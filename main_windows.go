package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
	"unsafe"
)

const (
	wmUI       = 0x8001
	wmTray     = 0x8002
	wmShow     = 0x8003
	hotkeyID   = 1
	timerPoll  = 1
	cmdSet     = 1
	cmdPause   = 2
	cmdExit    = 3
	cmdUpdate  = 4
	cmdReport  = 5
	cmdHistory = 6
	cmdLang    = 100
	cmdCur     = 200
	colorMoney = 0x8CD98C // soft green, BGR
)

var (
	mainWnd, popWnd uintptr
	inst            uintptr
	cfg             Config
	gpuName         string
	updateTo        string // newer version waiting, if any
	paused          bool
	fmtNoHistory    uint32
	taskbarCreated  uint32
	ibeam           uintptr
	trayIcon        uintptr
	uiQueue         = make(chan func(), 1024)

	// popup
	popMain, popNote string
	popMoney         []moneyRow
	popRTL           bool
	popAnchor        rect
	popVisible       bool
	jobCancel        context.CancelFunc
	jobID            int
	cache            = map[string]string{}
)

func curName(code string) string {
	for _, c := range currencies {
		if c.Code == code {
			return tr(c.Ar, c.En)
		}
	}
	return code
}

var iconCache = map[int32]uintptr{}

// appIcon returns the logo drawn for this pixel size.
func appIcon(px int32) uintptr {
	h, ok := iconCache[px]
	if !ok {
		if h = call("LoadImageW", inst, 1, 1, uintptr(px), uintptr(px), 0); h == 0 {
			h = trayIcon
		}
		iconCache[px] = h
	}
	return h
}

// name is the short name, for window titles and messages.
func name() string {
	if cpuOnly {
		return brand(sysLang()) + " (CPU test)"
	}
	return brand(sysLang())
}

// title is the full name people see: it follows the Windows display language.
func title() string { return appTitle(uint16(call("GetUserDefaultUILanguage"))) }

// view is the language being chosen in an open window; empty means the saved one.
var view string

func uiLang() string {
	if view != "" {
		return view
	}
	return cfg.Target
}
func rtlUI() bool                 { return isRTL(uiLang()) }
func tr(ar, en string) string     { return text(uiLang(), ar, en) }
func utf16Text(b []uint16) string { return syscall.UTF16ToString(b) }
func model() string               { return pickModel(cfg.Quality) }

// ui runs f on the window thread.
func ui(f func()) {
	uiQueue <- f
	call("PostMessageW", mainWnd, wmUI, 0, 0)
}

func main() {
	runtime.LockOSThread()
	if has("SetProcessDpiAwarenessContext") {
		call("SetProcessDpiAwarenessContext", ^uintptr(3)) // per-monitor v2
	}
	_, _, e := procs["CreateMutexW"].Call(0, 0, w(appName+".SingleInstance"))
	if e == syscall.ERROR_ALREADY_EXISTS {
		if h := call("FindWindowW", w(appName+"Main"), 0); h != 0 {
			call("PostMessageW", h, wmShow, 0, 0)
		}
		return
	}
	if cpuOnly && call("FindWindowW", w("WeshYaniMain"), 0) != 0 { // both would answer every highlight
		msgBox(0, pickText("سكّر البرنامج الأصلي أول: كليك يمين على أيقونته جنب الساعة، ثم خروج. وبعدها افتح نسخة التجربة.",
			"Close the normal app first: right-click its icon near the clock, then Exit. Then open the test version again."), name(), 0x40)
		return
	}
	log := filepath.Join(dataDir(), "crash.txt") // if the app ever breaks down: where, for a report. It stays on this PC.
	if st, err := os.Stat(log); err == nil && st.Size() > 0 {
		os.Rename(log, filepath.Join(dataDir(), "crash-last.txt"))
	}
	if f, err := os.Create(log); err == nil {
		debug.SetCrashOutput(f, debug.CrashOptions{})
		f.Close()
	}
	call("InitCommonControls")
	inst = call("GetModuleHandleW", 0)
	fmtNoHistory = uint32(call("RegisterClipboardFormatW", w("ExcludeClipboardContentFromMonitorProcessing")))
	taskbarCreated = uint32(call("RegisterWindowMessageW", w("TaskbarCreated")))
	ibeam = call("LoadCursorW", 0, 32513)
	sizeNS = call("LoadCursorW", 0, 32645)
	hand = call("LoadCursorW", 0, 32649)
	trayIcon = call("LoadIconW", inst, 1)
	if trayIcon == 0 {
		trayIcon = call("LoadIconW", 0, 32512)
	}
	makeJob()
	loadRiyalFont()
	loadPlex()
	if !cpuOnly {
		vram, gpuName = detectGPU()
	}
	ramSize = detectRAM()
	loadRates()
	var first bool
	cfg, first = loadConfig()
	if cfg.Quality == "auto" { // settings from the first build
		cfg.Quality = map[bool]string{true: "big", false: "small"}[strongPC(vram)]
	}

	if !slices.ContainsFunc(currencies, func(c struct{ Code, Ar, En string }) bool { return c.Code == cfg.Currency }) {
		cfg.Currency = "SAR"
	}
	setLook(cfg.Look)
	loadHistory(cfg.HistoryDays)
	if cfg.Startup && !storeBuild && !diag { // the file may have been moved since
		setStartup(true)
	}

	register(appName+"Main", mainProc, 0)
	register("WeshYaniPopup", popProc, 0x20000) // drop shadow
	register("WeshYaniSettings", setProc, 0)
	register("WeshYaniWelcome", welProc, 0)
	register("WeshYaniTerms", termProc, 0)
	register("WeshYaniAbout", aboutProc, 0)
	register("WeshYaniList", listProc, 0x20000)
	register("WeshYaniHistory", histProc, 0)
	register("WeshYaniNews", newsProc, 0)
	mainWnd = call("CreateWindowExW", 0, w(appName+"Main"), w(appName), 0, 0, 0, 0, 0, 0, 0, inst, 0)
	popWnd = call("CreateWindowExW", 0x08000088, w("WeshYaniPopup"), 0, 0x80000000, 0, 0, 10, 10, 0, 0, inst, 0)
	round := uint32(2)
	if has("DwmSetWindowAttribute") {
		call("DwmSetWindowAttribute", popWnd, 33, ptr(&round), 4)
	}
	border := uint32(0)
	popFrame = !has("DwmSetWindowAttribute") || call("DwmSetWindowAttribute", popWnd, 34, ptr(&border), 4) != 0
	addTray()
	hotkeyOK := call("RegisterHotKey", mainWnd, hotkeyID, 0x4003, 'T') != 0 // Ctrl+Alt+T
	call("SetTimer", mainWnd, timerPoll, 15, 0)

	go func() {
		var checked time.Time
		for {
			refreshRates()
			if !storeBuild && time.Since(checked) > 24*time.Hour {
				checked = time.Now()
				if v, _ := newVersion(context.Background(), updateRepo, version); v != "" {
					ui(func() { updateTo = v; updateTray() })
				}
			}
			time.Sleep(time.Hour)
			ui(func() {
				if pruneHistory(cfg.HistoryDays, time.Now()) {
					layHistory()
				}
			})
		}
	}()
	baseQuality = cfg.Quality
	if first {
		cfg.Target = sysLang()
	}
	if first || cfg.Agreed < termsVersion {
		needWelcome, langChosen = true, !first
		openMain()
	} else if newsDue(cfg, first) {
		openNews()
	}
	go func() {
		m := pickModel(cfg.Quality)
		ensureEngine()
		_, ok := engineState(m)
		ui(func() {
			if !ok && !needWelcome {
				page = pageGeneral // the download is there
				if newsWnd != 0 {  // one window at a time
					settingsAfterNews = true
				} else {
					showSettings()
				}
			}
		})
		if ok {
			time.Sleep(wakeDelay(time.Duration(call("GetTickCount64")) * time.Millisecond))
			ui(wake)
		}
	}()
	if !hotkeyOK {
		hotkeyTaken = true
	}

	var m msg
	for {
		got := int32(call("GetMessageW", ptr(&m), 0, 0, 0))
		if got == 0 { // WM_QUIT
			break
		}
		if got < 0 { // an error is no reason to close
			continue
		}
		switch m.Message {
		case 0x0100: // WM_KEYDOWN
			byKeys = true
		case 0x0201: // WM_LBUTTONDOWN
			byKeys = false
		}
		if welWnd != 0 && call("IsDialogMessageW", welWnd, ptr(&m)) != 0 {
			continue
		}
		if termWnd != 0 && call("IsDialogMessageW", termWnd, ptr(&m)) != 0 {
			continue
		}
		if newsWnd != 0 && call("IsDialogMessageW", newsWnd, ptr(&m)) != 0 {
			continue
		}
		if aboutWnd != 0 && call("IsDialogMessageW", aboutWnd, ptr(&m)) != 0 {
			continue
		}
		if setWnd != 0 && call("IsDialogMessageW", setWnd, ptr(&m)) != 0 {
			continue
		}
		call("TranslateMessage", ptr(&m))
		call("DispatchMessageW", ptr(&m))
	}
	delTray()
}

var hotkeyTaken bool

func register(name string, proc func(h uintptr, m uint32, wp, lp uintptr) uintptr, style uint32) {
	c := wndClassEx{Style: style, WndProc: syscall.NewCallback(proc), Instance: inst, Icon: trayIcon, IconSm: trayIcon,
		Cursor: call("LoadCursorW", 0, 32512), Background: 16, Class: w(name)}
	c.Size = uint32(unsafe.Sizeof(c))
	call("RegisterClassExW", ptr(&c))
}

func mainProc(h uintptr, m uint32, wp, lp uintptr) uintptr {
	switch m {
	case wmUI:
		for {
			select {
			case f := <-uiQueue:
				f()
				continue
			default:
			}
			return 0
		}
	case 0x002C: // WM_MEASUREITEM
		measureMenu(lp)
		return 1
	case 0x002B: // WM_DRAWITEM
		drawMenu(lp)
		return 1
	case 0x0113: // WM_TIMER
		if !needWelcome {
			pollMouse()
		}
		return 0
	case 0x0312: // WM_HOTKEY
		if needWelcome {
			openMain()
			return 0
		}
		var p point
		call("GetCursorPos", ptr(&p))
		capture(rect{p.X, p.Y, p.X, p.Y}, true)
		return 0
	case wmShow:
		openMain()
		return 0
	case wmTray:
		if lp&0xffff == 0x0205 || lp&0xffff == 0x0202 {
			trayMenu()
		}
		return 0
	}
	if m == 0x001A { // WM_SETTINGCHANGE: Windows itself may have gone dark or light
		if setWnd != 0 {
			relook(draft.Look)
		} else {
			relook(cfg.Look)
		}
	}
	if m == taskbarCreated && m != 0 {
		addTray()
	}
	return call("DefWindowProcW", h, uintptr(m), wp, lp)
}

// ---- noticing a highlight ----

var mouse struct {
	down     bool
	text     bool // the pointer was the text I-beam at some point of the press
	from     point
	lastUp   time.Time
	lastUpPt point
	fireAt   time.Time
	area     rect
	window   rect // of the program in use, when the button went down
	onPopup  bool
}

func cursorIsText() bool {
	ci := cursorInfo{}
	ci.Size = uint32(unsafe.Sizeof(ci))
	call("GetCursorInfo", ptr(&ci))
	return isIBeam(ci.Cursor)
}

var sizeNS, hand uintptr // the up-down arrow, also tall and thin, and the pointing hand

var beamCache = map[uintptr]bool{}

// isIBeam compares the pointer's shape, since some programs load their own copy of the text pointer.
func isIBeam(c uintptr) bool {
	if c == 0 || c == ibeam {
		return c != 0
	}
	if v, ok := beamCache[c]; ok {
		return v
	}
	hx, hy, bits := cursorShape(c)
	bx, by, want := cursorShape(ibeam)
	same := len(bits) > 0 && hx == bx && hy == by && bytes.Equal(bits, want) || c != sizeNS && beamShape(c)
	if len(beamCache) > 200 { // handles get reused
		beamCache = map[uintptr]bool{}
	}
	beamCache[c] = same
	return same
}

func cursorShape(c uintptr) (x, y uint32, bits []byte) {
	var ii struct {
		Icon        int32
		X, Y        uint32
		Mask, Color uintptr
	}
	if call("GetIconInfo", c, ptr(&ii)) == 0 {
		return
	}
	for _, b := range []uintptr{ii.Mask, ii.Color} {
		if b == 0 {
			continue
		}
		buf := make([]byte, 64<<10)
		n := call("GetBitmapBits", b, uintptr(len(buf)), ptr(&buf[0]))
		bits = append(bits, buf[:min(int(n), len(buf))]...)
		call("DeleteObject", b)
	}
	return ii.X, ii.Y, bits
}

func dist(a, b point) int32 {
	d := func(x int32) int32 {
		if x < 0 {
			return -x
		}
		return x
	}
	return max(d(a.X-b.X), d(a.Y-b.Y))
}

func pollMouse() {
	vk := uintptr(1)
	if call("GetSystemMetrics", 23) != 0 { // buttons swapped
		vk = 2
	}
	state := call("GetAsyncKeyState", vk)
	down := state&0x8000 != 0
	if !down && !mouse.down && state&1 != 0 { // a tap that began and ended between two looks
		mouseStep(true)
	}
	mouseStep(down)
}

func mouseStep(down bool) {
	var p point
	call("GetCursorPos", ptr(&p))
	now := time.Now()
	switch {
	case down && !mouse.down:
		if mouse.onPopup = popVisible && inPopup(p); mouse.onPopup { // the popup handles its own clicks
			mouse.down, mouse.text, mouse.lastUp = true, false, time.Time{}
			return
		}
		mouse.down, mouse.from, mouse.text, mouse.window = true, p, cursorIsText(), frontRect()
		mouse.fireAt = time.Time{}
		if popVisible {
			hidePopup()
		}
	case down && !mouse.onPopup:
		mouse.text = mouse.text || cursorIsText()
	case mouse.down && !down:
		mouse.down = false
		if mouse.onPopup {
			return
		}
		dbl := time.Duration(call("GetDoubleClickTime")) * time.Millisecond
		twice := now.Sub(mouse.lastUp) < dbl && dist(p, mouse.lastUpPt) < 6
		if diag && (twice || dist(p, mouse.from) > 6 || now.Sub(mouse.lastUp) < time.Second) {
			note("release in %s: text pointer %v, second click %v (gap %v, limit %v, moved %d), dragged %d, %s",
				frontApp(), mouse.text, twice, now.Sub(mouse.lastUp).Round(time.Millisecond), dbl, dist(p, mouse.lastUpPt), dist(p, mouse.from), pointerInfo())
		}
		mouse.lastUp, mouse.lastUpPt = now, p
		moved := dist(p, mouse.from) > 6 || twice
		if moved && (mouse.text || mayBeText(frontApp(), mouse.window, frontRect(), mouse.from, p, dpiAt(p))) {
			mouse.area = rect{min(p.X, mouse.from.X), min(p.Y, mouse.from.Y), max(p.X, mouse.from.X), max(p.Y, mouse.from.Y)}
			mouse.fireAt = now.Add(120 * time.Millisecond)
			if twice { // leave room for a third click, which highlights the paragraph
				mouse.fireAt = now.Add(300 * time.Millisecond)
			}
		}
	}
	if !mouse.fireAt.IsZero() && now.After(mouse.fireAt) {
		mouse.fireAt = time.Time{}
		if cfg.Auto && !paused {
			capture(mouse.area, false)
		}
	}
}

// In a terminal Ctrl+C can stop the running program, so those windows are left alone.
func unsafeWindow() bool {
	fg := call("GetForegroundWindow")
	if fg == 0 {
		return true
	}
	var pid uint32
	call("GetWindowThreadProcessId", fg, ptr(&pid))
	if pid == uint32(call("GetCurrentProcessId")) {
		return true
	}
	var b [128]uint16
	call("GetClassNameW", fg, ptr(&b[0]), 128)
	switch c := syscall.UTF16ToString(b[:]); c {
	case "ConsoleWindowClass", "CASCADIA_HOSTING_WINDOW_CLASS", "mintty", "PuTTY", "VirtualConsoleClass", "org.wezfurlong.wezterm", "Alacritty":
		return true
	}
	return false
}

var capturing bool

func capture(area rect, asked bool) {
	if capturing || unsafeWindow() {
		note("skipped: busy %v", capturing)
		return
	}
	capturing = true
	go func() {
		text := grabSelection()
		ui(func() {
			capturing = false
			note("copied %d characters, by shortcut %v, language %q", len([]rune(text)), asked, detect(text))
			handleText(strings.TrimSpace(text), area, asked)
		})
	}()
}

// ---- what to show ----

func handleText(text string, area rect, asked bool) {
	if text == "" {
		return
	}
	jobID++ // an older translation still running must not write over this one
	if jobCancel != nil {
		jobCancel()
		jobCancel = nil
	}
	popAnchor = area
	as := findMoney(text)
	popMoney = moneyLines(as)
	popMain, popNote, popCopied = "", "", false
	popRTL = isRTL(cfg.Target)

	src := sourceFor(text, cfg.Target)
	need := worthTranslating(text) && src != "" && src != cfg.Target && !(len(as) > 0 && onlyMoney(text, as))
	if !need {
		if len(popMoney) == 0 {
			if !asked {
				return
			}
			popNote = tr("ما فيه شيء يحتاج ترجمة", "Nothing to translate here")
		}
		remember("", cfg.Target, text, moneyText(popMoney))
		showPopup()
		return
	}
	mod := model()
	if utf8.RuneCountInString(text) > maxChars {
		text = string([]rune(text)[:maxChars])
		popNote = tr("النص طويل، ترجمت أول 2000 حرف", "Long text: only the first 2,000 characters are translated")
	}
	key := mod + cfg.Target + "\x00" + text
	if t, ok := cache[key]; ok {
		popMain = t
		remember(src, cfg.Target, text, t)
		showPopup()
		return
	}
	popMain = "…"
	showPopup()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	jobCancel = cancel
	id := jobID
	dst := langOf(cfg.Target)
	go func() {
		defer cancel()
		last := time.Time{}
		began, firstWord := time.Now(), time.Duration(0)
		ensureEngine() // in case it was closed
		out, err := translate(ctx, mod, langOf(src), dst, text, func(s string) {
			if firstWord == 0 {
				firstWord = time.Since(began)
			}
			if time.Since(last) < 60*time.Millisecond {
				return
			}
			last = time.Now()
			ui(func() {
				if id == jobID && popVisible {
					popMain = s
					showPopup()
				}
			})
		})
		report := ""
		if cpuOnly && err == nil {
			report = speedReport(mod, firstWord, time.Since(began))
		}
		ui(func() {
			if err == nil {
				if len(cache) > 300 {
					cache = map[string]string{}
				}
				cache[key] = out
			}
			if id != jobID || !popVisible {
				return
			}
			switch {
			case err == nil && len(as) == 0 && strings.EqualFold(strings.TrimSpace(out), strings.TrimSpace(text)) && !asked: // it was in the user's language already
				hidePopup()
				return
			case err == nil:
				popMain = out
				remember(src, dst.Code, text, out)
				if report != "" {
					popNote = report
				}
			case errors.Is(err, errNoModel):
				popMain, popNote = "", tr("الترجمة ما تحمّلت للحين، افتح الإعدادات", "The translation is not downloaded yet. Open Settings")
			case errors.Is(err, context.Canceled):
				return
			case errors.Is(err, context.DeadlineExceeded):
				popMain, popNote = "", tr("الترجمة أخذت وقت طويل، جرّب نص أقصر", "The translation took too long. Try a shorter text")
			default:
				popMain = ""
				popNote = tr("محرك الترجمة ما رد. افتح الإعدادات وشوف حالته", "No answer from the translation engine. Check its status in Settings")
			}
			showPopup()
		})
	}()
}

// ---- popup window ----

func dpiAt(p point) int32 {
	if has("GetDpiForMonitor") {
		var x, y uint32
		mon := call("MonitorFromPoint", p.pack(), 2)
		if call("GetDpiForMonitor", mon, 0, ptr(&x), ptr(&y)) == 0 && x > 0 {
			return int32(x)
		}
	}
	return 96
}

type popStyle struct {
	font     int32
	back, fg uint32
}

// drawCard lays the popup text out in width px and paints it when paint is set; it returns the size used.
func drawCard(dc uintptr, st popStyle, dpi, width int32, main string, money []moneyRow, note string, rtl, paint bool) (int32, int32) {
	pad := 12 * dpi / 96
	y, used := pad, int32(0)
	flags := uintptr(0x10 | 0x800 | 0x2000) // word break, no prefix, edit control
	if rtl {
		flags |= 0x20000 | 2
	}
	call("SetBkMode", dc, 1)
	put := func(s string, f uintptr, color uint32) {
		if s == "" {
			return
		}
		old := call("SelectObject", dc, f)
		u, _ := syscall.UTF16FromString(strings.ReplaceAll(s, "\x00", ""))
		if y > pad {
			y += 6 * dpi / 96
		}
		r := rect{0, 0, width, 0}
		call("DrawTextW", dc, ptr(&u[0]), uintptr(len(u)-1), ptr(&r), flags|0x400)
		if paint {
			call("SetTextColor", dc, uintptr(color))
			box := rect{pad, y, pad + width, y + r.B}
			call("DrawTextW", dc, ptr(&u[0]), uintptr(len(u)-1), ptr(&box), flags)
		}
		used = max(used, r.R-r.L)
		y += r.B
		call("SelectObject", dc, old)
		call("DeleteObject", f)
	}
	put(main, popupFont(main, st.font, dpi), st.fg)
	for _, m := range money {
		if y > pad {
			y += 6 * dpi / 96
		}
		mw, mh := drawMoney(dc, m, st, dpi, pad, y, width, rtl, paint)
		used = max(used, mw)
		y += mh
	}
	put(note, popupFont(note, max(9, st.font-3), dpi), mix(st.fg, st.back))
	return used + 2*pad + 2, y + pad
}

func lum(c uint32) int { return int(c&255)*3 + int(c>>8&255)*6 + int(c>>16&255) }

// green on dark backgrounds, darker green on light ones
func moneyColor(st popStyle) uint32 {
	if lum(st.back) > 1200 {
		return 0x2F6B12
	}
	return colorMoney
}
func mix(a, b uint32) uint32 {
	var o uint32
	for s := 0; s < 24; s += 8 {
		o |= ((a>>s&255)*7 + (b>>s&255)*3) / 10 << s
	}
	return o
}

var popFont int32
var popFrame bool // the popup draws its own thin border

func showPopup() {
	p := point{popAnchor.L, popAnchor.T}
	dpi := dpiAt(p)
	mi := monitorInfo{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	call("GetMonitorInfoW", call("MonitorFromPoint", p.pack(), 2), ptr(&mi))
	wa := mi.Work
	width := 420 * dpi / 96
	if utf8.RuneCountInString(popMain) > 400 {
		width = 680 * dpi / 96
	}
	width = min(width, wa.R-wa.L-40)
	popFont = int32(cfg.FontSize)
	dc := call("GetDC", popWnd)
	var cw, ch int32
	for ; ; popFont-- { // a long text in a large font is shrunk until it fits the screen
		cw, ch = drawCard(dc, popStyle{popFont, cfg.Back, cfg.Text}, dpi, width, popMain, popMoney, popNote, popRTL, false)
		if ch <= wa.B-wa.T-20-40*dpi/96 || popFont <= 9 {
			break
		}
	}
	popBtn = rect{}
	if copyText() != "" {
		bw, bh := buttonSize(dc, dpi)
		pad := 12 * dpi / 96
		cw = max(cw, bw+2*pad)
		ch += bh
		popBtn = rect{cw - pad - bw, ch - bh - pad*2/3, cw - pad, ch - pad*2/3}
		if popRTL { // at the end of the reading direction
			popBtn.L, popBtn.R = pad, pad+bw
		}
	}
	call("ReleaseDC", popWnd, dc)
	ch = min(ch, wa.B-wa.T-20)

	gap := 14 * dpi / 96
	x := (popAnchor.L+popAnchor.R)/2 - cw/2
	y := popAnchor.T - gap - ch
	if y < wa.T { // no room above: go below
		y = popAnchor.B + gap*2
	}
	x = max(wa.L+4, min(x, wa.R-cw-4))
	y = max(wa.T+4, min(y, wa.B-ch-4))
	call("SetWindowPos", popWnd, ^uintptr(0), uintptr(x), uintptr(y), uintptr(cw), uintptr(ch), 0x0050) // no activate, show
	call("InvalidateRect", popWnd, 0, 0)
	if !popVisible {
		note("popup shown")
	}
	popVisible = true
}

func hidePopup() {
	note("popup hidden")
	popVisible = false
	jobID++
	if jobCancel != nil {
		jobCancel()
		jobCancel = nil
	}
	call("ShowWindow", popWnd, 0)
}

func popProc(h uintptr, m uint32, wp, lp uintptr) uintptr {
	switch m {
	case 0x000F: // WM_PAINT
		var ps paintStruct
		dc := call("BeginPaint", h, ptr(&ps))
		var r rect
		call("GetClientRect", h, ptr(&r))
		c := newCanvas(dc, r.R, r.B)
		mem := c.dc
		back, ink := popColours(cfg)
		edge := blend(back, ink, 0.28)
		if popFrame {
			fill(mem, r, edge)
			fill(mem, rect{1, 1, r.R - 1, r.B - 1}, back)
		} else { // Windows 11 draws it, along the round corners
			call("DwmSetWindowAttribute", h, 34, ptr(&edge), 4)
			fill(mem, r, back)
		}
		dpi := dpiAt(point{popAnchor.L, popAnchor.T})
		stripe := rect{0, 0, 3 * dpi / 96, r.B} // a thin green edge on the side reading starts from
		if popRTL {
			stripe.L, stripe.R = r.R-stripe.R, r.R
		}
		fill(mem, stripe, colAccent)
		drawCard(mem, popStyle{popFont, back, ink}, dpi, r.R-2*(12*dpi/96), popMain, popMoney, popNote, popRTL, true)
		if popBtn.R > 0 {
			drawCopyButton(mem, dpi)
		}
		c.show(dc, 0, 0)
		call("EndPaint", h, ptr(&ps))
		return 0
	case 0x0014:
		return 1
	case 0x0021: // WM_MOUSEACTIVATE
		return 3
	case 0x0202: // WM_LBUTTONUP
		if overButton(point{int32(int16(lp)), int32(int16(lp >> 16))}) {
			copyResult()
		} else {
			hidePopup()
		}
		return 0
	case 0x0020: // WM_SETCURSOR
		var p point
		call("GetCursorPos", ptr(&p))
		call("ScreenToClient", h, ptr(&p))
		if overButton(p) {
			call("SetCursor", hand)
			return 1
		}
	}
	return call("DefWindowProcW", h, uintptr(m), wp, lp)
}

// ---- tray ----

func trayData() *notifyIcon {
	n := &notifyIcon{Hwnd: mainWnd, ID: 1, Flags: 7, Callback: wmTray, Icon: appIcon(int32(call("GetSystemMetrics", 49)))}
	n.Size = uint32(unsafe.Sizeof(*n))
	tip, _ := syscall.UTF16FromString(name() + " - " + langOf(cfg.Target).Native + ", " + cfg.Currency)
	if updateTo != "" {
		tip, _ = syscall.UTF16FromString(name() + " - " + strings.TrimLeft(tr(": فيه نسخة جديدة", ": a new version is ready"), " :："))
	}
	copy(n.Tip[:127], tip)
	return n
}
func addTray()    { call("Shell_NotifyIconW", 0, ptr(trayData())) }
func updateTray() { call("Shell_NotifyIconW", 1, ptr(trayData())) }
func delTray()    { call("Shell_NotifyIconW", 2, ptr(trayData())) }

func trayMenu() {
	menu := call("CreatePopupMenu")
	curs := call("CreatePopupMenu")
	menuRows = nil
	tick := func(on bool) uintptr {
		if on {
			return menuChecked
		}
		return 0
	}
	for i, l := range langs {
		addMenu(menu, tick(l.Code == cfg.Target), uintptr(cmdLang+i), l.Native, langFlag[l.Code])
	}
	for i, c := range currencies {
		addMenu(curs, tick(c.Code == cfg.Currency), uintptr(cmdCur+i), tr(c.Ar, c.En), curFlag(c.Code))
	}
	addMenu(menu, menuLine, 0, "", "")
	if updateTo != "" {
		addMenu(menu, 0, cmdUpdate, tr("فيه نسخة جديدة ", "Get the new version ")+updateTo, "")
	}
	addMenu(menu, menuSub, curs, tr("العملة", "Currency"), "")
	addMenu(menu, 0, cmdSet, tr("الإعدادات", "Settings"), "")
	addMenu(menu, 0, cmdHistory, tr("السجل", "History"), "")
	addMenu(menu, tick(paused), cmdPause, tr("إيقاف مؤقت", "Pause"), "")
	if storeBuild { // the Store asks for a way to report what the model writes
		addMenu(menu, 0, cmdReport, tr("الإبلاغ عن ترجمة غير لائقة", "Report an inappropriate translation"), "")
	}
	addMenu(menu, 0, cmdExit, tr("خروج", "Exit"), "")
	var p point
	call("GetCursorPos", ptr(&p))
	c := showMenu(menu, p)
	switch {
	case c == cmdUpdate:
		openUpdate()
	case c == cmdSet:
		openMain()
	case c == cmdHistory:
		if needWelcome {
			openMain()
		} else {
			showPage(pageHistory)
		}
	case c == cmdReport:
		openURL("https://github.com/" + updateRepo + "/issues/new")
	case c == cmdPause:
		if paused = !paused; paused { // paused means out of the way: give the memory back too
			rest()
		} else {
			wake()
		}
	case c == cmdExit:
		call("PostQuitMessage", 0)
	case c >= cmdCur && c < cmdCur+len(currencies):
		cfg.Currency = currencies[c-cmdCur].Code
		quickSave()
	case c >= cmdLang && c < cmdLang+len(langs):
		cfg.Target = langs[c-cmdLang].Code
		quickSave()
	}
}

func quickSave() {
	saveConfig(cfg)
	updateTray()
	if setWnd != 0 { // rebuild so an open settings window does not show old choices
		call("DestroyWindow", setWnd)
		showSettings()
	}
}

// wake loads the model in use quietly, ahead of the next translation. rest lets go of it.
func wake() {
	m := model()
	if paused || needWelcome || !roomFor(m) {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		if ensureEngine() {
			loadModel(ctx, m, stayAwake(m))
		}
	}()
}

func rest() {
	m := model()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if up, has := engineState(m); up && has {
			loadModel(ctx, m, "0")
		}
	}()
}

// ---- system ----

func localDir() string {
	d := os.Getenv("LOCALAPPDATA")
	if d == "" {
		return dataDir()
	}
	return filepath.Join(d, "WeshYani") // shared by the test build
}
func engineDir() string {
	if storeBuild { // beside the app, inside the package
		if exe, err := os.Executable(); err == nil {
			return filepath.Join(filepath.Dir(exe), "engine")
		}
	}
	return filepath.Join(localDir(), "engine")
}

func engineInstalled() bool {
	_, err := os.Stat(filepath.Join(engineDir(), "ollama.exe"))
	return err == nil
}

var (
	engineMu   sync.Mutex
	engineProc *exec.Cmd
)

// startEngine runs the engine hidden, reachable from this PC only, and tied to this app's life.
func startEngine() error {
	engineMu.Lock()
	defer engineMu.Unlock()
	if engineProc != nil {
		return nil
	}
	c := exec.Command(filepath.Join(engineDir(), "ollama.exe"), "serve")
	c.Env = append(os.Environ(), "OLLAMA_HOST="+enginePort, "OLLAMA_MODELS="+filepath.Join(localDir(), "models"),
		"OLLAMA_NO_CLOUD=1", "OLLAMA_NUM_PARALLEL=1", "OLLAMA_MAX_LOADED_MODELS=1")
	if cpuOnly {
		c.Env = append(c.Env, "OLLAMA_VULKAN=0", "OLLAMA_IGPU_ENABLE=0", "GGML_VK_VISIBLE_DEVICES=-1", "CUDA_VISIBLE_DEVICES=-1", "HIP_VISIBLE_DEVICES=-1", "ROCR_VISIBLE_DEVICES=-1")
	}
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	if err := c.Start(); err != nil {
		return err
	}
	engineProc = c
	if h, err := syscall.OpenProcess(0x0101, false, uint32(c.Process.Pid)); err == nil { // set quota, terminate
		call("AssignProcessToJobObject", engineJob, uintptr(h))
		syscall.CloseHandle(h)
	}
	go func() {
		c.Wait()
		engineMu.Lock()
		engineProc = nil
		engineMu.Unlock()
	}()
	return nil
}

// ensureEngine starts the engine when needed and waits until it answers.
func ensureEngine() bool {
	m := modelSmall
	if up, _ := engineState(m); up {
		return true
	}
	if !engineInstalled() || startEngine() != nil {
		return false
	}
	for i := 0; i < 60; i++ {
		time.Sleep(500 * time.Millisecond)
		if up, _ := engineState(m); up {
			return true
		}
	}
	return false
}

var engineJob uintptr

// Windows closes everything in this job when the app ends, even after a crash.
func makeJob() {
	engineJob = call("CreateJobObjectW", 0, 0)
	var info [144]byte // JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	*(*uint32)(unsafe.Pointer(&info[16])) = 0x2000
	call("SetInformationJobObject", engineJob, 9, ptr(&info[0]), 144)
}

// detectGPU reads the graphics card memory size that the driver writes to the registry.
func detectGPU() (best uint64, gpu string) {
	for i := 0; i < 12; i++ {
		var k syscall.Handle
		path, _ := syscall.UTF16PtrFromString(fmt.Sprintf(`SYSTEM\CurrentControlSet\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}\%04d`, i))
		if syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, path, 0, syscall.KEY_READ, &k) != nil {
			continue
		}
		var v uint64
		var typ uint32
		n := uint32(8)
		name, _ := syscall.UTF16PtrFromString("HardwareInformation.qwMemorySize")
		if syscall.RegQueryValueEx(k, name, nil, &typ, (*byte)(unsafe.Pointer(&v)), &n) == nil && v > best {
			best = v
			var b [128]uint16
			m := uint32(len(b)*2 - 2)
			desc, _ := syscall.UTF16PtrFromString("DriverDesc")
			if syscall.RegQueryValueEx(k, desc, nil, &typ, (*byte)(unsafe.Pointer(&b[0])), &m) == nil {
				gpu = syscall.UTF16ToString(b[:])
			}
		}
		syscall.RegCloseKey(k)
	}
	return
}

func setStartup(on bool) {
	const hkcu = 0x80000001
	key := `Software\Microsoft\Windows\CurrentVersion\Run`
	if !on {
		call("RegDeleteKeyValueW", hkcu, w(key), w(appName))
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	u, _ := syscall.UTF16FromString(`"` + exe + `"`)
	call("RegSetKeyValueW", hkcu, w(key), w(appName), 1, ptr(&u[0]), uintptr(len(u)*2))
}

func detectRAM() uint64 {
	var m struct {
		Size, Load uint32
		Total      uint64
		_          [6]uint64
	}
	m.Size = uint32(unsafe.Sizeof(m))
	call("GlobalMemoryStatusEx", ptr(&m))
	return m.Total
}

func openUpdate() { openURL("https://github.com/" + updateRepo + "/releases/latest") }

func openURL(u string) { call("ShellExecuteW", 0, w("open"), w(u), 0, 0, 1) }

// storePage opens Wesh Yani's own page in the Microsoft Store app.
const storePage = "ms-windows-store://pdp/?ProductId=9N11T10T5PDJ"

// checkUpdate is the "check for updates" button.
func checkUpdate() {
	if storeBuild {
		openURL(storePage) // it shows "Update" when there is one
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		v, err := newVersion(ctx, updateRepo, version)
		ui(func() {
			mine := tr("نسختك الحالية: ", "Your version: ") + version + "\n\n"
			switch {
			case v != "":
				updateTo = v
				updateTray()
				if msgBox(setWnd, mine+tr("فيه نسخة جديدة ", "There is a new version ")+v+tr("\nتبي تحمّلها الحين؟", "\nDownload it now?"), name(), 0x44) == 6 {
					openUpdate()
				}
			case errors.Is(err, errNoRepo):
				msgBox(setWnd, mine+tr("صفحة التحديثات ما انفتحت للحين.", "The update page is not open yet."), name(), 0x40)
			case err != nil:
				msgBox(setWnd, mine+tr("ما قدرت أفحص. تأكد من النت وجرّب مرة ثانية.", "Could not check. Check your connection and try again."), name(), 0x30)
			default:
				msgBox(setWnd, mine+tr("عندك آخر نسخة.", "You have the latest version."), name(), 0x40)
			}
		})
	}()
}

// ---- the processor-only test build ----

func pickText(ar, en string) string {
	if l := uiLang(); l == "ar" || l == "" && sysLang() == "ar" {
		return ar
	}
	return en
}

// speedReport says how long a translation took and, from the engine itself, what it ran on.
func speedReport(model string, first, all time.Duration) string {
	where := pickText("ما قدرت أتأكد وين اشتغلت", "could not confirm what it ran on")
	if share := gpuShare(model); share >= 0 {
		where = pickText("المعالج فقط", "processor only")
		if share > 0 {
			where = pickText("تنبيه: استخدم كرت الشاشة", "warning: used the graphics card")
		}
	}
	return fmt.Sprintf(pickText("أول كلمة %.1f ث، كامل %.1f ث، %s", "first word %.1f s, all %.1f s, %s"), first.Seconds(), all.Seconds(), where)
}
