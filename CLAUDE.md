# CLAUDE.md

Guidance for working on this repository. `README.md` is for users: what the project is, how it works, and how to build
and run it. **Put development notes, test results and debugging findings here, not in the README.**

## Layout

| Path | Contents |
|---|---|
| `client/overlay/` | New files copied into stremio-web. All filter code is in `src/routes/Details/Streams/filters/` |
| `client/patches/` | Small edits to stremio-web: `streams.patch` (`Streams.tsx`) and `streaming-server.patch` (`SearchParamsHandler.js`) |
| `client/tests/` | Filter rule tests, run with `node --test` during the Docker build |
| `client/Dockerfile` | Applies the patches, runs the filter tests, lints `Streams/` and builds the UI |
| `installer/` | Go program: CLI (`main.go`), UI server and streaming proxy (`server.go`), app detection (`platform.go`), shortcuts (`shortcut.go`), install and uninstall (`install.go`), closing and reopening Stremio (`restart.go`, `detached_*.go`) |
| `build.sh` | Builds everything. `.build/` and `dist/` are generated and ignored by git |

`../stremio-web` is a separate upstream clone. `build.sh` only reads it. Don't edit it: change the overlay or patches.

## Commands

Use Docker rather than relying on Node or Go being installed.

```sh
./build.sh              # full build and all tests, stremio-web v5.2.0
./build.sh v5.1.0       # another version. This also replaces the files in dist/

# Quick Go checks. Tests that need the built UI are skipped.
docker run --rm -u "$(id -u):$(id -g)" -e HOME=/tmp -e GOCACHE=/tmp/go-cache -v "$PWD/installer:/src" -w /src \
    golang:1-alpine sh -c 'gofmt -l . && go vet . && GOOS=windows go vet . && GOOS=darwin go vet . && go test .'
```

After changing the client, also check that the patches still fit and build on v5.1.0, v5.2.0 and `origin/development`.
Last checked against development commit `dc4d31cc` (2026-11-28). v5.0.0-beta.43 and earlier have a different stream
list. Before relying on a patch check, confirm that the patch isn't empty: an empty patch applies to anything.
`client/Dockerfile` can build another version from a separate context without replacing `dist/`.

## Testing safely

- **Never open, close or restart the user's real Stremio without asking.** They may be using it. Check again right
  before any command that could open it, because it may have closed since the last check.
- Test launching with a stand-in program (`-stremio PATH`, or a fake `flatpak` in `PATH`). Test installing with
  `XDG_DATA_HOME` set to a temporary folder.
- **`install`, `addon` and `uninstall` close Stremio.** Don't run them on the user's computer without asking. Launcher tests
  must use `fakeSystem`, which replaces every command that can find, close or open Stremio. It also replaces
  `startDetached` and `launcherRunning`: the tests install a copy of the test program, so really reopening it would run the tests in a loop.
- Run browser tests in a container. The port is fixed, so tests on the host conflict with a running launcher.
- **A normal browser can't test desktop playback.** It can play a stream URL directly, but the desktop app always goes
  through `withStreamingServer`. Simulate `window.chrome.webview` and check the `loadfile` command sent to mpv.
- For problems specific to the Linux app, use WebKitGTK. Chromium can give misleading results.
- Reproduce a bug before fixing it, then run the same test on the old and new builds. No test output is not a pass.
- Windows and macOS builds are cross-compiled and checked with `go vet`, but haven't been run on those systems. The
  macOS app's source wasn't available, so its support for `--webui-url` is unconfirmed.

## Design rules

### Client

- Keep patches small and put new code in the overlay. `build.sh` must fail if a patch doesn't fit exactly.
- Keep `streamFilters.ts` free of imports, so Node can test it directly.
- Filter only the addon with the manifest id `com.stremio.torrentio.addon`. Its display name changes with debrid.
- stremio-core doesn't give the UI separate size, quality or language fields, or `behaviorHints`. Parse `name` (quality
  is on its second line) and `description` (`👤` seeders, `💾` size, `⚙️` provider, then languages on the next line).
- REMUX is detected from the release name, because Torrentio's own check uses `behaviorHints`.
- Keep results with an unknown size or seeder count. Always show debrid error rows and leave them out of the counts.
  When sorting, keep `[XX download]` rows below ready streams and put errors last. Never change stremio-core's arrays.
- Minimum seeders ignores debrid rows, as Torrentio does.
- An empty language selection shows everything. `none` means no listed language. Labels such as `Multi Audio` and
  `Dubbed` aren't languages. English was added because Torrentio's option list doesn't include it.
- Defaults are in `localStorage` under `betterTorrentio.streamFilters` (version 1). Older data must still load. Ignore
  removed settings, and **never reuse a key with a new meaning**: `languages` used to mean "show first", so the filter
  uses `shownLanguages`.
- Temporary filters are kept outside React, so they survive episode changes. They reset for another title.
- **By the user's choice**, the panel has no provider, result limit or debrid settings, and never changes the Torrentio
  link. Keep the General, Languages and Sort tabs.
- Use `t('KEY', { defaultValue })` for text. Upstream's tests reject hardcoded JSX text, and require its copyright
  header in `.js` and `.less` files.

### Launcher and streaming

- **Don't change `127.0.0.1:11580`.** Saved filters and the sign-in are tied to this address. It's set in both
  `server.go` and `streaming-server.patch`.
- Stremio's streaming server (`127.0.0.1:11470`) lets only known UI addresses read its responses. Otherwise `baseUrl` is
  null and the desktop app shows "Stream is not supported". The launcher serves its own files and forwards everything
  else, so both use one address. It can't use a path prefix, because the player requests paths from the root.
- Signing in resets Stremio's settings, so the patch checks the server address whenever it changes. It replaces only the
  default address and keeps custom servers.
- **Don't use `NO_CORS`**, which lets any website read the streaming server's responses, or bypass the sandbox in
  Stremio's `/proxy`.
- Keep the proxy's protections: check `Host`, `Origin` and `Sec-Fetch-Site`, remove CORS headers, and add
  `Content-Security-Policy: sandbox` and `nosniff`. Torrents can contain web pages, and this address also holds the
  Stremio sign-in.
- Casting uses the streaming server's network address directly, so it may be blocked. It hasn't been tested.
- Don't serve UI files with permanent caching. The service worker is turned off because it showed old UIs after
  updates. `/service-worker.js` removes the old one, and `startURL` is different for each build. The Docker build
  commits the patched source, so asset addresses change too.
- Links can contain debrid keys. Never log, save or include them in errors.
- Linux uses `--url ADDRESS`. Windows and the old Qt app use `--webui-url=ADDRESS`. If Stremio is already open, it
  ignores a new UI address. `run` then only shows its window or passes on a link.
- Keep the launcher running until Stremio exits, even if its terminal closes, or Stremio loses its UI.

### Installer

- **`install` and `uninstall` reopen Stremio only if it was already open**, by the user's choice. Otherwise they must
  not open it. `addon` always opens Torrentio's install page. All three close an open Stremio first.
- After `uninstall`, open the normal app **without a UI address**, because the launcher is gone. If Stremio is open but
  its program can't be found, stop before closing it. If it's closed, uninstalling must work even without Stremio.
- `install`, `addon` and `uninstall` start Stremio **fully detached from the terminal**, by the user's choice: in its own session,
  with no input or output. Then they check that the launcher started (or Stremio, after `uninstall`), because errors
  aren't shown. `addon` starts
  itself with `-foreground`, which must stay there, or it would keep starting new copies. `run` stays in the terminal.
- Check everything possible before closing Stremio, and reopen it even if installing or uninstalling fails.
- Ask Stremio to quit, and force it only if that fails. On the Flatpak, use the `quit` action: closing the window can
  leave it in the tray. Then wait for ports 11580 and 11470. If the old streaming server is still running, the new one
  uses another port and videos don't play.
- **Replace Stremio's shortcut instead of adding another one**, by the user's choice. Save the original once and
  restore it on uninstall. An empty backup means there was no file. Don't overwrite a Linux shortcut changed since then.
- Never change Stremio's own files. On Linux, a user shortcut with the same ID overrides the system one. It needs
  `DBusActivatable=false`, or the desktop skips `Exec`. Keep `MimeType` and `%u` for `stremio://` links.
- On Linux, uninstalling leaves a **link to the system shortcut** in the user's folder. Don't simply delete our file.
  GLib's search index for each folder leaves out shortcuts that were overridden when it was built. Removing the override
  doesn't rebuild the system folder's index, so GNOME's app grid shows Stremio but search doesn't. This affects anyone
  who logs in with BetterTorrentio installed. Don't use a copy: it would go out of date and outlive Stremio. The
  installer must not save this link as the user's original.
- Test shortcut changes in GNOME Shell itself (`--headless --unsafe-mode` in a container, using `Shell.AppSystem.search`
  and `lookup_app` through `Eval`), and start it **with BetterTorrentio already installed**. `Gio.AppInfo.get_all()`
  and new processes don't show this bug.
- macOS gets a separate `.command` file, because the Dock and Launchpad open the app itself.

## Known Stremio messages

These come from Stremio Flatpak 1.3.0 and don't mean playback failed. Keep them visible, so real errors aren't hidden.
Only Node's deprecation warnings are turned off, with `NODE_NO_WARNINGS=1`.

| Message | Cause |
|---|---|
| `Error: stream ended` at startup (`server.js`, `onFinished`) | A failed hardware video conversion check. Reproduced with Stremio's server alone |
| `TypeError: undefined is not a function` at startup | The app sends a message before any page starts loading. Reproduced in WebKitGTK with a blank page. **Changing the UI can't fix it** |
| `Cannot load libcuda.so.1` | The NVIDIA conversion check, without NVIDIA's CUDA library |
| `sub-bold: Unsupported` | Printed when the mpv player starts. Likely an unsupported subtitle property |
| `Failed to populate properties cache` (`portal.Request`) | Likely a desktop request that had already closed. Not reproduced |

## Git and licensing

- Commit or push only when asked. Ask separately before a force push.
- Keep commits grouped by purpose. The original Torrentio server code was deliberately removed from the history, so
  don't bring it back.
- Everything outside `client/` uses MIT. `client/` must stay GPL-2.0 because it modifies stremio-web. The built programs
  include it, so sharing them means following GPL-2.0.
