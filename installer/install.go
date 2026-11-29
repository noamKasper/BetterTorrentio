package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func installedProgram() (string, error) {
	dir, err := dataDir()
	if err != nil {
		return "", err
	}
	name := "bettertorrentio"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(dir, name), nil
}

func install(program, uiFlag string) error {
	// Check Stremio first, so a failed install leaves nothing behind.
	app, err := findStremio(program, uiFlag)
	if err != nil {
		return err
	}
	target, err := installedProgram()
	if err != nil {
		return err
	}
	if err := copySelf(target); err != nil {
		return err
	}
	arguments := []string{"run"}
	if program != "" {
		path, err := exec.LookPath(program)
		if err != nil {
			return err
		}
		if path, err = filepath.Abs(path); err != nil {
			return err
		}
		arguments = append(arguments, "-stremio", path)
	}
	if uiFlag != "" {
		arguments = append(arguments, "-ui-flag", uiFlag)
	}
	shortcuts, err := installShortcuts(app, target, arguments)
	if err != nil {
		return err
	}
	fmt.Println("Installed. Shortcut:", strings.Join(shortcuts, ", "))
	fmt.Println("Open Stremio from this shortcut. If Stremio is open now, quit it completely first (including its tray icon).")
	return nil
}

func copySelf(target string) error {
	source, err := os.Executable()
	if err != nil {
		return err
	}
	sourceInfo, err := os.Stat(source)
	if err != nil {
		return err
	}
	if targetInfo, err := os.Stat(target); err == nil && os.SameFile(sourceInfo, targetInfo) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	// Write a new file and rename it, so an interrupted copy does not break an existing install.
	temporary, err := os.CreateTemp(filepath.Dir(target), ".install-*")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	_, err = io.Copy(temporary, input)
	if err = errors.Join(err, temporary.Close()); err != nil {
		return err
	}
	if err := os.Chmod(temporary.Name(), 0o755); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), target)
}

func uninstall() error {
	target, err := installedProgram()
	if err != nil {
		return err
	}
	if err := restoreShortcuts(); err != nil {
		return err
	}
	// Remove only files this program created, never a whole folder tree.
	if err := removeFile(target); err != nil {
		return fmt.Errorf("Stremio's shortcut was restored, but %s could not be deleted "+
			"(on Windows, run uninstall from the downloaded file instead): %w", target, err)
	}
	_ = os.Remove(filepath.Dir(target)) // Only succeeds if the folder is empty.
	fmt.Println("BetterTorrentio was removed. Stremio opens normally again, and its addons were not changed.")
	return nil
}
