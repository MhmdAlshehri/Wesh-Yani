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
	h := call("CreateDIBSection", 0, ptr(&bi), 0, ptr(&bits), 0, 0)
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

// textIn draws one vertically centred line; flags: 0 start, 1 centre, 2 right, 0x20000 right-to-left.
func textIn(dc uintptr, s string, r rect, f uintptr, color uint32, flags uintptr) {
	u, _ := syscall.UTF16FromString(s)
	old := call("SelectObject", dc, fit(f, s))
	call("SetBkMode", dc, 1)
	call("SetTextColor", dc, uintptr(color))
	call("DrawTextW", dc, ptr(&u[0]), uintptr(len(u)-1), ptr(&r), flags|0x4|0x20|0x100|0x800|0x8000)
	call("SelectObject", dc, old)
}

// unmirror turns off right-to-left mirroring on dc, so flags and text are never drawn backwards.
func unmirror(dc uintptr) func() {
	was := call("SetLayout", dc, 0)
	return func() { call("SetLayout", dc, was) }
}

type menuItemInfo struct {
	Size, Mask, Type, State, ID uint32
	SubMenu, Checked, Unchecked uintptr
	Data, TypeData              uintptr
	Cch                         uint32
	Bitmap                      uintptr
}

// paintHeader draws the coloured strip with the logo and the name.
func paintHeader(dc uintptr, r rect) {
	d := func(v int32) int32 { return v * setDPI / 96 }
	head := d(56)
	const steps = 160
	for i := int32(0); i < steps; i++ {
		k := float64(i) / (steps - 1) * 2
		if rtlUI() {
			k = 2 - k
		}
		c := blend(colHead[0], colHead[1], min(1, k))
		if k > 1 {
			c = blend(colHead[1], colHead[2], k-1)
		}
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
