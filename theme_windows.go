package main

import (
	"bytes"
	"embed"
	"image/png"
	"syscall"
	"unsafe"
)

//go:embed flags/*.png
var flagFiles embed.FS

var langFlag = map[string]string{"ar": "sa", "en": "gb", "fr": "fr", "es": "es", "ru": "ru", "ja": "jp", "tr": "tr", "zh": "cn", "hi": "in", "ur": "pk", "ko": "kr", "de": "de", "pt": "pt", "id": "id", "fa": "ir"}

func curFlag(code string) string { return string([]byte{code[0] | 32, code[1] | 32}) } // SAR -> sa, EUR -> eu

// soft palette, 0x00BBGGRR
const (
	colPage   = 0xF7F3EC
	colCard   = 0xFFFFFF
	colEdge   = 0xE8DFD3
	colInk    = 0x3A2B22
	colAccent = 0x7A9A1C
	colOff    = 0xD8D0C6
	colHover  = 0xF3EFDF
)

type bitmapInfo struct {
	Size         uint32
	W, H         int32
	Planes, Bits uint16
	Comp, Image  uint32
	XPpm, YPpm   int32
	Used, Imp    uint32
	_            uint32
}

var flagCache = map[string]uintptr{}

// flagBitmap scales a flag to wd x ht and gives it a thin edge, so white flags stay visible.
func flagBitmap(name string, wd, ht int32) uintptr {
	key := name + string(rune(wd)) + string(rune(ht))
	if b, ok := flagCache[key]; ok {
		return b
	}
	raw, err := flagFiles.ReadFile("flags/" + name + ".png")
	if err != nil {
		return 0
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return 0
	}
	bi := bitmapInfo{W: wd, H: -ht, Planes: 1, Bits: 32}
	bi.Size = 40
	var bits unsafe.Pointer
	h := call("CreateDIBSection", 0, ptr(&bi), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if h == 0 {
		return 0
	}
	px := unsafe.Slice((*uint32)(bits), int(wd*ht))
	sw, sh := int32(img.Bounds().Dx()), int32(img.Bounds().Dy())
	for y := int32(0); y < ht; y++ {
		for x := int32(0); x < wd; x++ {
			var r, g, b, n uint32
			for sy := y * sh / ht; sy < max((y+1)*sh/ht, y*sh/ht+1); sy++ {
				for sx := x * sw / wd; sx < max((x+1)*sw/wd, x*sw/wd+1); sx++ {
					cr, cg, cb, _ := img.At(int(sx), int(sy)).RGBA()
					r, g, b, n = r+cr>>8, g+cg>>8, b+cb>>8, n+1
				}
			}
			r, g, b = r/n, g/n, b/n
			if x == 0 || y == 0 || x == wd-1 || y == ht-1 {
				r, g, b = r*85/100, g*85/100, b*85/100
			}
			px[y*wd+x] = 0xFF<<24 | r<<16 | g<<8 | b
		}
	}
	flagCache[key] = h
	return h
}

func drawFlag(dc uintptr, name string, x, y, wd, ht int32) {
	b := flagBitmap(name, wd, ht)
	if b == 0 {
		return
	}
	mem := call("CreateCompatibleDC", dc)
	old := call("SelectObject", mem, b)
	call("BitBlt", dc, uintptr(x), uintptr(y), uintptr(wd), uintptr(ht), mem, 0, 0, 0x00CC0020)
	call("SelectObject", mem, old)
	call("DeleteDC", mem)
}

func fill(dc uintptr, r rect, c uint32) {
	b := call("CreateSolidBrush", uintptr(c))
	call("FillRect", dc, ptr(&r), b)
	call("DeleteObject", b)
}

func roundBox(dc uintptr, r rect, radius int32, back, edge uint32) {
	b := call("CreateSolidBrush", uintptr(back))
	p := call("CreatePen", 0, 1, uintptr(edge))
	ob, op := call("SelectObject", dc, b), call("SelectObject", dc, p)
	call("RoundRect", dc, uintptr(r.L), uintptr(r.T), uintptr(r.R), uintptr(r.B), uintptr(radius), uintptr(radius))
	call("SelectObject", dc, ob)
	call("SelectObject", dc, op)
	call("DeleteObject", b)
	call("DeleteObject", p)
}

// textIn draws one vertically centred line; flags: 0 start, 1 centre, 2 right, 0x20000 right-to-left.
func textIn(dc uintptr, s string, r rect, f uintptr, color uint32, flags uintptr) {
	u, _ := syscall.UTF16FromString(s)
	old := call("SelectObject", dc, f)
	call("SetBkMode", dc, 1)
	call("SetTextColor", dc, uintptr(color))
	call("DrawTextW", dc, ptr(&u[0]), uintptr(len(u)-1), ptr(&r), flags|0x4|0x20|0x800|0x8000)
	call("SelectObject", dc, old)
}

// unmirror turns off right-to-left mirroring on dc, so flags and text are never drawn backwards.
func unmirror(dc uintptr) func() {
	was := call("SetLayout", dc, 0)
	return func() { call("SetLayout", dc, was) }
}

var cards []rect // set by showSettings, in pixels

func paintSettings(h, dc uintptr) {
	d := func(v int32) int32 { return v * setDPI / 96 }
	var r rect
	call("GetClientRect", h, ptr(&r))
	defer unmirror(dc)()
	fill(dc, r, colPage)
	paintHeader(dc, r)
	for _, c := range cards {
		if rtlUI() {
			c.L, c.R = r.R-c.R, r.R-c.L
		}
		roundBox(dc, c, d(14), colCard, colEdge)
	}
}

func drawSettingsItem(lp uintptr) {
	var di drawItem
	call("RtlMoveMemory", ptr(&di), lp, unsafe.Sizeof(di))
	d := func(v int32) int32 { return v * setDPI / 96 }
	switch id := int(di.ID); id {
	case idPreview:
		drawPreview(di)
	case idSave, idEngine:
		defer unmirror(di.Dc)()
		fill(di.Dc, di.R, map[int]uint32{idSave: colPage, idEngine: colCard}[id])
		back, ink := uint32(colAccent), uint32(0xFFFFFF)
		if di.State&4 != 0 { // disabled
			back, ink = colOff, colInk
		} else if di.State&1 != 0 { // pressed
			back = 0x64801A
		}
		roundBox(di.Dc, di.R, d(10), back, back)
		s := tr("حفظ", "Save")
		if id == idEngine {
			s = ctlText[idEngine]
		}
		f := uintptr(1)
		if rtlUI() {
			f |= 0x20000
		}
		textIn(di.Dc, s, di.R, setFonts[1], ink, f)
	case idLang, idCur:
		if int32(di.Item) < 0 {
			return
		}
		// Stay in the window's own direction, but keep pictures from being mirrored.
		r := di.R
		saved := call("SaveDC", di.Dc)
		defer call("RestoreDC", di.Dc, saved)
		call("SelectClipRgn", di.Dc, 0)
		if rtlUI() {
			call("SetLayout", di.Dc, 9)
		}
		back := uint32(colCard)
		if di.State&1 != 0 && di.State&0x1000 == 0 {
			back = colHover
		}
		fill(di.Dc, r, back)
		flag, s := "", ""
		if id == idLang {
			l := langs[di.Item]
			flag, s = langFlag[l.Code], l.Native
		} else {
			c := currencies[di.Item]
			flag, s = curFlag(c.Code), tr(c.Ar, c.En)
		}
		fw, fh := d(24), d(18)
		y := (r.T + r.B - fh) / 2
		drawFlag(di.Dc, flag, r.L+d(6), y, fw, fh)
		r.L += d(14) + fw
		textIn(di.Dc, s, r, setFonts[0], colInk, 0)
		if id == idCur { // the sign at the far end of the row
			if sign := curSign(currencies[di.Item].Code); sign != "" {
				sf := signFont(currencies[di.Item].Code, 11, setDPI)
				sw, _ := textWidth(di.Dc, sign, sf, 0)
				textIn(di.Dc, sign, rect{r.R - d(8) - sw, r.T, r.R, r.B}, sf, colAccent, 0)
				call("DeleteObject", sf)
			}
		}
	}
}

type menuItemInfo struct {
	Size, Mask, Type, State, ID uint32
	SubMenu, Checked, Unchecked uintptr
	Data, TypeData              uintptr
	Cch                         uint32
	Bitmap                      uintptr
}

func menuFlag(menu uintptr, id int, flag string) {
	h := int32(call("GetSystemMetrics", 50)) // small icon height
	mi := menuItemInfo{Mask: 0x80, Bitmap: flagBitmap(flag, h*4/3, h)}
	mi.Size = uint32(unsafe.Sizeof(mi))
	call("SetMenuItemInfoW", menu, uintptr(id), 0, ptr(&mi))
}

// paintHeader draws the coloured strip with the logo and the name.
func paintHeader(dc uintptr, r rect) {
	d := func(v int32) int32 { return v * setDPI / 96 }
	head := d(56)
	const steps = 80
	for i := int32(0); i < steps; i++ { // navy to green
		k := uint32(i)
		if rtlUI() {
			k = steps - 1 - k
		}
		mixc := func(a, b uint32) uint32 { return (a*(steps-1-k) + b*k) / (steps - 1) }
		c := mixc(0x1B, 0x1C)&255 | mixc(0x21, 0x9A)&255<<8 | mixc(0x2E, 0x7A)&255<<16
		fill(dc, rect{r.R * i / steps, 0, r.R * (i + 1) / steps, head}, c)
	}
	big, small := font(16, setDPI, true), font(10, setDPI, false)
	in := rect{d(20), d(2), r.R - d(20), head}
	logo, lx := d(40), d(16)
	if rtlUI() {
		lx = r.R - d(16) - logo
	}
	call("DrawIconEx", dc, uintptr(lx), uintptr((head-logo)/2), appIcon(logo), uintptr(logo), uintptr(logo), 0, 0, 3)
	name, line := brand(sysLang()), tagline(uiLang())
	if cpuOnly {
		line = pickText("نسخة تجربة: على المعالج فقط", "Test version: processor only")
	}
	a, b := uintptr(0), uintptr(2)
	if rtlUI() {
		a, b = 0x20002, 0x20000
	}
	nameBox := rect{in.L + d(46), in.T, in.R - d(46), in.B}
	textIn(dc, name, nameBox, big, 0xFFFFFF, a)
	textIn(dc, line, in, small, 0xF0F5E6, b)
	call("DeleteObject", big)
	call("DeleteObject", small)
}
