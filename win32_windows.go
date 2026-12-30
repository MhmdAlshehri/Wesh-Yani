package main

import (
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
			"PostQuitMessage", "DestroyWindow", "ShowWindow", "SetWindowPos", "InvalidateRect", "BeginPaint", "EndPaint", "GetClientRect", "GetWindowRect", "FillRect", "DrawTextW",
			"GetDC", "ReleaseDC", "GetCursorPos", "GetCursorInfo", "LoadCursorW", "LoadIconW", "LoadImageW", "DrawIconEx", "GetAsyncKeyState", "GetSystemMetrics", "GetDoubleClickTime", "SetTimer", "KillTimer",
			"OpenClipboard", "CloseClipboard", "EmptyClipboard", "GetClipboardData", "SetClipboardData", "EnumClipboardFormats", "GetClipboardSequenceNumber", "RegisterClipboardFormatW",
			"SendInput", "RegisterHotKey", "MonitorFromPoint", "GetMonitorInfoW", "WindowFromPoint", "GetWindowThreadProcessId", "GetForegroundWindow", "GetClassNameW",
			"SetWindowTextW", "EnableWindow", "IsDialogMessageW", "FindWindowW", "SetForegroundWindow", "SetFocus", "CreatePopupMenu", "AppendMenuW", "TrackPopupMenu", "DestroyMenu",
			"MessageBoxW", "AdjustWindowRectEx", "SetProcessDpiAwarenessContext", "RegisterWindowMessageW", "IsWindowVisible", "SetMenuItemInfoW", "GetIconInfo", "SetCursor", "GetDlgItem", "ScreenToClient"},
		gdi32:    {"CreateFontW", "AddFontMemResourceEx", "CreateSolidBrush", "DeleteObject", "SelectObject", "SetTextColor", "SetBkMode", "SetBkColor", "CreateCompatibleDC", "CreateCompatibleBitmap", "BitBlt", "DeleteDC", "SetLayout", "CreateDIBSection", "RoundRect", "CreatePen", "GetObjectW", "GetBitmapBits", "GetStockObject", "SaveDC", "RestoreDC", "SelectClipRgn"},
		kernel32: {"GetModuleHandleW", "GetUserDefaultUILanguage", "GetLocaleInfoEx", "GlobalAlloc", "GlobalLock", "GlobalUnlock", "GlobalSize", "GlobalFree", "CreateMutexW", "GetCurrentProcessId", "QueryFullProcessImageNameW", "RtlMoveMemory", "GlobalMemoryStatusEx", "CreateJobObjectW", "SetInformationJobObject", "AssignProcessToJobObject"},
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
	keep = append(keep, p)
	if len(keep) > 512 { // strings only need to outlive the call they are passed to
		keep = append([]*uint16(nil), keep[256:]...)
	}
	return uintptr(unsafe.Pointer(p))
}

var keep []*uint16 // UI thread only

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

func ptr[T any](v *T) uintptr { return uintptr(unsafe.Pointer(v)) }
