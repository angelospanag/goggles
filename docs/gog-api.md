# GOG API notes

How GOG behaves, mostly undocumented, and how Goggles deals with it. The conventions and the rules
every change must keep are in [`AGENTS.md`](../AGENTS.md).

Reference: https://gogapidocs.readthedocs.io/en/latest/ — community-maintained, incomplete, and
occasionally wrong about details. Verify against a real response before trusting it.

**Where things were confirmed.** "Captured" and "confirmed" below are about how GOG behaves: they
come from live responses, and the tests are built from those captures. They do not say that Goggles
has run the whole path for real. It has on macOS and Windows (2026-12-17), achievement unlocks,
updates, save conflicts and restoring a snapshot included. On Linux
(Ubuntu 26.04.1, ARM, in a VM) sign-in, the library, game pages and installing a Windows build
work; playing, and everything that follows from it, is not confirmed there.

Hosts (`gog` package): `auth` (OAuth2), `embed` (owned library — legacy), `api` (product metadata),
`content-system` (build lists), `cdn` (manifests, depot chunks), plus `gameplay`, `remote-config`
and `cloudstorage`.

The client id/secret in `auth` are Galaxy's own, published in the docs above. GOG issues no
third-party client registrations, so every community client uses them.

**`redirect_uri` is validated, so the redirect cannot be moved.** Tested 2026-08-12: `auth.gog.com`
forwards any `redirect_uri` to `login.gog.com`, which makes it look permissive, but after a real
sign-in GOG answers `{"error":"redirect_uri_mismatch", …}` for `http://localhost:<port>/callback`
and custom schemes alike. Only Galaxy's registered
`https://embed.gog.com/on_login_success?origin=client` works. That rules out an RFC 8252 loopback
listener and any `goggles://` handler. Capturing the code therefore means observing a browser: the
desktop app embeds MyGo's `WebView` and takes the code from the address GOG redirects to
(`OnWillNavigate`/`OnDidNavigate`); the CLI, and the app's "sign in with your browser instead",
ask the user to paste the redirect URL (`auth.CodeFromRedirect`).

The web view identifies as Safari — WebKit's own user agent plus `Version/<installed Safari>
Safari/605.1.15` as a suffix, never a made-up whole string. GOG serves a CAPTCHA more readily to a
browser it does not recognise, and its login sits behind a Cloudflare check that refuses a user
agent at odds with the engine (which broke Heroic's GOG sign-in in 2.22.4).

## Generation 2 manifests (captured, not documented)

The docs only cover generation 1. Generation 2 — what Galaxy uses for modern builds — was captured
with `manifest -depots`. Generation 1 builds are not supported yet.

Metadata blobs are zlib-compressed JSON, sharded by hash: `/content-system/v2/meta/{h0..2}/{h2..4}/{hash}`
(`contentsystem.MetaURL`, `Inflate`). Build links point at `gog-cdn-fastly.gog.com`; follow
`build.link` rather than rebuilding the URL.

A build blob (`version: 2`) holds `baseProductId`, `platform`, `buildId`, `installDirectory`,
`clientId`/`clientSecret` (per-game Galaxy credentials, used for achievements and cloud saves),
`products[]`, `tags[]`, `scriptInterpreter`, an `offlineDepot`, and `depots[]`. Each depot entry has
`manifest` (the hash of a second blob), `size`, `compressedSize`, `productId`, `languages[]`
(`"*"` or e.g. `"en-US"`) and sometimes `osBitness[]` — so language and bitness selection happen at
depot granularity, before any file is fetched.

A depot blob is `{depot: {items[], smallFilesContainer}, version: 2}`. Each item is
`{path, type: "DepotFile", sha256, flags[] (e.g. "executable", "support"), chunks[]}`, and each chunk
is `{md5, size, compressedMd5, compressedSize}` — 10 MiB uncompressed per chunk.

**A build can span several products.** Baldur's Gate II: Enhanced Edition (`1207666373`) ships four
depots of its own and three of a DLC listed in the same manifest's `products[]`. GOG answers
**403 Forbidden** on `secure_link` for anything the account has not bought, so `manifest.Options.Owned`
filters those depots out before the engine can ask. The base product is always kept. The owned set
must come from `user/data/games`: `account/getFilteredProducts`, which fills the library, leaves DLC
out, so filtering by it drops DLC the account owns.

**Builds span branches, newest first.** `branch: null` is the default branch; named branches
(`"beta"`) are interleaved, so "the first item" is frequently a beta build. Always filter by branch.

## Downloading chunks (captured, not documented)

`GET content-system.gog.com/products/{id}/secure_link?generation=2&path=/&_version=2` (signed)
returns `{product_id, type: "depot", urls[]}`. Each entry is a CDN endpoint with a `url_format`
template, a `parameters` map, a `priority`, `supports_generation[]` and `fallback_only`. Two
templates were observed, and they place the path differently:

```
fastly  {base_url}/token=nva={expires_at}~dirs={dirs}~token={token}{path}
gcore   {base_url}/{path}?wsSecret={token}&wsTime={time}&prefix={prefix}
```

**The chunk hash extends the `path` parameter, not the end of the URL** — appending to the finished
string breaks gcore. `contentsystem.Endpoint.ChunkURL` substitutes `{path}` with
`path + "/" + Shard(compressedMd5)`.

Chunks are addressed by **`compressedMd5`**, zlib-compressed, served raw. Downloaded bytes match
`compressedSize`/`compressedMd5`; inflated bytes match `size`/`md5`. Tokens are short-lived:
`download.Links` keeps one secure link per product for the session and fetches another on a 403.

Still unknown: what `smallFilesContainer` means for extraction, and whether `priority` sorts
ascending or descending (highest-first is assumed; fastly at priority 10 does serve).

## Quirks confirmed against live responses

- **The content system has no Linux builds.** `/os/linux/builds` answers
  `404 {"error":"not_found","error_description":"Unsupported OS"}` for every product, including those
  whose `worksOn` says Linux: those versions exist only as offline installers (see below).
- `userData.checksum` mixes cases: `games` and `wishlist` are camelCase, `games_rating` and
  `reviews_votes` snake_case — hence explicit struct tags on `account.Checksum`.
- `worksOn` keys are PascalCase (`Windows`/`Mac`/`Linux`); `encoding/json` matches case-insensitively.
- Product images are protocol-relative, extension-less, from `gog-statics.com`:
  `//images-3.gog-statics.com/<hash>`. A size suffix must be appended (`_196.jpg`).
- Dates use PHP's `DateTime` shape (`{date, timezone_type, timezone}`) — `account.PHPTime`.
- A signed-out embed session returns an **HTML login page with HTTP 200**. `auth.Transport` treats
  it like a 401 — refresh, retry once — and if it survives the refresh, reports sign-in required.
- **Session expiry has one path.** `auth.Service.OnSignInRequired` listeners fire when the token
  endpoint refuses the credentials (400/401/403 only — 429 and 5xx are transient) or none are
  stored; the desktop app subscribes once and returns to sign-in. Screens just show the error. A
  401 that survives a refresh deliberately does *not* fire it: endpoints can refuse single products.
- `gameDetails/{id}.json` returns a literal `null` body for products the account does not own.
- Product `tags` have been seen as `["12"]`, `[12]` and `[{"id":"12"}]`; `account.TagIDs` reads all.
- `getFilteredProducts` reports `hasHiddenProducts`, so the hidden pass can usually be skipped.
- A product's `rating` there is GOG's **community average in whole stars (0–5)**, not the user's.
  The user's own ratings are `user/games_rating.json`, in stars×10.
- `content-system.gog.com` publishes dates as `2023-09-19T18:36:09+0000` — an offset with no colon,
  which `time.RFC3339` rejects. See `contentsystem.Timestamp` and `gog.ParseTime`.

## Launching (captured, not documented)

An installed build contains `goggame-{productId}.info` — at the install root on Windows/Linux, inside
`Contents/Resources/` on macOS. It holds `playTasks[]`, each `{category, isPrimary, name, path,
type}`; `type: "FileTask"` is runnable and `"URLTask"` a link. `path` is relative to the install
directory and backslash-separated on Windows builds, so it goes through `manifest.RelativePath` —
it is third-party input like any manifest path.

macOS builds install *as* the bundle: `installDirectory` is `absolutedrift.app`, the play task path
`Contents/MacOS/absolutedrift`. `launch.Start` detects the enclosing bundle and runs `open -W` on it,
so LaunchServices gives it a dock icon and `open` lasts as long as the game (which the after-exit
save sync and play time depend on).

## Windows builds on macOS/Linux (runners)

A `launch.Runner` turns a `Target` into an `*exec.Cmd`. Goggles drives a runner the user already
has and never installs one.

- **CrossOver:** `…/CrossOver.app/Contents/SharedSupport/CrossOver/bin/wine --bottle <name>
  --workdir <dir> <native exe path> <args>`. **Do not use `--cx-app`**: despite its help text it
  looks the path up inside the bottle's `C:` drive and fails (confirmed, CrossOver 26.2).
- A bottle is a directory under `~/Library/Application Support/CrossOver/Bottles` with
  `cxbottle.conf`; one runner is offered per bottle.
- **Wine:** `wine <exe> <args>` with `WINEPREFIX` set (Goggles' own, `WinePrefix` in the data
  folder). `FindRunners` checks `PATH` *and* Homebrew / Wine.app locations explicitly, because an
  app started from the Dock does not inherit the shell's `PATH`.
- CrossOver is looked for only where macOS has it, so on Linux Wine is the one runner offered, and
  the app suggests only Wine there (`desktop.runnerNames`).
- Play-task `arguments` are one Windows command line; `launch.SplitCommandLine` applies the C
  runtime's quoting rules so each argument reaches the game intact.
- **Play with logs** passes a log path to `launch.Start`, which writes the command line, everything
  the game or runner prints, and the exit code to `logs/{productId}.log`. A macOS bundle is exec'd
  directly in that mode rather than through `open`, whose output never comes back.
- **Rosetta:** on Apple Silicon without Rosetta, an Intel-only build — or any Windows build, since
  every Wine on macOS is x86_64 — fails with only "Bad CPU type". `launch.NeedsRosetta` reads the
  Mach-O header (thin or universal) and the game page says so before Play.

## Achievements: the Galaxy Communication Service (captured, not documented)

Games do not report achievements themselves. Their Galaxy SDK connects to a service Galaxy runs on
`127.0.0.1:9977`, and that service talks to GOG. Heroic bundles Comet (Rust) as a separate process;
Goggles builds the service in (`internal/galaxy`). Unlocks and stats have both reached
GOG this way.

- **Framing:** big-endian `u16` header length, a protobuf `gog.protocols.pb.Header` (`sort`, `type`,
  `size`, `oseq`), then `size` bytes of body. A reply quotes the request's `oseq` as `rseq`, header
  extension 100; extension 101 is a status code numbered like HTTP. `sort` 1 is the communication
  service. Definitions are vendored, CC0, in `internal/galaxy/proto` (see its README); the Go code in
  `pb/` is generated by `mise run generate`.
- **Auth is per game.** `AUTH_INFO_REQUEST` carries the *game's* `client_id`/`client_secret` (from the
  build manifest); the service exchanges the user's refresh token for that client
  (`auth.Service.TokenForClient`: `grant_type=refresh_token&without_new_session=1`, not stored, and a
  403 means "not owned", so it never requires sign-in) and returns the user id with `2 << 56` OR-ed in.
- **Handlers** (`galaxy.Handler`, shaped like `http.Handler`) return a reply, `nil` for no reply, or
  an error wrapping `galaxy.ErrRefused` to close the connection. Like Comet, the service never sends
  an error reply: unimplemented requests get silence, an unowned game gets its connection closed, and
  a failed exchange still gets a reply without a token so the game can run offline.
- **The SDK may ask for its "peer" library** (`LIBRARY_INFO_REQUEST`), which Comet downloads from
  `cfg.gog.com/desktop-galaxy-peer/7/master/files-{windows,osx}.json`. Goggles does not answer it
  yet; no game tested so far has asked, so it is presumably a newer-SDK thing.
- Confirmed with Absolute Drift (native macOS): the first message is `AUTH_INFO_REQUEST` with
  `client_id`, `client_secret`, `game_pid`. The game's `client_id` (`52472569771423029`) is not its
  product id; it is the build manifest's `clientId`, so Goggles knows it before launch. Unanswered, a
  request is re-sent with the same `oseq` every few seconds. After auth the game asks for three
  `sort 2 type 3` messages (Comet's "webbroker" subscriptions, not decoded or needed), then
  `GET_USER_STATS_REQUEST`, `GET_USER_ACHIEVEMENTS_REQUEST` and `GET_LEADERBOARDS_REQUEST`. Like Comet,
  the service first pushes `OVERLAY_STATE_CHANGE_NOTIFICATION` (initialized), since SDKs are known to
  work after it.
- **Achievements and stats** come from `gameplay.gog.com/clients/{gameClientId}/users/{userId}/
  {achievements,stats}` with the *game's* token (`gameplay.GalaxyClient`, deliberately outside
  `auth.Transport`, which would swap in Galaxy's). Ids are 64-bit numbers sent as strings; stats
  carry `type: int|float|avgrate`. Writes: `POST …/achievements/{id}` with
  `{"date_unlocked": "<RFC 3339>"}` (or `null` to clear) and `POST …/stats/{id}` with `{"value": n}`.
- The game is answered from a ledger, `gameplay/{galaxyUserId}/{clientId}.json`, refreshed from GOG
  on the first request of each session. Unlocks, clears and stat updates are written there as pending
  and sent in the background after an unlock or clear, on disconnect, and at the next sign-in — so an
  offline unlock is not lost. Games report stats far more often than they change (Absolute Drift sent
  350 updates to one stat in 80 s); only the latest goes to GOG. Leaderboards, playtime and
  `DELETE_USER_*` are left unanswered.
- **Playtime is the launcher's job, not the service's.** After a game exits, `playtime.Reporter`
  posts `gameplay.gog.com/games/{productId}/users/{userId}/sessions` with `{session_date (unix
  seconds), time (minutes)}`, skipping sessions under a minute and queueing them offline
  (`playtime.json`, keyed by user), as Heroic does.
- **In the desktop app** `galaxy.Host` starts the service on the first Play and keeps it until the
  app quits or signs out: Goggles cannot always tell when a game exits, and starting on Play means it
  never takes port 9977 from Galaxy or Comet for someone who does not play through it. If the port is
  taken, whoever holds it answers the game. Every message is logged, credentials redacted, to
  `logs/galaxy.log`.
- **Under CrossOver** a game's SDK reaches `127.0.0.1:9977` with nothing in between (Hell is Us,
  CrossOver 26.2); it did not need the dummy Windows service Comet registers. An older SDK might.

## Cloud saves (captured, not documented)

- **Where:** `GET remote-config.gog.com/components/galaxy_client/clients/{clientId}?component_version=2.0.45`,
  public. `content` has a key per platform (`MacOS`, `Windows`), each with
  `cloudStorage.{enabled, locations[{name, location}]}`, beside `content.cloudStorage.quota`.
  Locations are templates (`<?APPLICATION_SUPPORT?>/…`, `<?APPLICATION_DATA_LOCAL_LOW?>/…`);
  `name` (`saves`) prefixes the file names in storage. **Per platform, not per game:** The Coma 2
  enables cloud saves on Windows and disables them on macOS.
- **Storage:** `GET cloudstorage.gog.com/v1/{userId}/{clientId}` with `Accept: application/json`,
  signed with a token issued to the *game's* client, `userId` the `user_id` that token carries.
  `200 []` for nothing stored; `400 {"error":"not_enabled_for_client"}` where remote-config says off.
- **It is OpenStack Swift.** `PUT …/{clientId}/{locationName}/{relative path}`, body gzipped,
  `Content-Encoding: gzip`, `Etag` = MD5 of the **gzipped** bytes,
  `X-Object-Meta-LocalLastModified` = the file's mtime in UTC ISO 8601. The listing's `bytes` and
  `hash` are of the gzipped object, and **`last_modified` is the upload time, not the file's** — the
  local mtime comes back only as a header on `GET`/`HEAD`. `GET` serves the stored gzip as is, so the
  cloud-storage transport has decompression off (`DisableCompression`) and inflates objects itself.
- Because the hash covers gzip output, which differs between compressors, it cannot be compared with a
  local file. Change detection remembers what was last synced instead.

**How Goggles syncs** (`cloudsave`): `Syncer.Sync` resolves the locations (`Locations`: a macOS home,
a Windows user profile natively or inside a runner's prefix), lists the cloud, scans the folders, and
plans by comparing both sides with the sync record (`saves/{userId}/{clientId}[-scope].json`: per
file, the cloud hash plus the local size and mtime after the last sync). One side changed → copy it;
both → conflict. A first sync downloads and compares files on both sides, and identical contents are
just recorded. Rules that keep a sync from losing a save:

- **Nothing is deleted** on either side; a file missing on one side is copied back from the other.
- A real conflict is left alone and reported unless the request says `KeepLocal`/`KeepCloud`.
- Downloads are written beside their target and renamed into place, with the uploader's mtime.
- **Snapshots** are taken before and after any sync that moves a file
  (`saves/{userId}/snapshots/{clientId}[-scope]/`): contents stored once by SHA-256, an unchanged
  snapshot not kept, the newest N kept (Settings). Restore snapshots what is there first and deletes
  nothing; the next sync uploads the restored files.
- Cloud names and location templates are GOG's input: `..` and empty segments are refused. A
  `.DS_Store` is never uploaded, and an unfinished `.goggles-tmp` is never synced either way.
- **Under CrossOver or Wine** saves are in the runner's prefix: `Runner.UserProfile()` is
  `<bottle>/drive_c/users/crossover` or `<WINEPREFIX>/drive_c/users/$USER`, and `AppData/{Roaming,
  Local,LocalLow}`, `Documents` and `Saved Games` map into it. The record is **kept per bottle**
  (`Locations.Scope`), or moving a game between bottles would upload a stale save over a newer one.
- CrossOver's `bin/wine` is a Perl wrapper that stays until the program exits, so the after-exit sync
  works as for a native game. A game whose launcher starts the real game and exits would defeat it.
- **In the desktop app** Play syncs first and holds the game back on a conflict until a side is
  chosen; a sync that fails (offline) does not stop the game. Saves sync again when it exits. Syncs
  for one game never overlap.

Records and snapshots store a file's time as a plain `time.Time` (`modified`), at full precision. A
record in any other format is ignored, so the next sync compares the files as a first one does.

## Linux versions: offline installers (captured, not documented)

- **Listing:** `GET api.gog.com/products/{id}?expand=downloads`, public, has `downloads.installers[]`:
  `{id, os: windows|mac|linux, language: "en", version, files[{id, size, downlink}]}`. `version` can
  be null and `size` is rounded to a MiB. Films and goodie packs say they work on Linux but list no
  installer (`linux.ErrNoInstaller`).
- **Fetching:** `downlink`, signed with Galaxy's token, answers `{downlink, checksum}`: signed CDN
  addresses that expire. The CDN honours `Range`. `checksum` is XML with the exact `total_size` and an
  MD5 per 10 MiB `<chunk from to>`, which `download.Engine.DownloadFile` checks and resumes by.
- **The file** is a makeself script, then a MojoSetup zip. The zip's offsets do not count the script:
  `archive/zip` allows for that except in zip64 (past 4 GB), which `linux.openZip` corrects.
- **Layout:** the game is under `data/noarch/`: `start.sh`, `gameinfo` (title and versions, one per
  line), `game/`, `support/`. Only some have GOG's `game/goggame-{id}.info`, so Goggles writes its own
  at the top with `"platform": "linux"` and `start.sh` as the play task.
- **Nothing in it is run.** `support/postinst.sh` only joins files GOG split for their size
  (`X.split00`, `X.split01`…, listed in `support/split_files*`), and `linux.join` does that.

`linux.Installers` presents an installer as a `manifest.Build` of one file, so the page and the
queue treat it like any other; `jobs` sends it to `Installers` by its platform. It goes to
`<title> - Linux`, so never into the Windows build's folder, and **the info file is written last**, so these
installs need no `install.Unfinished` record, and uninstalling one leaves any record of an
unfinished Windows build alone. A game has one version installed at a time: the choice only shows
while none is. `goggles-files.json` lists what the installer put there, so an update knows what to
delete and leaves everything else. On Linux, a game with both versions gets a choice, kept in
`games.json`; what is installed decides first (`platform` in `library.go`). The build has no Galaxy
`clientId`/`clientSecret`, so these versions get no cloud-save sync; whether their Galaxy SDK
reaches the service for achievements is untried. Confirmed with Absolute Drift through the CLI
(`download -os linux`); playing one, and joining a real split file, is not.

## Extras and DLC (captured, not documented)

`account/gameDetails/{id}.json` also carries goodies and owned DLC (the Extras tab). `extras[]` is
`{manualUrl, name, type, info, size}`; `size` is display text (`"5 MB"`) and `type` is unreliable.
`manualUrl` (`/downloads/{slug}/{id}`) is fetched from embed with the bearer token and redirects to a
signed CDN URL whose last segment is the file name; the redirect drops `Authorization`.
`account.Client.DownloadExtra` refuses anything but an embed `/downloads/` path, since the token goes
wherever that URL points. `dlcs[]` lists owned DLC, each shaped like its parent (unverified against a
real entry). Goodies go to `~/Downloads/Goggles/<title>/`, not the library.

## The game page: store catalogue (captured, not documented)

`api.gog.com/v2/games/{id}?locale=en-US` is public and HAL-shaped: `description` is store HTML
(`catalog.PlainText`); `_embedded` has `product.globalReleaseDate`, `developers[]`, `publisher`,
`tags[]` (genres), `features[]`, `screenshots[]._links.self.href` — a template with `{formatter}`
(`catalog.Thumbnail`, `catalog.Medium`, `catalog.Large`; the first two are not among the
`formatters` it lists, but every screenshot tried has them) — and
`supportedOperatingSystems[].systemRequirements[]`. It answers 404 for products no longer listed.
`_links.boxArtImage` is the portrait cover the grid uses (`library.BoxArt`, cached in
`boxart.json`); the owned-library endpoints only carry 196×110 tiles.

Some games no longer sold on their own have test names and no tags: Pillars of Eternity
(`1207666813`) says "TEST DEVELOPER 2" and "TEST PUBLISHER 2" (2026-12-26). `catalog` drops those and
sets `Product.Placeholder`, and the page takes the developer and genres from the first pack still on
sale in `_links.isIncludedInGames[]` (`releaseStatus` "default"). Not the publisher, which can differ
between editions.

GOG has no "last played" (its sessions endpoint returns only `{"time_sum": …}`) and no favourites
list, so both are local (`games.json`), as is hiding a game: only choices that differ from GOG's are
stored. Achievements carry `rarity` (percent) and `rarity_level_description`; some games send `\'`
in their text, which `gameplay` unescapes.

## Library cache

`library.Cache` keeps the last sync in `library.json`. On launch the library shows it at once and
calls `library.Sync` with its checksum, which costs one `userData.json` request when
`checksum.games` is unchanged (~0.4 s, against 2–3 s for a full sync). Refresh always syncs in full.
The checksum is trusted for `library.MaxAge` (a day), since it tracks what is owned, not every field.
The file is tied to the account id and deleted on sign-out. Pages after the first are fetched four
at a time.

## Install layout, updates and uninstalling

`install.Library` owns the layout: a build goes into the library root under the directory name the
manifest gives it, nothing wrapped or renamed (`~/Games/Goggles/Tyranny/…`,
`~/Games/Goggles/absolutedrift.app/…`). A game is installed when GOG's `goggame-{productId}.info` is
present (with DLC there is one per product; the game's is the one that is its own `rootGameId`) —
**and** `install.Unfinished` (`unfinished-installs.json`) has no record of it. That record
is marked before the first byte and cleared only after the download (and an update's file removal)
completes: files are pre-sized and the marker arrives early, so an interrupted download otherwise
leaves a full-size, hollow tree that reads as installed (Baldur's Gate II once launched an 18 MB
executable of zeros). A Linux version needs no such record, as its marker is written last; see
"Linux versions" above.

**Updates:** `.info` records the `buildId` but not its branch, so `install.CheckUpdate` finds that
build in GOG's list and compares it with the newest on the same branch (the default branch for a
build GOG no longer lists). An update downloads the new build over the old — the engine re-hashes
chunks in place and fetches only what differs — then deletes what only the old build had
(`install.Compare`, `install.RemoveFiles`), and only once the download is complete. Confirmed with
Disney's Hercules 1.0 → hotfix. GOG's own delta patches are not used.

**Uninstalling:** `install.Uninstall` deletes a tree only if it is strictly inside the library root,
a real directory rather than a symlink, and contains `goggame-{productId}.info` for that product.
The guards live in `install`, so the CLI is protected too; its `uninstall` is a dry run without `-yes`.

**Download engine:** chunks are verified on both sides of decompression before touching disk; resume
re-hashes existing chunk ranges rather than keeping a state file; files are sized exactly to the
manifest and written at offset, so parallel workers never contend; retries rotate CDN endpoints and
re-fetch the secure link on 403.

## Install scripts and support files (captured, not documented)

Many Windows builds ship `goggame-{productId}.script`: what Galaxy does after copying files.
Some games will not start without it (Disney's Hercules: "Run SETUP from the CD."). Heroic runs GOG's
`scriptinterpreter.exe`; Goggles interprets scripts itself (`internal/setup`).

The shape: `{productId, actions[]}`, each `{name, languages[], osBitness[]?, install?, uninstall?}`
and each step `{action, arguments}`:

| Action | What it does |
|---|---|
| `setRegistry` | `root` (`HKLM`/`HKEY_LOCAL_MACHINE`, `HKCU`/…), `subkey` (`\` or `/`), `valueName` (absent = key only, `""` = default), `valueType` (`string`, `dword`, `binary`, any case), `valueData`, `deleteSubkeys` |
| `delRegistry` | deletes a key; mostly on uninstall |
| `setIni` | `filename`, `section`, `keyName`, `keyValue`, `utf8` |
| `supportData` | copies `source` to `target`, `overwrite`; no `source` just creates the folder |
| `deleteData` | deletes a file |
| `savePath` | informational: where saves go |
| `Execute` | `executable`, `argument`, `workingDir`, `runAsAdmin` |
| `installSDB` | a Windows compatibility database; Wine has none, so skipped there |

`conditions` (`onlyOnce`, `onLanguageChange`, `onVersionChange`) arrive as a list or as `""`, and GOG
once wrote `ValueData` for `valueData`. Placeholders: `{app}`, `{supportDir}` (once `%SUPPORT%`),
`{productID}`, `{userdocs}`, `{userappdata}`, `{localappdata}`; paths may climb but must end inside the
install, the support directory or the Windows profile. Braces with digits are GUIDs. Dwords are
decimal or `$`-prefixed hex. Some binary values are base64 of raw bytes, others (Hercules') of
Latin-1 written out as UTF-8 — `RegistryFile` tells them apart, an inference not checked against
Galaxy.

`setup.Installer` runs before Play for a Windows build, in the environment it is about to run in
(`setup.For`: Wine over the game's runner, or native Windows), when the build,
language or environment differs from `setup/{productId}.json`. Registry steps are batched into one
`.reg` file and imported with `reg import /reg:32`: GOG's interpreter is 32-bit, so its
`HKLM\Software` keys land in `WOW6432Node`, where the games read them. A failed file or registry
step leaves setup incomplete so the next Play retries; a failed helper (`firewall.cmd` under Wine)
is reported, not retried. Each run is logged to `logs/{productId}-setup.log`.

**Support files** are depot files flagged `support`. As in gogdl they go to
`support/{baseProductId}/{productId}/` in the data folder — the script's `{supportDir}` — not into
the install. Not built yet: redistributables, creating bottles or managing Wine builds, Proton.
