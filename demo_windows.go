package main

import (
	"syscall"
	"time"
)

// The moving example in the settings window: one text after another gets
// highlighted and its translation appears, in the colours and size being chosen.

var demos = []struct{ from, to, text, result string }{
	{"en", "ar", "Where is the nearest café?", "أين أقرب مقهى؟"},
	{"fr", "en", "Merci pour votre aide", "Thank you for your help"},
	{"", "", "5,000 円", ""}, // money, filled in with today's rate
	{"es", "fr", "Nos vemos mañana", "On se voit demain"},
	{"ru", "es", "Добро пожаловать", "Bienvenido"},
	{"ja", "ru", "おはようございます", "Доброе утро"},
	{"tr", "ja", "Çok teşekkür ederim", "どうもありがとうございます"},
	{"zh", "tr", "今天天气很好", "Bugün hava çok güzel"},
	{"ar", "zh", "كيف حالك؟", "你好吗？"},
	{"hi", "ar", "आप कैसे हैं?", "كيف حالك؟"},
	{"ur", "en", "خوش آمدید", "Welcome"},
	{"ko", "ar", "만나서 반갑습니다", "سعيد بلقائك"},
	{"de", "pt", "Gute Reise!", "Boa viagem!"},
	{"pt", "id", "Muito obrigado", "Terima kasih banyak"},
	{"id", "fa", "Selamat pagi", "صبح بخیر"},
	{"fa", "de", "فردا می‌بینمت", "Bis morgen"},
}

const demoLen = 4 * time.Second

var demoStart time.Time

func demoFrame(now time.Time) (i int, t float64) {
	e := now.Sub(demoStart)
	i = int(e/demoLen) % len(demos)
	return i, (e % demoLen).Seconds()
}

func textWidth(dc uintptr, s string, f uintptr, flags uintptr) (int32, int32) {
	u, _ := syscall.UTF16FromString(s)
	old := call("SelectObject", dc, f)
	var r rect
	call("DrawTextW", dc, ptr(&u[0]), uintptr(len(u)-1), ptr(&r), flags|0x420)
	call("SelectObject", dc, old)
	return r.R, r.B
}

func drawDemo(dc uintptr, w, h int32) {
	d := func(v int32) int32 { return v * setDPI / 96 }
	i, t := demoFrame(time.Now())
	x := demos[i]
	srcFlag, dstFlag := langFlag[x.from], langFlag[x.to]
	main, rtl := x.result, isRTL(x.to)
	var money []moneyRow
	if x.from == "" {
		cur := currencies[max(0, pick(idCur))].Code
		srcFlag, dstFlag, rtl = "jp", curFlag(cur), rtlUI()
		if m := convertRow(5000, "JPY", cur); m.text == "" && cur != "JPY" {
			money = []moneyRow{m}
		} else { // no rates yet: show the first example instead of an invented number
			x = demos[0]
			srcFlag, dstFlag = langFlag[x.from], langFlag[x.to]
			main, rtl = x.result, true
		}
	}

	page := rect{0, 0, w, h}
	fill(dc, page, colCard)
	roundBox(dc, page, d(10), 0xFCFAF6, colEdge)
	fw, fh := d(24), d(18)
	mid := w / 2
	f := font(10, setDPI, true)
	drawFlag(dc, srcFlag, mid-d(14)-fw, h-d(8)-fh, fw, fh)
	textIn(dc, "→", rect{mid - d(14), h - d(8) - fh, mid + d(14), h - d(8)}, f, colInk, 1)
	drawFlag(dc, dstFlag, mid+d(14), h-d(8)-fh, fw, fh)
	call("DeleteObject", f)

	// the text on the page, with the highlight running along the reading direction
	big := font(13, setDPI, false)
	defer call("DeleteObject", big)
	fl := uintptr(0)
	srcRTL := isRTL(x.from)
	if srcRTL {
		fl = 0x20000
	}
	tw, th := textWidth(dc, x.text, big, fl)
	line := rect{mid - tw/2, h - d(40) - th, mid - tw/2 + tw, h - d(40)}
	k := min(1, max(0, (t-0.4)/0.9))
	k = k * k * (3 - 2*k)
	sel := line
	end := line.L + int32(float64(tw)*k)
	sel.R = end
	if srcRTL {
		end = line.R - int32(float64(tw)*k)
		sel.L, sel.R = end, line.R
	}
	if k > 0 {
		fill(dc, sel, 0xF7D9A8) // light highlight blue
	}
	textIn(dc, x.text, line, big, colInk, fl)
	if t > 0.25 && t < 1.5 { // text pointer
		fill(dc, rect{end - d(1), line.T - d(2), end + max(1, d(1)), line.B + d(2)}, colInk)
		fill(dc, rect{end - d(4), line.T - d(3), end + d(4), line.T - d(2)}, colInk)
		fill(dc, rect{end - d(4), line.B + d(2), end + d(4), line.B + d(3)}, colInk)
	}

	if t < 1.5 || t > 3.8 {
		return
	}
	st := popStyle{int32(draft.FontSize), draft.Back, draft.Text}
	mem := call("CreateCompatibleDC", dc)
	cw, ch := drawCard(mem, st, setDPI, w-d(44), main, money, "", rtl, false)
	room := line.T - d(8) - d(6)
	ch = min(ch, room)
	rise := int32(float64(d(8)) * max(0, 1-(t-1.5)/0.2)) // slides up into place
	bmp := call("CreateCompatibleBitmap", dc, uintptr(cw), uintptr(ch))
	old := call("SelectObject", mem, bmp)
	fill(mem, rect{0, 0, cw, ch}, st.back)
	stripe := rect{0, 0, d(3), ch}
	if rtl {
		stripe.L, stripe.R = cw-d(3), cw
	}
	fill(mem, stripe, colAccent)
	drawCard(mem, st, setDPI, cw-2*d(12), main, money, "", rtl, true)
	call("BitBlt", dc, uintptr(mid-cw/2), uintptr(line.T-d(8)-ch+rise), uintptr(cw), uintptr(ch), mem, 0, 0, 0x00CC0020)
	call("SelectObject", mem, old)
	call("DeleteObject", bmp)
	call("DeleteDC", mem)
}

func drawPreview(di drawItem) {
	defer unmirror(di.Dc)()
	w, h := di.R.R, di.R.B
	mem := call("CreateCompatibleDC", di.Dc)
	call("SetLayout", mem, 0)
	bmp := call("CreateCompatibleBitmap", di.Dc, uintptr(w), uintptr(h))
	old := call("SelectObject", mem, bmp)
	drawDemo(mem, w, h)
	call("BitBlt", di.Dc, 0, 0, uintptr(w), uintptr(h), mem, 0, 0, 0x00CC0020)
	call("SelectObject", mem, old)
	call("DeleteObject", bmp)
	call("DeleteDC", mem)
}
