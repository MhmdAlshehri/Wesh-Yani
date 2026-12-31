package main

import "unsafe"

// The menu of the tray icon, drawn by the app so it follows the look. Its texts stay in the menu itself
// for screen readers.

type menuRow struct {
	text, flag string
	line, sub  bool
}

var (
	menuRows  []menuRow
	menuFonts uintptr
	menuDPI   int32 = 96
)

const (
	menuChecked = 0x8
	menuSub     = 0x10
	menuLine    = 0x800
)

// addMenu puts one row at the end of menu. state is as for AppendMenuW, id the command or the menu to open.
func addMenu(menu, state, id uintptr, text, flag string) {
	n := call("GetMenuItemCount", menu)
	if state&menuLine != 0 {
		call("AppendMenuW", menu, menuLine, 0, 0)
	} else {
		call("AppendMenuW", menu, state, id, w(text))
	}
	menuRows = append(menuRows, menuRow{text, flag, state&menuLine != 0, state&menuSub != 0})
	mi := menuItemInfo{Mask: 0x100 | 0x20, Type: 0x100, Data: uintptr(len(menuRows))} // drawn by the app
	if state&menuLine != 0 {
		mi.Type |= menuLine
	}
	mi.Size = uint32(unsafe.Sizeof(mi))
	call("SetMenuItemInfoW", menu, n, 1, ptr(&mi))
}

// showMenu opens menu at p and gives what was picked, or 0.
func showMenu(menu uintptr, p point) int {
	mi := struct {
		Size, Mask, Style, MaxH uint32
		Back                    uintptr
		Help                    uint32
		Data                    uintptr
	}{Mask: 0x80000002, Back: brushFor(colCard)} // the background, of the menus inside too
	mi.Size = uint32(unsafe.Sizeof(mi))
	call("SetMenuInfo", menu, ptr(&mi))
	menuDPI = dpiAt(p)
	menuFonts = font(9, menuDPI, false)
	call("SetForegroundWindow", mainWnd)
	c := int(call("TrackPopupMenu", menu, 0x0100|0x0020, uintptr(p.X), uintptr(p.Y), 0, mainWnd, 0))
	call("DestroyMenu", menu)
	call("DeleteObject", menuFonts)
	menuRows, menuFonts = nil, 0
	return c
}

func rowOf(data uintptr) (menuRow, bool) {
	if data == 0 || data > uintptr(len(menuRows)) {
		return menuRow{}, false
	}
	return menuRows[data-1], true
}

// measureMenu answers WM_MEASUREITEM.
func measureMenu(lp uintptr) {
	var m struct {
		Type, ID, Item, W, H uint32
		Data                 uintptr
	}
	call("RtlMoveMemory", ptr(&m), lp, unsafe.Sizeof(m))
	row, ok := rowOf(m.Data)
	if m.Type != 1 || !ok {
		return
	}
	d := func(v int32) int32 { return v * menuDPI / 96 }
	if row.line {
		m.W, m.H = uint32(d(40)), uint32(d(9))
	} else {
		dc := call("GetDC", mainWnd)
		n, _ := textWidth(dc, row.text, menuFonts, 0)
		call("ReleaseDC", mainWnd, dc)
		m.W, m.H = uint32(n+d(28+30+28)), uint32(d(27))
	}
	call("RtlMoveMemory", lp, ptr(&m), unsafe.Sizeof(m))
}

// drawMenu answers WM_DRAWITEM: a tick, a flag, the text and, for a menu inside, an arrow.
func drawMenu(lp uintptr) {
	di := readDrawItem(lp)
	var data uintptr
	call("RtlMoveMemory", ptr(&data), lp+unsafe.Sizeof(di), unsafe.Sizeof(data))
	row, ok := rowOf(data)
	if di.Type != 1 || !ok {
		return
	}
	d := func(v int32) int32 { return v * menuDPI / 96 }
	wd, ht := di.R.R-di.R.L, di.R.B-di.R.T
	c := newCanvas(di.Dc, wd, ht)
	fill(c.dc, rect{0, 0, wd, ht}, colCard)
	if row.line {
		fill(c.dc, rect{d(10), ht / 2, wd - d(10), ht/2 + 1}, colEdge)
	} else {
		if di.State&1 != 0 {
			back := blend(colCard, colAccent, 0.2)
			roundBox(c.dc, rect{d(3), 0, wd - d(3), ht}, d(10), back, back)
		}
		if di.State&8 != 0 {
			drawIcon(c.dc, "tick", d(9), (ht-d(16))/2, d(16), colAccent)
		}
		if row.flag != "" {
			drawFlag(c.dc, row.flag, d(31), (ht-d(15))/2, d(20), d(15))
		}
		textIn(c.dc, row.text, rect{d(60), 0, wd - d(4), ht}, menuFonts, colInk, 0)
		if row.sub {
			n := d(4)
			_, set := pixels(c.dc)
			for i := int32(0); i <= n; i++ { // a small arrow to the right
				for k := int32(0); k < max(1, d(2)); k++ {
					set(wd-d(18)+i+k, ht/2-n+i, colInk)
					set(wd-d(18)+i+k, ht/2+n-i, colInk)
				}
			}
		}
	}
	c.show(di.Dc, di.R.L, di.R.T)
	call("ExcludeClipRect", di.Dc, uintptr(di.R.L), uintptr(di.R.T), uintptr(di.R.R), uintptr(di.R.B)) // or Windows adds its own arrow
}
