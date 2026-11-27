//go:build !windows

package platform

import "fmt"

// CreateDesktopShortcut 非 Windows 暂不支持
func CreateDesktopShortcut(exePath string) error {
	return fmt.Errorf("desktop shortcut not supported on this platform")
}

// CreateStartMenuShortcut 非 Windows 暂不支持
func CreateStartMenuShortcut(exePath string) error {
	return fmt.Errorf("start menu shortcut not supported on this platform")
}
