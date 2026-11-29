# BetterTorrentio

BetterTorrentio adds filters and sorting for [Torrentio](https://torrentio.strem.fun) results to
[Stremio](https://www.stremio.com)'s stream list. Narrow down the results without reconfiguring or reinstalling the
addon.

## Features

- **Filter** by maximum size, minimum seeders, quality, format (REMUX, HDR, Dolby Vision, 3D) and language.
- **Sort** by quality, size or seeders.
- **Save your defaults**, with separate size limits for movies and series.
- **See changes immediately**, without reloading the results.
- Leaves results from other addons unchanged.

## How it works

```mermaid
flowchart LR
    Shortcut[Stremio shortcut] --> Launcher[BetterTorrentio launcher]
    Launcher -->|opens| App[Stremio app]
    App -->|loads the UI and sends streaming requests| Local[Launcher's local server]
    Local --> UI[Patched Stremio UI]
    Local --> Streaming[Stremio's streaming server]
```

Stremio's desktop app displays a web-based UI, which is open source as
[stremio-web](https://github.com/Stremio/stremio-web). BetterTorrentio has three parts:

1. **A patched UI.** The build adds the filter panel to stremio-web. The panel reads details such as size and quality
   from the text of Torrentio's results, then filters and sorts them on your computer.
2. **A launcher.** It makes the patched UI available only to your computer, at `http://127.0.0.1:11580`, and tells
   Stremio to load it. It also passes streaming requests to Stremio's own streaming server.
3. **An installer.** It adds the launcher and replaces Stremio's shortcut on Linux and Windows, so you can open Stremio
   as usual.

The launcher and installer are a single program, which also contains the patched UI. The Stremio app, the Torrentio
server and your Torrentio settings aren't changed.

## Supported platforms

| Platform | Support |
|---|---|
| Linux | Supported |
| Windows | Experimental |
| macOS | Experimental: some versions of Stremio may ignore the patched UI |
| Android, iOS and TV | Not supported |

## Build

You need [Git](https://git-scm.com), [Docker](https://docs.docker.com/get-docker/) and an internet connection. On
Windows, use WSL.

```sh
git clone https://github.com/noamKasper/BetterTorrentio.git
cd BetterTorrentio
./build.sh
```

This runs the tests and creates programs for Linux, Windows and macOS in `dist/`. The first build also downloads
stremio-web to `../stremio-web`. To use an existing copy instead, run `STREMIO_WEB=/path/to/stremio-web ./build.sh`.

The default is stremio-web v5.2.0. To build another version, add its Git tag:

```sh
./build.sh v5.1.0
```

Versions before v5.1.0 aren't supported. The build stops if the patches don't fit the version you choose.

## Run

### 1. Install BetterTorrentio

[Install Stremio](https://www.stremio.com/downloads) first, then run the program for your system. If Stremio is open, the
installer closes it and reopens it when finished, so stop any video first. Use `amd64` for Intel or AMD processors, or `arm64` for ARM, including Apple
silicon.

| System | Program |
|---|---|
| Linux | `./dist/bettertorrentio-linux-amd64` |
| Windows | Open `dist\bettertorrentio-windows-amd64.exe` |
| macOS | `./dist/bettertorrentio-darwin-arm64` |

Windows or macOS may show a warning because the programs aren't signed. Only run a program you built yourself or got
from someone you trust.

### 2. Open Stremio

- **Linux:** open **Stremio** as usual.
- **Windows:** open **Stremio** from the Start menu or desktop. Keep the minimized launcher window open while you use
  it. Pinned taskbar icons may still open the original UI.
- **macOS:** open `BetterTorrentio.command` in the `Applications` folder inside your home folder.

You may need to sign in the first time.

### 3. Add Torrentio

Skip this step if you already have Torrentio. Otherwise, run the same program with `addon`. It opens Torrentio's install
page in Stremio, restarting Stremio if it's already open. You can then close the terminal:

```sh
./dist/bettertorrentio-linux-amd64 addon
```

In Stremio, choose **Install**:

<img src="docs/images/install_addon.png" width="720"
     alt="Torrentio's install page in Stremio, with the Install button at the bottom right">

### 4. Use the filters

Open a movie or episode and choose **Torrentio filters** above the results. The numbers on the button show how many
results are visible, such as `24 / 86`.

<table>
  <tr>
    <th width="33%">General</th>
    <th width="33%">Languages</th>
    <th width="33%">Sort</th>
  </tr>
  <tr>
    <td valign="top"><img src="docs/images/general_filter.png" width="240"
        alt="General tab, with maximum size, minimum seeders, qualities and formats to hide"></td>
    <td valign="top"><img src="docs/images/languages.png" width="240"
        alt="Languages tab, with None, English and a list of other languages"></td>
    <td valign="top"><img src="docs/images/sort.png" width="240"
        alt="Sort tab, with Torrentio order, quality, size and seeder options"></td>
  </tr>
  <tr>
    <td valign="top">Set the maximum size and minimum seeders, and choose qualities and formats.</td>
    <td valign="top">Choose which languages to show. With none selected, all results are shown. <b>None</b> means no
        language is listed.</td>
    <td valign="top">Choose the order of the results.</td>
  </tr>
</table>

Torrentio usually doesn't label results that are only in English, so select both **None** and **English** to include
them.

Changes apply to the current movie or series. **Save as default** uses them for other titles too. **Use my default**
restores your saved settings, and **Show all** clears the filters.

### Update or uninstall

To update, get the latest code, build it and run the new program:

```sh
git pull
./build.sh
./dist/bettertorrentio-linux-amd64
```

To uninstall BetterTorrentio and restore Stremio's original shortcut, run the command below. If Stremio is open, it
closes and then reopens without the filters:

```sh
./dist/bettertorrentio-linux-amd64 uninstall
```

Uninstall BetterTorrentio before uninstalling Stremio.

### Other commands

Add these after the program name:

| Command | What it does |
|---|---|
| `run` | Opens Stremio with the filters and shows its messages in the terminal |
| `serve` | Makes the UI available to a browser on this computer. Torrents still need Stremio's streaming server |
| `addon -torrentio URL` | Opens the install page for your own Torrentio link |
| `addon -foreground` | Opens the install page, but stays in the terminal and shows Stremio's messages |
| `install -stremio PATH` | Installs using a Stremio program that wasn't found automatically |
| `help` | Shows all commands and options |

**Torrentio links can contain a debrid API key.** Don't share them. If yours has a key, paste the link into Stremio's
addon screen instead of using `-torrentio`, which can save it in your terminal history.

## Limitations

- BetterTorrentio can't show results that your Torrentio settings have already removed. You can change those settings,
  including providers and debrid, on [Torrentio's configuration page](https://torrentio.strem.fun/configure).
- Results with an unknown size or seeder count aren't hidden by those filters. The minimum seeders filter doesn't apply
  to debrid results.
- Languages that share a flag, such as Hindi, Tamil and Telugu, can't be filtered separately.
- **Resume** and automatic next-episode playback may use a result that your filters hide.
- Defaults are saved on each device and don't sync.
- Casting may not work. Custom streaming servers may not work either, and Stremio's own server must use its default
  port (11470).

## License

BetterTorrentio uses the [MIT License](LICENSE), except for `client/`, which modifies stremio-web and uses its
[GPL-2.0 license](client/LICENSE.md). The built programs include stremio-web, so sharing them means following GPL-2.0,
including its source code requirements.

BetterTorrentio is unofficial and isn't affiliated with Stremio or Torrentio.
