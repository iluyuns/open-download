//go:build !windows

package platform

import "unsafe"

// ForceForeground 非 Windows 无操作
func ForceForeground(hwndPtr unsafe.Pointer) {}
