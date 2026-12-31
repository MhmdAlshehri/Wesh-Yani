package main

import (
	"sync/atomic"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	shcore   = syscall.NewLazyDLL("shcore.dll")
)

var procs = map[string]*syscall.LazyProc{}

func init() {
	for dll, names := range map[*syscall.LazyDLL][]string{
		user32: {"RegisterClassExW", "CreateWindowExW", "DefWindowProcW", "GetMessageW", "TranslateMessage", "DispatchMessageW", "PostMessageW", "SendMessageW",
			"PostQuitMessage", "DestroyWindow", "ShowWindow", "SetWindowPos", "BeginDeferWindowPos", "DeferWindowPos", "EndDeferWindowPos", "InvalidateRect", "BeginPaint", "EndPaint", "GetClientRect", "GetWindowRect", "FillRect", "DrawTextW",
			"GetDC", "ReleaseDC", "GetCursorPos", "GetCursorInfo", "LoadCursorW", "LoadIconW", "LoadImageW", "DrawIconEx", "GetAsyncKeyState", "GetSystemMetrics", "GetDoubleClickTime", "SetTimer", "KillTimer",
			"OpenClipboard", "CloseClipboard", "EmptyClipboard", "GetClipboardData", "SetClipboardData", "EnumClipboardFormats", "GetClipboardSequenceNumber", "RegisterClipboardFormatW",
			"SendInput", "RegisterHotKey", "MonitorFromPoint", "GetMonitorInfoW", "WindowFromPoint", "GetWindowThreadProcessId", "GetForegroundWindow", "GetClassNameW",
			"SetWindowTextW", "EnableWindow", "IsDialogMessageW", "FindWindowW", "SetForegroundWindow", "SetFocus", "CreatePopupMenu", "AppendMenuW", "TrackPopupMenu", "DestroyMenu",
			"MessageBoxW", "AdjustWindowRectEx", "SetProcessDpiAwarenessContext", "RegisterWindowMessageW", "IsWindowVisible", "SetMenuItemInfoW", "GetMenuItemCount", "SetMenuInfo", "GetIconInfo", "SetCursor", "GetWindowLongW", "GetDlgItem", "ScreenToClient", "RedrawWindow", "GetFocus", "GetParent", "GetAncestor", "ClientToScreen", "SetCapture", "ReleaseCapture", "GetWindowTextW", "MoveWindow"},
		gdi32:    {"CreateFontW", "AddFontMemResourceEx", "CreateSolidBrush", "DeleteObject", "SelectObject", "SetTextColor", "SetBkMode", "SetBkColor", "CreateCompatibleDC", "CreateCompatibleBitmap", "BitBlt", "DeleteDC", "SetLayout", "CreateDIBSection", "RoundRect", "CreatePen", "GetObjectW", "GetBitmapBits", "GetStockObject", "SaveDC", "RestoreDC", "SelectClipRgn", "GetPixel", "GdiFlush", "GetClipBox", "SetPixelV", "IntersectClipRect", "ExcludeClipRect"},
		kernel32: {"GetModuleHandleW", "GetUserDefaultUILanguage", "GetLocaleInfoEx", "GetDateFormatEx", "GetTimeFormatEx", "GlobalAlloc", "GlobalLock", "GlobalUnlock", "GlobalSize", "GlobalFree", "CreateMutexW", "GetCurrentProcessId", "QueryFullProcessImageNameW", "RtlMoveMemory", "GlobalMemoryStatusEx", "GetTickCount64", "CreateJobObjectW", "SetInformationJobObject", "AssignProcessToJobObject"},
		shell32:  {"Shell_NotifyIconW", "ShellExecuteW"},
		advapi32: {"RegSetKeyValueW", "RegDeleteKeyValueW"},
		comdlg32: {"ChooseColorW"},
		comctl32: {"InitCommonControls"},
		dwmapi:   {"DwmSetWindowAttribute"},
		shcore:   {"GetDpiForMonitor"},
	} {
		for _, n := range names {
			procs[n] = dll.NewProc(n)
		}
	}
}

func call(name string, a ...uintptr) uintptr {
	r, _, _ := procs[name].Call(a...)
	return r
}

// has is for functions that older Windows versions lack.
func has(name string) bool { return procs[name].Find() == nil }

func w(s string) uintptr {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		p, _ = syscall.UTF16PtrFromString("?")
	}
	return ptr(p)
}

type point struct{ X, Y int32 }
type rect struct{ L, T, R, B int32 }

func (p point) pack() uintptr { return uintptr(uint32(p.X)) | uintptr(uint32(p.Y))<<32 }

type wndClassEx struct {
	Size, Style             uint32
	WndProc                 uintptr
	ClsExtra, WndExtra      int32
	Instance, Icon, Cursor  uintptr
	Background, Menu, Class uintptr
	IconSm                  uintptr
}
type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	_       uint32
}
type paintStruct struct {
	Hdc         uintptr
	Erase       int32
	Paint       rect
	Restore     int32
	IncUpdate   int32
	RgbReserved [32]byte
}
type cursorInfo struct {
	Size, Flags uint32
	Cursor      uintptr
	Pos         point
}
type monitorInfo struct {
	Size          uint32
	Monitor, Work rect
	Flags         uint32
}
type keyInput struct {
	Type      uint32
	_         uint32
	Vk, Scan  uint16
	Flags     uint32
	Time      uint32
	_         uint32
	ExtraInfo uintptr
	_         uint64
}
type notifyIcon struct {
	Size        uint32
	Hwnd        uintptr
	ID, Flags   uint32
	Callback    uint32
	Icon        uintptr
	Tip         [128]uint16
	State, Mask uint32
	Info        [256]uint16
	Version     uint32
	InfoTitle   [64]uint16
	InfoFlags   uint32
	Guid        [16]byte
	BalloonIcon uintptr
}
type chooseColor struct {
	Size       uint32
	Owner      uintptr
	Instance   uintptr
	Result     uint32
	CustColors uintptr
	Flags      uint32
	Data, Hook uintptr
	Template   uintptr
}

// held keeps what was last given to Windows. Windows gets a plain number, which does not stop Go from
// moving a variable on the stack or freeing it while Windows still uses it; being held here does.
var (
	held  [4096]unsafe.Pointer
	heldN atomic.Uint32
)

func ptr[T any](v *T) uintptr {
	p := unsafe.Pointer(v)
	atomic.StorePointer(&held[heldN.Add(1)%uint32(len(held))], p)
	return uintptr(p)
}
