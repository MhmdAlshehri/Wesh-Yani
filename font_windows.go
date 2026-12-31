package main

import "sync"

func loadPlex() {
	for _, b := range [][]byte{plexRegular, plexMedium, plexBold} {
		var n uint32
		call("AddFontMemResourceEx", ptr(&b[0]), uintptr(len(b)), 0, ptr(&n))
	}
}

type fontKind struct {
	pt, dpi int32
	bold    bool
	plex    bool
}

var (
	fontMu    sync.Mutex
	fontKinds = map[uintptr]fontKind{} // what font() made
	fontTwins = map[fontKind]uintptr{} // the other face in the same size, kept for the life of the app
)

// plexHeight sets Plex a little larger: at the same size its letters are smaller than the Windows ones.
func plexHeight(pt, dpi int32) uintptr { return uintptr(-(pt*dpi*108/72 + 50) / 100) }

func makeFont(k fontKind) uintptr {
	face, weight, height := "Segoe UI", uintptr(400), uintptr(-k.pt*k.dpi/72)
	if k.bold {
		weight = 600
	}
	if k.plex {
		face, height = "Wesh Yani Arabic", plexHeight(k.pt, k.dpi)
		if k.bold {
			weight = 700
		}
	}
	return call("CreateFontW", height, 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, w(face))
}

// font is the font of the app's own words, in the language they are shown in.
func font(pt, dpi int32, bold bool) uintptr {
	k := fontKind{pt, dpi, bold, rtlUI()}
	f := makeFont(k)
	fontMu.Lock()
	fontKinds[f] = k
	fontMu.Unlock()
	return f
}

// forget is for fonts made elsewhere: Windows gives a deleted font's number to a new one.
func forget(f uintptr) uintptr {
	fontMu.Lock()
	delete(fontKinds, f)
	fontMu.Unlock()
	return f
}

// fit returns f, or the other face in its size when that suits s better: Arabic letters are
// always drawn in Plex, and text with a letter Plex does not have is drawn in the Windows font.
func fit(f uintptr, s string) uintptr {
	fontMu.Lock()
	defer fontMu.Unlock()
	k, ok := fontKinds[f]
	if !ok {
		return f
	}
	plex := (k.plex || hasArabic(s)) && plexHas(s)
	if plex == k.plex {
		return f
	}
	k.plex = plex
	if fontTwins[k] == 0 {
		fontTwins[k] = makeFont(k)
	}
	return fontTwins[k]
}

// popupFont draws a translation: Arabic letters in Plex, a little heavier for the dark box.
func popupFont(s string, pt, dpi int32) uintptr {
	if hasArabic(s) && plexHas(s) {
		return forget(call("CreateFontW", plexHeight(pt, dpi), 0, 0, 0, 500, 0, 0, 0, 1, 0, 0, 5, 0, w("Wesh Yani Arabic Medium")))
	}
	return forget(makeFont(fontKind{pt, dpi, false, false}))
}
