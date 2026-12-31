package main

import (
	"syscall"
	"unsafe"
)

// The second first-run screen: what the app does not promise. Nothing works until it is agreed to.

const (
	termsVersion = 1 // raise it when the wording changes in substance, and everyone is asked again

	idGo   = 1 // Enter
	idPrev = 3
	idTick = 4
)

var (
	termWnd   uintptr
	termTick  uintptr
	termYes   bool
	termGo    uintptr
	termCard  rect
	termFonts []uintptr
)

func termsText() []string {
	return []string{
		tr("الترجمة آلية وممكن تغلط.", "Translations are automatic and can be wrong."),
		tr("أسعار العملات تقريبية، وممكن تختلف عن سعر البنك.", "Exchange rates are approximate and may differ from your bank's."),
		tr("لا تعتمد على البرنامج في القرارات المهمة، مثل القانونية أو الطبية أو المالية.", "Do not rely on the app for important decisions, such as legal, medical or financial ones."),
		tr("البرنامج مجاني ومقدم كما هو بدون أي ضمان، وما نتحمل أي مسؤولية عن أي خطأ أو ضرر ينتج عن استخدامه.", "The app is free and provided as is, without any warranty. We accept no responsibility for any error or damage that results from using it."),
	}
}

func showTerms() {
	if termWnd != 0 {
		call("ShowWindow", termWnd, 9)
		call("SetForegroundWindow", termWnd)
		return
	}
	view = cfg.Target
	var cp point
	call("GetCursorPos", ptr(&cp))
	setDPI = dpiAt(cp)
	d := func(v int32) int32 { return v * setDPI / 96 }
	const W = 520
	style, ex := uintptr(0x00CA0000), uintptr(0x00010000)
	if rtlUI() {
		ex |= 0x00400000
	}
	termWnd = call("CreateWindowExW", ex, w("WeshYaniTerms"), w(name()), style, 0, 0, 100, 100, 0, 0, inst, 0)
	frameLook(termWnd)
	termYes = false
	f, fb := font(11, setDPI, false), font(13, setDPI, true)
	termFonts = []uintptr{f, fb}
	dc := call("GetDC", termWnd)
	high := func(s string, f uintptr, width int32) int32 { // height of s wrapped at width
		u, _ := syscall.UTF16FromString(s)
		old := call("SelectObject", dc, f)
		r := rect{0, 0, width, 0}
		call("DrawTextW", dc, ptr(&u[0]), uintptr(len(u)-1), ptr(&r), 0x0C10) // word wrap, measure, no prefix
		call("SelectObject", dc, old)
		return r.B
	}
	add := func(id int, class, text string, style uint32, x, y, wd, h int32, f uintptr) uintptr {
		c := call("CreateWindowExW", 0, w(class), w(text), uintptr(style|0x50000000), uintptr(x), uintptr(y), uintptr(wd), uintptr(h), termWnd, uintptr(id), inst, 0)
		call("SendMessageW", c, 0x30, f, 1)
		return c
	}
	x, inner, y := d(38), d(W-76), d(86)
	put := func(s string, f uintptr, left, gap int32) {
		if rtlUI() {
			s = rtlText(s)
		}
		h := high(s, f, inner-left)
		add(0, "STATIC", s, 0x80, x+left, y, inner-left, h, f) // no prefix
		y += h + gap
	}
	put(tr("قبل ما تبدأ", "Before you start"), fb, 0, d(12))
	for _, s := range termsText() {
		add(0, "STATIC", "\u2022", 0x80, x, y, d(14), d(20), f)
		put(s, f, d(16), d(9))
	}
	termCard = rect{d(20), d(72), d(W - 20), y + d(9)}
	y = termCard.B + d(12)
	termTick = add(idTick, "BUTTON", tr("قرأت هذا وأوافق عليه", "I have read this and I agree"), 0x0001000B, d(24), y, d(W-48), d(28), f)
	y += d(40)
	// the way forward sits at the end of the row, in either reading direction
	add(idPrev, "BUTTON", tr("رجوع", "Back"), 0x0001000B, d(20), y, d(110), d(36), f)
	termGo = add(idGo, "BUTTON", tr("متابعة", "Continue"), 0x0801000B, d(W-20-180), y, d(180), d(36), f) // disabled until ticked
	call("ReleaseDC", termWnd, dc)

	r := rect{0, 0, d(W), y + d(52)}
	call("AdjustWindowRectEx", ptr(&r), style, 0, ex)
	mi := monitorInfo{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	call("GetMonitorInfoW", call("MonitorFromPoint", cp.pack(), 2), ptr(&mi))
	ww, hh := r.R-r.L, r.B-r.T
	call("SetWindowPos", termWnd, 0, uintptr((mi.Work.L+mi.Work.R-ww)/2), uintptr(max(mi.Work.T, (mi.Work.T+mi.Work.B-hh)/2)), uintptr(ww), uintptr(hh), 0x4)
	call("ShowWindow", termWnd, 5)
	call("SetForegroundWindow", termWnd)
	call("SetFocus", termTick)
}

func agree() {
	c := cfg
	c.Agreed, c.Seen = termsVersion, newsFor
	if err := saveConfig(c); err != nil {
		msgBox(termWnd, err.Error(), name(), 0x10)
		return
	}
	cfg, needWelcome = c, false
	updateTray()
	page = pageGeneral // where the download is
	showSettings()     // first, so there is no gap between the two windows
	call("DestroyWindow", termWnd)
}

func termProc(h uintptr, m uint32, wp, lp uintptr) uintptr {
	d := func(v int32) int32 { return v * setDPI / 96 }
	switch m {
	case 0x0111:
		if code := wp >> 16 & 0xffff; code != 0 && code != 5 { // pressed, or pressed twice quickly
			return 0
		}
		switch wp & 0xffff {
		case idTick:
			termYes = !termYes
			call("InvalidateRect", termTick, 0, 0)
			on := uintptr(0)
			if termYes {
				on = 1
			}
			call("EnableWindow", termGo, on)
			call("InvalidateRect", termGo, 0, 1)
		case idGo:
			if f := call("GetFocus"); lp == 0 && f != 0 && f == call("GetDlgItem", h, idPrev) { // Enter on "Back"
				clickFocused(h)
			} else if termYes {
				agree()
			}
		case idPrev:
			langChosen = false
			call("DestroyWindow", h)
			showWelcome()
		case 2:
			call("DestroyWindow", h)
		}
		return 0
	case 0x0014:
		var r rect
		call("GetClientRect", h, ptr(&r))
		defer unmirror(wp)()
		pageFill(h, wp, r)
		paintHeader(wp, r)
		roundBox(wp, termCard, d(14), colCard, colEdge) // same margins on both sides, so no mirroring needed
		return 1
	case 0x0138:
		call("SetTextColor", wp, uintptr(colInk))
		call("SetBkColor", wp, uintptr(colCard))
		return brushFor(colCard)
	case 0x002B:
		di := readDrawItem(lp)
		switch di.ID {
		case idTick:
			drawTick(&di)
		case idPrev:
			flatButton(&di, tr("رجوع", "Back"), termFonts[0], colPage)
		default:
			mainButton(&di, tr("متابعة", "Continue"), termFonts[0], colPage)
		}
		return 1
	case 0x0002:
		termWnd = 0
		if setWnd == 0 {
			view = ""
		}
		for _, f := range termFonts {
			call("DeleteObject", f)
		}
		return 0
	}
	return call("DefWindowProcW", h, uintptr(m), wp, lp)
}

// drawTick draws the box to tick, with its words.
func drawTick(di *drawItem) {
	d := func(v int32) int32 { return v * setDPI / 96 }
	buffered(di.Dc, di.R, func(dc uintptr) {
		pageFill(di.Hwnd, dc, di.R)
		s := d(18)
		top := (di.R.B - s) / 2
		box, text, fl := rect{0, top, s, top + s}, rect{s + d(8), 0, di.R.R, di.R.B}, uintptr(0)
		if rtlUI() {
			box, text, fl = rect{di.R.R - s, top, di.R.R, top + s}, rect{0, 0, di.R.R - s - d(8), di.R.B}, 0x20002
		}
		back, edge := colField, colFieldEdge
		if termYes {
			back, edge = colAccent, colAccent
		}
		if tabbed(di) {
			edge = colInk
		}
		roundBox(dc, box, d(8), back, edge)
		if termYes {
			drawIcon(dc, "tick", box.L+d(1), box.T+d(1), s-2*d(1), 0xFFFFFF)
		}
		textIn(dc, tr("قرأت هذا وأوافق عليه", "I have read this and I agree"), text, termFonts[0], colInk, fl)
	})
}
