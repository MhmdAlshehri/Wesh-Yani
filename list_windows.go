package main

import (
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

// Drop-down choices. The closed box is a button in the Settings window; pressing it opens a small list below it.
// Both are drawn here, because the ones Windows offers cannot follow the app's looks.

type choice struct{ flag, text, code string } // code is a currency whose sign is shown at the far end

type field struct {
	items []choice
	sel   int
	pick  func(i int)
}

var (
	fields     = map[int]*field{} // by control number
	listWnd    uintptr
	listOf     int
	listHot    int
	listBar    scroller
	listTyped  string
	listTypeAt time.Time
	listShut   time.Time
	listLast   int
)

func listRow() int32 { return 30 * setDPI / 96 }

func drawChoice(dc uintptr, r rect, c choice, ink uint32) {
	d := func(v int32) int32 { return v * setDPI / 96 }
	rtl := rtlUI()
	r.L, r.R = r.L+d(10), r.R-d(10)
	if c.flag != "" {
		fw, fh := d(24), d(18)
		y := (r.T + r.B - fh) / 2
		if rtl {
			drawFlag(dc, c.flag, r.R-fw, y, fw, fh)
			r.R -= fw + d(8)
		} else {
			drawFlag(dc, c.flag, r.L, y, fw, fh)
			r.L += fw + d(8)
		}
	}
	if sign := curSign(c.code); sign != "" {
		f := signFont(c.code, 11, setDPI)
		sw, _ := textWidth(dc, sign, f, 0)
		if rtl {
			textIn(dc, sign, rect{r.L, r.T, r.L + sw, r.B}, f, colAccent, 0)
			r.L += sw + d(6)
		} else {
			textIn(dc, sign, rect{r.R - sw, r.T, r.R, r.B}, f, colAccent, 0)
			r.R -= sw + d(6)
		}
		call("DeleteObject", f)
	}
	fl := uintptr(0)
	if rtl {
		fl = 0x20002
	}
	textIn(dc, c.text, r, setFonts[0], ink, fl)
}

func drawField(di *drawItem) {
	f := fields[int(di.ID)]
	if f == nil {
		return
	}
	d := func(v int32) int32 { return v * setDPI / 96 }
	buffered(di.Dc, di.R, func(dc uintptr) {
		fill(dc, di.R, bgOf(di.Hwnd))
		edge := colFieldEdge
		if tabbed(di) || listWnd != 0 && listOf == int(di.ID) {
			edge = colAccent
		}
		roundBox(dc, di.R, d(8), colField, edge)
		r, s := di.R, d(16)
		x := r.R - d(8) - s
		if rtlUI() {
			x = r.L + d(8)
			r.L += d(18)
		} else {
			r.R -= d(18)
		}
		drawIcon(dc, "down", x, (r.T+r.B-s)/2, s, colInk)
		if f.sel >= 0 && f.sel < len(f.items) {
			drawChoice(dc, r, f.items[f.sel], colInk)
		}
	})
}

func openList(id int) {
	f := fields[id]
	if f == nil || listWnd != 0 || listLast == id && time.Since(listShut) < 250*time.Millisecond { // that press closed it
		return
	}
	d := func(v int32) int32 { return v * setDPI / 96 }
	var at rect
	call("GetWindowRect", ctl[id], ptr(&at))
	mi := monitorInfo{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	call("GetMonitorInfoW", call("MonitorFromPoint", point{(at.L + at.R) / 2, at.B}.pack(), 2), ptr(&mi))
	pad := d(4)
	below, above := mi.Work.B-at.B-d(4), at.T-mi.Work.T-d(4)
	rows := min(int32(len(f.items)), 10)
	fit := func(room int32) int32 { return max(1, min(rows, (room-2*pad)/listRow())) }
	n, y := fit(below), at.B+d(2)
	if n < rows && fit(above) > n {
		n = fit(above)
		y = at.T - d(2) - n*listRow() - 2*pad
	}
	listOf, listHot, listTyped = id, f.sel, ""
	listBar = scroller{total: int32(len(f.items)) * listRow(), view: n * listRow()}
	listBar.pos = int32(f.sel)*listRow() - listBar.view/2
	listBar.clamp()
	listWnd = call("CreateWindowExW", 0x88, w("WeshYaniList"), 0, 0x80000000, uintptr(at.L), uintptr(y), uintptr(at.R-at.L), uintptr(n*listRow()+2*pad), setWnd, 0, inst, 0)
	if listWnd == 0 {
		return
	}
	call("ShowWindow", listWnd, 5)
	call("SetFocus", listWnd)
	call("InvalidateRect", ctl[id], 0, 0)
}

// closeList shuts the list and, when i is one of its rows, picks it.
func closeList(i int) {
	h, id := listWnd, listOf
	if h == 0 {
		return
	}
	listWnd, listShut, listLast = 0, time.Now(), id
	if setWnd != 0 && call("GetFocus") == h {
		call("SetFocus", ctl[id])
	}
	call("DestroyWindow", h)
	call("InvalidateRect", ctl[id], 0, 0)
	f := fields[id]
	if f == nil || i < 0 || i >= len(f.items) || i == f.sel {
		return
	}
	f.sel = i
	f.pick(i)
}

func listProc(h uintptr, m uint32, wp, lp uintptr) uintptr {
	f := fields[listOf]
	if h != listWnd || f == nil {
		return call("DefWindowProcW", h, uintptr(m), wp, lp)
	}
	d := func(v int32) int32 { return v * setDPI / 96 }
	var r rect
	call("GetClientRect", h, ptr(&r))
	pad := d(4)
	track := rect{r.R - d(9), pad, r.R - d(4), r.B - pad}
	if rtlUI() {
		track.L, track.R = d(4), d(9)
	}
	rowAt := func(p point) int {
		if p.X < 0 || p.X >= r.R || p.Y < pad || p.Y >= r.B-pad {
			return -1
		}
		if i := int((p.Y - pad + listBar.pos) / listRow()); i < len(f.items) {
			return i
		}
		return -1
	}
	hot := func(i int) { // from the keyboard: keep it in sight
		listHot = max(0, min(i, len(f.items)-1))
		top := int32(listHot) * listRow()
		if top < listBar.pos {
			listBar.pos = top
		} else if top+listRow() > listBar.pos+listBar.view {
			listBar.pos = top + listRow() - listBar.view
		}
		listBar.clamp()
		call("InvalidateRect", h, 0, 0)
	}
	switch m {
	case 0x000F:
		var ps paintStruct
		dc := call("BeginPaint", h, ptr(&ps))
		buffered(dc, r, func(dc uintptr) {
			fill(dc, r, colFieldEdge)
			fill(dc, rect{1, 1, r.R - 1, r.B - 1}, colField)
			row := rect{pad, 0, r.R - pad, 0}
			if listBar.need() {
				if rtlUI() {
					row.L += d(8)
				} else {
					row.R -= d(8)
				}
			}
			for i := int(listBar.pos / listRow()); i < len(f.items); i++ {
				row.T = pad + int32(i)*listRow() - listBar.pos
				row.B = row.T + listRow()
				if row.T >= r.B-pad {
					break
				}
				if i == listHot {
					roundBox(dc, row, d(8), colHover, colHover)
				}
				in := row
				in.L, in.R = in.L-d(3), in.R+d(3)
				drawChoice(dc, in, f.items[i], colInk)
			}
			// rows that are cut at either end stay inside the border
			fill(dc, rect{1, 1, r.R - 1, pad}, colField)
			fill(dc, rect{1, r.B - pad, r.R - 1, r.B - 1}, colField)
			listBar.draw(dc, track)
		})
		call("EndPaint", h, ptr(&ps))
		return 0
	case 0x0014:
		return 1
	case 0x0006: // WM_ACTIVATE
		if wp&0xffff == 0 {
			closeList(-1)
		}
		return 0
	case 0x0008: // WM_KILLFOCUS
		closeList(-1)
		return 0
	case 0x0200: // WM_MOUSEMOVE
		p := unmirrored(h, mousePoint(lp))
		if listBar.drag {
			listBar.move(p, track)
			call("InvalidateRect", h, 0, 0)
		} else if i := rowAt(p); i >= 0 && i != listHot {
			listHot = i
			call("InvalidateRect", h, 0, 0)
		}
		return 0
	case 0x0201: // WM_LBUTTONDOWN
		if listBar.press(unmirrored(h, mousePoint(lp)), track) {
			call("SetCapture", h)
			call("InvalidateRect", h, 0, 0)
		}
		return 0
	case 0x0202: // WM_LBUTTONUP
		if listBar.drag {
			listBar.drag = false
			call("ReleaseCapture")
		} else if i := rowAt(unmirrored(h, mousePoint(lp))); i >= 0 {
			closeList(i)
		}
		return 0
	case 0x020A: // WM_MOUSEWHEEL
		listBar.pos -= int32(int16(wp>>16)) * 3 * listRow() / 120
		listBar.clamp()
		call("InvalidateRect", h, 0, 0)
		return 0
	case 0x0100, 0x0104: // WM_KEYDOWN, WM_SYSKEYDOWN
		page := int(listBar.view / listRow())
		switch wp {
		case 0x26:
			hot(listHot - 1)
		case 0x28:
			hot(listHot + 1)
		case 0x21:
			hot(listHot - page)
		case 0x22:
			hot(listHot + page)
		case 0x24:
			hot(0)
		case 0x23:
			hot(len(f.items) - 1)
		case 0x0D:
			closeList(listHot)
		case 0x1B, 0x09, 0x73: // Esc, Tab, F4
			closeList(-1)
		default:
			return call("DefWindowProcW", h, uintptr(m), wp, lp)
		}
		return 0
	case 0x0102: // WM_CHAR: typing the start of a name goes to it
		if wp < 32 {
			return 0
		}
		if time.Since(listTypeAt) > time.Second {
			listTyped = ""
		}
		listTypeAt = time.Now()
		listTyped += strings.ToLower(string(utf16.Decode([]uint16{uint16(wp)})))
		for i, c := range f.items {
			if strings.HasPrefix(strings.ToLower(c.text), listTyped) {
				hot(i)
				break
			}
		}
		return 0
	}
	return call("DefWindowProcW", h, uintptr(m), wp, lp)
}

var _ = syscall.UTF16ToString
