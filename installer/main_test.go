package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

func TestAddonPage(t *testing.T) {
	want := "#/addons?addon=https%3A%2F%2Ftorrentio.strem.fun%2Fmanifest.json"
	for _, link := range []string{defaultManifest, "stremio://torrentio.strem.fun/manifest.json"} {
		if got, err := addonPage(link); err != nil || got != want {
			t.Errorf("addonPage(%q) = %q, %v", link, got, err)
		}
	}
	for _, link := range []string{
		"http://torrentio.strem.fun/manifest.json",
		"https://torrentio.strem.fun.example/manifest.json",
		"https://torrentio.strem.fun/realdebrid=SECRET/configure",
		"",
	} {
		if _, err := addonPage(link); err == nil {
			t.Errorf("addonPage(%q) was accepted", link)
		} else if strings.Contains(err.Error(), "SECRET") {
			t.Error("the error shows a debrid key")
		}
	}
}

func TestArguments(t *testing.T) {
	flatpak := stremio{prefix: []string{"run", flatpakID}, uiFlag: newUIFlag}
	if got := flatpak.arguments("http://x/"); !reflect.DeepEqual(got, []string{"run", flatpakID, "--url", "http://x/"}) {
		t.Error(got)
	}
	windows := stremio{uiFlag: defaultUIFlag("windows")}
	if got := windows.arguments("http://x/"); !reflect.DeepEqual(got, []string{"--webui-url=http://x/"}) {
		t.Error(got)
	}
	if _, err := findStremio("", "--other"); err == nil {
		t.Error("an unknown UI flag was accepted")
	}
}

func TestHandler(t *testing.T) {
	hash := strings.Repeat("a", 40)
	handler := uiHandler(fstest.MapFS{
		"index.html":                 {Data: []byte("page")},
		hash + "/binaries/core.wasm": {Data: []byte("wasm")},
	})
	call := func(method, host, path string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, path, nil)
		request.Host = host
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response
	}
	page := call(http.MethodGet, address, "/")
	if page.Code != 200 || page.Body.String() != "page" || page.Header().Get("Cache-Control") != "no-cache" {
		t.Error(page.Code, page.Body.String(), page.Header())
	}
	wasm := call(http.MethodGet, address, "/"+hash+"/binaries/core.wasm")
	if wasm.Header().Get("Content-Type") != "application/wasm" || wasm.Header().Get("Cache-Control") != "no-cache" {
		t.Error(wasm.Header())
	}
	if code := call(http.MethodGet, "evil.example:11580", "/").Code; code != http.StatusForbidden {
		t.Error("another host name returned", code)
	}
}

func TestQuoting(t *testing.T) {
	if got := shellLauncher("/a b/it's", []string{"run"}); got != "#!/bin/sh\nexec '/a b/it'\\''s' 'run'\n" {
		t.Errorf("%q", got)
	}
	if got := desktopQuote(`/a b/$x%`); got != `"/a b/\\$x%%"` {
		t.Error(got)
	}
}

const originalEntry = `[Desktop Entry]
Name=Stremio
Icon=com.stremio.Stremio
Type=Application
Exec=/usr/bin/flatpak run com.stremio.Stremio @@u %u @@
TryExec=flatpak
MimeType=x-scheme-handler/stremio;
Terminal=false
DBusActivatable=true
Actions=quit;

[Desktop Action quit]
Name=Quit
Exec=stremio --quit
`

// shortcutHome is a temporary home folder with Stremio's shortcut installed for the whole system.
func shortcutHome(t *testing.T) (home, fake, shortcut string) {
	t.Helper()
	home = t.TempDir()
	system := filepath.Join(home, "system")
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
	t.Setenv("XDG_DATA_DIRS", system)
	fake = filepath.Join(home, "fake stremio")
	writeTest(t, fake, "#!/bin/sh\n", 0o755)
	writeTest(t, filepath.Join(system, "applications", "com.stremio.Stremio.desktop"), originalEntry, 0o644)
	return home, fake, filepath.Join(home, "data", "applications", "com.stremio.Stremio.desktop")
}

func writeTest(t *testing.T, path, text string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), mode); err != nil {
		t.Fatal(err)
	}
}

func readTest(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return "missing"
	}
	return string(data)
}

func TestInstallReplacesTheShortcut(t *testing.T) {
	home, fake, shortcut := shortcutHome(t)
	old := filepath.Join(filepath.Dir(shortcut), "bettertorrentio.desktop")
	writeTest(t, old, "old", 0o644)
	if err := install(filepath.Join(home, "missing"), ""); err == nil {
		t.Fatal("installed without Stremio")
	}
	target, _ := installedProgram()
	if readTest(target) != "missing" || readTest(shortcut) != "missing" || readTest(old) != "old" {
		t.Fatal("a failed install changed files")
	}
	for range 2 { // Installing again must also work.
		if err := install(fake, oldUIFlag); err != nil {
			t.Fatal(err)
		}
	}
	files, _ := filepath.Glob(filepath.Join(filepath.Dir(shortcut), "*.desktop"))
	if !reflect.DeepEqual(files, []string{shortcut}) {
		t.Error("expected only Stremio's shortcut, got", files)
	}
	entry := readTest(shortcut)
	for _, want := range []string{
		"Name=Stremio\n", "Icon=com.stremio.Stremio\n", "MimeType=x-scheme-handler/stremio;\n", "DBusActivatable=false\n",
		`Exec="` + target + `" "run" "-stremio" "` + fake + `" "-ui-flag" "--webui-url" %u` + "\n",
	} {
		if strings.Count(entry, want) != 1 {
			t.Errorf("expected %q once in:\n%s", want, entry)
		}
	}
	for _, unwanted := range []string{"DBusActivatable=true", "TryExec", "Actions", "Desktop Action", "@@u", "--quit"} {
		if strings.Contains(entry, unwanted) {
			t.Errorf("unexpected %q in:\n%s", unwanted, entry)
		}
	}

	keep := filepath.Join(filepath.Dir(target), "user-file")
	writeTest(t, keep, "", 0o600)
	for range 2 {
		if err := uninstall(); err != nil {
			t.Fatal(err)
		}
	}
	if readTest(target) != "missing" || readTest(shortcut) != "missing" {
		t.Error("uninstall left files behind")
	}
	if readTest(keep) == "missing" {
		t.Error("uninstall removed a file it did not create")
	}
	if readTest(filepath.Join(home, "system", "applications", "com.stremio.Stremio.desktop")) != originalEntry {
		t.Error("Stremio's own shortcut was changed")
	}
}

func TestUninstallRestoresTheUsersShortcut(t *testing.T) {
	home, fake, shortcut := shortcutHome(t)
	// A link must be replaced, without changing the file it points to.
	linked := filepath.Join(home, "linked.desktop")
	writeTest(t, linked, "[Desktop Entry]\nName=Mine\n", 0o644)
	if err := os.MkdirAll(filepath.Dir(shortcut), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(linked, shortcut); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := install(fake, ""); err != nil {
			t.Fatal(err)
		}
	}
	if !strings.Contains(readTest(shortcut), shortcutMark) || strings.Contains(readTest(linked), shortcutMark) {
		t.Fatal("the wrong file was replaced")
	}
	if err := uninstall(); err != nil {
		t.Fatal(err)
	}
	if got := readTest(shortcut); got != "[Desktop Entry]\nName=Mine\n" {
		t.Error("restored", got)
	}

	if err := install(fake, ""); err != nil {
		t.Fatal(err)
	}
	writeTest(t, shortcut, "changed later", 0o644)
	if err := uninstall(); err != nil {
		t.Fatal(err)
	}
	if got := readTest(shortcut); got != "changed later" {
		t.Error("a later change was lost:", got)
	}
}

func TestInstallDoesNotOpenStremio(t *testing.T) {
	if err := checkUI(); err != nil {
		t.Skip("needs the built UI, which build.sh adds:", err)
	}
	home, fake, shortcut := shortcutHome(t)
	opened := filepath.Join(home, "opened")
	writeTest(t, fake, "#!/bin/sh\n: > '"+opened+"'\n", 0o755)
	// Without a command, it must install too.
	for _, args := range [][]string{{"install", "-stremio", fake}, {"-stremio", fake}} {
		if err := dispatch(args); err != nil {
			t.Fatal(err)
		}
	}
	if readTest(shortcut) == "missing" {
		t.Error("nothing was installed")
	}
	if readTest(opened) != "missing" {
		t.Error("installing opened Stremio")
	}
}

func TestTorrentioLinkIsOnlyForAddon(t *testing.T) {
	for _, command := range []string{"install", "run"} {
		err := dispatch([]string{command, "-torrentio", "https://torrentio.strem.fun/SECRET/manifest.json"})
		if err == nil || strings.Contains(err.Error(), "SECRET") {
			t.Error(command, "returned", err)
		}
	}
	if err := dispatch([]string{"addon", "-torrentio", "https://example.com/SECRET"}); err == nil ||
		!strings.Contains(err.Error(), "torrentio.strem.fun") || strings.Contains(err.Error(), "SECRET") {
		t.Error("addon returned", err)
	}
}

func TestShortcutWithoutAnOriginal(t *testing.T) {
	entry := desktopEntry("", "/bt", []string{"run"})
	if !strings.Contains(entry, "Name=Stremio\n") || !strings.Contains(entry, "Exec=\"/bt\" \"run\" %u\n") {
		t.Error(entry)
	}
}

func TestRunAcceptsOnlyStremioLinks(t *testing.T) {
	for _, args := range [][]string{
		{"run", "https://example.com/SECRET"}, {"run", "stremio://a", "stremio://SECRET"}, {"install", "stremio://SECRET"},
	} {
		if err := dispatch(args); err == nil || !strings.Contains(err.Error(), "unexpected argument") || strings.Contains(err.Error(), "SECRET") {
			t.Error(args, "returned", err)
		}
	}
}

// Uses stand-ins for flatpak and pgrep, so tests never open the real Stremio.
func TestRunWithFakeStremio(t *testing.T) {
	bin := t.TempDir()
	opened := filepath.Join(bin, "opened")
	write := func(name, script string) {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
	write("pgrep", "exit 1\n")
	fake := `case "$1" in
info) exit 0 ;;
ps) %s ;;
run) echo "$@ $NODE_NO_WARNINGS" > "` + opened + `" ;;
esac
`
	write("flatpak", strings.Replace(fake, "%s", "echo "+flatpakID, 1))
	if err := launch("#/x", fstest.MapFS{}); err == nil || !strings.Contains(err.Error(), "already running") {
		t.Fatal("expected a refusal, got", err)
	}
	if _, err := os.Stat(opened); !os.IsNotExist(err) {
		t.Fatal("Stremio was opened although it was already running")
	}

	// The shortcut shows the open window or passes on a link, and does not choose a UI.
	for link, want := range map[string]string{"": "run " + flatpakID, "stremio:///search": "run " + flatpakID + " stremio:///search"} {
		target, err := findStremio("", "")
		if err != nil {
			t.Fatal(err)
		}
		if err := open(target, "", link, fstest.MapFS{}); err != nil {
			t.Fatal(err)
		}
		if got := strings.TrimSpace(readTest(opened)); got != want {
			t.Errorf("showed with %q, want %q", got, want)
		}
	}

	write("flatpak", strings.Replace(fake, "%s", "exit 0", 1))
	target, err := findStremio("", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := open(target, "", "stremio:///search", fstest.MapFS{}); err != nil {
		t.Fatal(err)
	}
	if got, want := readTest(opened), "run "+flatpakID+" --url "+baseURL+" stremio:///search 1\n"; got != want {
		t.Errorf("opened a link with %q, want %q", got, want)
	}
	if err := launch("#/x", fstest.MapFS{}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(opened)
	if want := "run " + flatpakID + " --url " + baseURL + "#/x 1\n"; err != nil || string(got) != want {
		t.Errorf("opened with %q, want %q (%v)", got, want, err)
	}
}

func launch(page string, files fstest.MapFS) error {
	target, err := findStremio("", "")
	if err != nil {
		return err
	}
	return open(target, page, "", files)
}

func TestStopWaitsForStremio(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "stopped")
	command := exec.Command("/bin/sh", "-c", `trap 'echo yes > "$0"; exit 0' TERM; kill -HUP $PPID; kill -TERM $PPID; while :; do sleep 0.1; done`, marker)
	if err := runUntilExit(command); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Error("the stop request was not passed on:", err)
	}
}

func TestStreamingProxy(t *testing.T) {
	var received *http.Request
	var body string
	streaming := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		received, body = r, string(data)
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "text/html")
		w.Header().Set("Content-Range", "bytes 0-1/9")
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write([]byte("ok"))
	}))
	defer streaming.Close()
	hash := strings.Repeat("a", 40)
	handler := newHandler(fstest.MapFS{"index.html": {Data: []byte("page")}, hash + "/main.js": {Data: []byte("ui")}}, streaming.URL)
	call := func(method, path string, headers ...string) *httptest.ResponseRecorder {
		received = nil
		request := httptest.NewRequest(method, path, strings.NewReader("data"))
		request.Host = address
		for index := 0; index < len(headers); index += 2 {
			request.Header.Set(headers[index], headers[index+1])
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response
	}

	own := strings.TrimSuffix(baseURL, "/")
	response := call(http.MethodPost, "/"+hash+"/create?a=b%2Fc", "Origin", own, "Sec-Fetch-Site", "same-origin", "Range", "bytes=0-1")
	if response.Code != http.StatusPartialContent || response.Header().Get("Content-Range") == "" || body != "data" {
		t.Fatal(response.Code, response.Header(), body)
	}
	if received.RequestURI != "/"+hash+"/create?a=b%2Fc" || received.Host != address ||
		received.Header.Get("Origin") != "" || received.Header.Get("Range") != "bytes=0-1" {
		t.Error(received.RequestURI, received.Host, received.Header)
	}
	if response.Header().Get("Access-Control-Allow-Origin") != "" ||
		response.Header().Get("Content-Security-Policy") != "sandbox" ||
		response.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("unsafe response headers:", response.Header())
	}
	if code := call(http.MethodGet, "/"+hash+"/0").Code; code != http.StatusPartialContent {
		t.Error("a media player request returned", code)
	}

	for _, headers := range [][]string{
		{"Origin", "https://evil.example"}, {"Origin", "null"}, {"Origin", "http://127.0.0.1:9999"},
		{"Sec-Fetch-Site", "cross-site"}, {"Sec-Fetch-Site", "same-site"},
	} {
		if code := call(http.MethodGet, "/settings", headers...).Code; code != http.StatusForbidden || received != nil {
			t.Error(headers, "returned", code)
		}
	}

	if text := call(http.MethodGet, "/"+hash+"/main.js").Body.String(); text != "ui" || received != nil {
		t.Error("a UI file was forwarded:", text)
	}
	streaming.Close()
	if code := call(http.MethodGet, "/settings").Code; code != http.StatusBadGateway {
		t.Error("a missing streaming server returned", code)
	}
}

func TestOldServiceWorkerIsReplaced(t *testing.T) {
	handler := uiHandler(fstest.MapFS{"index.html": {Data: []byte("page")}, "service-worker.js": {Data: []byte("precache")}})
	request := httptest.NewRequest(http.MethodGet, "/service-worker.js", nil)
	request.Host = address
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Body.String() != removeServiceWorker || response.Header().Get("Cache-Control") != "no-store" {
		t.Error(response.Header(), response.Body.String())
	}
}

func TestEachBuildHasItsOwnStartURL(t *testing.T) {
	one := startURL(fstest.MapFS{"index.html": {Data: []byte("one")}}, "#/x")
	two := startURL(fstest.MapFS{"index.html": {Data: []byte("two")}}, "#/x")
	if one == two || !strings.HasPrefix(one, baseURL+"?build=") || !strings.HasSuffix(one, "#/x") {
		t.Error(one, two)
	}
}
