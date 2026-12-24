package main

import (
	"syscall"
	"time"
	"unsafe"
)

type clipItem struct {
	format uint32
	data   []byte
}

func openClip() bool {
	for i := 0; i < 20; i++ {
		if call("OpenClipboard", mainWnd) != 0 {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false
}

// handles that are not plain memory; Windows rebuilds CF_BITMAP from CF_DIB itself
func plainMemory(f uint32) bool {
	switch f {
	case 2, 3, 9, 14, 0x80, 0x82, 0x83, 0x8E:
		return false
	}
	return f < 0x200 || f > 0x3FF
}

func globalBytes(h uintptr) []byte {
	n := call("GlobalSize", h)
	p := call("GlobalLock", h)
	if p == 0 || n == 0 {
		return nil
	}
	b := make([]byte, n)
	call("RtlMoveMemory", uintptr(unsafe.Pointer(&b[0])), p, n)
	call("GlobalUnlock", h)
	return b
}

func saveClip() (items []clipItem, ok bool) {
	if !openClip() {
		return nil, false
	}
	defer call("CloseClipboard")
	for f := call("EnumClipboardFormats", 0); f != 0; f = call("EnumClipboardFormats", f) {
		if !plainMemory(uint32(f)) {
			continue
		}
		if h := call("GetClipboardData", f); h != 0 {
			if b := globalBytes(h); b != nil {
				items = append(items, clipItem{uint32(f), b})
			}
		}
	}
	return items, true
}

func putClip(f uint32, b []byte) {
	h := call("GlobalAlloc", 2, uintptr(len(b)))
	if h == 0 {
		return
	}
	p := call("GlobalLock", h)
	call("RtlMoveMemory", p, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	call("GlobalUnlock", h)
	if call("SetClipboardData", uintptr(f), h) == 0 {
		call("GlobalFree", h)
	}
}

func restoreClip(items []clipItem) {
	if !openClip() {
		return
	}
	defer call("CloseClipboard")
	call("EmptyClipboard")
	for _, it := range items {
		putClip(it.format, it.data)
	}
	// keep the restored copy from appearing twice in the Win+V history
	putClip(fmtNoHistory, []byte{0, 0, 0, 0})
}

func readClipText() string {
	if !openClip() {
		return ""
	}
	defer call("CloseClipboard")
	h := call("GetClipboardData", 13)
	if h == 0 {
		return ""
	}
	b := globalBytes(h)
	if len(b) < 2 {
		return ""
	}
	return syscall.UTF16ToString(unsafe.Slice((*uint16)(unsafe.Pointer(&b[0])), len(b)/2))
}

func keyDown(vk uintptr) bool { return call("GetAsyncKeyState", vk)&0x8000 != 0 }

func sendCopy() {
	in := [4]keyInput{
		{Type: 1, Vk: 0x11}, {Type: 1, Vk: 0x43},
		{Type: 1, Vk: 0x43, Flags: 2}, {Type: 1, Vk: 0x11, Flags: 2},
	}
	call("SendInput", 4, ptr(&in[0]), unsafe.Sizeof(in[0]))
}

// grabSelection copies the highlighted text and puts the clipboard back as it was.
func grabSelection() string {
	for i := 0; ; i++ { // Shift, Ctrl, Alt or Win still held would change Ctrl+C into something else
		if !keyDown(0x10) && !keyDown(0x11) && !keyDown(0x12) && !keyDown(0x5B) && !keyDown(0x5C) {
			break
		}
		if i > 100 {
			return ""
		}
		time.Sleep(10 * time.Millisecond)
	}
	saved, ok := saveClip()
	if !ok {
		return ""
	}
	seq := call("GetClipboardSequenceNumber")
	sendCopy()
	for i := 0; call("GetClipboardSequenceNumber") == seq; i++ {
		if i > 50 {
			return "" // nothing was highlighted, the clipboard is untouched
		}
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(20 * time.Millisecond)
	text := readClipText()
	restoreClip(saved)
	return text
}
