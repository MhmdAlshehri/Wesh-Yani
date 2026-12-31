package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

// The window with the notices and licences, opened from the About page. Its addresses can be clicked.

const (
	idClose    = 2 // Esc
	idLicences = 9
	idLink     = 20 // and up, one for each address
)

type link struct{ label, show, url string }

var (
	aboutWnd   uintptr
	aboutFonts []uintptr
	aboutCard  rect
	aboutLinks []link
)

func contacts() (out []link) {
	if updateRepo != "" {
		out = append(out, link{"GitHub: ", "github.com/" + updateRepo, "https://github.com/" + updateRepo})
		out = append(out, link{"GitHub Issues: ", "github.com/" + updateRepo + "/issues", "https://github.com/" + updateRepo + "/issues"})
	}
	if twitter != "" {
		out = append(out, link{"X: ", twitter, "https://" + twitter})
	}
	return
}

func credits() []link {
	return []link{
		{"Translation model: TranslateGemma by Google. Gemma is provided under and subject to the Gemma Terms of Use found at", "ai.google.dev/gemma/terms", "https://ai.google.dev/gemma/terms"},
		{"Engine: Ollama and llama.cpp (MIT licence). Built with Go (BSD licence). Flags: flag-icons (MIT licence). Riyal sign: Saudi Riyal Font by Emran Alhaddad (OFL). Arabic font: based on IBM Plex Sans Arabic by IBM (OFL). Exchange rates:", "exchangerate-api.com", "https://www.exchangerate-api.com"},
	}
}

func showAbout(parent uintptr) {
	if aboutWnd != 0 {
		call("SetForegroundWindow", aboutWnd)
		return
	}
	d := func(v int32) int32 { return v * setDPI / 96 }
	const W = 560
	style, ex := uintptr(0x00C80000), uintptr(0x00010000)
	if rtlUI() {
		ex |= 0x00400000
	}
	aboutWnd = call("CreateWindowExW", ex, w("WeshYaniAbout"), w(name()+" "+version), style, 0, 0, 100, 100, parent, 0, inst, 0)
	frameLook(aboutWnd)
	f, fb, fs := font(10, setDPI, false), font(13, setDPI, true), font(9, setDPI, false)
	aboutFonts, aboutLinks = []uintptr{f, fb, fs}, nil
	dc := call("GetDC", aboutWnd)
	add := func(id int, class, text string, style uint32, x, y, wd, h int32, f uintptr) {
		c := call("CreateWindowExW", 0, w(class), w(text), uintptr(style|0x50000000), uintptr(x), uintptr(y), uintptr(wd), uintptr(h), aboutWnd, uintptr(id), inst, 0)
		call("SendMessageW", c, 0x30, f, 1)
	}
	x, inner, y := d(38), d(W-76), d(86)
	put := func(s string, f uintptr, gap int32, latin bool) {
		st := uint32(0x80) // no prefix
		if rtlUI() && latin {
			st |= 2 // in a mirrored window this is the left side
		} else if rtlUI() {
			s = rtlText(s)
		}
		u, _ := syscall.UTF16FromString(s)
		old := call("SelectObject", dc, f)
		r := rect{0, 0, inner, 0}
		call("DrawTextW", dc, ptr(&u[0]), uintptr(len(u)-1), ptr(&r), 0x0C10)
		call("SelectObject", dc, old)
		add(0, "STATIC", s, st, x, y, inner, r.B, f)
		y += r.B + gap
	}
	address := func(l link, f uintptr, gap int32) { // a button drawn as a link, so Tab and Enter work too
		tw, th := textWidth(dc, l.label+l.show, f, 0)
		tw += d(6)
		left := x
		if rtlUI() {
			left = x + inner - tw // these lines are Latin: keep them at the left
		}
		add(idLink+len(aboutLinks), "BUTTON", l.label+l.show, 0x0001000B, left, y, tw, th+d(2), f)
		aboutLinks = append(aboutLinks, l)
		y += th + d(2) + gap
	}
	put(title(), fb, d(4), false)
	put(version+"   \u00a9 2026 "+owner, f, d(6), true)
	for _, l := range contacts() {
		address(l, f, d(3))
	}
	y += d(9)
	put(tr("كل الترجمة تصير على جهازك، والنص ما يطلع منه.", "All translation happens on this PC. Your text never leaves it."), f, d(10), false)
	for _, s := range termsText() {
		put(s, f, d(5), false)
	}
	y += d(8)
	for _, l := range credits() {
		put(l.label, fs, 0, true)
		address(link{"", l.show, l.url}, fs, d(8))
	}
	aboutCard = rect{d(20), d(72), d(W - 20), y + d(4)}
	y = aboutCard.B + d(12)
	add(idLicences, "BUTTON", licencesAsk(), 0x0001000B, d(20), y, d(330), d(34), f)
	add(idClose, "BUTTON", tr("رجوع", "Back"), 0x0001000B, d(W-20-140), y, d(140), d(34), f)
	call("ReleaseDC", aboutWnd, dc)

	r := rect{0, 0, d(W), y + d(48)}
	call("AdjustWindowRectEx", ptr(&r), style, 0, ex)
	var pr rect
	if parent == 0 || call("GetWindowRect", parent, ptr(&pr)) == 0 { // opened with no Settings window behind it
		var cp point
		call("GetCursorPos", ptr(&cp))
		m0 := monitorInfo{}
		m0.Size = uint32(unsafe.Sizeof(m0))
		call("GetMonitorInfoW", call("MonitorFromPoint", cp.pack(), 2), ptr(&m0))
		pr = m0.Work
	}
	mi := monitorInfo{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	call("GetMonitorInfoW", call("MonitorFromPoint", point{(pr.L + pr.R) / 2, (pr.T + pr.B) / 2}.pack(), 2), ptr(&mi))
	ww, hh := r.R-r.L, r.B-r.T
	px := (pr.L + pr.R - ww) / 2
	py := max(mi.Work.T, min((pr.T+pr.B-hh)/2, mi.Work.B-hh))
	call("SetWindowPos", aboutWnd, 0, uintptr(px), uintptr(py), uintptr(ww), uintptr(hh), 0x4)
	call("ShowWindow", aboutWnd, 5)
	call("SetForegroundWindow", aboutWnd)
}

func licencesAsk() string {
	return strings.TrimSpace(tr("\n\nتبي تشوف نصوص التراخيص كاملة؟", "\n\nShow the full licence texts?"))
}

// buildAbout fills the About page of Settings.
func buildAbout() {
	card(108, 190)
	image(cardL, 122, 54, 54, func(dc uintptr, at rect) {
		call("DrawIconEx", dc, uintptr(at.L), uintptr(at.T), appIcon(at.R-at.L), uintptr(at.R-at.L), uintptr(at.B-at.T), 0, 0, 3)
	})
	x := pressEnd(idUpdate, tr("فحص التحديثات", "Check for updates"), cardR, 134, 30, 100)
	words(0, name()+" "+version, 3, &colInk, &colCard, cardL+68, 124, x-8-cardL-68, 26)
	words(0, tr("برنامج مجاني من محمد سعيد الشهري", "A free app by Mohammad Saeed Alshehri"), 2, &colSoft, &colCard, cardL+68, 152, x-8-cardL-68, 34)

	card(202, 350)
	words(0, tr("رأيك يهمنا", "Your opinion matters to us"), 1, &colInk, &colCard, cardL, 210, cardR-cardL, 20)
	words(0, tr("اكتب لنا المزايا اللي تتمناها والمشاكل اللي واجهتك", "Tell us which features you would like and which problems you ran into"), 2, &colSoft, &colCard, cardL, 230, cardR-cardL, 34)
	link := func(id int, label, show string, y int32) {
		words(0, label, 0, &colInk, &colCard, cardL, y, 160, 22)
		wd := wide(show, 0) + 2
		press(id, show, cardR-wd, y-1, wd, 22)
	}
	rule(268)
	link(idTwitter, "X", "@"+twitter[strings.LastIndex(twitter, "/")+1:], 278)
	rule(309)
	link(idGitHub, "GitHub", "github.com/"+updateRepo, 319)

	card(362, 446)
	words(0, tr("الخصوصية", "Privacy"), 0, &colInk, &colCard, cardL, 373, 130, 22)
	wordsMid(tr("كل الترجمة تصير على جهازك، والنص ما يطلع منه.", "All translation happens on this PC. Your text never leaves it."), 2, &colSoft, &colCard, cardL+140, 367, cardR-cardL-140, 34)
	rule(404)
	x = pressEnd(idLicence, tr("عرض", "Show"), cardR, 410, 30, 70)
	words(0, tr("التراخيص", "Licences"), 0, &colInk, &colCard, cardL, 415, x-8-cardL, 22)
	words(0, tr("الترجمة آلية وممكن تغلط.", "Translations are automatic and can be wrong."), 2, &colSoft, &colPage, pageL, 456, pageR-pageL, 34)
}

func showLicences() {
	if storeBuild { // Notepad cannot see the private folder of a packaged app
		openURL("https://github.com/" + updateRepo + "/blob/main/LICENSES.txt")
		return
	}
	p := filepath.Join(dataDir(), "LICENSES.txt")
	if os.WriteFile(p, licences, 0o644) == nil {
		openURL(p)
	}
}

func aboutProc(h uintptr, m uint32, wp, lp uintptr) uintptr {
	d := func(v int32) int32 { return v * setDPI / 96 }
	switch m {
	case 0x0111:
		if wp>>16&0xffff != 0 {
			return 0
		}
		switch id := int(wp & 0xffff); {
		case id == 1: // Enter
			clickFocused(h)
		case id == idClose:
			call("DestroyWindow", h)
		case id == idLicences:
			showLicences()
		case id >= idLink && id < idLink+len(aboutLinks):
			openURL(aboutLinks[id-idLink].url)
		}
		return 0
	case 0x0020: // WM_SETCURSOR: the hand over an address
		for i := range aboutLinks {
			if call("GetDlgItem", h, uintptr(idLink+i)) == wp {
				call("SetCursor", hand)
				return 1
			}
		}
	case 0x0014:
		var r rect
		call("GetClientRect", h, ptr(&r))
		defer unmirror(wp)()
		pageFill(h, wp, r)
		paintHeader(wp, r)
		roundBox(wp, aboutCard, d(14), colCard, colEdge)
		return 1
	case 0x0138, 0x0135:
		call("SetTextColor", wp, uintptr(colInk))
		call("SetBkColor", wp, uintptr(colCard))
		return brushFor(colCard)
	case 0x002B:
		di := readDrawItem(lp)
		if di.ID == idLicences || di.ID == idClose {
			label := tr("رجوع", "Back")
			if di.ID == idLicences {
				label = licencesAsk()
			}
			flatButton(&di, label, aboutFonts[0], colPage)
			return 1
		}
		i := int(di.ID) - idLink
		if i < 0 || i >= len(aboutLinks) {
			return 1
		}
		defer unmirror(di.Dc)()
		fill(di.Dc, di.R, colCard)
		l, f := aboutLinks[i], aboutFonts[0]
		if l.label == "" {
			f = aboutFonts[2]
		}
		r := di.R
		if l.label != "" {
			textIn(di.Dc, l.label, r, f, colInk, 0)
			lw, _ := textWidth(di.Dc, l.label, f, 0)
			r.L += lw
		}
		textIn(di.Dc, l.show, r, f, colLink, 0)
		tw, th := textWidth(di.Dc, l.show, f, 0)
		line := (r.T+r.B+th)/2 - d(2)
		if di.State&0x10 != 0 { // reached with Tab: a thicker line
			line--
			fill(di.Dc, rect{r.L, line + 1, r.L + tw, line + 2}, colLink)
		}
		fill(di.Dc, rect{r.L, line, r.L + tw, line + 1}, colLink)
		return 1
	case 0x0002:
		aboutWnd = 0
		for _, f := range aboutFonts {
			call("DeleteObject", f)
		}
		return 0
	}
	return call("DefWindowProcW", h, uintptr(m), wp, lp)
}
