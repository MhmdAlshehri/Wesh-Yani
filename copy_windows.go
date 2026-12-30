package main

import (
	"strings"
	"syscall"
	"unsafe"
)

// The copy button in the corner of the popup.

var (
	popBtn    rect // in the popup's own coordinates; empty when there is nothing to copy
	popCopied bool
)

// copyText is what the button copies: the translation, or the converted amounts when there is only money.
func copyText() string {
	if popMain != "" {
		if popMain == "…" {
			return ""
		}
		return popMain
	}
	var out []string
	for _, m := range popMoney {
		if m.text == "" {
			out = append(out, m.v2)
		}
	}
	return strings.Join(out, "\r\n")
}

func buttonLabel() string {
	if popCopied {
		return "✓ " + tr("انتسخ", "Copied")
	}
	return tr("نسخ", "Copy")
}

func buttonFont(dpi int32) uintptr { return font(max(9, min(popFont-3, 14)), dpi, true) }

// buttonSize fits both labels, so the button does not jump after a click.
func buttonSize(dc uintptr, dpi int32) (int32, int32) {
	f := buttonFont(dpi)
	defer call("DeleteObject", f)
	a, h := textWidth(dc, tr("نسخ", "Copy"), f, 0)
	b, _ := textWidth(dc, "✓ "+tr("انتسخ", "Copied"), f, 0)
	return max(a, b) + 22*dpi/96, h + 8*dpi/96
}

func drawCopyButton(dc uintptr, dpi int32) {
	edge := mix(cfg.Text, cfg.Back)
	ink := cfg.Text
	if popCopied {
		edge = moneyColor(popStyle{0, cfg.Back, cfg.Text})
		ink = edge
	}
	f := buttonFont(dpi)
	defer call("DeleteObject", f)
	roundBox(dc, popBtn, 8*dpi/96, cfg.Back, edge)
	fl := uintptr(1)
	if popRTL {
		fl |= 0x20000
	}
	textIn(dc, buttonLabel(), popBtn, f, ink, fl)
}

func overButton(p point) bool {
	return popBtn.R > 0 && p.X >= popBtn.L && p.X < popBtn.R && p.Y >= popBtn.T && p.Y < popBtn.B
}

func inPopup(p point) bool {
	var r rect
	call("GetWindowRect", popWnd, ptr(&r))
	return p.X >= r.L && p.X < r.R && p.Y >= r.T && p.Y < r.B
}

func copyResult() {
	u, err := syscall.UTF16FromString(strings.NewReplacer("\x00", "", "\r\n", "\r\n", "\n", "\r\n").Replace(copyText()))
	if err != nil || len(u) < 2 || !openClip() {
		return
	}
	call("EmptyClipboard")
	putClip(13, unsafe.Slice((*byte)(unsafe.Pointer(&u[0])), len(u)*2))
	call("CloseClipboard")
	popCopied = true
	call("InvalidateRect", popWnd, 0, 0)
}
