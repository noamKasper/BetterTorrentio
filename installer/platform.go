package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

const (
	flatpakID = "com.stremio.Stremio"
	newUIFlag = "--url"       // current Linux app
	oldUIFlag = "--webui-url" // Windows app and the older Qt app
)

type stremio struct {
	program string
	prefix  []string
	uiFlag  string
}

func (app stremio) arguments(address string) []string {
	arguments := append([]string{}, app.prefix...)
	if app.uiFlag == oldUIFlag {
		// The Qt app only accepts the --flag=value form.
		return append(arguments, oldUIFlag+"="+address)
	}
	return append(arguments, app.uiFlag, address)
}

// forwardArguments starts Stremio without choosing a UI. When it is already open, this shows its window.
func (app stremio) forwardArguments(link string) []string {
	arguments := append([]string{}, app.prefix...)
	if link != "" {
		arguments = append(arguments, link)
	}
	return arguments
}

// notify shows a message when there is no terminal, such as after using the shortcut on Linux.
func notify(message string) {
	if runtime.GOOS == "linux" && !hasTerminal() {
		_ = exec.Command("notify-send", "--app-name=Stremio", "BetterTorrentio", message).Run()
	}
}

func hasTerminal() bool {
	info, err := os.Stderr.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	// Programs started in the background use this, and it looks like a terminal.
	null, err := os.Stat(os.DevNull)
	return err != nil || !os.SameFile(info, null)
}

func defaultUIFlag(goos string) string {
	if goos == "linux" {
		return newUIFlag
	}
	return oldUIFlag
}

func findStremio(program, uiFlag string) (stremio, error) {
	if uiFlag != "" && uiFlag != newUIFlag && uiFlag != oldUIFlag {
		return stremio{}, fmt.Errorf("-ui-flag must be %s or %s", newUIFlag, oldUIFlag)
	}
	selected := uiFlag
	if selected == "" {
		selected = defaultUIFlag(runtime.GOOS)
	}
	if program != "" {
		path, err := exec.LookPath(program)
		if err != nil {
			return stremio{}, fmt.Errorf("cannot run %s: %w", program, err)
		}
		return stremio{program: path, uiFlag: selected}, nil
	}
	if runtime.GOOS == "linux" {
		if flatpak, err := exec.LookPath("flatpak"); err == nil &&
			exec.Command(flatpak, "info", flatpakID).Run() == nil {
			return stremio{program: flatpak, prefix: []string{"run", flatpakID}, uiFlag: newUIFlag}, nil
		}
		if path, err := exec.LookPath("stremio"); err == nil {
			return stremio{program: path, uiFlag: selected}, nil
		}
	}
	for _, path := range knownLocations() {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return stremio{program: path, uiFlag: selected}, nil
		}
	}
	return stremio{}, errors.New("Stremio was not found. Install it from https://www.stremio.com/downloads, " +
		"or give its location with -stremio PATH")
}

func knownLocations() []string {
	switch runtime.GOOS {
	case "windows":
		var paths []string
		local := os.Getenv("LOCALAPPDATA")
		for _, base := range []string{filepath.Join(local, "Programs"), os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")} {
			if base != "" {
				paths = append(paths, filepath.Join(base, "Stremio", "stremio-shell-ng.exe"))
			}
		}
		return append(paths, filepath.Join(local, "Programs", "LNV", "Stremio-4", "stremio.exe"))
	case "darwin":
		return []string{"/Applications/Stremio.app/Contents/MacOS/Stremio", "/Applications/Stremio.app/Contents/MacOS/stremio"}
	}
	return []string{"/opt/stremio/stremio"}
}

func stremioRunning() bool {
	if runtime.GOOS == "windows" {
		return len(runningWindowsPrograms()) > 0
	}
	return flatpakRunning() || exec.Command("pgrep", processMatch(), "stremio").Run() == nil
}

// processMatch is the pgrep and pkill option for an exact name. On macOS, the name can start with a capital letter.
func processMatch() string {
	if runtime.GOOS == "linux" {
		return "-x"
	}
	return "-ix"
}

func flatpakRunning() bool {
	if runtime.GOOS != "linux" {
		return false
	}
	output, err := exec.Command("flatpak", "ps", "--columns=application").Output()
	return err == nil && slices.Contains(strings.Fields(string(output)), flatpakID)
}

func runningWindowsPrograms() []string {
	output, err := exec.Command("tasklist", "/FO", "CSV", "/NH").Output()
	if err != nil {
		return nil
	}
	var running []string
	for _, name := range []string{"stremio-shell-ng.exe", "stremio.exe"} {
		if strings.Contains(strings.ToLower(string(output)), `"`+name+`"`) {
			running = append(running, name)
		}
	}
	return running
}

func dataDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	switch runtime.GOOS {
	case "windows":
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			return filepath.Join(local, "BetterTorrentio"), nil
		}
		return filepath.Join(home, "AppData", "Local", "BetterTorrentio"), nil
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "BetterTorrentio"), nil
	}
	return filepath.Join(xdgDataHome(home), "bettertorrentio"), nil
}

func xdgDataHome(home string) string {
	if dir := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(dir) {
		return dir
	}
	return filepath.Join(home, ".local", "share")
}
