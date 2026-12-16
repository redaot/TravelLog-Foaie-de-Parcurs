//go:build !windows

package main

import (
	"fmt"
	"os/exec"
)

func openApp(url string) { exec.Command("xdg-open", url).Start() }
func openFile(p string)  { exec.Command("xdg-open", p).Start() }
func fileDialog(save bool, name, filter string) (string, error) {
	return "", fmt.Errorf("fereastra de alegere a fisierului exista doar pe Windows; scrie calea manual")
}
