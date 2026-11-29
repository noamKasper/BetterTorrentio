package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Tests shorten the times and replace the functions, because the program they install is the test program itself.
var (
	quitTimeout     = 10 * time.Second
	forceTimeout    = 5 * time.Second
	portTimeout     = 5 * time.Second
	launcherTimeout = 10 * time.Second
	startDetached   = startInBackground
	launcherRunning = func() bool { return !portFree(address) }
)

// installAndReopen opens Stremio only if it was already open.
func installAndReopen(program, uiFlag string) error {
	// Check everything possible before closing Stremio.
	app, err := findStremio(program, uiFlag)
	if err != nil {
		return err
	}
	arguments, err := runArguments(program, uiFlag)
	if err != nil {
		return err
	}
	target, err := installedProgram()
	if err != nil {
		return err
	}
	wasOpen := stremioRunning()
	if wasOpen {
		if err := closeStremio(); err != nil {
			return err
		}
	}
	err = install(program, uiFlag)
	if !wasOpen {
		return err
	}
	fmt.Println("Reopening Stremio.")
	if err == nil {
		return startLauncher(target, arguments...)
	}
	// The install failed. Use the previous version if there is one, or open Stremio normally.
	if _, statErr := os.Stat(target); statErr == nil {
		return errors.Join(err, startLauncher(target, arguments...))
	}
	return errors.Join(err, startNormally(app))
}

// uninstallAndReopen opens the normal Stremio app afterwards, and only if Stremio was already open.
func uninstallAndReopen(program, uiFlag string) error {
	if !stremioRunning() {
		// Also works after Stremio itself was removed.
		return uninstall()
	}
	// Do not close Stremio if it cannot be opened again.
	app, err := findStremio(program, uiFlag)
	if err != nil {
		return err
	}
	if err := closeStremio(); err != nil {
		return err
	}
	err = uninstall()
	fmt.Println("Reopening Stremio.")
	return errors.Join(err, startNormally(app))
}

// startNormally opens Stremio without this program's UI.
func startNormally(app stremio) error {
	if err := startDetached(app.program, app.forwardArguments("")...); err != nil {
		return err
	}
	if !waitUntil(launcherTimeout, stremioRunning) {
		return errors.New("Stremio did not reopen. Open it from its shortcut")
	}
	return nil
}

// addonInBackground opens Torrentio's install page without keeping the terminal busy.
func addonInBackground(program, uiFlag, torrentio string) error {
	// Check everything possible before closing Stremio.
	if _, err := addonPage(torrentio); err != nil {
		return err
	}
	if _, err := findStremio(program, uiFlag); err != nil {
		return err
	}
	options, err := runArguments(program, uiFlag)
	if err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	if stremioRunning() {
		if err := closeStremio(); err != nil {
			return err
		}
	}
	fmt.Println("Opening Stremio.")
	arguments := append([]string{"addon", "-foreground", "-torrentio", torrentio}, options[1:]...)
	return startLauncher(self, arguments...)
}

// startLauncher starts this program in the background and checks that it is running. Its messages are not shown, so
// a failure would otherwise look like success.
func startLauncher(program string, arguments ...string) error {
	if launcherRunning() {
		return fmt.Errorf("cannot open Stremio: another program, such as bettertorrentio serve, is using %s", address)
	}
	if err := startDetached(program, arguments...); err != nil {
		return err
	}
	if !waitUntil(launcherTimeout, launcherRunning) {
		return errors.New("BetterTorrentio did not start. To see why, use the run command, or addon -foreground")
	}
	return nil
}

// closeStremio asks Stremio to quit, and forces it only if that does not work.
func closeStremio() error {
	fmt.Println("Closing Stremio.")
	closed := func() bool { return !stremioRunning() }
	if quitStremio(false) != nil || !waitUntil(quitTimeout, closed) {
		fmt.Println("Stremio did not quit normally, so it will be forced to close.")
		_ = quitStremio(true)
		if !waitUntil(forceTimeout, closed) {
			return errors.New("Stremio could not be closed. Quit it completely (including its tray icon), then run this again")
		}
	}
	// Until its old streaming server stops, a new one would use another port, and videos would not play. The
	// earlier launcher must also stop. Another program may use these ports, so this does not wait forever.
	waitUntil(portTimeout, func() bool {
		return portFree(address) && portFree(strings.TrimPrefix(streamingServer, "http://"))
	})
	return nil
}

func quitStremio(force bool) error {
	switch runtime.GOOS {
	case "windows":
		var failed error
		for _, name := range runningWindowsPrograms() {
			arguments := []string{"/IM", name}
			if force {
				// Also ends its streaming server.
				arguments = append(arguments, "/F", "/T")
			}
			failed = errors.Join(failed, exec.Command("taskkill", arguments...).Run())
		}
		return failed
	case "linux":
		if flatpakRunning() {
			if force {
				return exec.Command("flatpak", "kill", flatpakID).Run()
			}
			// The same as Quit in the app's menu. Closing its window can leave it in the tray.
			return exec.Command("gapplication", "action", flatpakID, "quit").Run()
		}
	}
	signal := "-TERM"
	if force {
		signal = "-KILL"
	}
	// Only this user's programs.
	return exec.Command("pkill", signal, "-u", strconv.Itoa(os.Getuid()), processMatch(), "stremio").Run()
}

func portFree(address string) bool {
	connection, err := net.DialTimeout("tcp", address, time.Second)
	if err != nil {
		return true
	}
	_ = connection.Close()
	return false
}

func waitUntil(limit time.Duration, done func() bool) bool {
	for deadline := time.Now().Add(limit); ; time.Sleep(100 * time.Millisecond) {
		if done() {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
	}
}

// startInBackground starts a program in its own session, with no connection to the terminal. It also uses no input or
// output (Go's default), and does not keep the current folder in use.
func startInBackground(program string, arguments ...string) error {
	command := exec.Command(program, arguments...)
	command.SysProcAttr = detached()
	if home, err := os.UserHomeDir(); err == nil {
		command.Dir = home
	}
	if err := command.Start(); err != nil {
		return fmt.Errorf("cannot open Stremio: %w", err)
	}
	return command.Process.Release()
}
