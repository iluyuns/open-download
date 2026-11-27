//go:build windows

package platform

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// CreateDesktopShortcut 桌面快捷方式
func CreateDesktopShortcut(exePath string) error {
	desktop, err := knownFolder("Desktop")
	if err != nil {
		return err
	}
	return createLnk(filepath.Join(desktop, "OpenDownload.lnk"), exePath)
}

// CreateStartMenuShortcut 开始菜单快捷方式
func CreateStartMenuShortcut(exePath string) error {
	programs, err := knownFolder("Programs")
	if err != nil {
		return err
	}
	dir := filepath.Join(programs, "OpenDownload")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return createLnk(filepath.Join(dir, "OpenDownload.lnk"), exePath)
}

func knownFolder(name string) (string, error) {
	script := fmt.Sprintf("[Environment]::GetFolderPath('%s')", name)
	out, err := exec.Command("powershell", "-NoProfile", "-Command", script).Output()
	if err != nil {
		return "", err
	}
	path := strings.TrimSpace(string(out))
	if path == "" {
		return "", fmt.Errorf("empty folder: %s", name)
	}
	return path, nil
}

func createLnk(linkPath, exePath string) error {
	exePath, _ = filepath.Abs(exePath)
	workDir := filepath.Dir(exePath)
	linkPath = strings.ReplaceAll(linkPath, "'", "''")
	exePath = strings.ReplaceAll(exePath, "'", "''")
	workDir = strings.ReplaceAll(workDir, "'", "''")

	script := fmt.Sprintf(
		"$s=(New-Object -ComObject WScript.Shell).CreateShortcut('%s');$s.TargetPath='%s';$s.WorkingDirectory='%s';$s.Description='OpenDownload';$s.Save()",
		linkPath, exePath, workDir,
	)
	cmd := exec.Command("powershell", "-NoProfile", "-Command", script)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("create shortcut: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}
