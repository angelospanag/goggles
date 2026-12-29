# Goggles

A cross-platform client for GOG.com in Go, with a native UI drawn by [MyGo](https://mygo.run/docs).
Built from scratch, with its own download and manifest engine.

## Commands

Tools are pinned in `mise.toml` (Go, golangci-lint, buf) or as Go tools in `go.mod`, run with
`go tool`: govulncheck, and MyGo's CLI and `protoc-gen-go`, which must each match a library the
code imports.

```bash
mise run test                     # go test ./... -race -count=1; needs no display server
mise run lint                     # golangci-lint run ./..., then go tool mygo vet .
mise run fmt                      # golangci-lint fmt ./... (gci, gofmt, gofumpt, goimports, golines)
mise run vuln                     # go tool govulncheck ./...
mise run deps                     # go get -u ./... and go get -u tool, then go mod tidy
mise run dev                      # the desktop app with live reload
mise run build                    # Goggles.app and a .dmg under build/<os>-<arch>/
mise run generate                 # regenerate internal/galaxy/pb from its .proto files (buf)

go run ./cmd/goggles              # the desktop app, unpackaged
go run ./cmd/goggles-cli help     # dev harness; flags may follow the arguments
go run ./cmd/goggles-cli login    # OAuth: paste back the redirect URL
go run ./cmd/goggles-cli library -dump ./fixtures
go run ./cmd/goggles-cli builds <productId> -os windows|osx|linux
go run ./cmd/goggles-cli manifest <productId> -depots      # fetch + outline v2 manifests
go run ./cmd/goggles-cli securelink <productId>
go run ./cmd/goggles-cli chunk <productId> <compressedMd5> # download + verify one chunk
go run ./cmd/goggles-cli download <productId> -os linux    # a Linux version, from its installer
go run ./cmd/goggles-cli details <productId> -extra <n> -out <dir>
go run ./cmd/goggles-cli galaxy-service -capture ./galaxy  # log what a game asks Galaxy for
go run ./cmd/goggles-cli saves <productId> -os osx -download
go run ./cmd/goggles-cli saves <productId> -os osx -sync -keep local|cloud
go run ./cmd/goggles-cli setup <productId> -dry-run -force # apply a Windows build's install script
```

Before handing work over: `mise run fmt && mise run lint && mise run test`. CI
(`.github/workflows/ci.yml`) runs lint, govulncheck, tests and a packaged build on macOS, Linux and
Windows, and lint and govulncheck weekly. Pushing a tag `vX.Y.Z` publishes a GitHub release with the
macOS, Windows and Linux packages (`.github/workflows/release.yml`); the tag must match `version` in
`mygo.json`. Push only the tag: the workflow creates the release itself, and fails if one already
exists for it.

**`goggles-cli` is a development harness, not a product.** It exists for what the desktop app
cannot do — capturing raw responses with `-dump`, outlining undocumented blobs with
`manifest -depots`, isolating failures (`play -dry-run` proved launch resolution right while the
launch itself was wrong), and running headless. It is also the second consumer of the core
packages, which keeps them free of the UI. It owes the app no feature parity and needs no polish.

Games go to `-library` (default: the library folder from Settings, else `~/Games/Goggles`, the same
root the desktop app uses) so `download`, `play` and `uninstall` agree. `-out` is only for manifest
and API dumps.

`-dump <dir>` writes every response to disk. Access tokens, refresh tokens, session ids, the client
secret and the authorization code are redacted from bodies and URLs by `dump.Transport`, but
**dumps still contain the user's email, account id and owned library — never commit them.**
`/fixtures/` and `/galaxy/` are git-ignored for that reason.

## Layout

```
cmd/goggles/           the desktop app: makes the session and the window, nothing else
cmd/goggles-cli/       the dev harness
internal/
  desktop/             MyGo UI — sign-in, then a top bar over Library, Downloads and Settings
                       app, home, login, library(_view), game(_view), jobs (download queue),
                       queue_file, downloads_view, saves, sessions (play sessions), settings, problems
                       (the error screen), theme, format
  session/             the composition root: every client and record, wired once; DefaultDir
  gog/                 what every GOG client shares: hosts, StatusError, GetJSON
    auth/              OAuth2, token Store (file or memory), Transport that signs requests
    account/           embed.gog.com — owned library, userData, gameDetails, extras
    catalog/           api.gog.com/v2/games — store text, screenshots, system requirements
    contentsystem/     builds, secure links, CDN, meta blobs
    products/          api.gog.com/products — offline installers, their links and checksums
    gameplay/          gameplay.gog.com — achievements, stats, sessions (Galaxy's and the game's token)
    remoteconfig/      remote-config.gog.com — where each game keeps its saves, per platform
    cloudstorage/      cloudstorage.gog.com — cloud saves (OpenStack Swift)
    gogtest/, cloudstorage/cloudstoragetest/   fakes for tests
  library/             Game, Sync, Cache (library.json), LocalState (games.json), BoxArt, StatsCache
  manifest/            Resolver → Build (files, chunks, offsets); RelativePath
  download/            Engine — parallel, resumable, verified; Links (secure-link cache); DownloadFile
  linux/               Installers — games' Linux versions, unpacked from GOG's offline installers
  install/             Library (layout, Scan), Info (goggame-{id}.info), Unfinished,
                       Uninstall, RemoveFiles, CheckUpdate, Compare (build diff)
  launch/              Start, ResolveInstall; Runner (CrossOver, Wine), FindRunners, Preferences,
                       SplitCommandLine, NeedsRosetta
  setup/               Windows install scripts: Script, Installer, RegistryFile, ini, Paths,
                       Environment (Wine or Native), Records
  cloudsave/           Syncer, Locations, the planner and record, Snapshots
  galaxy/              the local Communication Service: Server, Service, Host, ledger; pb/ is generated
  playtime/            Reporter — reports sessions, queues them offline (playtime.json)
  settings/            Settings, Store (settings.json), Units (sizes and rates)
  atomicfile/          atomic writes of the small files in the data folder
  dump/                credential-redacting response dumps (the CLI's -dump)
```

**The one hard rule: only `internal/desktop` and `cmd/goggles` import MyGo.** That keeps the
tests headless and the download engine off the UI thread. No linter checks it.

One package per GOG host is deliberate: each host speaks its own JSON dialect (embed is camelCase
with snake_case exceptions, content-system is snake_case, api.gog.com is HAL), and `account.Product`
and `catalog.Product` are different things. They are reconciled in `library`, never shared.

## Conventions

- **Idiomatic Go.** No `Manager`/`Helper`/`Impl` names, no `I`-prefixed
  interfaces, no `GetX` getters, no constructors for types whose zero value or a literal works.
  Name by what a thing is in its package: `download.Engine`, `install.Library`, `cloudsave.Syncer`.
- **No interface until there are two implementations** or a test needs a fake: `auth.Store`,
  `launch.Runner`, `setup.Environment`, `setup.Action`, `galaxy.Handler`, `desktop.downloader`.
  Interfaces are declared where they are used.
- **A little repetition beats a catch-all helper.** Do not write utility functions that accept many
  types of parameter, whether through `any`, generics or a pile of options, least of all around HTTP
  calls. Each caller builds its request and decodes the answer with its own concrete types, so the
  call site shows what is sent and read; what is shared takes plain types, as `gog.GetJSON` returns
  `[]byte`. `any` is for `Printf`-style arguments and JSON of unknown shape (`dump`).
- **Errors** are wrapped with `%w` and a prefix naming the step (`"recording the install: %w"`);
  failures callers branch on are sentinels or types (`auth.ErrNotSignedIn`, `*gog.StatusError`,
  `galaxy.ErrRefused`) checked with `errors.Is`/`errors.As`.
- **`context.Context` comes first** in anything that does I/O. The desktop package keeps lifetime
  contexts in a few structs (the signed-in home, an open game page), cancelled on sign-out or close,
  because MyGo's handlers take no context.
- **Clients take an `*http.Client`** and nothing else (`account.New(c)`); signing, dumping and
  retries are `http.RoundTripper`s chained by `session`. Code that needs the time takes it as an
  argument or a `now func() time.Time`, so tests can pin it.
- **Tests use the standard library only**: table-driven where it fits, `gogtest`'s stub transport
  and `cloudstoragetest`'s fake Swift container, no mocking or assertion libraries.
- **Formatting is the linter's**: gci, gofmt, gofumpt, goimports and golines.
  `mise run fmt` fixes it. `-race` always.
- **Current Go idioms**: golangci-lint's `modernize` fails lint where the language or standard
  library now has a simpler form; `golangci-lint run --fix` applies it.
- **Comments are succinct:** one line where it will do, saying *why*, particularly where code works
  around a GOG quirk. Skip the ones that restate the code.
- **Every package has a package comment** that says what it does, names its main types, and gives any
  rule its callers must follow.

### MyGo UI rules (internal/desktop)

- **Signals belong to the main thread.** A goroutine does the I/O and hands results back with
  `post` (`ui.Current().Post`, captured once in `App.View`); it never reads or writes a signal.
  Every model's methods run on the main thread unless their comment says otherwise.
- **Write signals only in event handlers or a `ui.Watch`'s apply** — never while a view builds, in a
  memo or in an effect. `go tool mygo vet .` reports writes in a view's body; that is why `App.View`
  gives the first screen as the signals are made and posts the home's start-up work.
- Handlers do not track reads, so they need no `ui.Untrack`. Menus are built when opened and read
  with `Peek`.
- Shared styles are `s.Of(...)` values in a `var` block. `s.Wrap` wraps a row's *children*; text
  wraps on its own, and `s.SingleLine(true)` keeps it to one line with an ellipsis.
- Places (Library, Downloads, Settings) stay mounted and are hidden with `.Hidden(...)`, so the
  library keeps its scroll and open page.
- UI tests drive the real views with `ui.NewTester` over a session in a temp dir with an offline
  transport (`app_test.go`), and fail on `tt.Untracked()`. They pin `App.goos` to `darwin`, so a
  page picks the same version on every CI machine; a test of Linux behaviour sets it to `linux`.
  `tt.Image()` renders a frame to PNG, which is the quickest way to check a layout.

## GOG notes

[`docs/gog-api.md`](docs/gog-api.md) records how GOG's undocumented APIs behave and how Goggles deals
with them. **Read the section for the area before changing it**, and add what you learn there:

| Changing | Read |
|---|---|
| Sign-in, hosts, any `gog/` client | the introduction, "Quirks confirmed against live responses" |
| `manifest`, `download`, `contentsystem` | "Generation 2 manifests", "Downloading chunks" |
| `launch` | "Launching", "Windows builds on macOS/Linux" |
| `galaxy`, `gameplay`, `playtime` | "Achievements" |
| `cloudsave`, `cloudstorage`, `remoteconfig` | "Cloud saves" |
| `linux`, `products` | "Linux versions" |
| `install`, updates | "Install layout, updates and uninstalling" |
| `setup` | "Install scripts and support files" |
| `library`, `catalog`, the game page | "Library cache", "The game page", "Extras and DLC" |

### Rules that protect the user's games, saves and account

- **Saves:** a sync never deletes a file on either side. A real conflict waits for the user's choice.
  Snapshots are taken before and after any sync that moves a file, downloads are written beside their
  target and renamed, and the sync record is kept per bottle (`Locations.Scope`).
- **Installs:** `install.Unfinished` is marked before the first byte and cleared only once everything,
  removals included, is done; otherwise a hollow install reads as playable. A Linux version's info file
  is written last instead. An update deletes old files only after the download completes.
- **Deleting:** `install.Uninstall`'s guards (strictly inside the library root, not a symlink, holds
  that product's info file) stay in `install`, so the CLI has them too.
- **GOG's input is untrusted:** paths from manifests, info files, scripts and cloud names go through
  `manifest.RelativePath` or their package's own check, and `..` is refused. Nothing in a Linux
  installer is run.
- **Tokens** go only to GOG's own hosts, never to the CDN. Calls signed with a game's token stay outside
  `auth.Transport`, which would swap in Galaxy's.
- **DLC the account does not own** is filtered out with `manifest.Options.Owned` before downloading.

## The desktop app

`internal/desktop` is one package: `App` (sign-in or home), `home` (the top bar and everything that
outlives a screen: the download queue, cloud-save syncs, play sessions), and a model plus view per
place. ⌘1–3 and ⌘, switch places; shortcuts are registered with `ui.Shortcut` at the home.

- **Look:** the icon's violet `#5B3FD0` as accent, amber `#F2A33A` for what wants attention,
  violet-tinted surfaces, pills for navigation; light and dark themes in `theme.go`. Game pages are
  always dark (`ui.Themed`).
- **Library:** `ui.GridView` with a 176 pt minimum cell and fixed row height, so covers crop slightly
  as columns widen; a list view; filters, genres and sorting. Covers are `netimage` images (memory
  and disk cache, throttled) of the catalogue's box art, falling back to the tile art.
- **Downloads** (`jobs`): one at a time, in an order the user can change (drag, or the row's
  buttons), kept in `downloads.json` with the exact build so a restart restores the queue — paused,
  so launching never starts a download unasked. Pause cancels and keeps the job; the engine's resume
  does the rest. Speed counts network bytes only, and the bar never moves backwards while a resume
  re-hashes.
- **Settings** (`settings.json`): library folder (the CLI follows it), MiB or MB, theme, snapshots to
  keep, default Windows runner (`runners.json`). Changes apply at once.
- **The error screen** (`problems`): install, launch and setup failures show full-window with Copy
  details / Copy log, and are appended to `logs/errors.log`. Expected failures (offline, refused
  sign-in) stay inline. Panics are not caught globally.
- **Not yet verified in a running app:** whether ⌘V works in the embedded web view sign-in. macOS
  needs an Edit menu for it; MyGo provides a default one.

Tokens are a plaintext JSON file (`tokens.json`, mode 600) in the data folder —
`~/Library/Application Support/Goggles/` on macOS, `~/.config/Goggles/` on Linux, `%AppData%\Goggles\`
on Windows (`session.DefaultDir`). MyGo's `Secrets` (Keychain and equivalents) could replace it
behind `auth.Store`, at the cost of signing in again.
