//go:build diag

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

// The check build writes what happens after each highlight to Wesh-Yani-log.txt beside the program.
// It never writes the highlighted text itself, only its length.
const diag = true

func note(f string, a ...any) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	l, err := os.OpenFile(filepath.Join(filepath.Dir(exe), "Wesh-Yani-log.txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer l.Close()
	fmt.Fprintf(l, time.Now().Format("15:04:05.000 ")+f+"\r\n", a...)
}

func pointerNow() cursorInfo {
	ci := cursorInfo{}
	ci.Size = uint32(unsafe.Sizeof(ci))
	call("GetCursorInfo", ptr(&ci))
	return ci
}

func pointerShown() bool { return pointerNow().Flags&1 != 0 }

func pointerInfo() string {
	ci := pointerNow()
	x, y, bits := cursorShape(ci.Cursor)
	bx, by, want := cursorShape(ibeam)
	var b [128]uint16
	call("GetClassNameW", call("GetForegroundWindow"), ptr(&b[0]), 128)
	return fmt.Sprintf("pointer %x flags %d spot %d,%d size %d; standard %x spot %d,%d size %d; window %s",
		ci.Cursor, ci.Flags, x, y, len(bits), ibeam, bx, by, len(want), syscall.UTF16ToString(b[:]))
}
