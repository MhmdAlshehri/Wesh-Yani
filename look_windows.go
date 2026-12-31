package main

import (
	"bytes"
	"embed"
	"image/png"
	"math"
	"syscall"
	"unsafe"
)

// The app's looks: light, dark, sunrise and sunset. "auto" is light or dark, whichever Windows itself is set to.

//go:embed ui/*.png
var iconFiles embed.FS

// All colours are Windows colours, 0x00BBGGRR. They change together, in setLook.
var (
	colPage, colCard, colEdge, colInk, colSoft, colField, colFieldEdge, colDemo, colOff, colHover uint32
	colAccent, colPress, colLink                                                                  uint32
	colButton                                                                                     [2]uint32 // the main buttons, from their left end to their right
	colPopup                                                                                      uint32    // the translation box, until the user picks a colour
	colHead                                                                                       [3]uint32
	darkLook                                                                                      bool
	lookNow                                                                                       string // light, dark, sunrise or sunset
)

func rgb(c uint32) uint32 { return c&255<<16 | c&0xFF00 | c>>16 }

func systemDark() bool {
	var k syscall.Handle
	path, _ := syscall.UTF16PtrFromString(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`)
	if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, path, 0, syscall.KEY_READ, &k) != nil {
		return false
	}
	defer syscall.RegCloseKey(k)
	light, typ, n := uint32(1), uint32(0), uint32(4)
	name, _ := syscall.UTF16PtrFromString("AppsUseLightTheme")
	return syscall.RegQueryValueEx(k, name, nil, &typ, (*byte)(unsafe.Pointer(&light)), &n) == nil && light == 0
}

// setLook switches every colour and reports whether anything changed.
func setLook(look string) bool {
	if look != "light" && look != "dark" && look != "sunrise" && look != "sunset" {
		look = map[bool]string{true: "dark", false: "light"}[systemDark()]
	}
	if look == lookNow {
		return false
	}
	lookNow = look
	set := func(page, card, edge, ink, soft, field, fieldEdge, demo, off, hover, link uint32) {
		colPage, colCard, colEdge, colInk, colSoft = rgb(page), rgb(card), rgb(edge), rgb(ink), rgb(soft)
		colField, colFieldEdge, colDemo, colOff, colHover, colLink = rgb(field), rgb(fieldEdge), rgb(demo), rgb(off), rgb(hover), rgb(link)
	}
	colAccent, colPress = rgb(0x1C9A7A), rgb(0x1A8064)
	colButton = [2]uint32{colAccent, colAccent}
	sky = nil
	colHead = [3]uint32{rgb(0x1B212E), rgb(0x1C5E54), rgb(0x1C9A7A)}
	colPopup, darkLook = defaultConfig().Back, true
	switch look {
	case "light":
		set(0xECF3F7, 0xFFFFFF, 0xD3DFE8, 0x222B3A, 0x53616A, 0xFFFFFF, 0xAEB4B9, 0xF6FAFC, 0xA9B1B8, 0xDFEFF3, 0x1A62B0)
		darkLook = false
	case "dark":
		set(0x141A24, 0x1D2531, 0x2F3B4B, 0xE8EEF4, 0x9DAEBD, 0x273140, 0x44546A, 0x18202B, 0x5F6E7E, 0x33425A, 0x6FC7F2)
	case "sunrise": // blue sky above, the first light below
		set(0xE3F1F8, 0xFFFFFF, 0xE6DCD6, 0x22303F, 0x56626F, 0xFFFFFF, 0xC5CBD1, 0xFFFFFF, 0xAEB9C3, 0xFFE8D3, 0x1A62B0)
		darkLook = false
		colAccent, colPress = rgb(0xDB5A2B), rgb(0x1A5A94)
		colButton = [2]uint32{rgb(0x3A8CCB), rgb(0x1F6CB0)}
		colHead = [3]uint32{rgb(0xA8325F), rgb(0xDD5340), rgb(0xEF8F2F)}
		colPopup = rgb(0x17324D)
		sky = []skyStop{{0, rgb(0xBFE3F8)}, {0.36, rgb(0xE3F1F8)}, {0.7, rgb(0xFFEBD6)}, {1, rgb(0xFFCFA0)}}
		menuTint, menuKeep = rgb(0xFFFFFF), 0.72
	case "sunset": // night above, the last light below
		set(0x3B1B5C, 0x231939, 0x46306A, 0xF3ECFB, 0xBFAFD6, 0x2E2347, 0x604A8A, 0x1D1430, 0x6B5A8A, 0x432F6B, 0xF29AC8)
		colAccent, colPress = rgb(0xD63F8C), rgb(0x4A2390)
		colButton = [2]uint32{rgb(0x8A3FD0), rgb(0x5B2BA8)}
		colHead = [3]uint32{rgb(0x2A1650), rgb(0x7A2BB5), rgb(0xE8468F)}
		colPopup = rgb(0x120C20)
		sky = []skyStop{{0, rgb(0x1B1138)}, {0.4, rgb(0x3B1B5C)}, {0.73, rgb(0x7A2A6B)}, {1, rgb(0xC2456F)}}
		menuTint, menuKeep = rgb(0x18102A), 0.62
	}
	return true
}

// ---- the page behind everything: one colour, or a sky that changes from top to bottom ----

type skyStop struct {
	at float64 // 0 under the window's header, 1 at its lower edge
	c  uint32
}

var (
	sky      []skyStop
	menuTint uint32  // laid over the sky behind the menu
	menuKeep float64 // how strongly
)

func skyAt(k float64) uint32 {
	for i := 1; i < len(sky); i++ {
		if k <= sky[i].at {
			a, b := sky[i-1], sky[i]
			return blend(a.c, b.c, max(0, (k-a.at)/(b.at-a.at)))
		}
	}
	return sky[len(sky)-1].c
}

// pageFill paints r, given in h's own coordinates, with whatever the page looks like there.
// h is one of the app's windows or something standing in it.
func pageFill(h, dc uintptr, r rect) { skyFill(h, dc, r, colPage, 0) }

// menuFill is pageFill for the menu at the side.
func menuFill(h, dc uintptr, r rect) { skyFill(h, dc, r, colCard, menuKeep) }

func skyFill(h, dc uintptr, r rect, flat uint32, tint float64) {
	if sky == nil {
		fill(dc, r, flat)
		return
	}
	root := call("GetAncestor", h, 2)
	var client, at rect
	call("GetClientRect", root, ptr(&client))
	top := int32(0)
	if h != root {
		var zero point
		call("ClientToScreen", root, ptr(&zero))
		call("GetWindowRect", h, ptr(&at))
		top = at.T - zero.Y
	}
	head := 56 * setDPI / 96
	cv, clip := points(dc)
	for y := r.T; y < r.B; y++ {
		c := skyAt(float64(top+y-head) / float64(max(1, client.B-head-1)))
		if tint > 0 {
			c = blend(c, menuTint, tint)
		}
		if cv != nil {
			cv.fill(rect{r.L, y, r.R, y + 1}, clip, c)
		} else {
			fill(dc, rect{r.L, y, r.R, y + 1}, c)
		}
	}
}

// behind paints r with the plain colour on, or with the page when that is what on stands for.
func behind(h, dc uintptr, r rect, on uint32) {
	if on == colPage {
		pageFill(h, dc, r)
	} else {
		fill(dc, r, on)
	}
}

// relook repaints whatever is open after a change of look.
func relook(look string) {
	if !setLook(look) {
		return
	}
	for _, h := range []uintptr{setWnd, aboutWnd, newsWnd, termWnd, welWnd, listWnd} {
		if h != 0 {
			frameLook(h)
			call("RedrawWindow", h, 0, 0, 0x85) // with everything inside it
		}
	}
	if popVisible {
		call("InvalidateRect", popWnd, 0, 0)
	}
}

// frameLook gives the window's own title bar the same look, where Windows can do it.
func frameLook(h uintptr) {
	if !has("DwmSetWindowAttribute") {
		return
	}
	on := uint32(0)
	if darkLook {
		on = 1
	}
	call("DwmSetWindowAttribute", h, 20, ptr(&on), 4)
	card, ink := colCard, colInk
	call("DwmSetWindowAttribute", h, 35, ptr(&card), 4) // Windows 11
	call("DwmSetWindowAttribute", h, 36, ptr(&ink), 4)
}

// popColours are the translation box's colours: the user's own, or the look's while none were picked.
func popColours(c Config) (back, text uint32) {
	o := defaultConfig()
	if c.Back == o.Back && c.Text == o.Text {
		return colPopup, o.Text
	}
	return c.Back, c.Text
}

var brushes = map[uint32]uintptr{}

func brushFor(c uint32) uintptr {
	b, ok := brushes[c]
	if !ok {
		b = call("CreateSolidBrush", uintptr(c))
		brushes[c] = b
	}
	return b
}

// blend is a at 0 and b at 1.
func blend(a, b uint32, k float64) uint32 {
	var o uint32
	for s := 0; s < 24; s += 8 {
		x, y := float64(a>>s&255), float64(b>>s&255)
		o |= uint32(x+(y-x)*k+0.5) & 255 << s
	}
	return o
}

// roundBox draws a filled box with smooth round corners; radius is the width of the whole corner circle.
func roundBox(dc uintptr, r rect, radius int32, back, edge uint32) {
	gradBox(dc, r, radius, back, back, edge)
}

// gradBox is roundBox with a colour running from a on the left to b on the right.
// The device must not be mirrored.
func gradBox(dc uintptr, r rect, radius int32, a, b, edge uint32) {
	wd, ht := r.R-r.L, r.B-r.T
	if wd <= 0 || ht <= 0 {
		return
	}
	n := min(radius/2, wd/2, ht/2)
	at := func(x int32) uint32 { // x counts from the left side
		if a == b {
			return a
		}
		return blend(a, b, float64(x)/float64(max(1, wd-1)))
	}
	get, _ := pixels(dc)
	under := make([]uint32, 4*n*n) // what is behind the corners
	corner := func(i, x, y int32) (int32, int32) {
		cx, cy := r.L+x, r.T+y
		if i&1 != 0 {
			cx = r.R - 1 - x
		}
		if i&2 != 0 {
			cy = r.B - 1 - y
		}
		return cx, cy
	}
	for i := int32(0); i < 4; i++ {
		for y := int32(0); y < n; y++ {
			for x := int32(0); x < n; x++ {
				cx, cy := corner(i, x, y)
				under[(i*n+y)*n+x] = get(cx, cy)
			}
		}
	}
	fill(dc, r, edge)
	in := rect{r.L + 1, r.T + 1, r.R - 1, r.B - 1}
	if a == b {
		fill(dc, in, a)
	} else {
		for x := in.L; x < in.R; x += 2 {
			fill(dc, rect{x, in.T, min(x+2, in.R), in.B}, at(x-r.L))
		}
	}
	_, set := pixels(dc)
	for i := int32(0); i < 4; i++ {
		for y := int32(0); y < n; y++ {
			for x := int32(0); x < n; x++ {
				u := under[(i*n+y)*n+x]
				if u == 0xFFFFFFFF { // outside what is being painted
					continue
				}
				far := math.Hypot(float64(n-x)-0.5, float64(n-y)-0.5)
				outer := min(1, max(0, float64(n)-far+0.5))
				inner := min(1, max(0, float64(n)-1-far+0.5))
				cx, cy := corner(i, x, y)
				if inner >= 1 {
					continue // already the box's own colour
				}
				c := blend(blend(u, edge, outer), at(cx-r.L), inner)
				set(cx, cy, c)
			}
		}
	}
}

type maskKey struct {
	name string
	size int32
}

var iconMasks = map[maskKey][]float64{}

// iconMask is how much of each point one of the app's line drawings covers, 0 to 1.
func iconMask(name string, size int32) []float64 {
	raw, err := iconFiles.ReadFile("ui/" + name + ".png")
	if err != nil {
		return nil
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil
	}
	mask := make([]float64, size*size)
	side := int32(img.Bounds().Dx())
	for j := int32(0); j < size; j++ {
		for i := int32(0); i < size; i++ {
			var sum, n uint32
			for sy := j * side / size; sy < max((j+1)*side/size, j*side/size+1); sy++ {
				for sx := i * side / size; sx < max((i+1)*side/size, i*side/size+1); sx++ {
					_, _, _, al := img.At(int(sx), int(sy)).RGBA()
					sum, n = sum+al>>8, n+1
				}
			}
			mask[j*size+i] = float64(sum) / float64(n) / 255
		}
	}
	return mask
}

// drawIcon draws one of the app's line drawings in ink over whatever is there.
func drawIcon(dc uintptr, name string, x, y, size int32, ink uint32) {
	key := maskKey{name, size}
	mask, ok := iconMasks[key]
	if !ok {
		mask = iconMask(name, size)
		iconMasks[key] = mask
	}
	get, set := pixels(dc)
	for i, a := range mask {
		if a == 0 {
			continue
		}
		px, py := x+int32(i)%size, y+int32(i)/size
		if u := get(px, py); u != 0xFFFFFFFF {
			set(px, py, blend(u, ink, a))
		}
	}
}

// buffered runs draw on a bitmap the size of r and shows it in one go, so nothing flickers.
func buffered(dc uintptr, r rect, draw func(dc uintptr)) {
	defer unmirror(dc)()
	c := newCanvas(dc, r.R, r.B)
	draw(c.dc)
	c.show(dc, 0, 0)
}

// ---- buttons ----

func readDrawItem(lp uintptr) (di drawItem) {
	call("RtlMoveMemory", ptr(&di), lp, unsafe.Sizeof(di))
	return
}

// tabbed reports whether the control was reached with the keyboard and should show it.
func tabbed(di *drawItem) bool { return byKeys && di.State&0x10 != 0 }

var byKeys bool // the last thing used was the keyboard, not the mouse

func centred() uintptr {
	if rtlUI() {
		return 0x20001
	}
	return 1
}

// mainButton draws one of the app's coloured buttons on the colour on.
func mainButton(di *drawItem, label string, f uintptr, on uint32) {
	buffered(di.Dc, di.R, func(dc uintptr) {
		behind(di.Hwnd, dc, di.R, on)
		a, b, ink := colButton[0], colButton[1], uint32(0xFFFFFF)
		switch {
		case di.State&4 != 0: // disabled
			a, b, ink = colOff, colOff, colPage
			if !darkLook {
				a, b, ink = colEdge, colEdge, colSoft
			}
		case di.State&1 != 0 || tabbed(di):
			a, b = colPress, colPress
		}
		gradBox(dc, di.R, 12*setDPI/96, a, b, blend(a, b, 0.5))
		textIn(dc, label, di.R, f, ink, centred())
	})
}

// flatButton draws a quiet button on the colour on.
func flatButton(di *drawItem, label string, f uintptr, on uint32) {
	buffered(di.Dc, di.R, func(dc uintptr) {
		behind(di.Hwnd, dc, di.R, on)
		back, edge, ink := colField, colFieldEdge, colInk
		if di.State&1 != 0 {
			back = colHover
		}
		if tabbed(di) {
			edge = colAccent
		}
		if di.State&4 != 0 {
			ink = colOff
		}
		roundBox(dc, di.R, 8*setDPI/96, back, edge)
		textIn(dc, label, di.R, f, ink, centred())
	})
}

// drawSwitch draws an on-off switch filling r.
func drawSwitch(dc uintptr, r rect, on, focus bool) {
	c := colOff
	if on {
		c = colAccent
	}
	edge := c
	if focus {
		edge = colInk
	}
	h := r.B - r.T
	roundBox(dc, r, h, c, edge)
	gap := max(2, h*3/22)
	k := h - 2*gap
	knob := rect{r.L + gap, r.T + gap, r.L + gap + k, r.T + gap + k}
	if on != rtlUI() { // it slides towards the end of the reading direction
		knob.L, knob.R = r.R-gap-k, r.R-gap
	}
	roundBox(dc, knob, k, 0xFFFFFF, 0xFFFFFF)
}

// clickFocused is for Enter: it presses the button the keyboard is on, if there is one in h.
func clickFocused(h uintptr) bool {
	f := call("GetFocus")
	if f == 0 || call("GetParent", f) != h {
		return false
	}
	var b [32]uint16
	call("GetClassNameW", f, ptr(&b[0]), 32)
	if syscall.UTF16ToString(b[:]) != "Button" {
		return false
	}
	call("PostMessageW", f, 0xF5, 0, 0) // BM_CLICK
	return true
}

// ---- a thin scroll bar of our own, so it follows the look ----

type scroller struct {
	pos, total, view int32
	drag             bool
	grab             int32
}

func (s *scroller) clamp()     { s.pos = max(0, min(s.pos, s.total-s.view)) }
func (s *scroller) need() bool { return s.total > s.view }

// thumb is the part to hold, inside the strip track.
func (s *scroller) thumb(track rect) rect {
	room := track.B - track.T
	size := max(24*setDPI/96, int32(int64(room)*int64(s.view)/int64(max(1, s.total))))
	size = min(size, room)
	top := track.T + int32(int64(room-size)*int64(s.pos)/int64(max(1, s.total-s.view)))
	return rect{track.L, top, track.R, top + size}
}

func (s *scroller) draw(dc uintptr, track rect) {
	if s.need() {
		roundBox(dc, s.thumb(track), track.R-track.L, colOff, colOff)
	}
}

// press starts dragging when p is on the strip; move continues it.
func (s *scroller) press(p point, track rect) bool {
	if !s.need() || p.X < track.L-4 || p.X >= track.R+4 {
		return false
	}
	t := s.thumb(track)
	if p.Y < t.T || p.Y >= t.B { // jump there first
		s.grab = (t.B - t.T) / 2
		s.move(p, track)
	} else {
		s.grab = p.Y - t.T
	}
	s.drag = true
	return true
}

func (s *scroller) move(p point, track rect) {
	t := s.thumb(track)
	room := (track.B - track.T) - (t.B - t.T)
	s.pos = int32(int64(p.Y-s.grab-track.T) * int64(s.total-s.view) / int64(max(1, room)))
	s.clamp()
}

// unmirrored turns a place in h into a place in what buffered draws. In Arabic, Urdu and Persian the Settings
// window is mirrored, and so are the windows inside it: Windows counts their mouse from the right.
func unmirrored(h uintptr, p point) point {
	if call("GetWindowLongW", h, ^uintptr(19))&0x00400000 != 0 { // GWL_EXSTYLE, WS_EX_LAYOUTRTL
		var r rect
		call("GetClientRect", h, ptr(&r))
		p.X = r.R - 1 - p.X
	}
	return p
}

func mousePoint(lp uintptr) point { return point{int32(int16(lp)), int32(int16(lp >> 16))} }
