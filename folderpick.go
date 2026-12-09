package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

var errNoPicker = errors.New("wpisz ścieżkę folderu ręcznie")

const pickPrompt = "Gdzie zapisywać skany?"

func folderPickerAvailable() bool {
	switch runtime.GOOS {
	case "darwin", "windows":
		return true
	default:
		return linuxPicker() != ""
	}
}

func linuxPicker() string {
	for _, name := range []string{"zenity", "kdialog"} {
		if _, err := exec.LookPath(name); err == nil {
			return name
		}
	}
	return ""
}

func pickFolder(ctx context.Context, start string) (string, error) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.CommandContext(ctx, "osascript",
			"-e", "on run argv",
			"-e", `set f to choose folder with prompt "`+pickPrompt+`" default location (POSIX file (item 1 of argv))`,
			"-e", "return POSIX path of f",
			"-e", "end run",
			start)
	case "windows":
		cmd = exec.CommandContext(ctx, "powershell", "-NoProfile", "-STA", "-Command", `
[Console]::OutputEncoding = [Text.Encoding]::UTF8
Add-Type -AssemblyName System.Windows.Forms
$owner = New-Object System.Windows.Forms.Form -Property @{ TopMost = $true }
$d = New-Object System.Windows.Forms.FolderBrowserDialog
$d.Description = $env:SKAN_PROMPT
$d.SelectedPath = $env:SKAN_DIR
if ($d.ShowDialog($owner) -eq 'OK') { $d.SelectedPath }`)
		cmd.Env = append(os.Environ(), "SKAN_DIR="+start, "SKAN_PROMPT="+pickPrompt)
		hideWindow(cmd)
	default:
		switch linuxPicker() {
		case "zenity":
			cmd = exec.CommandContext(ctx, "zenity", "--file-selection", "--directory", "--title="+pickPrompt, "--filename="+start+"/")
		case "kdialog":
			cmd = exec.CommandContext(ctx, "kdialog", "--getexistingdirectory", start, "--title", pickPrompt)
		default:
			return "", errNoPicker
		}
	}
	out, err := cmd.Output()
	dir := strings.TrimSpace(string(out))
	if err != nil || dir == "" {
		return "", nil
	}
	if len(dir) > 1 {
		dir = strings.TrimRight(dir, `/\`)
	}
	return dir, nil
}

func openFolder(dir string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", dir)
	case "darwin":
		cmd = exec.Command("open", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	_ = cmd.Start()
}
