package main

import (
	"strings"
	"syscall"
	"unsafe"
)

// The support page: it says that giving is optional and brings nothing extra, and asks before opening the link.

// support is the developer's donation page, as a full https address. While it is empty, nothing about support is shown.
// It is filled in only by a build with the "support" tag (support_on.go).
// Support must stay optional and unlock nothing: the Microsoft Store counts anything else as a purchase.
var support = supportPage

// supportURL is the page in Arabic for an Arabic interface, and in English for the others.
func supportURL() string {
	if uiLang() == "ar" {
		return strings.Replace(support, "/en/", "/ar/", 1)
	}
	return support
}

const (
	idSupYes = 11
	idSupNo  = 2 // Esc
)

var (
	supWnd   uintptr
	supFonts []uintptr
	supCard  rect
)

func supportOn() bool { return strings.HasPrefix(support, "https://") }

func supportLabel() string { return tr("دعم المطور", "Support the developer") }

// supportShort is the label of the small button in Settings: one word in most languages, then a heart.
func supportShort() string {
	s := tr("دعم المطور", "Support") + " \u2665"
	if rtlUI() { // keeps the heart after the words
		s = "\u200f" + s + "\u200f"
	}
	return s
}

func supportText() []string {
	return []string{
		tr("الدعم اختياري، ومو مطلوب منك.", "Support is optional, and nobody expects it from you."),
		tr("وما يعطيك أي مزايا إضافية. البرنامج مجاني بالكامل للكل.", "It gives you no extra features. The app is totally free for everyone."),
		tr("دعواتكم وتمنياتكم لي بالتوفيق تكفي.", "Your prayers and good wishes for me are enough."),
	}
}

func showSupport(parent uintptr) {
	if supWnd != 0 {
		call("SetForegroundWindow", supWnd)
		return
	}
	var cp point
	call("GetCursorPos", ptr(&cp))
	d := func(v int32) int32 { return v * setDPI / 96 }
	const W = 480
	style, ex := uintptr(0x00C80000), uintptr(0x00010000)
	if rtlUI() {
		ex |= 0x00400000
	}
	supWnd = call("CreateWindowExW", ex, w("WeshYaniSupport"), w(name()), style, 0, 0, 100, 100, parent, 0, inst, 0)
	f, fb := font(11, setDPI, false), font(13, setDPI, true)
	supFonts = []uintptr{f, fb}
	dc := call("GetDC", supWnd)
	add := func(id int, class, text string, style uint32, x, y, wd, h int32, f uintptr) uintptr {
		c := call("CreateWindowExW", 0, w(class), w(text), uintptr(style|0x50000000), uintptr(x), uintptr(y), uintptr(wd), uintptr(h), supWnd, uintptr(id), inst, 0)
		call("SendMessageW", c, 0x30, f, 1)
		return c
	}
	x, inner, y := d(38), d(W-76), d(86)
	put := func(s string, f uintptr, gap int32) {
		if rtlUI() {
			s += "\u200f"
		}
		u, _ := syscall.UTF16FromString(s)
		old := call("SelectObject", dc, f)
		r := rect{0, 0, inner, 0}
		call("DrawTextW", dc, ptr(&u[0]), uintptr(len(u)-1), ptr(&r), 0x0C10)
		call("SelectObject", dc, old)
		add(0, "STATIC", s, 0x80, x, y, inner, r.B, f)
		y += r.B + gap
	}
	put(supportLabel(), fb, d(12))
	for _, s := range supportText() {
		put(s, f, d(8))
	}
	y += d(8)
	put(tr("متأكد إنك تبي تدعم المطور؟", "Are you sure you want to support the developer?"), fb, d(4))
	supCard = rect{d(20), d(72), d(W - 20), y + d(8)}
	y = supCard.B + d(12)
	add(idSupYes, "BUTTON", tr("متأكد", "Yes, I'm sure"), 0x0001000B, d(20), y, d(214), d(36), f)
	no := add(idSupNo, "BUTTON", tr("لا، شكرًا", "No, thanks"), 0x00010001, d(W-20-214), y, d(214), d(36), f)
	call("ReleaseDC", supWnd, dc)

	r := rect{0, 0, d(W), y + d(52)}
	call("AdjustWindowRectEx", ptr(&r), style, 0, ex)
	mi := monitorInfo{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	call("GetMonitorInfoW", call("MonitorFromPoint", cp.pack(), 2), ptr(&mi))
	ww, hh := r.R-r.L, r.B-r.T
	call("SetWindowPos", supWnd, 0, uintptr((mi.Work.L+mi.Work.R-ww)/2), uintptr(max(mi.Work.T, (mi.Work.T+mi.Work.B-hh)/2)), uintptr(ww), uintptr(hh), 0x4)
	call("ShowWindow", supWnd, 5)
	call("SetForegroundWindow", supWnd)
	call("SetFocus", no) // Enter alone never opens the link
}

// greenButton draws one of the app's main buttons.
func greenButton(di *drawItem, label string, f uintptr, page uint32) {
	defer unmirror(di.Dc)()
	fill(di.Dc, di.R, page)
	back := uint32(colAccent)
	if di.State&0x11 != 0 { // pressed, or reached with Tab
		back = 0x64801A
	}
	roundBox(di.Dc, di.R, 10*setDPI/96, back, back)
	fl := uintptr(1)
	if rtlUI() {
		fl |= 0x20000
	}
	textIn(di.Dc, label, di.R, f, 0xFFFFFF, fl)
}

func supportProc(h uintptr, m uint32, wp, lp uintptr) uintptr {
	switch m {
	case 0x0111:
		if wp>>16&0xffff != 0 {
			return 0
		}
		switch wp & 0xffff {
		case idSupYes:
			call("DestroyWindow", h)
			openURL(supportURL())
		case idSupNo:
			call("DestroyWindow", h)
		}
		return 0
	case 0x0014:
		var r rect
		call("GetClientRect", h, ptr(&r))
		defer unmirror(wp)()
		fill(wp, r, colPage)
		paintHeader(wp, r)
		roundBox(wp, supCard, 14*setDPI/96, colCard, colEdge)
		return 1
	case 0x0138:
		call("SetTextColor", wp, colInk)
		call("SetBkColor", wp, colCard)
		return call("GetStockObject", 0)
	case 0x002B:
		var di drawItem
		call("RtlMoveMemory", ptr(&di), lp, unsafe.Sizeof(di))
		greenButton(&di, tr("متأكد", "Yes, I'm sure"), supFonts[0], colPage)
		return 1
	case 0x0002:
		supWnd = 0
		for _, f := range supFonts {
			call("DeleteObject", f)
		}
		return 0
	}
	return call("DefWindowProcW", h, uintptr(m), wp, lp)
}
