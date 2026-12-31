package main

import (
	"runtime"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

//go:noinline
func deep(n int) int {
	var b [1024]byte
	b[n%1024] = byte(n)
	if n == 0 {
		return int(b[3])
	}
	return deep(n-1) + int(b[n%1024])
}

// While Windows fills in one of our variables it can call back into the app. That may move the app's
// stack, so such a variable must live elsewhere, or Windows writes to memory that is no longer ours.
func TestPtrSurvivesCallbacks(t *testing.T) {
	proc := syscall.NewCallback(func(h uintptr, m uint32, wp, lp uintptr) uintptr {
		if m == 0x14 { // WM_ERASEBKGND, sent by BeginPaint before it fills in ps
			deep(2000)
			runtime.GC()
			return 1
		}
		return call("DefWindowProcW", h, uintptr(m), wp, lp)
	})
	c := wndClassEx{WndProc: proc, Class: w("PtrTest"), Background: 16}
	c.Size = uint32(unsafe.Sizeof(c))
	call("RegisterClassExW", ptr(&c))
	for i := 0; i < 20; i++ {
		done := make(chan bool)
		go func() { // a new goroutine starts with a small stack
			runtime.LockOSThread()
			h := call("CreateWindowExW", 0, w("PtrTest"), 0, 0x90000000, 0, 0, 50, 50, 0, 0, 0, 0)
			call("InvalidateRect", h, 0, 1)
			var ps paintStruct
			dc := call("BeginPaint", h, ptr(&ps))
			ok := dc != 0 && ps.Hdc == dc
			call("EndPaint", h, ptr(&ps))
			call("DestroyWindow", h)
			done <- ok
		}()
		select {
		case ok := <-done:
			if !ok {
				t.Fatal("Windows wrote to a place the app had already left")
			}
		case <-time.After(20 * time.Second):
			t.Fatal("stuck")
		}
	}
}
