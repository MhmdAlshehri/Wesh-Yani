package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

// The page shown once after an update: it asks for opinions and points to the contact links.

// newsFor is the version whose page this is. Someone who has seen it, or who installed that version new, does not get it again.
const newsFor = "1.2"

const (
	idNewsContact = 11
	idNewsClose   = 2 // Esc
)

var (
	newsWnd   uintptr
	newsFonts []uintptr
	newsCard  rect

	settingsAfterNews bool // Settings has something to say, once this page is closed
)

func newsDue(c Config, first bool) bool {
	return !first && c.Agreed >= termsVersion && c.Seen != newsFor
}

func newsText() []string {
	return []string{
		fmt.Sprintf(tr("شكرًا إنك حدّثت إلى نسخة %s.", "Thank you for updating to version %s."), newsFor),
		tr("الجديد: إعدادات مرتبة في صفحات، ومظهر فاتح وداكن وشروق وغروب، وسجل لترجماتك تشغّله إذا تبيه.", "What's new: settings arranged in pages, light, dark, sunrise and sunset looks, and a history of your translations that you can turn on if you want it."),
		tr("اكتب لنا المزايا اللي تتمناها والمشاكل اللي واجهتك، عشان نشتغل عليها في التحديثات الجاية.", "Tell us which features you would like and which problems you ran into, so we can work on them in the next updates."),
	}
}

// openNews shows the page and remembers that it was shown.
func openNews() {
	cfg.Seen = newsFor
	saveConfig(cfg)
	showNews()
}

func showNews() {
	if newsWnd != 0 {
		call("SetForegroundWindow", newsWnd)
		return
	}
	var cp point
	call("GetCursorPos", ptr(&cp))
	if setWnd == 0 {
		setDPI = dpiAt(cp)
	}
	d := func(v int32) int32 { return v * setDPI / 96 }
	const W = 480
	style, ex := uintptr(0x00C80000), uintptr(0x00010000)
	if rtlUI() {
		ex |= 0x00400000
	}
	newsWnd = call("CreateWindowExW", ex, w("WeshYaniNews"), w(name()), style, 0, 0, 100, 100, 0, 0, inst, 0)
	frameLook(newsWnd)
	f, fb := font(11, setDPI, false), font(13, setDPI, true)
	newsFonts = []uintptr{f, fb}
	dc := call("GetDC", newsWnd)
	add := func(id int, class, text string, style uint32, x, y, wd, h int32, f uintptr) uintptr {
		c := call("CreateWindowExW", 0, w(class), w(text), uintptr(style|0x50000000), uintptr(x), uintptr(y), uintptr(wd), uintptr(h), newsWnd, uintptr(id), inst, 0)
		call("SendMessageW", c, 0x30, f, 1)
		return c
	}
	x, inner, y := d(38), d(W-76), d(86)
	put := func(s string, f uintptr, gap int32) {
		if rtlUI() {
			s = rtlText(s)
		}
		u, _ := syscall.UTF16FromString(s)
		old := call("SelectObject", dc, f)
		r := rect{0, 0, inner, 0}
		call("DrawTextW", dc, ptr(&u[0]), uintptr(len(u)-1), ptr(&r), 0x0C10)
		call("SelectObject", dc, old)
		add(0, "STATIC", s, 0x80, x, y, inner, r.B, f)
		y += r.B + gap
	}
	put(tr("رأيك يهمنا", "Your opinion matters to us"), fb, d(12))
	for _, s := range newsText() {
		put(s, f, d(8))
	}
	newsCard = rect{d(20), d(72), d(W - 20), y + d(8)}
	y = newsCard.B + d(12)
	add(idNewsContact, "BUTTON", tr("طرق التواصل", "Contact us"), 0x0001000B, d(20), y, d(214), d(36), f)
	no := add(idNewsClose, "BUTTON", tr("إغلاق", "Close"), 0x0001000B, d(W-20-214), y, d(214), d(36), f)
	call("ReleaseDC", newsWnd, dc)

	r := rect{0, 0, d(W), y + d(52)}
	call("AdjustWindowRectEx", ptr(&r), style, 0, ex)
	mi := monitorInfo{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	call("GetMonitorInfoW", call("MonitorFromPoint", cp.pack(), 2), ptr(&mi))
	ww, hh := r.R-r.L, r.B-r.T
	call("SetWindowPos", newsWnd, 0, uintptr((mi.Work.L+mi.Work.R-ww)/2), uintptr(max(mi.Work.T, (mi.Work.T+mi.Work.B-hh)/2)), uintptr(ww), uintptr(hh), 0x4)
	call("ShowWindow", newsWnd, 5)
	call("SetForegroundWindow", newsWnd)
	call("SetFocus", no)
}

func newsProc(h uintptr, m uint32, wp, lp uintptr) uintptr {
	switch m {
	case 0x0111:
		if wp>>16&0xffff != 0 {
			return 0
		}
		switch wp & 0xffff {
		case 1: // Enter
			clickFocused(h)
		case idNewsContact:
			settingsAfterNews = false
			call("DestroyWindow", h)
			showPage(pageAbout)
		case idNewsClose:
			call("DestroyWindow", h)
		}
		return 0
	case 0x0014:
		var r rect
		call("GetClientRect", h, ptr(&r))
		defer unmirror(wp)()
		pageFill(h, wp, r)
		paintHeader(wp, r)
		roundBox(wp, newsCard, 14*setDPI/96, colCard, colEdge)
		return 1
	case 0x0138:
		call("SetTextColor", wp, uintptr(colInk))
		call("SetBkColor", wp, uintptr(colCard))
		return brushFor(colCard)
	case 0x002B:
		di := readDrawItem(lp)
		if di.ID == idNewsClose {
			flatButton(&di, tr("إغلاق", "Close"), newsFonts[0], colPage)
		} else {
			mainButton(&di, tr("طرق التواصل", "Contact us"), newsFonts[0], colPage)
		}
		return 1
	case 0x0002:
		newsWnd = 0
		for _, f := range newsFonts {
			call("DeleteObject", f)
		}
		if settingsAfterNews {
			settingsAfterNews = false
			showSettings()
		}
		return 0
	}
	return call("DefWindowProcW", h, uintptr(m), wp, lp)
}
