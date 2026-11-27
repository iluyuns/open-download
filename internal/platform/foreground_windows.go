//go:build windows

package platform

import (
	"syscall"
	"unsafe"
)

var (
	user32                       = syscall.NewLazyDLL("user32.dll")
	kernel32                     = syscall.NewLazyDLL("kernel32.dll")
	procShowWindow               = user32.NewProc("ShowWindow")
	procIsIconic                 = user32.NewProc("IsIconic")
	procSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	procBringWindowToTop         = user32.NewProc("BringWindowToTop")
	procSetWindowPos             = user32.NewProc("SetWindowPos")
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procAttachThreadInput        = user32.NewProc("AttachThreadInput")
	procGetCurrentThreadId       = kernel32.NewProc("GetCurrentThreadId")
	procAllowSetForegroundWindow = user32.NewProc("AllowSetForegroundWindow")
)

const (
	swRestore     = 9
	swShow        = 5
	hwndTopmost   = ^uintptr(0) // -1
	hwndNoTopmost = ^uintptr(1) // -2
	swpNoMove     = 0x0002
	swpNoSize     = 0x0001
	swpShowWindow = 0x0040
	asfwAny       = ^uint32(0) // -1
)

// ForceForeground 强制窗口到前台（绕过 Win 焦点限制）
func ForceForeground(hwndPtr unsafe.Pointer) {
	if hwndPtr == nil {
		return
	}
	hwnd := uintptr(hwndPtr)

	_, _, _ = procAllowSetForegroundWindow.Call(uintptr(asfwAny))

	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		_, _, _ = procShowWindow.Call(hwnd, swRestore)
	}
	_, _, _ = procShowWindow.Call(hwnd, swShow)

	fg, _, _ := procGetForegroundWindow.Call()
	curTid, _, _ := procGetCurrentThreadId.Call()
	fgTid, _, _ := procGetWindowThreadProcessId.Call(fg, 0)
	if fg != 0 && fgTid != 0 && fgTid != curTid {
		_, _, _ = procAttachThreadInput.Call(curTid, fgTid, 1)
		defer procAttachThreadInput.Call(curTid, fgTid, 0)
	}

	_, _, _ = procSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpShowWindow)
	_, _, _ = procSetForegroundWindow.Call(hwnd)
	_, _, _ = procBringWindowToTop.Call(hwnd)
	_, _, _ = procSetWindowPos.Call(hwnd, hwndNoTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpShowWindow)
}
