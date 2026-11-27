//go:build darwin

package platform

import "os/exec"

func OSName() string {
	return "darwin"
}

func RevealFile(filePath string) error {
	return exec.Command("open", "-R", filePath).Start()
}
