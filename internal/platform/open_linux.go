//go:build !darwin && !windows

package platform

import (
	"fmt"
	"os/exec"
	"path/filepath"
)

func OSName() string {
	return "linux"
}

func RevealFile(filePath string) error {
	dir := filepath.Dir(filePath)
	if err := exec.Command("xdg-open", dir).Start(); err != nil {
		return fmt.Errorf("open file manager: %w", err)
	}
	return nil
}
