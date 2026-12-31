package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// The Settings window: a menu at the side and one page at a time beside it.

const (
	pageGeneral = iota
	pageTranslation
	pageHistory
	pageAbout
	pageSupport
)

const (
	idLang = 1000 + iota
	idCur
	idLook
	idQuality
	idAuto
	idStartup
	idFont
	idBack
	idText
	idPreview
	idStatus
	idState
	idEngine
	idSave
	idReset
	idRates
	idUpdate
	idDelete
	idHistory
	idFind
	idDays
	idClear
	idTwitter
	idGitHub
	idLicence
	idGive

	idNav = 1100 // + page
)

const (
	pageL, pageR = 210, 778 // where a page's contents start and end, and the same inside its cards
	cardL, cardR = 226, 762
)

type role struct{ ink, bg *uint32 }

type picture struct {
	at   rect
	draw func(dc uintptr, at rect)
}

var (
	setWnd   uintptr
	page     int
	ctl      = map[int]uintptr{}
	pageCtl  []uintptr          // everything that goes when the page changes
	labels   = map[int]string{} // what the drawn controls say
	roles    = map[uintptr]role{}
	cards    []rect // of the page, in pixels, before any mirroring
	rules    []rect // thin lines between the rows of a card
	pictures []picture
	draft    Config
	setFonts []uintptr // normal, bold, small, title, menu, menu bold
	setDPI   int32
	engine   struct{ up, has, big, pulling bool }
	pullText string
	gpuText  string
	custom   [16]uint32
	engAct   func()
	findBox  uintptr
	findArea rect // the whole search box, wider than the words inside it
)

var fontSizes = []int{10, 12, 13, 15, 18, 22, 28}

func menuPages() []int {
	out := []int{pageGeneral, pageTranslation, pageHistory, pageAbout}
	if supportOn() {
		out = append(out, pageSupport)
	}
	return out
}

func pageName(p int) string {
	switch p {
	case pageTranslation:
		return tr("الترجمة", "Translation")
	case pageHistory:
		return tr("السجل", "History")
	case pageAbout:
		return tr("حول وتواصل", "About and contact")
	case pageSupport:
		return tr("دعم المطور", "Support the developer")
	}
	return tr("عام", "General")
}

// menuName is what the menu calls a page: there the support page has a shorter name.
func menuName(p int) string {
	if p == pageSupport {
		return tr("دعم المطور", "Support")
	}
	return pageName(p)
}

func showPage(p int) {
	if setWnd != 0 && page != p {
		turnTo(p)
	}
	page = p
	showSettings()
}

func showSettings() {
	if setWnd != 0 {
		call("ShowWindow", setWnd, 9)
		call("SetForegroundWindow", setWnd)
		return
	}
	draft = cfg
	demoStart = time.Now()
	buildSettings(nil)
}

// rebuildSettings redraws the open window in the language just picked, keeping every other choice.
func rebuildSettings() {
	if setWnd == 0 {
		return
	}
	var at rect
	call("GetWindowRect", setWnd, ptr(&at))
	keepLook = true
	call("DestroyWindow", setWnd)
	keepLook = false
	buildSettings(&at)
}

var keepLook bool

func buildSettings(at *rect) {
	view = draft.Target
	var cp point
	call("GetCursorPos", ptr(&cp))
	if at != nil {
		cp = point{(at.L + at.R) / 2, (at.T + at.B) / 2}
	}
	setDPI = dpiAt(cp)
	d := func(v int32) int32 { return v * setDPI / 96 }
	style, ex := uintptr(0x02CA0000), uintptr(0x00010000) // caption, system menu, minimise, clip children
	if rtlUI() {
		ex |= 0x00400000 // mirror the layout
	}
	const W, H = 800, 600
	r := rect{0, 0, d(W), d(H)}
	call("AdjustWindowRectEx", ptr(&r), style, 0, ex)
	mi := monitorInfo{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	call("GetMonitorInfoW", call("MonitorFromPoint", cp.pack(), 2), ptr(&mi))
	if room := mi.Work.B - mi.Work.T; r.B-r.T > room { // a small screen with large letters: a smaller window, all of it in sight
		setDPI = max(72, setDPI*(room-(r.B-r.T-d(H)))/d(H))
		r = rect{0, 0, d(W), d(H)}
		call("AdjustWindowRectEx", ptr(&r), style, 0, ex)
	}
	ww, hh := r.R-r.L, r.B-r.T
	px, py := (mi.Work.L+mi.Work.R-ww)/2, max(mi.Work.T, (mi.Work.T+mi.Work.B-hh)/2)
	if at != nil {
		px, py = at.L, at.T
	}
	setWnd = call("CreateWindowExW", ex, w("WeshYaniSettings"), w(name()+" - "+tr("الإعدادات", "Settings")), style,
		uintptr(px), uintptr(py), uintptr(ww), uintptr(hh), 0, 0, inst, 0)
	frameLook(setWnd)
	setFonts = []uintptr{font(10, setDPI, false), font(10, setDPI, true), font(9, setDPI, false), font(13, setDPI, true), font(11, setDPI, false), font(11, setDPI, true)}
	for _, p := range menuPages() {
		if wide(menuName(p), 5) > 124 { // a language with long names: the whole menu a little smaller
			call("DeleteObject", setFonts[4])
			call("DeleteObject", setFonts[5])
			setFonts[4], setFonts[5] = font(10, setDPI, false), font(10, setDPI, true)
			break
		}
	}
	for i, p := range menuPages() {
		labels[idNav+p] = menuName(p)
		put(idNav+p, "BUTTON", menuName(p), 0x0001000B, 10, 70+int32(i)*44, 168, 40)
	}
	pageCtl = nil // the menu stays
	buildPage()
	call("SetTimer", setWnd, 3, 33, 0)
	call("SetTimer", setWnd, 2, 3000, 0)
	call("ShowWindow", setWnd, 5)
	call("SetForegroundWindow", setWnd)
	checkEngine()
}

// put makes one control of the Settings window; places and sizes are in the design's own units.
func put(id int, class, text string, style uint32, x, y, wd, h int32) uintptr {
	d := func(v int32) int32 { return v * setDPI / 96 }
	c := call("CreateWindowExW", 0, w(class), w(text), uintptr(style)|newborn(), uintptr(d(x)), uintptr(d(y)), uintptr(d(x+wd)-d(x)), uintptr(d(y+h)-d(y)), setWnd, uintptr(id), inst, 0)
	call("SendMessageW", c, 0x30, setFonts[0], 0) // painted once the page is complete
	if id != 0 {
		ctl[id] = c
	}
	pageCtl = append(pageCtl, c)
	roles[c] = role{&colInk, &colCard}
	return c
}

// words puts a text that is not pressed. Long ones wrap.
func words(id int, s string, f int, ink, bg *uint32, x, y, wd, h int32) uintptr {
	if n := high("ا", f, 100); rtlUI() && n > h && 2*h > n*3/2 { // Plex lines are taller, with the free space on top
		y, h = y-(n-h), n
	}
	s = rtlText(s)
	c := put(id, "STATIC", s, 0x80, x, y, wd, h)
	call("SendMessageW", c, 0x30, setFonts[f], 0)
	roles[c] = role{ink, bg}
	return c
}

// wordsMid is words with the text in the middle of h, however many lines it takes.
func wordsMid(s string, f int, ink, bg *uint32, x, y, wd, h int32) {
	n := high(s, f, wd)
	words(0, s, f, ink, bg, x, y+max(0, h-n)/2, wd, n)
}

// high is the height of a wrapped text in the design's units, rounded up.
func high(s string, f int, wd int32) int32 {
	dc := call("GetDC", setWnd)
	n := tall(dc, rtlText(s), setFonts[f], wd*setDPI/96)
	call("ReleaseDC", setWnd, dc)
	return (n*96 + setDPI - 1) / setDPI
}

// rtlText wraps each line of a right-to-left interface, so numbers, Latin names and full stops keep their places.
func rtlText(s string) string {
	if !rtlUI() || s == "" {
		return s
	}
	return "\u202b" + strings.ReplaceAll(s, "\r\n", "\u200f\u202c\r\n\u202b") + "\u200f\u202c"
}

// press puts a drawn button.
func press(id int, label string, x, y, wd, h int32) uintptr {
	labels[id] = label
	return put(id, "BUTTON", label, 0x0001000B, x, y, wd, h)
}

// pressEnd puts a button that ends at right and is as wide as its label; it returns where it starts.
func pressEnd(id int, label string, right, y, h, least int32) int32 {
	wd := max(least, wide(label, 0)+28)
	press(id, label, right-wd, y, wd, h)
	return right - wd
}

// drop puts a drop-down.
func drop(id int, x, y, wd int32, items []choice, sel int, picked func(i int)) {
	fields[id] = &field{items, sel, picked}
	text := ""
	if sel >= 0 && sel < len(items) {
		text = items[sel].text
	}
	put(id, "BUTTON", text, 0x0001000B, x, y, wd, 30)
}

// wide is a text's width in the design's units, rounded up.
func wide(s string, f int) int32 {
	dc := call("GetDC", setWnd)
	n, _ := textWidth(dc, s, setFonts[f], 0)
	call("ReleaseDC", setWnd, dc)
	return (n*96 + setDPI - 1) / setDPI
}

func card(top, bottom int32) {
	d := func(v int32) int32 { return v * setDPI / 96 }
	cards = append(cards, rect{d(pageL), d(top), d(pageR), d(bottom)})
}

func rule(y int32) {
	d := func(v int32) int32 { return v * setDPI / 96 }
	rules = append(rules, rect{d(cardL), d(y), d(cardR), d(y) + 1})
}

func image(x, y, wd, h int32, draw func(dc uintptr, at rect)) {
	d := func(v int32) int32 { return v * setDPI / 96 }
	pictures = append(pictures, picture{rect{d(x), d(y), d(x + wd), d(y + h)}, draw})
}

// turnTo changes the page.
func turnTo(p int) {
	if p == page {
		return
	}
	old := page
	page = p
	histFind = ""
	buildPage()
	call("SetFocus", ctl[idNav+p])
	for _, q := range []int{old, p} {
		call("InvalidateRect", ctl[idNav+q], 0, 0)
	}
}

func buildPage() {
	closeList(-1)
	if page == pageSupport && !supportOn() {
		page = pageGeneral
	}
	gone := pageCtl
	pageCtl, cards, rules, pictures, engAct, findBox = nil, nil, nil, nil, nil, 0
	histWnd, histRows, histDone, histOpen = 0, nil, histEntry{}, map[histEntry]bool{}
	focus := call("GetFocus")
	for _, c := range gone {
		if c == focus {
			call("SetFocus", ctl[idNav+page])
		}
		delete(roles, c)
		for id, x := range ctl {
			if x == c {
				delete(ctl, id)
				delete(fields, id)
			}
		}
	}
	building, unseen = true, map[uintptr]bool{}
	ctlText = map[int]string{}
	room := int32(pageR - pageL)
	if page == pageHistory { // its switch is on the same line
		room = 300
	}
	words(0, pageName(page), 3, &colInk, &colPage, pageL, 72, room, 28)
	switch page {
	case pageGeneral:
		buildGeneral()
	case pageTranslation:
		buildTranslation()
	case pageHistory:
		buildHistory()
	case pageAbout:
		buildAbout()
	case pageSupport:
		buildSupport()
	}
	refreshEngine()
	building = false
	// The new page is made out of sight, takes the place of the old one in one step and is painted at once.
	// Only then does the old one go, which takes Windows longest.
	const still = 0x1 | 0x2 | 0x4 | 0x8 | 0x10 // no size, place, order, painting or focus
	all := call("BeginDeferWindowPos", uintptr(len(gone)+len(pageCtl)))
	swap := func(c, flag uintptr) {
		if all != 0 {
			all = call("DeferWindowPos", all, c, 0, 0, 0, 0, 0, still|flag)
		}
	}
	for _, c := range gone {
		swap(c, 0x80)
	}
	for _, c := range pageCtl {
		if !unseen[c] {
			swap(c, 0x40)
		}
	}
	if all == 0 || call("EndDeferWindowPos", all) == 0 { // one by one, then
		for _, c := range pageCtl {
			if !unseen[c] {
				call("ShowWindow", c, 8)
			}
		}
	}
	call("RedrawWindow", setWnd, 0, 0, 0x185) // all of it now, not when Windows finds the time
	for _, c := range gone {
		call("DestroyWindow", c)
	}
}

var (
	building bool             // a page is being made
	unseen   map[uintptr]bool // its controls that stay hidden
)

// newborn is the style of a child window: visible at once, except while a page is being made.
func newborn() uintptr {
	if building {
		return 0x40000000
	}
	return 0x50000000
}

func saveButton() { press(idSave, tr("حفظ", "Save"), pageR-150, 542, 150, 36) }

const fieldW = 236

func buildGeneral() {
	card(108, 256)
	var names []choice
	sel := 0
	for i, l := range langs {
		if l.Code == draft.Target {
			sel = i
		}
		names = append(names, choice{langFlag[l.Code], l.Native, ""})
	}
	words(0, tr("ترجم إلى", "Translate into"), 0, &colInk, &colCard, cardL, 126, 280, 22)
	drop(idLang, cardR-fieldW, 120, fieldW, names, sel, func(i int) {
		draft.Target = langs[i].Code
		ui(func() { // once the list is out of the way
			rebuildSettings()
			call("SetFocus", ctl[idLang])
		})
	})
	rule(157)
	names, sel = nil, 0
	for i, c := range currencies {
		if c.Code == draft.Currency {
			sel = i
		}
		names = append(names, choice{curFlag(c.Code), tr(c.Ar, c.En), c.Code})
	}
	words(0, tr("حوّل العملات إلى", "Convert money to"), 0, &colInk, &colCard, cardL, 162, 280, 20)
	press(idRates, "Rates By Exchange Rate API", cardL, 182, wide("Rates By Exchange Rate API", 2)+2, 18)
	drop(idCur, cardR-fieldW, 167, fieldW, names, sel, func(i int) { draft.Currency = currencies[i].Code })
	rule(207)
	looks := []string{"auto", "light", "dark", "sunrise", "sunset"}
	sel = 0
	for i, l := range looks {
		if l == draft.Look {
			sel = i
		}
	}
	words(0, tr("المظهر", "Appearance"), 0, &colInk, &colCard, cardL, 222, 280, 22)
	drop(idLook, cardR-fieldW, 216, fieldW, []choice{
		{"", tr("تلقائي", "Automatic"), ""}, {"", tr("فاتح", "Light"), ""}, {"", tr("داكن", "Dark"), ""}, {"", tr("شروق", "Sunrise"), ""}, {"", tr("غروب", "Sunset"), ""},
	}, sel, func(i int) {
		draft.Look = looks[i]
		relook(draft.Look)
	})

	card(268, 368)
	x := cardR - int32(190)
	drop(idQuality, x, 278, 190, []choice{
		{"", tr("العادية، 2.5 جيجا", "Standard, 2.5 GB"), ""}, {"", tr("الأفضل، 7.3 جيجا", "Better, 7.3 GB"), ""},
	}, map[string]int{"small": 0, "big": 1}[draft.Quality], qualityPicked)
	x = pressEnd(idDelete, tr("حذف", "Delete"), x-8, 278, 30, 70)
	words(0, tr("نسخة الترجمة", "Translation version"), 0, &colInk, &colCard, cardL, 274, x-8-cardL, 20)
	words(idState, "", 2, &colSoft, &colCard, cardL, 294, x-8-cardL, 18)
	rule(318)
	words(idStatus, "", 2, &colSoft, &colCard, cardL, 325, cardR-cardL, 36)
	press(idEngine, "", cardR-200, 326, 200, 34)

	card(380, 428)
	if storeBuild { // Windows keeps this switch itself for Store apps
		words(0, tr("يشتغل مع ويندوز", "Start with Windows"), 0, &colInk, &colCard, cardL, 394, 340, 22)
		pressEnd(idStartup, tr("الإعدادات", "Settings")+"\u2026", cardR, 389, 30, 90)
	} else {
		press(idStartup, tr("يشتغل مع ويندوز", "Start with Windows"), cardL, 382, cardR-cardL, 44)
	}
	put(idPreview, "STATIC", "", 0x0D, pageL, 440, 404, 138)
	saveButton()
}

func hotkeyText() string {
	if hotkeyTaken {
		return tr("الاختصار Ctrl+Alt+T محجوز لبرنامج ثاني", "Ctrl+Alt+T is taken by another program")
	}
	return tr("الاختصار Ctrl+Alt+T يترجم أي نص مظلل", "Ctrl+Alt+T translates any highlighted text")
}

func buildTranslation() {
	card(108, 170)
	press(idAuto, tr("تطلع الترجمة أول ما أظلل النص", "Show the translation as soon as I highlight text"), cardL, 112, cardR-cardL, 54)

	card(182, 272)
	var names []choice
	sel := 2
	for i, s := range fontSizes {
		if s == draft.FontSize {
			sel = i
		}
		names = append(names, choice{"", fmt.Sprint(s), ""})
	}
	words(0, tr("حجم الخط", "Font size"), 0, &colInk, &colCard, cardL, 194, 280, 22)
	drop(idFont, cardR-90, 189, 90, names, sel, func(i int) {
		draft.FontSize = fontSizes[i]
		call("InvalidateRect", ctl[idPreview], 0, 0)
	})
	rule(226)
	x := pressEnd(idReset, tr("الأصلي", "Reset"), cardR, 234, 30, 70)
	x = pressEnd(idText, tr("النص…", "Text…"), x-8, 234, 30, 70)
	x = pressEnd(idBack, tr("الخلفية…", "Background…"), x-8, 234, 30, 70)
	words(0, tr("لون مربع الترجمة", "Translation box colours"), 0, &colInk, &colCard, cardL, 239, x-8-cardL, 22)
	put(idPreview, "STATIC", "", 0x0D, pageL, 284, pageR-pageL, 246)
	saveButton()
}

func qualityPicked(i int) {
	q := []string{"small", "big"}[i]
	if q == "big" && !strongPC(vram) && !cpuOnly &&
		msgBox(setWnd, tr("النسخة الأفضل تحتاج كرت شاشة قوي، وممكن تكون بطيئة على جهازك.\nتبي تكمل؟", "The better version needs a strong graphics card and may be slow on your PC.\nContinue anyway?"), name(), 0x134) != 6 {
		showQuality()
		return
	}
	draft.Quality = q
	engine.has, gpuText = false, ""
	showQuality()
	checkEngine()
}

// showQuality puts the draft's version in the box.
func showQuality() {
	if f := fields[idQuality]; f != nil {
		f.sel = map[string]int{"small": 0, "big": 1}[draft.Quality]
		call("InvalidateRect", ctl[idQuality], 0, 0)
	}
}

func buildHistory() {
	label := tr("حفظ السجل", "Save history")
	wd := wide(label, 0) + 60
	press(idHistory, label, pageR-wd, 70, wd, 32)
	if !cfg.History && len(history) == 0 {
		image(pageL+257, 190, 54, 54, func(dc uintptr, at rect) { drawIcon(dc, "history", at.L, at.T, at.R-at.L, colSoft) })
		image(pageL, 252, pageR-pageL, 30, func(dc uintptr, at rect) {
			textIn(dc, tr("السجل طافي", "History is off"), at, setFonts[3], colInk, centred())
		})
		image(pageL+60, 288, pageR-pageL-120, 66, func(dc uintptr, at rect) {
			paragraph(dc, tr("شغّله إذا تبي ترجماتك تنحفظ وترجع لها. تنحفظ على جهازك بس.", "Turn it on to keep your translations and come back to them. They are saved only on this PC."), at, setFonts[0], colSoft)
		})
		return
	}
	words(0, tr("محفوظ على جهازك بس، وما يطلع لأي مكان", "Saved only on this PC, never sent anywhere"), 2, &colSoft, &colPage, pageL, 100, pageR-pageL, 18)
	x := pressEnd(idClear, tr("مسح الكل", "Clear all"), pageR, 124, 32, 80)
	var names []choice
	sel := 0
	for i, n := range historyDays {
		if n == cfg.HistoryDays {
			sel = i
		}
		names = append(names, choice{"", []string{tr("آخر 30 يوم", "Last 30 days"), tr("آخر 90 يوم", "Last 90 days"), tr("آخر سنة", "Last year")}[i], ""})
	}
	most := int32(0)
	for _, c := range names {
		most = max(most, wide(c.text, 0))
	}
	x -= 10 + most + 48
	drop(idDays, x, 125, most+48, names, sel, func(i int) {
		cfg.HistoryDays, draft.HistoryDays = historyDays[i], historyDays[i]
		saveConfig(cfg)
		pruneHistory(cfg.HistoryDays, time.Now())
		layHistory()
	})
	x -= 10
	image(pageL, 124, x-pageL, 32, func(dc uintptr, at rect) {
		edge := colFieldEdge
		if call("GetFocus") == findBox {
			edge = colAccent
		}
		roundBox(dc, at, 8*setDPI/96, colField, edge)
	})
	findArea = pictures[len(pictures)-1].at
	findBox = put(idFind, "EDIT", histFind, 0x00010080, pageL+10, 131, x-pageL-20, 19)
	roles[findBox] = role{&colInk, &colField}
	call("SendMessageW", findBox, 0x1501, 1, w(tr("ابحث في ترجماتك", "Search your translations"))) // shown while it is empty
	d := func(v int32) int32 { return v * setDPI / 96 }
	histBar = scroller{}
	histWnd = call("CreateWindowExW", 0x00100000, w("WeshYaniHistory"), 0, 0x00010000|newborn(), uintptr(d(pageL)), uintptr(d(166)), uintptr(d(pageR)-d(pageL)), uintptr(d(584)-d(166)), setWnd, 0, inst, 0)
	pageCtl = append(pageCtl, histWnd)
	layHistory()
}

func buildSupport() {
	card(108, 304)
	image(pageL+258, 124, 52, 52, func(dc uintptr, at rect) { drawIcon(dc, "support", at.L, at.T, at.R-at.L, colAccent) })
	image(cardL, 182, cardR-cardL, 26, func(dc uintptr, at rect) {
		paragraph(dc, supportText()[0], at, setFonts[5], colInk)
	})
	image(cardL, 212, cardR-cardL, 86, func(dc uintptr, at rect) {
		paragraph(dc, strings.Join(supportText()[1:], "\n"), at, setFonts[0], colSoft)
	})
	wd := max(200, wide(tr("دعم المطور", "Support the developer"), 1)+40)
	press(idGive, tr("دعم المطور", "Support the developer"), (pageL+pageR-wd)/2, 320, wd, 38)
	image(pageL, 366, pageR-pageL, 60, func(dc uintptr, at rect) {
		paragraph(dc, tr("تنفتح صفحتي في كريترز بالمتصفح", "Opens my page on Creators in your browser")+"\n"+payText(), at, setFonts[2], colSoft)
	})
}

// paragraph draws centred lines, wrapped to the box.
func paragraph(dc uintptr, s string, r rect, f uintptr, ink uint32) {
	u, _ := syscall.UTF16FromString(s)
	old := call("SelectObject", dc, fit(f, s))
	call("SetBkMode", dc, 1)
	call("SetTextColor", dc, uintptr(ink))
	fl := uintptr(1 | 0x10 | 0x800)
	if rtlUI() {
		fl |= 0x20000
	}
	call("DrawTextW", dc, ptr(&u[0]), uintptr(len(u)-1), ptr(&r), fl)
	call("SelectObject", dc, old)
}

func paintSettings(h, dc uintptr) {
	d := func(v int32) int32 { return v * setDPI / 96 }
	var r rect
	call("GetClientRect", h, ptr(&r))
	flip := func(c rect) rect {
		if rtlUI() {
			c.L, c.R = r.R-c.R, r.R-c.L
		}
		return c
	}
	buffered(dc, r, func(dc uintptr) {
		pageFill(h, dc, r)
		menuFill(h, dc, flip(rect{0, 0, d(188), r.B}))
		if sky == nil {
			fill(dc, flip(rect{d(188) - 1, 0, d(188), r.B}), colEdge)
		}
		paintHeader(dc, r)
		for _, c := range cards {
			roundBox(dc, flip(c), d(16), colCard, colEdge)
		}
		for _, c := range rules {
			fill(dc, flip(c), colEdge)
		}
		for _, p := range pictures {
			p.draw(dc, flip(p.at))
		}
	})
}

// bgOf is the colour a control stands on.
func bgOf(h uintptr) uint32 {
	if r, ok := roles[h]; ok {
		return *r.bg
	}
	return colCard
}

func drawSettingsItem(lp uintptr) {
	di := readDrawItem(lp)
	d := func(v int32) int32 { return v * setDPI / 96 }
	id := int(di.ID)
	start := uintptr(0) // text at the side reading starts from
	if rtlUI() {
		start = 0x20002
	}
	switch {
	case id == idPreview:
		drawPreview(di)
	case fields[id] != nil:
		drawField(&di)
	case id == idSave:
		mainButton(&di, labels[id], setFonts[1], colPage)
	case id == idGive:
		mainButton(&di, labels[id], setFonts[1], colPage)
	case id == idEngine:
		mainButton(&di, labels[id], setFonts[1], colCard)
	case id == idClear:
		flatButton(&di, labels[id], setFonts[0], colPage)
	case id == idRates || id == idTwitter || id == idGitHub:
		buffered(di.Dc, di.R, func(dc uintptr) {
			fill(dc, di.R, colCard)
			f, ink := setFonts[0], colLink
			if id == idRates {
				f, ink = setFonts[2], colSoft
			}
			if tabbed(&di) {
				fill(dc, rect{di.R.L, di.R.B - 1, di.R.R, di.R.B}, ink)
			}
			textIn(dc, labels[id], di.R, f, ink, start&^0x20000)
		})
	case id == idAuto || id == idHistory || id == idStartup && !storeBuild:
		on := map[int]bool{idAuto: draft.Auto, idHistory: cfg.History, idStartup: draft.Startup}[id]
		buffered(di.Dc, di.R, func(dc uintptr) {
			back := colCard
			if id == idHistory {
				back = colPage
			}
			behind(di.Hwnd, dc, di.R, back)
			sw, sh := d(40), d(22)
			top := (di.R.B - sh) / 2
			s, text := rect{di.R.R - sw, top, di.R.R, top + sh}, rect{0, 0, di.R.R - sw - d(12), di.R.B}
			fl := start
			if id == idHistory { // the words stay close to the switch
				fl ^= 2
			}
			if rtlUI() {
				s, text = rect{0, top, sw, top + sh}, rect{sw + d(12), 0, di.R.R, di.R.B}
			}
			if id == idAuto {
				text.T, text.B = d(6), d(28)
				textIn(dc, hotkeyText(), rect{text.L, d(28), text.R, d(48)}, setFonts[2], colSoft, start)
			}
			textIn(dc, labels[id], text, setFonts[0], colInk, fl)
			drawSwitch(dc, s, on, tabbed(&di))
		})
	case id >= idNav && id <= idNav+pageSupport:
		p := id - idNav
		buffered(di.Dc, di.R, func(dc uintptr) {
			menuFill(di.Hwnd, dc, di.R)
			ink, back, f := colSoft, colCard, setFonts[4]
			if p == page {
				ink, f = colInk, setFonts[5]
				back = blend(colCard, colAccent, 0.13)
				roundBox(dc, di.R, d(14), back, back)
				bar := rect{0, d(9), d(3), di.R.B - d(9)}
				if rtlUI() {
					bar.L, bar.R = di.R.R-d(3), di.R.R
				}
				roundBox(dc, bar, d(3), colAccent, colAccent)
			}
			if tabbed(&di) {
				gradBox(dc, di.R, d(14), back, back, colAccent)
			}
			s := d(18)
			x, text := d(12), rect{d(39), 0, di.R.R - d(1), di.R.B}
			if rtlUI() {
				x, text = di.R.R-d(12)-s, rect{d(1), 0, di.R.R - d(39), di.R.B}
			}
			icon := []string{"general", "translation", "history", "about", "support"}[p]
			drawIcon(dc, icon, x, (di.R.B-s)/2, s, ink)
			textIn(dc, labels[id], text, f, ink, start)
		})
	default:
		flatButton(&di, labels[id], setFonts[0], colCard)
	}
}

func draftModel() string { return pickModel(draft.Quality) }

func checkEngine() {
	m := draftModel()
	go func() {
		up, has := engineState(m)
		big := installedName(modelBig) != ""
		if !up && engineInstalled() {
			startEngine()
		}
		g := -1
		if has {
			g = gpuShare(m)
		}
		ui(func() {
			if m != draftModel() {
				return
			}
			engine.up, engine.has, engine.big = up, has, big
			if g >= 0 {
				gpuText = fmt.Sprintf(tr("\r\nشغال على كرت الشاشة بنسبة %d%%", "\r\nRunning %d%% on the graphics card"), g)
			}
			refreshEngine()
		})
	}()
}

func setText(id int, s string) {
	if old, ok := ctlText[id]; ok && s == old {
		return
	}
	ctlText[id] = s
	if _, drawn := labels[id]; drawn {
		labels[id] = s
	} else {
		s = rtlText(s)
	}
	call("SetWindowTextW", ctl[id], w(s))
	call("InvalidateRect", ctl[id], 0, 1)
}

var ctlText = map[int]string{}

// refreshEngine brings the General page in line with the engine: what it says, and which buttons are there.
func refreshEngine() {
	if setWnd == 0 || page != pageGeneral {
		return
	}
	d := func(v int32) int32 { return v * setDPI / 96 }
	state, status, button := "", "", ""
	engAct = nil
	size := sizeText(draftModel())
	switch {
	case engine.pulling:
		state, status = tr("جاري التحميل…", "Downloading…"), pullText
	case engine.up && !engine.has, !engine.up && !engineInstalled():
		state = tr("ما تحمّلت للحين", "Not downloaded yet")
		status = tr("باقي تحميل الترجمة على جهازك. مرة وحدة بس، وبعدها تشتغل بدون نت.", "The translation still has to be downloaded to this PC. Only once, then it works offline.")
		button = fmt.Sprintf(tr("تحميل (%s جيجا)", "Download (%s GB)"), size)
		engAct = startPull
	case !engine.up:
		state, status = tr("لحظة…", "One moment…"), tr("المحرك يشتغل الحين، ثواني…", "The engine is starting, a few seconds…")
	case draft.Quality != "big" && strongPC(vram) && !engine.big:
		state = tr("جاهزة على جهازك، وتشتغل بدون نت", "Ready on this PC, works offline")
		status = tr("جاهز. وفيه نسخة أفضل لجهازك: ترجمة أدق، ومجانية بالكامل.", "Ready. There is a better version for your PC: more accurate, and totally free.")
		button = tr("ترقية مجانية (7.3 جيجا)", "Free upgrade (7.3 GB)")
		engAct = func() { startPullOf(modelBig) }
	default:
		state = tr("جاهزة على جهازك، وتشتغل بدون نت", "Ready on this PC, works offline")
		status = advice() + gpuText
	}
	setText(idState, state)
	if button != "" {
		if ctlText[idEngine] != button {
			setText(idEngine, button)
			call("MoveWindow", ctl[idEngine], uintptr(d(cardR-engineWide(button))), uintptr(d(326)), uintptr(d(engineWide(button))), uintptr(d(34)), 1)
		}
	}
	wd := int32(cardR - cardL)
	if button != "" {
		wd -= engineWide(button) + 12
	}
	if old, ok := ctlText[idStatus]; !ok || old != status || wd != statusWide {
		statusWide = wd
		h := min(high(status, 2, wd), 44)
		call("MoveWindow", ctl[idStatus], uintptr(d(cardL)), uintptr(d(343-h/2)), uintptr(d(wd)), uintptr(d(h)), 1)
		setText(idStatus, status)
	}
	show := func(id int, on bool) {
		v := uintptr(0)
		if on {
			v = 5
		} else if call("GetFocus") == ctl[id] {
			call("SetFocus", ctl[idNav+page])
		}
		if building {
			unseen[ctl[id]] = !on
			return
		}
		call("ShowWindow", ctl[id], v)
	}
	show(idEngine, button != "")
	show(idDelete, engine.up && engine.has && !engine.pulling)
}

func engineWide(label string) int32 { return max(200, wide(label, 1)+28) }

var statusWide int32

// removeVersion deletes the version chosen in the list from the disk, after a warning.
func removeVersion() {
	m := draftModel()
	ask := fmt.Sprintf(tr("إذا بغيتها بعدين بتحتاج تحمّلها مرة ثانية (%s جيجا).\nمتأكد تبي تحذفها؟", "You would have to download it again (%s GB) to use it.\nAre you sure you want to delete it?"), sizeText(m))
	if msgBox(setWnd, ask, name(), 0x134) != 6 { // yes or no, and no is the default
		return
	}
	engine.has = false
	refreshEngine()
	go func() {
		deleteModel(m)
		other := map[string]string{modelSmall: "big", modelBig: "small"}[m]
		left := installedName(pickModel(other)) != ""
		ui(func() {
			if left && pickModel(cfg.Quality) == m { // carry on with the one that is left
				cfg.Quality = other
				saveConfig(cfg)
				if setWnd != 0 {
					draft.Quality = other
					showQuality()
				}
			}
			checkEngine()
		})
	}()
}

// sizeText is a version's download size in GB, written the way the window's language does.
func sizeText(m string) string {
	size := "2.5"
	if m == modelBig {
		size = "7.3"
	}
	switch uiLang() {
	case "fr", "es", "ru", "tr", "de", "pt", "id":
		size = strings.Replace(size, ".", ",", 1)
	}
	return size
}

func startPull() { startPullOf(draftModel()) }

func startPullOf(m string) {
	engine.pulling = true
	pullText = tr("يبدأ التحميل…", "Starting the download…")
	refreshEngine()
	go func() {
		show := func(part string) func(d, t int64) {
			last := int64(-1)
			return func(d, t int64) {
				p := d * 1000 / max(t, 1)
				if p == last {
					return
				}
				last = p
				ui(func() {
					pullText = fmt.Sprintf(tr("%s: %.2f من %.2f جيجا (%d%%). تقدر تقفل هذي النافذة.", "%s: %.2f of %.2f GB (%d%%). You can close this window."), part, float64(d)/1e9, float64(t)/1e9, d*100/max(t, 1))
					refreshEngine()
				})
			}
		}
		var err error
		if up, _ := engineState(m); !up && !engineInstalled() {
			err = downloadEngine(context.Background(), engineDir(), show(tr("المحرك", "Engine")))
		}
		if err == nil && !ensureEngine() {
			err = errors.New("the engine did not start")
		}
		if err == nil {
			err = getModel(context.Background(), m, show(tr("الترجمة", "Translation data")))
		}
		ui(func() {
			engine.pulling = false
			if err == nil && m == modelBig && cfg.Quality != "big" { // upgraded: switch over; the standard version stays until the user deletes it
				cfg.Quality, draft.Quality = "big", "big"
				saveConfig(cfg)
				showQuality()
			}
			if err != nil && setWnd != 0 {
				msgBox(setWnd, tr("التحميل وقف. اضغط الزر مرة ثانية ويكمل من مكانه.", "The download stopped. Press the button again and it continues from there.")+"\n\n"+err.Error(), name(), 0x30)
			}
			if err == nil && m == model() {
				wake() // ready for the very first translation
			}
			checkEngine()
		})
	}()
}

func chooseCol(cur uint32) uint32 {
	cc := chooseColor{Owner: setWnd, Result: cur, CustColors: ptr(&custom[0]), Flags: 3}
	cc.Size = uint32(unsafe.Sizeof(cc))
	if call("ChooseColorW", ptr(&cc)) == 0 {
		return cur
	}
	return cc.Result
}

func setProc(h uintptr, m uint32, wp, lp uintptr) uintptr {
	switch m {
	case 0x0111: // WM_COMMAND
		id, code := int(wp&0xffff), wp>>16&0xffff
		if id == idFind {
			switch code {
			case 0x300: // EN_CHANGE
				var b [200]uint16
				call("GetWindowTextW", findBox, ptr(&b[0]), 200)
				histFind = utf16Text(b[:])
				histBar.pos = 0
				layHistory()
				call("InvalidateRect", findBox, 0, 1)
			case 0x100, 0x200: // focus came or went
				call("InvalidateRect", h, 0, 1)
			}
			return 0
		}
		if code != 0 && code != 5 { // pressed, or pressed twice quickly
			return 0
		}
		if fields[id] != nil {
			openList(id)
			return 0
		}
		switch {
		case id == 1: // Enter
			if !clickFocused(h) && ctl[idSave] != 0 {
				save()
			}
		case id == 2: // Esc
			call("DestroyWindow", h)
		case id >= idNav && id <= idNav+pageSupport:
			turnTo(id - idNav)
		case id == idAuto:
			draft.Auto = !draft.Auto
			call("InvalidateRect", ctl[id], 0, 0)
		case id == idStartup && storeBuild:
			openURL("ms-settings:startupapps")
		case id == idStartup:
			draft.Startup = !draft.Startup
			call("InvalidateRect", ctl[id], 0, 0)
		case id == idHistory: // this one counts at once
			cfg.History = !cfg.History
			draft.History = cfg.History
			if err := saveConfig(cfg); err != nil {
				msgBox(h, err.Error(), name(), 0x10)
			}
			buildPage()
			call("SetFocus", ctl[idHistory])
		case id == idClear:
			if len(history) > 0 && msgBox(h, tr("بتنمسح كل الترجمات المحفوظة، وما تقدر ترجعها.\nمتأكد؟", "All saved translations will be deleted for good.\nAre you sure?"), name(), 0x134) == 6 {
				if err := clearHistory(); err != nil {
					msgBox(h, err.Error(), name(), 0x10)
				}
				histFind = ""
				buildPage()
			}
		case id == idBack || id == idText:
			back, ink := popColours(draft)
			was := [2]uint32{back, ink}
			if id == idBack {
				back = chooseCol(back)
			} else {
				ink = chooseCol(ink)
			}
			if was != [2]uint32{back, ink} {
				draft.Back, draft.Text = back, ink
			}
			call("InvalidateRect", ctl[idPreview], 0, 0)
		case id == idReset:
			o := defaultConfig()
			draft.Back, draft.Text, draft.FontSize = o.Back, o.Text, o.FontSize
			fields[idFont].sel = 2
			call("InvalidateRect", ctl[idFont], 0, 0)
			call("InvalidateRect", ctl[idPreview], 0, 0)
		case id == idEngine:
			if engAct != nil {
				engAct()
			}
		case id == idSave:
			save()
		case id == idDelete:
			removeVersion()
		case id == idUpdate:
			checkUpdate()
		case id == idRates:
			openURL("https://www.exchangerate-api.com")
		case id == idTwitter:
			openURL("https://" + twitter)
		case id == idGitHub:
			openURL("https://github.com/" + updateRepo)
		case id == idLicence:
			showAbout(h)
		case id == idGive:
			openURL(supportURL())
		}
		return 0
	case 0x002B: // WM_DRAWITEM
		drawSettingsItem(lp)
		return 1
	case 0x0014: // WM_ERASEBKGND
		paintSettings(h, wp)
		return 1
	case 0x0138, 0x0133, 0x0135: // texts and the search box
		r, ok := roles[lp]
		if !ok {
			r = role{&colInk, &colCard}
		}
		call("SetTextColor", wp, uintptr(*r.ink))
		if r.bg == &colPage && sky != nil { // the page shows through the text
			var in rect
			call("GetClientRect", lp, ptr(&in))
			pageFill(lp, wp, in)
			call("SetBkMode", wp, 1)
			return call("GetStockObject", 5)
		}
		call("SetBkColor", wp, uintptr(*r.bg))
		return brushFor(*r.bg)
	case 0x0020: // WM_SETCURSOR: the hand over a link
		for _, id := range []int{idRates, idTwitter, idGitHub} {
			if c := ctl[id]; c != 0 && c == wp {
				call("SetCursor", hand)
				return 1
			}
		}
	case 0x0201: // the edge of the search box counts as the box
		if p := mousePoint(lp); findBox != 0 && p.X >= findArea.L && p.X < findArea.R && p.Y >= findArea.T && p.Y < findArea.B {
			call("SetFocus", findBox)
			return 0
		}
	case 0x0086: // WM_NCACTIVATE: the window still counts as active while its own list is open
		if listWnd != 0 {
			wp = 1
		}
	case 0x020A: // the wheel, wherever the keyboard is
		if listWnd != 0 {
			return listProc(listWnd, m, wp, lp)
		}
		if histWnd != 0 {
			return histProc(histWnd, m, wp, lp)
		}
	case 0x0003: // WM_MOVE
		closeList(-1)
	case 0x0113:
		if wp == 3 {
			// redraw only while something moves
			if _, t := demoFrame(time.Now()); page == pageGeneral && (t < 1.9 || t > 3.7) {
				call("InvalidateRect", ctl[idPreview], 0, 0)
			}
			return 0
		}
		if !engine.pulling {
			checkEngine()
		}
		return 0
	case 0x0002: // WM_DESTROY
		closeList(-1)
		call("KillTimer", h, 2)
		call("KillTimer", h, 3)
		setWnd, view, findBox, histFind = 0, "", 0, ""
		ctl, ctlText, labels, roles, fields = map[int]uintptr{}, map[int]string{}, map[int]string{}, map[uintptr]role{}, map[int]*field{}
		pageCtl, cards, rules, pictures = nil, nil, nil, nil
		for _, f := range setFonts {
			call("DeleteObject", f)
		}
		if !keepLook { // closed without saving: back to the saved look
			relook(cfg.Look)
		}
		return 0
	}
	return call("DefWindowProcW", h, uintptr(m), wp, lp)
}

type drawItem struct {
	Type, ID, Item, Action, State uint32
	Hwnd, Dc                      uintptr
	R                             rect
}

func save() {
	if err := saveConfig(draft); err != nil {
		msgBox(setWnd, err.Error(), name(), 0x10)
		return
	}
	if !storeBuild && (draft.Startup != cfg.Startup || draft.Startup) {
		setStartup(draft.Startup)
	}
	changed := pickModel(cfg.Quality) != pickModel(draft.Quality)
	cfg = draft
	if changed {
		wake()
	}
	updateTray()
	call("DestroyWindow", setWnd)
}

//go:embed LICENSES.txt
var licences []byte

const (
	version = "1.2"
	owner   = "Mohammad Saeed Alshehri"
	twitter = "x.com/I_SNRR" // shown in About
)

// advice says which model suits this PC and why.
func advice() string {
	gb := func(b uint64) int { return int((b + 1<<29) >> 30) }
	pc := strings.NewReplacer("AMD Radeon ", "", "NVIDIA GeForce ", "").Replace(gpuName)
	if vram > 0 {
		pc += fmt.Sprintf(" %dGB", gb(vram))
	}
	if pc == "" {
		pc = fmt.Sprintf("RAM %dGB", gb(ramSize))
	}
	switch {
	case strongPC(vram):
		return fmt.Sprintf(tr("جهازك قوي (%s)، يتحمل النسخة الأفضل", "Strong PC (%s): it can run the better version"), pc)
	case ramSize > 0 && ramSize < 7<<30:
		return fmt.Sprintf(tr("جهازك ضعيف (%s)، العادية وبتكون بطيئة", "Weak PC (%s): use Standard, it will be slow"), pc)
	}
	return fmt.Sprintf(tr("مواصفاتك (%s)، أنصحك بالعادية", "Your PC (%s): Standard is recommended"), pc)
}

func msgBox(owner uintptr, text, title string, style uintptr) int {
	if rtlUI() {
		style |= 0x180000 // right-to-left
	}
	return int(call("MessageBoxW", owner, w(text), w(title), style))
}
