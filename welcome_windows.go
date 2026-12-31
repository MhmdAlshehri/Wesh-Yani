package main

import "unsafe"

// The first window a new user sees: pick a language, and everything after it speaks that language.

const idWelcome = 2000 // + index in langs

var (
	welWnd      uintptr
	needWelcome bool // still to do: the language choice, the notice, or both
	langChosen  bool // only the notice is left
	baseQuality string
	welFonts    []uintptr
)

func sysLang() string { return langFromID(uint16(call("GetUserDefaultUILanguage"))) }

// openMain shows the settings, or whichever first-run screen is still to be answered.
func openMain() {
	if needWelcome {
		if langChosen {
			showTerms()
		} else {
			showWelcome()
		}
		return
	}
	showSettings()
}

func showWelcome() {
	if welWnd != 0 {
		call("ShowWindow", welWnd, 9)
		call("SetForegroundWindow", welWnd)
		return
	}
	view = sysLang()
	var cp point
	call("GetCursorPos", ptr(&cp))
	setDPI = dpiAt(cp)
	d := func(v int32) int32 { return v * setDPI / 96 }
	const W, H = 700, 400
	style, ex := uintptr(0x00CA0000), uintptr(0x00010000)
	r := rect{0, 0, d(W), d(H)}
	call("AdjustWindowRectEx", ptr(&r), style, 0, ex)
	mi := monitorInfo{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	call("GetMonitorInfoW", call("MonitorFromPoint", cp.pack(), 2), ptr(&mi))
	ww, hh := r.R-r.L, r.B-r.T
	welWnd = call("CreateWindowExW", ex, w("WeshYaniWelcome"), w(name()), style,
		uintptr((mi.Work.L+mi.Work.R-ww)/2), uintptr(max(mi.Work.T, (mi.Work.T+mi.Work.B-hh)/2)), uintptr(ww), uintptr(hh), 0, 0, inst, 0)
	frameLook(welWnd)
	welFonts = []uintptr{font(12, setDPI, false), font(12, setDPI, true)}
	var focus uintptr
	for i, l := range langs {
		x, y := int32(20+(i%3)*223), int32(112+(i/3)*55)
		b := call("CreateWindowExW", 0, w("BUTTON"), w(l.Native), 0x5001000B, uintptr(d(x)), uintptr(d(y)), uintptr(d(214)), uintptr(d(46)), welWnd, uintptr(idWelcome+i), inst, 0)
		if l.Code == view {
			focus = b
		}
	}
	call("ShowWindow", welWnd, 5)
	call("SetForegroundWindow", welWnd)
	call("SetFocus", focus)
}

func chooseLanguage(code string) {
	langChosen = true
	cfg.Target = code
	cfg.Quality = baseQuality
	// start from the currency of the Windows region, when it is one the app offers
	var b [8]uint16
	if call("GetLocaleInfoEx", 0, 0x15, ptr(&b[0]), 8) > 0 {
		for _, c := range currencies {
			if c.Code == utf16Text(b[:]) {
				cfg.Currency = c.Code
			}
		}
	}
	updateTray()
	old := welWnd
	welWnd = 0
	showTerms() // first, so there is no gap between the two windows
	call("DestroyWindow", old)
}

func welProc(h uintptr, m uint32, wp, lp uintptr) uintptr {
	d := func(v int32) int32 { return v * setDPI / 96 }
	switch m {
	case 0x0111:
		id := int(wp & 0xffff)
		if i := id - idWelcome; i >= 0 && i < len(langs) && wp>>16&0xffff == 0 {
			chooseLanguage(langs[i].Code)
		} else if id == 1 { // Enter
			clickFocused(h)
		} else if id == 2 {
			call("DestroyWindow", h)
		}
		return 0
	case 0x0014:
		var r rect
		call("GetClientRect", h, ptr(&r))
		pageFill(h, wp, r)
		paintHeader(wp, r)
		say := "Choose your language"
		if view != "en" { // in the PC's own language, with English beside it
			say = tr("اختر لغتك", say) + "  ·  " + say
		}
		textIn(wp, say, rect{d(20), d(62), r.R - d(20), d(108)}, welFonts[1], colInk, 1)
		return 1
	case 0x002B:
		var di drawItem
		call("RtlMoveMemory", ptr(&di), lp, unsafe.Sizeof(di))
		l := langs[int(di.ID)-idWelcome]
		back, edge := colCard, colEdge
		if di.State&0x11 != 0 { // pressed or focused
			back, edge = colHover, colAccent
		}
		pageFill(di.Hwnd, di.Dc, di.R)
		roundBox(di.Dc, di.R, d(12), back, edge)
		drawFlag(di.Dc, langFlag[l.Code], d(12), (di.R.B-d(24))/2, d(32), d(24))
		textIn(di.Dc, l.Native, rect{d(54), 0, di.R.R - d(8), di.R.B}, welFonts[0], colInk, 0)
		return 1
	case 0x0002:
		if h == welWnd {
			welWnd = 0
		}
		if setWnd == 0 && termWnd == 0 {
			view = ""
		}
		for _, f := range welFonts {
			call("DeleteObject", f)
		}
		return 0
	}
	return call("DefWindowProcW", h, uintptr(m), wp, lp)
}
