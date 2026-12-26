<p align="center">
  <img src="resources/goggles.svg" alt="Goggles logo" width="128" height="128">
</p>

<h1 align="center">Goggles</h1>

<p align="center">
  <a href="https://github.com/angelospanag/goggles/actions/workflows/ci.yml"><img src="https://github.com/angelospanag/goggles/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="License: MIT"></a>
  <a href="https://go.dev"><img src="https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&amp;logoColor=white" alt="Go 1.27"></a>
  <a href="https://mygo.run"><img src="https://img.shields.io/badge/UI-MyGo-5B3FD0" alt="MyGo native UI"></a>
  <img src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-lightgrey" alt="Platforms: macOS, Linux, Windows">
</p>

A fast, native, cross-platform client for [GOG.com](https://www.gog.com) — written in Go with
[MyGo](https://mygo.run)'s native UI, and built from scratch down to the download and manifest engine.

> **Status: early.** Goggles has been tested on macOS and Windows against the real GOG API: the
> library, downloading, updating and playing games, cloud saves, achievements and stats. It also runs
> on Linux (Ubuntu 26.04, ARM), where it installs games' Windows versions and, newer and less tried,
> their native Linux versions. Playing games on Linux has yet to be tried.

<table>
  <tr>
    <td width="50%"><img src="docs/screenshots/library.jpg" alt="Your GOG library in Goggles: a grid of cover art with search, genre filter and sorting"></td>
    <td width="50%"><img src="docs/screenshots/library-light.jpg" alt="The same library in the light theme"></td>
  </tr>
  <tr>
    <td align="center">Your library, with search, genres and sorting</td>
    <td align="center">The light theme</td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screenshots/game-page.jpg" alt="A game's page: title, genres and description over the game's art, a screenshot carousel, and an Info tab with developer, release date, time played and recent achievements"></td>
    <td width="50%"><img src="docs/screenshots/achievements.jpg" alt="The Achievements tab: every achievement as a card with its rarity and when it was earned, locked and hidden ones dimmed"></td>
  </tr>
  <tr>
    <td align="center">A game's page — store details, screenshots and play time</td>
    <td align="center">Achievements, as GOG has recorded them</td>
  </tr>
</table>

## Why

[Heroic Games Launcher](https://heroicgameslauncher.com) is a mature, full-featured launcher for GOG
and other stores, and a great choice if you want something proven. Goggles is a smaller project with a
different goal: to build the whole stack in Go, from the download engine to a native UI, in a single
binary. It owes a lot to the community's work on GOG's APIs, including Heroic,
[gogdl](https://github.com/Heroic-Games-Launcher/heroic-gogdl) and
[Comet](https://github.com/imLinguin/comet).

## Install

Download Goggles from the [latest release](https://github.com/angelospanag/goggles/releases/latest):

- **macOS** (Apple silicon and Intel): open the `.dmg` and drag Goggles to Applications. The app is
  not notarized, so macOS refuses to open it the first time: choose **Open Anyway** in System
  Settings → Privacy & Security.
- **Windows** (Intel and AMD): run the `goggles-setup-…-amd64.exe` installer. If SmartScreen warns
  that the app is unrecognised, choose **More info → Run anyway**.
- **Linux** (Intel, AMD and ARM): install the `.deb` or `.rpm` for your distribution, or unpack the
  `.tar.gz` and run its `install.sh`, which installs Goggles for your user in `~/.local`.

## Building from source

Goggles needs Go 1.27 and a few tools, all pinned in [`mise.toml`](mise.toml). With
[mise](https://mise.jdx.dev) installed:

```bash
git clone https://github.com/angelospanag/goggles.git
cd goggles
mise install        # Go, golangci-lint, buf

mise run dev        # run the desktop app, reloading as the code changes
mise run build      # build Goggles.app and a .dmg (or this platform's app) under build/
mise run test       # the tests, with the race detector; no display server needed
mise run lint       # golangci-lint, and MyGo's checks of the UI code
```

Without mise, any Go 1.27 works for running and testing: `go run ./cmd/goggles` and
`go test ./...`.

## Signing in

The desktop app signs in inside its window, in the system's own web view, and finishes on its own.
If that doesn't work for you — or GOG serves a CAPTCHA the embedded view can't handle — choose
**Sign in with your browser instead**: GOG's page opens in your browser, and when it lands on a
blank-looking `embed.gog.com` page, copy the whole address and paste it back into Goggles.

## Your data

Goggles keeps your sign-in, library cache, download queue and save records in one folder:
`~/Library/Application Support/Goggles` on macOS, `~/.config/Goggles` on Linux and
`%AppData%\Goggles` on Windows. The sign-in tokens (`tokens.json`) are stored as plain text, readable
only by your user account.

## Playing Windows games on macOS and Linux

Many GOG games only ship for Windows. Goggles can run them through a compatibility layer you already
have installed — much like Heroic's per-game "Wine version":

- **[CrossOver](https://www.codeweavers.com/crossover)** (on macOS) — every bottle you have is offered
  separately, so different games can live in different bottles.
- **Wine** — any `wine` on your `PATH`, from Homebrew, or from the Wine Stable / Devel / Staging
  app bundles. Goggles keeps its own prefix for it, in its data folder.

On Linux, a game with a Linux version of its own installs that one unless you choose **Windows** next
to Install.

Install the Windows build as usual, then pick a runner with **⚙** on the game's page and press Play.
Each game remembers its own choice, and new games start with the default from Settings, or the last
one you picked.

Before Play, Goggles applies the game's install script in that bottle: the registry keys, settings
files and support files GOG Galaxy would set up. Some older games refuse to start without them;
Disney's Hercules asks you to "Run SETUP from the CD". This happens the first time, after an update,
and when you move a game to another bottle, and its steps are logged to `logs/<game id>-setup.log`.

Goggles drives these tools; it doesn't install them, create bottles, or set up a game's
redistributables (DirectX, Visual C++ runtimes). If a game starts and then complains about a missing
DLL, install the runtime into its bottle from CrossOver.

On Apple Silicon, Windows games (and Intel-only Mac games) need Rosetta. If it isn't installed, the
game's page says so before you press Play, with the command that installs it.

## Games' Linux versions

GOG offers Linux versions only as offline installers: one large `.sh` file each. Goggles downloads
that file, checks it, and unpacks the game from it without running it.

A game installs as one version at a time. When it has both, choose **Linux** or **Windows** next to
Install; to switch later, uninstall it first.

- An update downloads the whole installer again, not only what changed. Your saves and any files you
  added to the game's folder stay.
- While installing, a game needs room for both the installer and the unpacked game. The installer is
  deleted afterwards.
- DLC comes in installers of its own, which Goggles doesn't install yet.
- Cloud saves aren't synced for Linux versions yet.
- GOG's Linux versions are generally built for Intel and AMD processors, so they don't run on ARM.

## Achievements

Games launched from Goggles unlock achievements on GOG, the same as from GOG Galaxy — for native
builds and for Windows games in CrossOver, where a game in a bottle reaches Goggles directly.

Goggles does this with its own version of the background service games expect GOG Galaxy to run, so
there is nothing else to install. Achievements earned offline are kept, and reach GOG the next time you
play that game online. Stats and play time are reported too.

Only one program can answer games at a time. If GOG Galaxy or
[Comet](https://github.com/imLinguin/comet) is running, it answers instead, so quit it if achievements
don't appear.

The message formats come from the community's reverse-engineered
[gog_protocols](https://github.com/Yepoleb/gog_protocols) (public domain), checked against real game
traffic.

## Cloud saves

Games whose saves GOG keeps in the cloud sync them through Goggles, using the same cloud storage and
format as GOG Galaxy, so the two share saves.

- **Pressing Play** brings down anything newer from the cloud before the game starts.
- **Quitting the game** sends what it saved up to the cloud, even if you've gone back to the library
  in the meantime.
- **If saves changed both here and in the cloud** since the last sync, the game waits while you
  choose **Keep this computer's** or **Keep the cloud's**. Saves that are identical on both sides
  never ask.
- **Sync now** on the game's page syncs by hand.

Goggles never deletes a save on either side. Before and after every sync that changes anything, it
keeps a snapshot of the game's saves on this computer; **Restore saves…** in the game page's **⋮**
menu puts one back. Some games have cloud saves on one platform but not another: The Coma 2 has them
on Windows but not on macOS.

Windows games in CrossOver or Wine sync too. Their saves live inside the bottle (or Wine prefix) you
picked, so moving a game to another bottle gives it that bottle's saves; the next sync brings the
cloud's copy into it.

## Contributing

[`AGENTS.md`](AGENTS.md) has the code's layout and conventions, and [`docs/gog-api.md`](docs/gog-api.md)
everything learned about GOG's undocumented APIs. `go run ./cmd/goggles-cli help` lists the commands of
the development harness, which drives the same code from a terminal. Its `-dump` option saves GOG's
responses, which contain your email, account id and owned library: never commit them.

## Roadmap

- [x] OAuth2 login, token storage and refresh; sign-in inside the window
- [x] Library sync, cached so the last one shows instantly at launch
- [x] Manifest resolution against GOG's undocumented generation 2 manifests
- [x] Download engine — parallel, resumable, checksum-verified — with a reorderable queue
- [x] Launch native builds, and Windows builds through CrossOver (any bottle) or Wine
- [x] Install scripts for Windows builds, applied in their bottle before Play
- [x] Updates that download only what changed and remove files the new version dropped
- [x] Cloud saves compatible with GOG Galaxy, with snapshots to restore from
- [x] Achievements, stats and play time reported to GOG
- [x] Tested on macOS and Windows against the real GOG
- [x] Run on Linux
- [x] Install games' Linux versions from GOG's offline installers
- [ ] Play them on a real Linux PC, and install their DLC
- [ ] Dependencies and redistributables (DirectX, Visual C++ runtimes)
- [ ] Older games that only have generation 1 builds
- [ ] Delta patching with GOG's own patch files
- [ ] Tokens in the system keychain
- [ ] Creating CrossOver bottles and managing Wine builds; Proton on Linux

## Notes

Goggles uses GOG's unofficial API, documented by the community at
[gogapidocs](https://gogapidocs.readthedocs.io/en/latest/). It is not affiliated with, endorsed by,
or supported by GOG.com or CD PROJEKT.

## License

[MIT](LICENSE)
