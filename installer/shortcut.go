package main

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// shortcutMark identifies Linux shortcuts made by this program.
const shortcutMark = "X-BetterTorrentio=true"

var linuxShortcuts = []string{flatpakID + ".desktop", "smartcode-stremio.desktop", "stremio.desktop"}

// installShortcuts replaces Stremio's shortcuts and keeps the originals, so uninstalling can put them back.
func installShortcuts(app stremio, target string, arguments []string) ([]string, error) {
	paths, err := shortcutPaths()
	if err != nil {
		return nil, err
	}
	old, err := oldShortcut()
	if err != nil {
		return nil, err
	}
	if runtime.GOOS == "darwin" {
		// Same file as before, so it must not be saved as an original.
		if err := removeFile(old); err != nil {
			return nil, err
		}
	}
	for _, path := range paths {
		if err := replaceShortcut(path, func(temporary string) error {
			return writeShortcut(temporary, filepath.Base(path), app, target, arguments)
		}); err != nil {
			return nil, fmt.Errorf("cannot replace %s: %w", path, err)
		}
	}
	if runtime.GOOS != "darwin" {
		if err := removeFile(old); err != nil {
			return nil, err
		}
	}
	refreshShortcuts()
	return paths, nil
}

func shortcutPaths() ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	switch runtime.GOOS {
	case "windows":
		return windowsShortcuts()
	case "darwin":
		// The Dock and Launchpad open Stremio.app itself, which must not be changed.
		return []string{filepath.Join(home, "Applications", "BetterTorrentio.command")}, nil
	}
	// A shortcut in the user's folder replaces the system shortcut with the same name.
	name := linuxShortcuts[0]
	for _, candidate := range linuxShortcuts {
		if systemShortcutPath(candidate) != "" {
			name = candidate
			break
		}
	}
	return []string{filepath.Join(xdgDataHome(home), "applications", name)}, nil
}

// oldShortcut is the separate shortcut that earlier versions added.
func oldShortcut() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", "BetterTorrentio.lnk"), nil
	case "darwin":
		return filepath.Join(home, "Applications", "BetterTorrentio.command"), nil
	}
	return filepath.Join(xdgDataHome(home), "applications", "bettertorrentio.desktop"), nil
}

func removeFile(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func backupDir() (string, error) {
	dir, err := dataDir()
	return filepath.Join(dir, "original-shortcuts"), err
}

// replaceShortcut saves the original once. An empty backup means that there was no file.
func replaceShortcut(path string, write func(temporary string) error) error {
	dir, err := backupDir()
	if err != nil {
		return err
	}
	backup := filepath.Join(dir, url.QueryEscape(path))
	if _, err := os.Stat(backup); errors.Is(err, os.ErrNotExist) {
		var original []byte
		// A link from an earlier uninstall is not the user's own shortcut, and its contents must not be saved.
		if !isSystemLink(path) {
			original, err = os.ReadFile(path)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		if err := writeFile(backup, original); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	return replaceFile(path, write)
}

func writeFile(path string, data []byte) error {
	return replaceFile(path, func(temporary string) error { return os.WriteFile(temporary, data, 0o644) })
}

// replaceFile never leaves a half-written file, and replaces a symbolic link instead of changing the file it points to.
func replaceFile(path string, write func(temporary string) error) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	temporary := filepath.Join(filepath.Dir(path), ".bettertorrentio-"+filepath.Base(path))
	defer os.Remove(temporary)
	if err := write(temporary); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}

func restoreShortcuts() error {
	old, err := oldShortcut()
	if err != nil {
		return err
	}
	if err := removeFile(old); err != nil {
		return err
	}
	dir, err := backupDir()
	if err != nil {
		return err
	}
	backups, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for _, entry := range backups {
		path, err := url.QueryUnescape(entry.Name())
		if err != nil || !filepath.IsAbs(path) {
			continue // Not a backup made by this program.
		}
		backup := filepath.Join(dir, entry.Name())
		if err := restoreShortcut(path, backup); err != nil {
			return fmt.Errorf("cannot restore %s: %w", path, err)
		}
		if err := removeFile(backup); err != nil {
			return err
		}
	}
	_ = os.Remove(dir) // Only succeeds if the folder is empty.
	refreshShortcuts()
	return nil
}

func restoreShortcut(path, backup string) error {
	if runtime.GOOS == "linux" {
		current, err := os.ReadFile(path)
		if err == nil && !strings.Contains(string(current), shortcutMark) {
			return nil // Replaced by someone else since, so keep it.
		}
	}
	original, err := os.ReadFile(backup)
	if err != nil {
		return err
	}
	if len(original) > 0 {
		return writeFile(path, original)
	}
	if runtime.GOOS == "linux" {
		// Only removing the file would hide Stremio from GNOME's search until the next login. GLib's search index for
		// the system folder leaves out shortcuts that were replaced when it was made, and is not updated when a file
		// in the user's folder is removed. A link, unlike a copy, stays up to date and shows nothing without Stremio.
		if system := systemShortcutPath(filepath.Base(path)); system != "" {
			return replaceFile(path, func(temporary string) error {
				if err := removeFile(temporary); err != nil {
					return err
				}
				return os.Symlink(system, temporary)
			})
		}
	}
	return removeFile(path)
}

// isSystemLink reports whether the file is a link to a system shortcut, even if that shortcut no longer exists.
func isSystemLink(path string) bool {
	target, err := os.Readlink(path)
	return err == nil && slices.Contains(systemShortcutPaths(filepath.Base(path)), target)
}

// refreshShortcuts updates the list of apps that can open stremio:// links. Desktops also do this by themselves.
func refreshShortcuts() {
	if home, err := os.UserHomeDir(); err == nil && runtime.GOOS == "linux" {
		_ = exec.Command("update-desktop-database", filepath.Join(xdgDataHome(home), "applications")).Run()
	}
}

func writeShortcut(path, name string, app stremio, target string, arguments []string) error {
	switch runtime.GOOS {
	case "windows":
		return windowsShortcut(path, app, target, arguments)
	case "darwin":
		return os.WriteFile(path, []byte(shellLauncher(target, arguments)), 0o755)
	}
	return os.WriteFile(path, []byte(desktopEntry(systemShortcut(name), target, arguments)), 0o644)
}

// systemShortcut returns the contents of a shortcut installed with Stremio, or "" if there is none.
func systemShortcut(name string) string {
	data, err := os.ReadFile(systemShortcutPath(name))
	if err != nil {
		return ""
	}
	return string(data)
}

func systemShortcutPath(name string) string {
	for _, path := range systemShortcutPaths(name) {
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return path
		}
	}
	return ""
}

// systemShortcutPaths returns every place where a shortcut can be installed with Stremio.
func systemShortcutPaths(name string) []string {
	dirs := os.Getenv("XDG_DATA_DIRS")
	if dirs == "" {
		dirs = "/usr/local/share:/usr/share"
	}
	candidates := append(filepath.SplitList(dirs), "/var/lib/flatpak/exports/share")
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append([]string{filepath.Join(xdgDataHome(home), "flatpak", "exports", "share")}, candidates...)
	}
	var paths []string
	for _, dir := range candidates {
		if filepath.IsAbs(dir) {
			paths = append(paths, filepath.Join(dir, "applications", name))
		}
	}
	return paths
}

// desktopEntry keeps Stremio's name, icon and link support, but opens this program.
func desktopEntry(original, target string, arguments []string) string {
	command := []string{desktopQuote(target)}
	for _, argument := range arguments {
		command = append(command, desktopQuote(argument))
	}
	lines := []string{"[Desktop Entry]"}
	inEntry := false
	for _, line := range strings.Split(original, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			inEntry = line == "[Desktop Entry]"
			continue
		}
		key, _, found := strings.Cut(line, "=")
		switch strings.TrimSpace(key) {
		case "Exec", "TryExec", "Terminal", "DBusActivatable", "Actions":
			continue
		}
		if inEntry && found && !strings.HasPrefix(line, "#") {
			lines = append(lines, line)
		}
	}
	if len(lines) == 1 {
		lines = append(lines, "Type=Application", "Name=Stremio", "Icon="+flatpakID,
			"Categories=AudioVideo;Video;Player;", "MimeType=x-scheme-handler/stremio;")
	}
	return strings.Join(append(lines,
		"Exec="+strings.Join(command, " ")+" %u",
		"Terminal=false",
		// Otherwise the desktop starts Stremio directly and ignores Exec.
		"DBusActivatable=false",
		shortcutMark,
		"",
	), "\n")
}

func desktopQuote(value string) string {
	// Exec values are unescaped twice: first as a string, then as a quoted argument.
	quoted := strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "`", "\\\\`", `$`, `\\$`, `%`, `%%`).Replace(value)
	return `"` + quoted + `"`
}

func shellLauncher(target string, arguments []string) string {
	command := []string{shellQuote(target)}
	for _, argument := range arguments {
		command = append(command, shellQuote(argument))
	}
	return "#!/bin/sh\nexec " + strings.Join(command, " ") + "\n"
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

// windowsShortcuts returns Stremio's Start menu shortcut, and its desktop shortcut if there is one.
func windowsShortcuts() ([]string, error) {
	// Windows can move these folders, for example into OneDrive.
	output, err := powershell(`[Console]::OutputEncoding=[Text.Encoding]::UTF8;`+
		`[Environment]::GetFolderPath('Programs');[Environment]::GetFolderPath('DesktopDirectory')`, nil)
	if err != nil {
		return nil, err
	}
	folders := strings.Split(strings.ReplaceAll(strings.TrimSpace(output), "\r\n", "\n"), "\n")
	if !filepath.IsAbs(folders[0]) {
		return nil, errors.New("the Start menu folder was not found")
	}
	paths := []string{filepath.Join(folders[0], "Stremio.lnk")}
	if len(folders) > 1 && filepath.IsAbs(folders[1]) {
		desktop := filepath.Join(folders[1], "Stremio.lnk")
		if _, err := os.Stat(desktop); err == nil {
			paths = append(paths, desktop)
		}
	}
	return paths, nil
}

func windowsShortcut(path string, app stremio, target string, arguments []string) error {
	quoted := make([]string, len(arguments))
	for index, argument := range arguments {
		quoted[index] = `"` + argument + `"` // Windows paths cannot contain double quotes.
	}
	// Window style 7 starts the launcher's window minimized.
	_, err := powershell(`$s=(New-Object -ComObject WScript.Shell).CreateShortcut($env:BT_LINK);`+
		`$s.TargetPath=$env:BT_TARGET;$s.Arguments=$env:BT_ARGS;$s.IconLocation=$env:BT_ICON;$s.WindowStyle=7;$s.Save()`,
		[]string{"BT_LINK=" + path, "BT_TARGET=" + target, "BT_ARGS=" + strings.Join(quoted, " "), "BT_ICON=" + app.program + ",0"})
	return err
}

// powershell gets values through the environment, so it never treats them as code.
func powershell(script string, environment []string) (string, error) {
	command := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", "$ErrorActionPreference='Stop';"+script)
	command.Env = append(os.Environ(), environment...)
	output, err := command.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(string(output)))
	}
	return string(output), nil
}
