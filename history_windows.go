package main

import (
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// The list on the History page: days, newest first, each with its translations on one card.

type histRow struct {
	y, h  int32
	day   string // a day's name, or an entry when empty
	e     histEntry
	first bool // the first and last entry of a day round off its card
	last  bool
}

var (
	histWnd  uintptr
	histRows []histRow
	histBar  scroller
	histOpen = map[histEntry]bool{} // entries shown in full
	histDone histEntry              // the one just copied
	histFind string
)

// remember keeps one finished translation, when the user wants a history.
func remember(from, to, text, out string) {
	if !cfg.History || strings.TrimSpace(out) == "" {
		return
	}
	addHistory(histEntry{time.Now().Unix(), from, to, text, out}, cfg.HistoryDays)
	if histWnd != 0 {
		layHistory()
	} else if setWnd != 0 && page == pageHistory {
		buildPage() // the first one: the empty picture gives way to the list
	}
}

func moneyText(ms []moneyRow) string {
	var out []string
	for _, m := range ms {
		if m.text == "" {
			out = append(out, m.v1+" "+curName(m.cur1)+" = "+m.v2+" "+curName(m.cur2))
		}
	}
	return strings.Join(out, "\n")
}

func dayName(t, now time.Time) string {
	switch daysApart(t, now) {
	case 0:
		return tr("اليوم", "Today")
	case 1:
		return tr("أمس", "Yesterday")
	}
	type place struct{ locale, form string }
	p, ok := map[string]place{
		"ar": {"ar-EG", "d MMMM yyyy"}, "en": {"en-GB", "d MMMM yyyy"}, "fr": {"fr-FR", "d MMMM yyyy"}, "es": {"es-ES", "d 'de' MMMM 'de' yyyy"},
		"ru": {"ru-RU", "d MMMM yyyy"}, "ja": {"ja-JP", "yyyy'年'M'月'd'日'"}, "tr": {"tr-TR", "d MMMM yyyy"}, "zh": {"zh-CN", "yyyy'年'M'月'd'日'"},
		"hi": {"hi-IN", "d MMMM yyyy"}, "ur": {"ur-PK", "d MMMM yyyy"}, "ko": {"ko-KR", "yyyy'년' M'월' d'일'"}, "de": {"de-DE", "d. MMMM yyyy"},
		"pt": {"pt-BR", "d 'de' MMMM 'de' yyyy"}, "id": {"id-ID", "d MMMM yyyy"},
	}[uiLang()]
	if ok && has("GetDateFormatEx") {
		st := systemTime(t)
		var b [80]uint16
		if call("GetDateFormatEx", w(p.locale), 0, ptr(&st), w(p.form), ptr(&b[0]), 80, 0) > 0 {
			return utf16Text(b[:])
		}
	}
	return t.Format("2006-01-02")
}

func systemTime(t time.Time) [8]uint16 {
	return [8]uint16{uint16(t.Year()), uint16(t.Month()), uint16(t.Weekday()), uint16(t.Day()), uint16(t.Hour()), uint16(t.Minute()), uint16(t.Second())}
}

// clock is the time of day, the way this Windows writes it.
func clock(t time.Time) string {
	st := systemTime(t)
	var b [40]uint16
	if call("GetTimeFormatEx", 0, 2, ptr(&st), 0, ptr(&b[0]), 40) > 0 {
		return utf16Text(b[:])
	}
	return t.Format("15:04")
}

// histParts are the places inside one entry, for a list wd wide: its texts, its time and its copy and delete buttons.
func histParts(dc uintptr, wd int32) (texts, when, button, bin rect) {
	d := func(v int32) int32 { return v * setDPI / 96 }
	a, _ := textWidth(dc, tr("نسخ", "Copy"), setFonts[2], 0)
	b, _ := textWidth(dc, "✓ "+tr("انتسخ", "Copied"), setFonts[2], 0)
	c, _ := textWidth(dc, clock(time.Date(2026, 12, 28, 22, 58, 0, 0, time.Local)), setFonts[2], 0)
	e, _ := textWidth(dc, clock(time.Date(2026, 12, 28, 10, 58, 0, 0, time.Local)), setFonts[2], 0)
	bw, tw := max(a, b)+d(20), max(c, e)+d(4)
	right := wd - d(12) // the strip for scrolling is outside this
	bin = rect{right - d(8) - d(26), 0, right - d(8), d(26)}
	button = rect{bin.L - d(4) - bw, 0, bin.L - d(4), d(26)}
	when = rect{button.L - d(10) - tw, 0, button.L - d(10), 0}
	texts = rect{d(14), 0, when.L - d(10), 0}
	if rtlUI() {
		flip := func(r rect) rect { return rect{wd - r.R, r.T, wd - r.L, r.B} }
		texts, when, button, bin = flip(texts), flip(when), flip(button), flip(bin)
	}
	return
}

func tall(dc uintptr, s string, f uintptr, wd int32) int32 {
	u, _ := syscall.UTF16FromString(strings.ReplaceAll(s, "\x00", ""))
	old := call("SelectObject", dc, fit(f, s))
	r := rect{0, 0, wd, 0}
	call("DrawTextW", dc, ptr(&u[0]), uintptr(len(u)-1), ptr(&r), 0x10|0x400|0x800|0x2000)
	call("SelectObject", dc, old)
	return r.B
}

// layHistory works out where every row goes, after anything changed.
func layHistory() {
	if histWnd == 0 {
		return
	}
	d := func(v int32) int32 { return v * setDPI / 96 }
	var r rect
	call("GetClientRect", histWnd, ptr(&r))
	dc := call("GetDC", histWnd)
	texts, _, _, _ := histParts(dc, r.R)
	histRows = nil
	y, now, day := int32(0), time.Now(), -1
	for _, e := range searchHistory(histFind) {
		t := time.Unix(e.At, 0)
		if n := daysApart(t, now); n != day {
			if day != -1 {
				histRows[len(histRows)-1].last = true
				y += d(6)
			}
			day = n
			histRows = append(histRows, histRow{y: y, h: d(26), day: dayName(t, now)})
			y += d(26)
			histRows = append(histRows, histRow{y: y, first: true, e: e})
		} else {
			histRows = append(histRows, histRow{y: y, e: e})
		}
		it := &histRows[len(histRows)-1]
		it.h = d(48)
		if histOpen[e] {
			wd := texts.R - texts.L
			it.h = max(it.h, tall(dc, e.Out, setFonts[0], wd)+tall(dc, e.Text, setFonts[2], wd)+d(16))
		}
		y += it.h
	}
	if n := len(histRows); n > 0 {
		histRows[n-1].last = true
	}
	call("ReleaseDC", histWnd, dc)
	histBar.total, histBar.view = y, r.B
	histBar.clamp()
	call("InvalidateRect", histWnd, 0, 0)
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func paintHistory(dc uintptr, r rect) {
	d := func(v int32) int32 { return v * setDPI / 96 }
	pageFill(histWnd, dc, r)
	if len(histRows) == 0 {
		say := tr("ما لقيت شيء بهذي الكلمة", "Nothing found")
		if strings.TrimSpace(histFind) == "" {
			say = tr("ما فيه ترجمات محفوظة للحين", "No saved translations yet")
		}
		textIn(dc, say, r, setFonts[0], colSoft, centred())
		return
	}
	texts, when, button, bin := histParts(dc, r.R)
	rtl := rtlUI()
	side := func(s string) uintptr { // each text reads its own way, but starts at the window's side
		fl := uintptr(0)
		if rtl {
			fl = 2
		}
		if isRTL(detect(s)) {
			fl |= 0x20000
		}
		return fl
	}
	card := rect{0, 0, r.R - d(12), 0}
	if rtl {
		card.L, card.R = d(12), r.R
	}
	for _, it := range histRows {
		top := it.y - histBar.pos
		if top+it.h < 0 {
			continue
		}
		if top >= r.B {
			break
		}
		if it.day != "" {
			fl := uintptr(0)
			if rtl {
				fl = 0x20002
			}
			textIn(dc, it.day, rect{card.L + d(2), top, card.R - d(2), top + it.h}, setFonts[2], colSoft, fl)
			continue
		}
		box := rect{card.L, top, card.R, top + it.h}
		round := box // a card whose cut-off ends lie outside the clip
		if !it.first {
			round.T -= d(20)
		}
		if !it.last {
			round.B += d(20)
		}
		saved := call("SaveDC", dc)
		call("IntersectClipRect", dc, uintptr(box.L), uintptr(max(0, box.T)), uintptr(box.R), uintptr(box.B))
		roundBox(dc, round, d(14), colCard, colEdge)
		if !it.first {
			fill(dc, rect{box.L + d(14), box.T, box.R - d(14), box.T + 1}, colEdge)
		}
		if histOpen[it.e] {
			y := top + d(7)
			put := func(s string, f uintptr, ink uint32) {
				h := tall(dc, s, f, texts.R-texts.L)
				u, _ := syscall.UTF16FromString(strings.ReplaceAll(s, "\x00", ""))
				old := call("SelectObject", dc, fit(f, s))
				call("SetBkMode", dc, 1)
				call("SetTextColor", dc, uintptr(ink))
				at := rect{texts.L, y, texts.R, y + h}
				call("DrawTextW", dc, ptr(&u[0]), uintptr(len(u)-1), ptr(&at), side(s)|0x10|0x800|0x2000)
				call("SelectObject", dc, old)
				y += h + d(2)
			}
			put(it.e.Out, setFonts[0], colInk)
			put(it.e.Text, setFonts[2], colSoft)
		} else {
			textIn(dc, oneLine(it.e.Out), rect{texts.L, top + d(5), texts.R, top + d(26)}, setFonts[0], colInk, side(it.e.Out))
			textIn(dc, oneLine(it.e.Text), rect{texts.L, top + d(25), texts.R, top + d(43)}, setFonts[2], colSoft, side(it.e.Text))
		}
		textIn(dc, clock(time.Unix(it.e.At, 0)), rect{when.L, top, when.R, top + d(48)}, setFonts[2], colSoft, 1)
		b := rect{button.L, top + d(11), button.R, top + d(11) + button.B}
		label, ink := tr("نسخ", "Copy"), colInk
		if it.e == histDone {
			label, ink = "✓ "+tr("انتسخ", "Copied"), colAccent
		}
		roundBox(dc, b, d(8), colField, colFieldEdge)
		textIn(dc, label, b, setFonts[2], ink, centred())
		drawIcon(dc, "bin", bin.L+(bin.R-bin.L-d(16))/2, top+d(16), d(16), colSoft)
		call("RestoreDC", dc, saved)
	}
	histBar.draw(dc, histTrack(r))
}

func histTrack(r rect) rect {
	d := func(v int32) int32 { return v * setDPI / 96 }
	if rtlUI() {
		return rect{0, 0, d(6), r.B}
	}
	return rect{r.R - d(6), 0, r.R, r.B}
}

func histProc(h uintptr, m uint32, wp, lp uintptr) uintptr {
	d := func(v int32) int32 { return v * setDPI / 96 }
	var r rect
	call("GetClientRect", h, ptr(&r))
	hit := func(p point) (e histEntry, copyIt, dropIt, ok bool) {
		for _, it := range histRows {
			top := it.y - histBar.pos
			if it.day == "" && p.Y >= top && p.Y < top+it.h {
				dc := call("GetDC", h)
				_, _, b, bin := histParts(dc, r.R)
				call("ReleaseDC", h, dc)
				on := func(b rect) bool { return p.X >= b.L && p.X < b.R && p.Y >= top+d(11) && p.Y < top+d(11)+b.B }
				return it.e, on(b), on(bin), true
			}
		}
		return histEntry{}, false, false, false
	}
	scroll := func(by int32) {
		histBar.pos += by
		histBar.clamp()
		call("InvalidateRect", h, 0, 0)
	}
	switch m {
	case 0x000F:
		var ps paintStruct
		dc := call("BeginPaint", h, ptr(&ps))
		buffered(dc, r, func(dc uintptr) { paintHistory(dc, r) })
		call("EndPaint", h, ptr(&ps))
		return 0
	case 0x0014:
		return 1
	case 0x0087: // WM_GETDLGCODE: the arrows scroll
		return 1
	case 0x0100:
		switch wp {
		case 0x26:
			scroll(-d(48))
		case 0x28:
			scroll(d(48))
		case 0x21:
			scroll(-r.B + d(48))
		case 0x22:
			scroll(r.B - d(48))
		case 0x24:
			scroll(-histBar.total)
		case 0x23:
			scroll(histBar.total)
		}
		return 0
	case 0x020A:
		scroll(-int32(int16(wp>>16)) * d(96) / 120)
		return 0
	case 0x0201:
		call("SetFocus", h)
		if histBar.press(unmirrored(h, mousePoint(lp)), histTrack(r)) {
			call("SetCapture", h)
			call("InvalidateRect", h, 0, 0)
		}
		return 0
	case 0x0200:
		if histBar.drag {
			histBar.move(unmirrored(h, mousePoint(lp)), histTrack(r))
			call("InvalidateRect", h, 0, 0)
		}
		return 0
	case 0x0215: // WM_CAPTURECHANGED
		histBar.drag = false
		return 0
	case 0x0202:
		if histBar.drag {
			call("ReleaseCapture")
			return 0
		}
		e, copyIt, dropIt, ok := hit(unmirrored(h, mousePoint(lp)))
		switch {
		case !ok:
		case copyIt:
			if setClipText(e.Out) {
				histDone = e
				call("InvalidateRect", h, 0, 0)
				call("SetTimer", h, 1, 1500, 0)
			}
		case dropIt:
			delete(histOpen, e)
			dropHistory(e)
			if len(history) == 0 {
				buildPage()
			} else {
				layHistory()
			}
		default:
			if histOpen[e] {
				delete(histOpen, e)
			} else {
				histOpen[e] = true
			}
			layHistory()
		}
		return 0
	case 0x0113:
		call("KillTimer", h, 1)
		histDone = histEntry{}
		call("InvalidateRect", h, 0, 0)
		return 0
	case 0x0020:
		var p point
		call("GetCursorPos", ptr(&p))
		call("ScreenToClient", h, ptr(&p))
		if _, _, _, ok := hit(unmirrored(h, p)); ok {
			call("SetCursor", hand)
			return 1
		}
	case 0x0002:
		if h == histWnd { // and not the list of an earlier page
			histWnd, histRows, histDone = 0, nil, histEntry{}
			histOpen = map[histEntry]bool{}
		}
		return 0
	}
	return call("DefWindowProcW", h, uintptr(m), wp, lp)
}

// setClipText puts plain text on the clipboard.
func setClipText(s string) bool {
	s = strings.NewReplacer("\x00", "", "\r\n", "\r\n", "\n", "\r\n").Replace(s)
	u, err := syscall.UTF16FromString(s)
	if err != nil || len(u) < 2 || !openClip() {
		return false
	}
	call("EmptyClipboard")
	putClip(13, unsafe.Slice((*byte)(unsafe.Pointer(&u[0])), len(u)*2))
	call("CloseClipboard")
	return true
}
