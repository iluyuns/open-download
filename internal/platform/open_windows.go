//go:build windows

package platform

import "os/exec"

func OSName() string {
	return "windows"
}

func RevealFile(filePath string) error {
	return exec.Command("explorer.exe", "/select,", filePath).Start()
}
