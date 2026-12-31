package main

import "unsafe"

// canvas is a picture in the app's own memory. The app reads and writes its points directly:
// asking Windows for them one by one made pages with round corners and a fading sky slow to appear.
type canvas struct {
	dc, bmp, old uintptr
	px           []uint32 // 0x00RRGGBB, row by row
	w, h         int32
}

var canvases = map[uintptr]*canvas{} // by device; window thread only

func newCanvas(dc uintptr, w, h int32) *canvas {
	w, h = max(1, w), max(1, h)
	c := &canvas{dc: call("CreateCompatibleDC", dc), w: w, h: h}
	call("SetLayout", c.dc, 0)
	bi := bitmapInfo{W: w, H: -h, Planes: 1, Bits: 32}
	bi.Size = 40
	var bits unsafe.Pointer
	if c.bmp = call("CreateDIBSection", 0, ptr(&bi), 0, ptr(&bits), 0, 0); c.bmp != 0 && bits != nil {
		c.px = unsafe.Slice((*uint32)(bits), int(w)*int(h))
		canvases[c.dc] = c
	} else {
		c.bmp = call("CreateCompatibleBitmap", dc, uintptr(w), uintptr(h))
	}
	c.old = call("SelectObject", c.dc, c.bmp)
	return c
}

// show copies the canvas to dc at x, y and lets go of it.
func (c *canvas) show(dc uintptr, x, y int32) {
	call("BitBlt", dc, uintptr(x), uintptr(y), uintptr(c.w), uintptr(c.h), c.dc, 0, 0, 0x00CC0020)
	delete(canvases, c.dc)
	call("SelectObject", c.dc, c.old)
	call("DeleteObject", c.bmp)
	call("DeleteDC", c.dc)
}

// points is what may be painted on dc now: its canvas and the part not clipped away, or nil for other devices.
func points(dc uintptr) (*canvas, rect) {
	c := canvases[dc]
	if c == nil {
		return nil, rect{}
	}
	call("GdiFlush") // Windows may still be drawing
	var r rect
	if call("GetClipBox", dc, ptr(&r)) <= 1 { // nothing
		return c, rect{}
	}
	return c, rect{max(0, r.L), max(0, r.T), min(c.w, r.R), min(c.h, r.B)}
}

// pixels gives ways to read and write single points of dc, in Windows' order of colours.
// Reading gives 0xFFFFFFFF outside what may be painted.
func pixels(dc uintptr) (get func(x, y int32) uint32, set func(x, y int32, c uint32)) {
	c, clip := points(dc)
	if c == nil {
		return func(x, y int32) uint32 { return uint32(call("GetPixel", dc, uintptr(x), uintptr(y))) },
			func(x, y int32, v uint32) { call("SetPixelV", dc, uintptr(x), uintptr(y), uintptr(v)) }
	}
	in := func(x, y int32) bool { return x >= clip.L && x < clip.R && y >= clip.T && y < clip.B }
	return func(x, y int32) uint32 {
			if !in(x, y) {
				return 0xFFFFFFFF
			}
			return rgb(c.px[y*c.w+x] & 0xFFFFFF)
		}, func(x, y int32, v uint32) {
			if in(x, y) {
				c.px[y*c.w+x] = rgb(v)
			}
		}
}

func fill(dc uintptr, r rect, c uint32) {
	if cv, clip := points(dc); cv != nil {
		cv.fill(r, clip, c)
		return
	}
	b := call("CreateSolidBrush", uintptr(c))
	call("FillRect", dc, ptr(&r), b)
	call("DeleteObject", b)
}

func (c *canvas) fill(r, clip rect, v uint32) {
	r = rect{max(r.L, clip.L), max(r.T, clip.T), min(r.R, clip.R), min(r.B, clip.B)}
	v = rgb(v)
	for y := r.T; y < r.B && r.L < r.R; y++ {
		row := c.px[y*c.w+r.L : y*c.w+r.R]
		for i := range row {
			row[i] = v
		}
	}
}
