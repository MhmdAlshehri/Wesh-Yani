package main

import (
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

// Deciding whether a mouse gesture highlighted text. The text pointer is the usual sign. Some programs draw
// their own, and in browsers and PDF readers the pointer over text can be a hand or an arrow.

type bitmap struct {
	Type, W, H, Stride int32
	Planes, Bits       uint16
	Data               uintptr
}

// looksLikeBeam reports whether the drawn part of a pointer is a tall thin shape held near its middle.
func looksLikeBeam(on func(x, y int) bool, w, h, hotX, hotY int) bool {
	l, t, r, b := w, h, -1, -1
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if on(x, y) {
				l, t, r, b = min(l, x), min(t, y), max(r, x), max(b, y)
			}
		}
	}
	bw, bh := r-l+1, b-t+1
	if r < 0 || bh < 10 || bw*10 > bh*6 {
		return false
	}
	// the hot spot is inside, away from both ends: an arrow is held at its tip
	return hotX >= l-1 && hotX <= r+1 && hotY > t+bh/6 && hotY < b-bh/6
}

// beamShape applies looksLikeBeam to a pointer handle.
func beamShape(c uintptr) bool {
	var ii struct {
		Icon        int32
		X, Y        uint32
		Mask, Color uintptr
	}
	if call("GetIconInfo", c, ptr(&ii)) == 0 {
		return false
	}
	defer func() {
		call("DeleteObject", ii.Mask)
		if ii.Color != 0 {
			call("DeleteObject", ii.Color)
		}
	}()
	read := func(h uintptr) (bitmap, []byte) {
		var bm bitmap
		if h == 0 || call("GetObjectW", h, unsafe.Sizeof(bm), ptr(&bm)) == 0 || bm.W <= 0 || bm.H <= 0 || bm.W > 256 || bm.H > 512 {
			return bitmap{}, nil
		}
		buf := make([]byte, int(bm.Stride)*int(bm.H))
		n := call("GetBitmapBits", h, uintptr(len(buf)), ptr(&buf[0]))
		if int(n) < len(buf) {
			return bitmap{}, nil
		}
		return bm, buf
	}
	bit := func(bm bitmap, b []byte, x, y int) bool { return b[y*int(bm.Stride)+x/8]>>(7-x%8)&1 == 1 }
	m, mb := read(ii.Mask)
	if mb == nil {
		return false
	}
	if ii.Color == 0 { // AND mask above, XOR mask below: a pixel shows when it covers or inverts the screen
		h := int(m.H) / 2
		return looksLikeBeam(func(x, y int) bool { return !bit(m, mb, x, y) || bit(m, mb, x, y+h) }, int(m.W), h, int(ii.X), int(ii.Y))
	}
	if cm, cb := read(ii.Color); cb != nil && cm.Bits == 32 {
		alpha := false
		for i := 3; i < len(cb); i += 4 {
			alpha = alpha || cb[i] != 0
		}
		if alpha {
			return looksLikeBeam(func(x, y int) bool { return cb[y*int(cm.Stride)+x*4+3] > 60 }, int(cm.W), int(cm.H), int(ii.X), int(ii.Y))
		}
	}
	return looksLikeBeam(func(x, y int) bool { return !bit(m, mb, x, y) }, int(m.W), int(m.H), int(ii.X), int(ii.Y))
}

// programs where text is highlighted with other pointers too, and Ctrl+C with nothing highlighted does nothing
var textApps = map[string]bool{
	"chrome": true, "msedge": true, "firefox": true, "brave": true, "opera": true, "vivaldi": true, "arc": true, "zen": true,
	"acrobat": true, "acrord32": true, "sumatrapdf": true, "foxitpdfreader": true, "foxitpdfeditor": true, "winword": true,
}

// frontApp is the name of the program in use, such as "chrome".
func frontApp() string {
	var pid uint32
	call("GetWindowThreadProcessId", call("GetForegroundWindow"), ptr(&pid))
	h, err := syscall.OpenProcess(0x1000, false, pid) // limited information only
	if err != nil {
		return ""
	}
	defer syscall.CloseHandle(h)
	var b [600]uint16
	n := uint32(len(b))
	if call("QueryFullProcessImageNameW", uintptr(h), 0, ptr(&b[0]), ptr(&n)) == 0 {
		return ""
	}
	return strings.TrimSuffix(strings.ToLower(filepath.Base(syscall.UTF16ToString(b[:]))), ".exe")
}

func frontRect() (r rect) {
	call("GetWindowRect", call("GetForegroundWindow"), ptr(&r))
	return
}

// mayBeText is asked when the pointer was not a text pointer. from and to are the ends of the gesture.
func mayBeText(app string, before, now rect, from, to point, dpi int32) bool {
	if !textApps[app] || before != now { // the window itself was being moved or resized
		return false
	}
	edge := 26 * dpi / 96
	if from.X >= now.R-edge || from.Y < now.T+edge*3/2 { // the scroll bar, or the tabs and title
		return false
	}
	return true
}
