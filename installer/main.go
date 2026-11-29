// BetterTorrentio opens the installed Stremio app with a patched copy of its web UI.
// It never changes Stremio's own files.
package main

import (
	"embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"
)

//go:embed all:web
var embedded embed.FS

const usage = `BetterTorrentio: Stremio with filters in the Torrentio stream list

Usage: bettertorrentio [command] [options]

  install     replace Stremio's shortcut, then open Stremio on the Torrentio install page (default)
  run [LINK]  open Stremio with the filters, and an optional stremio:// link
  serve       only serve the UI, for use in a browser on this computer
  uninstall   remove this program and restore Stremio's shortcut

Options for install, run:
  -stremio PATH      Stremio program to use instead of the detected one
  -ui-flag FLAG      option that program uses to load a UI (--url or --webui-url)
  -torrentio URL     Torrentio manifest link to offer (install only). It may contain a debrid key;
                     it is not saved by this program
  -no-launch         do not open Stremio after installing (install only)
`

func main() {
	if err := dispatch(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		notify(err.Error())
		pauseIfDoubleClicked()
		os.Exit(1)
	}
}

func dispatch(args []string) error {
	command := "install"
	if len(args) > 0 && args[0] != "" && args[0][0] != '-' {
		command, args = args[0], args[1:]
	}
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	program := flags.String("stremio", "", "")
	uiFlag := flags.String("ui-flag", "", "")
	torrentio := flags.String("torrentio", defaultManifest, "")
	noLaunch := flags.Bool("no-launch", false, "")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	link := ""
	if command == "run" && flags.NArg() == 1 {
		link = flags.Arg(0)
	}
	// Links can contain a debrid key, so they must not appear in the error.
	if flags.NArg() > 1 || (flags.NArg() == 1 && !strings.HasPrefix(link, "stremio://")) {
		return errors.New("unexpected argument (try: bettertorrentio help)")
	}

	switch command {
	case "help":
		fmt.Print(usage)
		return nil
	case "uninstall":
		return uninstall()
	case "install":
		page, err := addonPage(*torrentio)
		if err != nil {
			return err
		}
		if err := checkUI(); err != nil {
			return err
		}
		if err := install(*program, *uiFlag); err != nil {
			return err
		}
		if *noLaunch {
			return nil
		}
		return run(*program, *uiFlag, page, "")
	case "run":
		return run(*program, *uiFlag, "", link)
	case "serve":
		return serveOnly()
	}
	return fmt.Errorf("unknown command %q (try: bettertorrentio help)", command)
}

func webFiles() fs.FS {
	files, err := fs.Sub(embedded, "web")
	if err != nil {
		panic(err)
	}
	return files
}

func checkUI() error {
	if _, err := fs.Stat(webFiles(), "index.html"); err != nil {
		return errors.New("this program was built without the Stremio UI; build it with ./build.sh")
	}
	return nil
}

func serveOnly() error {
	server, err := startServer(webFiles())
	if err != nil {
		return err
	}
	fmt.Println("Open", startURL(webFiles(), ""), "in a browser. Press Ctrl+C to stop.")
	return server.wait()
}

func run(program, uiFlag, page, link string) error {
	if err := checkUI(); err != nil {
		return err
	}
	target, err := findStremio(program, uiFlag)
	if err != nil {
		return err
	}
	return open(target, page, link, webFiles())
}

func open(target stremio, page, link string, files fs.FS) error {
	if stremioRunning() {
		if page == "" {
			return showRunning(target, link)
		}
		return errors.New("Stremio is already running, so it would keep its current UI. " +
			"Quit it completely (including its tray icon), then run this again")
	}
	server, err := startServer(files)
	if err != nil {
		return err
	}
	defer server.close()

	arguments := target.arguments(startURL(files, page))
	if link != "" {
		arguments = append(arguments, link)
	}
	command := exec.Command(target.program, arguments...)
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	// Hides Node's deprecation warnings about Stremio's own server. Real errors are still shown.
	command.Env = append(os.Environ(), "NODE_NO_WARNINGS=1")
	fmt.Println("Opening Stremio. Keep this program running while you use it.")
	if err := runUntilExit(command); err != nil {
		return fmt.Errorf("Stremio stopped with an error: %w", err)
	}
	return nil
}

// showRunning does what Stremio's own shortcut does when Stremio is already open, including in the tray.
func showRunning(target stremio, link string) error {
	if connection, err := net.DialTimeout("tcp", address, time.Second); err == nil {
		_ = connection.Close()
	} else {
		message := "Stremio is already open without the filters. To use them, quit it completely " +
			"(including its tray icon), then open it again."
		fmt.Println(message)
		notify(message)
	}
	command := exec.Command(target.program, target.forwardArguments(link)...)
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	return command.Run()
}

// runUntilExit keeps the UI available for as long as Stremio is open. Closing the terminal must not stop either
// program, and a request to stop this one is passed on to Stremio first.
func runUntilExit(command *exec.Cmd) error {
	signal.Ignore(syscall.SIGHUP)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)
	if err := command.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()
	for {
		select {
		case err := <-done:
			return err
		case received := <-stop:
			_ = command.Process.Signal(received) // Not supported on Windows, where Stremio must be closed itself.
		}
	}
}

// A console opened by double-clicking on Windows closes before its error can be read.
func pauseIfDoubleClicked() {
	if runtime.GOOS == "windows" && len(os.Args) == 1 {
		fmt.Fprint(os.Stderr, "Press Enter to close.")
		_, _ = fmt.Scanln()
	}
}
