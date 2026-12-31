package main

import (
	_ "embed"
	"syscall"
	"time"
)

// The Saudi riyal sign (U+20C1) is too new for many Windows fonts, so the app brings its own.
//
//go:embed riyal.ttf
var riyalFont []byte

const riyalFace = "saudi_riyal"

func loadRiyalFont() {
	var n uint32
	call("AddFontMemResourceEx", ptr(&riyalFont[0]), uintptr(len(riyalFont)), 0, ptr(&n))
}

// moneyRow is one conversion: 5,000 yen = 125 riyals. text replaces it when there is nothing to convert.
type moneyRow struct {
	v1, v2     string
	cur1, cur2 string
	note, text string
}

func convertRow(v float64, from, to string) moneyRow {
	r, at, ok := convert(v, from, to)
	if !ok {
		return moneyRow{text: tr("أسعار العملات ما تحمّلت، تحتاج نت أول مرة", "No exchange rates yet: go online once")}
	}
	m := moneyRow{v1: formatNum(v), cur1: from, v2: formatNum(r), cur2: to}
	if time.Since(at) > 48*time.Hour {
		m.note = "(" + tr("سعر ", "rate of ") + at.Format("2006-01-02") + ")"
	}
	return m
}

func moneyLines(as []Amount) (out []moneyRow) {
	seen := map[moneyRow]bool{}
	line := func(v float64, from string) {
		if from == cfg.Currency {
			return
		}
		if m := convertRow(v, from, cfg.Currency); !seen[m] {
			seen[m] = true
			out = append(out, m)
		}
	}
	for _, a := range as {
		if len(out) >= 4 {
			break
		}
		line(a.Value, a.Code)
		if a.Ambiguous { // ¥ or dirham alone: show both
			line(a.Value, map[string]string{"JPY": "CNY", "AED": "MAD"}[a.Code])
		}
	}
	return
}

// signFont is the font for a currency's sign: the app's own for the riyal, the normal one for the rest.
func signFont(code string, pt, dpi int32) uintptr {
	if code != "SAR" {
		return font(pt, dpi, true)
	}
	// its drawing is lower than the digits of the main font, so it is set a little larger
	return forget(call("CreateFontW", uintptr(-pt*dpi*122/100/72), 0, 0, 0, 700, 0, 0, 0, 1, 0, 0, 5, 0, w(riyalFace)))
}

// drawMoney lays out one conversion from the side reading starts. Each amount keeps its sign on the left
// with a space, in every language, as the Saudi Central Bank asks for the riyal sign.
func drawMoney(dc uintptr, m moneyRow, st popStyle, dpi, x, y, width int32, rtl, paint bool) (used, height int32) {
	type piece struct {
		s     string
		f     uintptr
		fl    uintptr
		w, h  int32
		glued int32 // space after this piece
	}
	color := uintptr(moneyColor(st))
	for pt := st.font; ; pt-- {
		normal := font(pt, dpi, true)
		fonts := []uintptr{normal}
		gap := pt * dpi / 72 * 3 / 10
		dir := uintptr(0)
		if rtl {
			dir = 0x20000
		}
		mk := func(s string, f, fl uintptr) piece {
			w, h := textWidth(dc, s, f, fl)
			return piece{s, f, fl, w, h, gap}
		}
		side := func(v, code string) (ps []piece) {
			num := mk(v, normal, 0)
			if sign := curSign(code); sign != "" {
				sf := signFont(code, pt, dpi)
				fonts = append(fonts, sf)
				sg := mk(sign, sf, 0)
				if rtl { // pieces run right to left, so the number comes first and the sign lands on its left
					ps = append(ps, num, sg)
				} else {
					ps = append(ps, sg, num)
				}
			} else {
				ps = append(ps, num)
			}
			return append(ps, mk(curName(code), normal, dir))
		}
		var a, b []piece
		if m.text != "" {
			a = []piece{mk(m.text, normal, dir)}
		} else {
			a = append(side(m.v1, m.cur1), mk("=", normal, 0))
			b = side(m.v2, m.cur2)
			if m.note != "" {
				b = append(b, mk(m.note, normal, dir))
			}
		}
		size := func(ps []piece) (w, h int32) {
			for i, p := range ps {
				w = w + p.w
				if p.f == normal {
					h = max(h, p.h)
				}
				if i > 0 {
					w += gap
				}
			}
			return
		}
		wa, h := size(a)
		wb, _ := size(b)
		rows := [][]piece{append(append([]piece{}, a...), b...)}
		if used = wa + gap + wb; len(b) == 0 {
			used = wa
		} else if used > width { // two lines, broken after the equals sign
			rows, used = [][]piece{a, b}, max(wa, wb)
		}
		if used > width && pt > 8 { // still too wide: smaller letters
			for _, f := range fonts {
				call("DeleteObject", f)
			}
			continue
		}
		height = h * int32(len(rows))
		if paint {
			call("SetTextColor", dc, color)
			call("SetBkMode", dc, 1)
			for i, ps := range rows {
				at, top := x, y+int32(i)*h
				if rtl {
					at = x + width
				}
				for _, p := range ps {
					left := at
					if rtl {
						left = at - p.w
					}
					u, _ := syscall.UTF16FromString(p.s)
					old := call("SelectObject", dc, p.f)
					r := rect{left, top, left + p.w, top + h}
					call("DrawTextW", dc, ptr(&u[0]), uintptr(len(u)-1), ptr(&r), p.fl|0x924) // one line, centred, no prefix, no clip
					call("SelectObject", dc, old)
					if rtl {
						at -= p.w + p.glued
					} else {
						at += p.w + p.glued
					}
				}
			}
		}
		for _, f := range fonts {
			call("DeleteObject", f)
		}
		return used, height
	}
}
