//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func hidden(cmd *exec.Cmd) *exec.Cmd {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return cmd
}

func openApp(url string) {
	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LocalAppData")} {
		if base == "" {
			continue
		}
		edge := filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe")
		if _, err := os.Stat(edge); err == nil {
			if exec.Command(edge, "--app="+url, "--window-size=1280,860").Start() == nil {
				return
			}
		}
	}
	hidden(exec.Command("rundll32", "url.dll,FileProtocolHandler", url)).Start()
}

func openFile(p string) {
	hidden(exec.Command("rundll32", "url.dll,FileProtocolHandler", p)).Start()
}

func psQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

func fileDialog(save bool, name, filter string) (string, error) {
	if filter == "" {
		filter = "Excel (*.xlsx)|*.xlsx"
	}
	kind := "OpenFileDialog"
	if save {
		kind = "SaveFileDialog"
	}
	script := `Add-Type -AssemblyName System.Windows.Forms;` +
		`[Console]::OutputEncoding=[Text.Encoding]::UTF8;` +
		`$o=New-Object System.Windows.Forms.Form;$o.TopMost=$true;$o.ShowInTaskbar=$false;$o.WindowState='Minimized';$o.Show();$o.Hide();` +
		`$f=New-Object System.Windows.Forms.` + kind + `;$f.Filter=` + psQuote(filter) + `;`
	if name != "" {
		script += `$f.FileName=` + psQuote(filepath.Base(name)) + `;`
		if d := filepath.Dir(name); d != "." && d != "" {
			script += `$f.InitialDirectory=` + psQuote(d) + `;`
		}
	}
	script += `if($f.ShowDialog($o) -eq 'OK'){Write-Output $f.FileName}`
	out, err := hidden(exec.Command("powershell", "-NoProfile", "-STA", "-ExecutionPolicy", "Bypass", "-Command", script)).Output()
	if err != nil {
		return "", fmt.Errorf("nu pot deschide fereastra de alegere a fisierului: %v", err)
	}
	return strings.TrimSpace(string(out)), nil
}
