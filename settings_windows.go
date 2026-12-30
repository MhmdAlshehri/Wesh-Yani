package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"strings"
	"time"
	"unsafe"
)

const (
	idLang = 1000 + iota
	idCur
	idQuality
	idAuto
	idStartup
	idFont
	idBack
	idText
	idPreview
	idStatus
	idEngine
	idSave
	idReset
	idAbout
	idRates
	idUpdate
	idDelete
	idSupport
)

var (
	setWnd   uintptr
	ctl      = map[int]uintptr{}
	draft    Config
	setFonts []uintptr
	setDPI   int32
	langIdx  []string
	engine   struct{ up, has, big, pulling bool }
	pullText string
	gpuText  string
	custom   [16]uint32
	engAct   func()
)

var fontSizes = []int{10, 12, 13, 15, 18, 22, 28}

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

// langPicked switches the window's language once the list is closed, not while someone moves through it.
func langPicked() {
	if setWnd == 0 || call("SendMessageW", ctl[idLang], 0x0157, 0, 0) != 0 {
		return
	}
	t := langIdx[max(0, pick(idLang))]
	if t == draft.Target {
		return
	}
	draft.Target = t
	if needsBig(t) && draft.Quality != "big" {
		draft.Quality = "big"
		engine.has, gpuText = false, ""
	}
	rebuildSettings()
	call("SetFocus", ctl[idLang])
}

// rebuildSettings redraws the open window in the language just picked, keeping every other choice.
func rebuildSettings() {
	if setWnd == 0 {
		return
	}
	readControls()
	var at rect
	call("GetWindowRect", setWnd, ptr(&at))
	call("DestroyWindow", setWnd)
	buildSettings(&at)
}

func buildSettings(at *rect) {
	view = draft.Target
	var cp point
	call("GetCursorPos", ptr(&cp))
	if at != nil {
		cp = point{(at.L + at.R) / 2, (at.T + at.B) / 2}
	}
	setDPI = dpiAt(cp)
	d := func(v int32) int32 { return v * setDPI / 96 }
	style, ex := uintptr(0x00CA0000), uintptr(0x00010000) // caption, system menu, minimise
	if rtlUI() {
		ex |= 0x00400000 // mirror the layout
	}
	const W, H = 800, 502
	r := rect{0, 0, d(W), d(H)}
	call("AdjustWindowRectEx", ptr(&r), style, 0, ex)
	mi := monitorInfo{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	call("GetMonitorInfoW", call("MonitorFromPoint", cp.pack(), 2), ptr(&mi))
	ww, hh := r.R-r.L, r.B-r.T
	px, py := (mi.Work.L+mi.Work.R-ww)/2, max(mi.Work.T, (mi.Work.T+mi.Work.B-hh)/2)
	if at != nil {
		px, py = at.L, at.T
	}
	setWnd = call("CreateWindowExW", ex, w("WeshYaniSettings"), w(name()+" - "+tr("الإعدادات", "Settings")), style,
		uintptr(px), uintptr(py), uintptr(ww), uintptr(hh), 0, 0, inst, 0)

	f := font(10, setDPI, false)
	fb := font(10, setDPI, true)
	setFonts = []uintptr{f, fb}
	add := func(id int, class, text string, style uint32, x, y, wd, h int32) uintptr {
		c := call("CreateWindowExW", 0, w(class), w(text), uintptr(style|0x50000000), uintptr(d(x)), uintptr(d(y)), uintptr(d(wd)), uintptr(d(h)), setWnd, uintptr(id), inst, 0)
		call("SendMessageW", c, 0x30, f, 1)
		if id != 0 {
			ctl[id] = c
		}
		return c
	}
	label := func(text string, y int32) { add(0, "STATIC", text, 0, 32, y+4, 160, 22) }
	combo := func(id int, y int32, items []string, sel int) {
		style := uint32(0x00210003)
		if id == idLang || id == idCur {
			style |= 0x210 // owner drawn, for the flags
		}
		c := add(id, "COMBOBOX", "", style, 200, y, 268, 320)
		for _, s := range items {
			call("SendMessageW", c, 0x0143, 0, w(s))
		}
		call("SendMessageW", c, 0x014E, uintptr(sel), 0)
	}
	cards = nil
	card := func(x, top, right, bottom int32) { cards = append(cards, rect{d(x), d(top), d(right), d(bottom)}) }

	card(16, 66, 484, 242)
	var names []string
	langIdx = nil
	sel := 0
	for i, l := range langs {
		if l.Code == draft.Target {
			sel = i
		}
		langIdx = append(langIdx, l.Code)
		names = append(names, l.Native)
	}
	label(tr("ترجم إلى", "Translate into"), 76)
	combo(idLang, 76, names, sel)

	names, sel = nil, 0
	for i, c := range currencies {
		if c.Code == draft.Currency {
			sel = i
		}
		names = append(names, tr(c.Ar, c.En))
	}
	label(tr("حوّل العملات إلى", "Convert money to"), 112)
	combo(idCur, 112, names, sel)

	label(tr("نسخة الترجمة", "Translation version"), 148)
	combo(idQuality, 148, []string{
		tr("العادية، 2.5 جيجا", "Standard, 2.5 GB"),
		tr("الأفضل، أدق، 7.3 جيجا، مجانية", "Better, more accurate, 7.3 GB, free"),
	}, map[string]int{"small": 0, "big": 1}[draft.Quality])

	add(0, "STATIC", advice(), 0x4000, 32, 180, 436, 22)
	add(idDelete, "BUTTON", tr("حذف هذي النسخة من الجهاز", "Delete this version from the PC"), 0x08010000, 200, 206, 268, 27)

	card(16, 250, 484, 346)
	check := func(id int, text string, on bool, y int32) {
		c := add(id, "BUTTON", text, 0x00010003, 32, y, 436, 24)
		if on {
			call("SendMessageW", c, 0xF1, 1, 0)
		}
	}
	check(idAuto, tr("تطلع الترجمة أول ما أظلل النص", "Show the translation as soon as I highlight text"), draft.Auto, 258)
	if storeBuild { // Windows keeps this switch itself for Store apps
		add(idStartup, "BUTTON", tr("يشتغل مع ويندوز", "Start with Windows")+"\u2026", 0x00010000, 32, 284, 200, 27)
	} else {
		check(idStartup, tr("يشتغل مع ويندوز", "Start with Windows"), draft.Startup, 285)
	}
	hk := tr("الاختصار Ctrl+Alt+T يترجم أي نص مظلل", "Ctrl+Alt+T translates any highlighted text")
	if hotkeyTaken {
		hk = tr("الاختصار Ctrl+Alt+T محجوز لبرنامج ثاني", "Ctrl+Alt+T is taken by another program")
	}
	add(0, "STATIC", hk, 0, 32, 315, 436, 22)

	card(16, 354, 484, 446)
	names, sel = nil, 2
	for i, s := range fontSizes {
		if s == draft.FontSize {
			sel = i
		}
		names = append(names, fmt.Sprint(s))
	}
	label(tr("حجم الخط", "Font size"), 364)
	combo(idFont, 364, names, sel)
	add(idBack, "BUTTON", tr("لون الخلفية…", "Background…"), 0x00010000, 32, 404, 140, 28)
	add(idText, "BUTTON", tr("لون الترجمة…", "Text colour…"), 0x00010000, 180, 404, 140, 28)
	add(idReset, "BUTTON", tr("الشكل الأصلي", "Original look"), 0x00010000, 328, 404, 140, 28)

	card(496, 66, 784, 322)
	add(idPreview, "STATIC", "", 0x0D, 506, 76, 268, 236) // owner drawn

	card(496, 330, 784, 446)
	add(idStatus, "STATIC", "", 0, 508, 338, 264, 62)
	add(idEngine, "BUTTON", "", 0x0001000B, 508, 404, 264, 32)

	add(idAbout, "BUTTON", tr("حول البرنامج والتواصل", "About and contact"), 0x00010000, 16, 458, 160, 30)
	add(idRates, "BUTTON", "Rates By Exchange Rate API", 0x00010000, 318, 458, 176, 30)
	add(idUpdate, "BUTTON", tr("فحص التحديثات", "Check for updates"), 0x00010000, 182, 458, 130, 30)
	if supportOn() { // a small one, after Save
		add(idSave, "BUTTON", tr("حفظ", "Save"), 0x0001000B, 500, 456, 186, 34)
		add(idSupport, "BUTTON", supportShort(), 0x00010000, 694, 461, 90, 24)
		small := font(7, setDPI, false)
		setFonts = append(setFonts, small)
		call("SendMessageW", ctl[idSupport], 0x30, small, 1)
	} else {
		add(idSave, "BUTTON", tr("حفظ", "Save"), 0x0001000B, 584, 456, 200, 34)
	}

	call("SetTimer", setWnd, 3, 33, 0)
	refreshEngine()
	call("SetTimer", setWnd, 2, 3000, 0)
	call("ShowWindow", setWnd, 5)
	call("SetForegroundWindow", setWnd)
	checkEngine()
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
	if s != ctlText[id] {
		ctlText[id] = s
		call("SetWindowTextW", ctl[id], w(s))
	}
}

var ctlText = map[int]string{}

func refreshEngine() {
	if setWnd == 0 {
		return
	}
	status, button := "", ""
	engAct = nil
	size := sizeText(draftModel())
	switch {
	case engine.pulling:
		status, button = pullText, tr("جاري التحميل…", "Downloading…")
	case engine.up && !engine.has, !engine.up && !engineInstalled():
		status = tr("باقي تحميل الترجمة على جهازك. مرة وحدة بس، وبعدها تشتغل بدون نت.", "The translation still has to be downloaded to this PC. Only once, then it works offline.")
		button = fmt.Sprintf(tr("تحميل (%s جيجا)", "Download (%s GB)"), size)
		engAct = startPull
	case !engine.up:
		status, button = tr("المحرك يشتغل الحين، ثواني…", "The engine is starting, a few seconds…"), tr("لحظة…", "One moment…")
	case draft.Quality != "big" && strongPC(vram) && !engine.big:
		status = tr("جاهز. وفيه نسخة أفضل لجهازك: ترجمة أدق، ومجانية بالكامل.", "Ready. There is a better version for your PC: more accurate, and totally free.")
		button = tr("ترقية مجانية (7.3 جيجا)", "Free upgrade (7.3 GB)")
		engAct = func() { startPullOf(modelBig) }
	default:
		status, button = tr("جاهز. ظلل أي نص وبتطلع لك الترجمة.", "Ready. Highlight any text to see its translation.")+gpuText, tr("كل شيء جاهز", "All set")
	}
	setText(idStatus, status)
	setText(idEngine, button)
	en := uintptr(0)
	if engAct != nil {
		en = 1
	}
	call("EnableWindow", ctl[idEngine], en)
	del := uintptr(0)
	if engine.up && engine.has && !engine.pulling {
		del = 1
	}
	call("EnableWindow", ctl[idDelete], del)
}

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
			if left && pickModel(cfg.Quality) == m && !(other == "small" && needsBig(cfg.Target)) { // carry on with the one that is left
				cfg.Quality = other
				saveConfig(cfg)
				if setWnd != 0 && !(other == "small" && needsBig(draft.Target)) {
					draft.Quality = other
					call("SendMessageW", ctl[idQuality], 0x014E, uintptr(map[string]int{"small": 0, "big": 1}[other]), 0)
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
			err = getModel(context.Background(), m, show(tr("الترجمة", "Translation")))
		}
		ui(func() {
			engine.pulling = false
			if err == nil && m == modelBig && cfg.Quality != "big" { // upgraded: switch over; the standard version stays until the user deletes it
				cfg.Quality, draft.Quality = "big", "big"
				saveConfig(cfg)
				if setWnd != 0 {
					call("SendMessageW", ctl[idQuality], 0x014E, 1, 0)
				}
			}
			if err != nil && setWnd != 0 {
				msgBox(setWnd, tr("التحميل وقف. اضغط الزر مرة ثانية ويكمل من مكانه.", "The download stopped. Press the button again and it continues from there.")+"\n\n"+err.Error(), name(), 0x30)
			}
			checkEngine()
		})
	}()
}

func pick(id int) int { return int(int32(call("SendMessageW", ctl[id], 0x0147, 0, 0))) }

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
		switch {
		case id == idFont && code == 1:
			draft.FontSize = fontSizes[max(0, pick(idFont))]
		case id == idCur && code == 1:
		case id == idLang && (code == 1 || code == 8): // picked, or list closed
			ui(langPicked)
			return 0
		case id == idQuality && code == 1:
			draft.Quality = []string{"small", "big"}[max(0, pick(idQuality))]
			engine.has, gpuText = false, ""
			checkEngine()
			return 0
		case id == idBack && code == 0:
			draft.Back = chooseCol(draft.Back)
		case id == idText && code == 0:
			draft.Text = chooseCol(draft.Text)
		case id == idReset && code == 0:
			o := defaultConfig()
			draft.Back, draft.Text, draft.FontSize = o.Back, o.Text, o.FontSize
			call("SendMessageW", ctl[idFont], 0x014E, 2, 0)
		case id == idEngine && code == 0:
			if engAct != nil {
				engAct()
			}
			return 0
		case (id == idSave || id == 1) && code == 0:
			save()
			return 0
		case id == idSupport && code == 0:
			showSupport(h)
			return 0
		case id == idAbout && code == 0:
			showAbout(h)
			return 0
		case storeBuild && id == idStartup && code == 0:
			openURL("ms-settings:startupapps")
			return 0
		case id == idDelete && code == 0:
			removeVersion()
			return 0
		case id == idUpdate && code == 0:
			checkUpdate()
			return 0
		case id == idRates && code == 0:
			call("ShellExecuteW", 0, w("open"), w("https://www.exchangerate-api.com"), 0, 0, 1)
			return 0
		case id == 2: // Esc
			call("DestroyWindow", h)
			return 0
		default:
			return 0
		}
		call("InvalidateRect", ctl[idPreview], 0, 1)
		return 0
	case 0x002B: // WM_DRAWITEM
		drawSettingsItem(lp)
		return 1
	case 0x002C: // WM_MEASUREITEM
		*(*uint32)(unsafe.Add(unsafe.Pointer(nil), lp+16)) = uint32(22 * setDPI / 96)
		return 1
	case 0x0014: // WM_ERASEBKGND
		paintSettings(h, wp)
		return 1
	case 0x0138, 0x0135: // labels and check boxes sit on white cards
		call("SetTextColor", wp, colInk)
		call("SetBkColor", wp, colCard)
		return call("GetStockObject", 0)
	case 0x0113:
		if wp == 3 {
			// redraw only while something moves
			if _, t := demoFrame(time.Now()); t < 1.9 || t > 3.7 {
				call("InvalidateRect", ctl[idPreview], 0, 0)
			}
			return 0
		}
		if !engine.pulling {
			checkEngine()
		}
		return 0
	case 0x0002: // WM_DESTROY
		call("KillTimer", h, 2)
		call("KillTimer", h, 3)
		setWnd, view = 0, ""
		ctl, ctlText = map[int]uintptr{}, map[int]string{}
		for _, f := range setFonts {
			call("DeleteObject", f)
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

func readControls() {
	draft.Currency = currencies[max(0, pick(idCur))].Code
	draft.Auto = call("SendMessageW", ctl[idAuto], 0xF0, 0, 0) == 1
	if !storeBuild {
		draft.Startup = call("SendMessageW", ctl[idStartup], 0xF0, 0, 0) == 1
	}
}

func save() {
	readControls()
	if needsBig(draft.Target) && draftModel() != modelBig {
		msgBox(setWnd, tr("الهندي والأردو يحتاجون النسخة الأفضل، وهي مجانية. اخترها من نسخة الترجمة.", "Hindi and Urdu need the better version, which is free. Choose it under Translation version."), name(), 0x40)
		return
	}
	if err := saveConfig(draft); err != nil {
		msgBox(setWnd, err.Error(), name(), 0x10)
		return
	}
	if !storeBuild && (draft.Startup != cfg.Startup || draft.Startup) {
		setStartup(draft.Startup)
	}
	cfg = draft
	updateTray()
	call("DestroyWindow", setWnd)
}

//go:embed LICENSES.txt
var licences []byte

const (
	version = "1.1"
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
