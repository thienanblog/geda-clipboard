# Copy That

[![CI](https://github.com/thienanblog/geda-clipboard/actions/workflows/ci.yml/badge.svg)](https://github.com/thienanblog/geda-clipboard/actions/workflows/ci.yml)

A menu bar / system tray clipboard manager for macOS and Windows, built with Go
and [Wails v2](https://wails.io). It was called Geda Clipboard before 0.17.0; the
repository, the Homebrew cask and the data folder keep that name.

It keeps a searchable history of what you copy, **posts a notification each time
you copy or paste**, and pastes any earlier entry straight back into the app you
were working in.

## Features

- **Popup at the mouse pointer** — where you are already looking when you press
  the shortcut — with search, keyboard navigation and `⌘1`–`⌘9` accelerators.
  Preferences can anchor it under the tray icon instead.
- **Notifications on copy and paste**, showing the source app and a preview.
  Each can be toggled independently. Content previews can be hidden while
  keeping alerts and application names, and the system sound that plays with
  them can be switched off.
- **Text, image and file history** with Compact, Comfortable or Large image
  thumbnails. Filter by content type or source application without weakening
  full-text search. Images are stored as separate blobs; copied files remain
  lightweight references to their original paths. Sandboxed macOS builds keep
  local security-scoped bookmarks so those references remain usable after the
  app restarts.
- **Searchable preferences** — search across categories from the header, then
  jump to the matching control. Use `⌘F` / `Ctrl+F` to search and `Esc` to clear
  the query before closing. Image and file capture can be switched separately;
  turning either off keeps existing history.
- **Copy counting** — re-copying the same content bumps an existing entry and
  increments its counter rather than creating a duplicate. This is driven by the
  OS clipboard change counter, so an identical re-copy is still detected.
- **History order** — choosing an entry moves it to the top of its history
  group by default. Turn off **Move chosen entries to the top** in
  **Preferences › Clipboard** to keep its position. Pinned entries remain above
  unpinned history, and manually prioritised pins keep their order.
- **Local statistics** — one day, week, month or year chart compares all copies,
  text, images and repeats at once. Each series can be hidden independently and
  a shared tooltip shows the nearest time bucket. Only bounded counters for the
  latest 370 days are stored, so copying more often does not make the statistics
  file grow.
- **Provenance** — each entry records the app it came from, with its icon, plus
  first/last copy time. The popup shows that icon at the start of each row,
  loading it only for the rows in view and the next page.
- **Universal Clipboard** — copies handed over from an iPhone or iPad are
  recorded and notified like any other, labelled *Universal Clipboard* rather
  than blamed on whichever Mac app happened to be frontmost, and never dropped
  by that app's ignore-list entry. The payload comes across on demand, so the
  notification lands a second or so after the copy.
- **Pin** entries to keep them past the history limit, arrange important pins
  above the automatically ordered ones, and clear routine history without
  losing pinned content. Pinned clearing remains available as an opt-in.
  Pinned rows carry a light accent background.
- **Save as File** — right-click an image or text entry, use the save button
  that appears beside the pin, or press `⌥S` to write it out as a file. Images
  save as PNG (the stored copy, written unchanged), JPEG or lossless WebP; text
  saves as `.txt` or `.md`, and text that is SVG markup also as `.svg`. Files
  are named by the time they are saved, such as `geda-20261130-143205.png`.
  By default a save panel asks where each file goes; **Preferences › Clipboard
  › Saving files** can switch to writing straight into a chosen folder, with a
  confirmation in the popup that links to Finder or Explorer. JPEG uses white
  behind transparent areas, since the format has no transparency.
- **Backup and restore** — **Preferences › Privacy › Backup** exports
  statistics and, optionally, history with or without images to a
  `.gedabackup` file, and imports it on another computer. Importing merges:
  matching entries are combined, importing the same file again changes
  nothing, and the history limit still applies to unpinned entries. The file is a plain ZIP archive and is not
  encrypted, so a backup that includes history is readable by anyone who has
  it. Sandbox bookmarks for copied files are not exported, so restored file
  entries work only where the same paths exist.
- **Paste back into the previous app**: the app you came from is remembered
  before the popup steals focus, then refocused and sent the paste keystroke.
- **Focus returns after closing the popup**: choosing an item, pressing Esc, or
  toggling the popup off returns to the previous app. Clicking into another
  window leaves focus there.
- **Privacy** — honours the conventions password managers use to opt out
  (`org.nspasteboard.ConcealedType` on macOS,
  `ExcludeClipboardContentFromMonitorProcessing` on Windows), plus a per-app
  ignore list.
- **Global hotkey** (default `⇧⌘V` on macOS, `Ctrl+Shift+V` on Windows),
  rebindable in preferences.
- **Launch at login** via `SMAppService` (macOS), which registers the bundle
  with the system and shows up under Login Items in System Settings, or the
  `Run` registry key (Windows).

## Requirements

To run:

- macOS 13 or later. Launch at login goes through `SMAppService`, and the app
  is sandboxed, which rules out the LaunchAgent that earlier versions wrote.
- Windows 10 or later.

To build:

- Go 1.25+ (see `go.mod`)
- Node 20.19+ or 22.12+
- [Wails CLI v2](https://wails.io/docs/gettingstarted/installation)
- macOS: Xcode command line tools (the app uses cgo for AppKit)

## Install

On macOS, with [Homebrew](https://brew.sh):

```bash
brew install --cask thienanblog/tap/geda-clipboard
```

`brew` taps [thienanblog/homebrew-tap](https://github.com/thienanblog/homebrew-tap)
itself the first time, so there is no separate `brew tap` step.

The app updates itself through Sparkle, which the cask declares with
`auto_updates true`, so a plain `brew upgrade` deliberately leaves it alone —
reinstalling the version the cask pins over a copy that has already updated
itself would walk you backwards. To have Homebrew do the upgrade instead, ask
for it: `brew upgrade --cask --greedy geda-clipboard`.

Otherwise, every [release](https://github.com/thienanblog/geda-clipboard/releases)
has a macOS bundle and Windows executables attached.

- **macOS** — unzip, move `Copy That.app` to `/Applications`, and open it.
  The build is signed with a Developer ID certificate and notarized by Apple,
  so Gatekeeper lets it through with no extra step. It checks for its own
  updates through [Sparkle](https://sparkle-project.org).

- **Windows** — unzip and run `Geda Clipboard.exe`. This build is not signed,
  so SmartScreen warns about an unknown publisher: choose
  **More info › Run anyway**.

The first launch opens a short Welcome window that points out the menu bar or
notification-area icon and the global shortcut. After that, Copy That starts quietly
in the background. If it is already running, opening the app again shows the
clipboard popup.

Building from source is also fine, and skips the SmartScreen prompt on Windows
since a locally built binary is never marked as downloaded:

```bash
git clone https://github.com/thienanblog/geda-clipboard.git
cd geda-clipboard
wails build
```

That builds whatever is on `main`. For the last released version instead,
`git checkout` the newest tag from the
[releases page](https://github.com/thienanblog/geda-clipboard/releases) first —
naming one here only guarantees it is out of date by the next release.

See [CHANGELOG.md](CHANGELOG.md) for what changed in each release.

## Build and run

```bash
wails build
```

The bundle is written to `build/bin/`. On macOS:

```bash
open "build/bin/Copy That.app"
```

For development, with hot reload and a browser-accessible UI at
<http://localhost:34115>:

```bash
wails dev
```

Cross-compile check for the Windows sources from any host:

```bash
GOOS=windows GOARCH=amd64 go vet ./internal/...
```

This deliberately excludes the root package, which embeds `frontend/dist` and
therefore cannot be loaded until the frontend has been built.

Run the tests (after a `wails build`, for the same reason):

```bash
go test ./...
```

## Permissions (macOS)

Two OS permissions gate the headline features. The app detects both and tells
you in **Preferences** when either is missing.

| Feature | Permission | Where |
| --- | --- | --- |
| Notifications on copy/paste | Notifications | System Settings › Notifications › Copy That |
| Pasting automatically (direct download only) | Accessibility | System Settings › Privacy & Security › Accessibility |

Without Accessibility the app still copies the entry to the clipboard — you just
paste it yourself. Without Notifications, history still works but the alerts are
silently dropped, which is why Preferences surfaces the status and offers a
**Send a test notification** button. Focus and Do Not Disturb hold back both the
banner and its sound, and the app does not detect when they are on.

The App Store build does not paste for you and never asks for Accessibility.
Sending ⌘V to another application is what that permission is for, and App
Review rejected it under guideline 2.4.5, which reserves Accessibility for
features that assist people with disabilities. That build is compiled without
the `axpaste` build tag, so it contains no Accessibility code at all and hides
the preferences that would offer it; choosing an entry copies it and returns
focus to the app you came from, leaving you one ⌘V away. The build published
here and on Homebrew carries the tag and pastes automatically.

Both permissions are optional, and neither gates the shortcut: opening the popup
uses the system shortcut API, which claims one combination rather than watching
what you type, so it works from first launch and inside the App Store build's
sandbox. macOS only offers to grant Accessibility once, so Preferences also has
an **Open Accessibility settings…** button that goes straight to the list, and
it re-checks the permission whenever the window comes back to the front.

The app is a menu bar accessory (`LSUIElement`), so it has no Dock icon.

> **Note:** if you use Bartender or a similar menu bar manager, a newly added
> icon is usually hidden by default — unhide "Copy That" there to see it.

## Keyboard shortcuts

| Action | Shortcut |
| --- | --- |
| Toggle the popup | `⇧⌘V` (configurable) |
| Navigate | `↑` / `↓`, `Home` / `End` |
| Choose the selected entry | `Return` |
| Choose entry 1–9 | `⌘1` … `⌘9` |
| Copy without pasting | `⌘C` |
| Pin / unpin | `⌥P` |
| Save as a file | `⌥S` |
| Open the entry menu | Right-click, `Shift+F10` |
| Delete entry | `⌥⌫` |
| Clear history | `⌥⇧⌘⌫` |
| Preferences | `⌘,` |
| Clear search, then close | `Esc` |
| Quit | `⌘Q` |

The search field keeps focus while the popup is open, so two of these defer to
it when there is text to act on: `⌥⌫` deletes the previous word of a non-empty
query rather than an entry, and `⌘C` copies a selection in the field rather than
the highlighted entry. With the query empty they act on the list as listed
above.

## Where data lives

- macOS: `~/Library/Containers/com.geda.clipboard/Data/Library/Application Support/geda-clipboard/`.
  The app is sandboxed, so macOS redirects it there; the code still asks for
  `~/Library/Application Support`, which is where an unsandboxed build writes.
- Windows: `%AppData%\geda-clipboard\`

```
settings.json    preferences
history.json     history index (text, thumbnails, metadata)
icons.json       source-app icons, one copy per app
statistics.json  bounded hourly and daily copy counters
blobs/           full-size PNGs for image entries
```

History is written atomically (temp file + rename) and saves are coalesced, so
rapid copying does not thrash the disk.

A `.gedabackup` export is a ZIP archive containing `manifest.json`,
`statistics.json` and, when history is included, `history.json`, `icons.json`
and `images/`. Statistics merge by keeping the larger count in each bucket, and
history merges by content, so a repeated import is a no-op.

Statistics are aggregated rather than logged per event. The file holds 24
hourly buckets for today and at most 369 earlier daily totals, with no clipboard
content, hashes or source-application names. Its size is therefore bounded by
time rather than copy volume.

Because the index is rewritten whenever the history changes, two things are kept
out of it: full-size images live in `blobs/`, and app icons live once per app in
`icons.json` rather than being repeated on every entry. Thumbnails are bounded at
360×150 — twice the largest size they are ever displayed at. An index written by
an older build, with icons inline, is migrated automatically on first load.

## Architecture

```
main.go                    Wails setup: frameless, always-on-top, starts hidden
app.go                     Bound API, orchestration, capture and paste flow
internal/
  tray/                    Menu bar item. macOS: native NSStatusItem via cgo.
                           Windows: energye/systray. Also reports the pointer
                           and the work area around it, for popup placement.
  window/                  Moves the app's own window in global, all-display
                           coordinates, which Wails cannot do
  clipboard/               Change-counter polling, read/write, source-app
                           detection, paste keystroke synthesis
  store/                   History: dedupe, copy counting, pinning, eviction,
                           persistence
  statistics/              Bounded, content-free hourly and daily copy totals
  settings/                Preferences with validation and change callbacks
  notify/                  Native notifications (UNUserNotifications / toast)
  savefile/                Save as File: format conversion, unique names,
                           save panel, reveal in Finder / Explorer
  imageutil/               Thumbnail generation
  autostart/               Launch at login
  appdir/                  Per-user paths, atomic writes
frontend/                  Vue 3 + TypeScript
```

### Three design decisions worth knowing

**The macOS tray is hand-written rather than using a systray library.** The usual
choice, `energye/systray`, calls `[[NSApplication sharedApplication]
setDelegate:]`, which takes over the delegate Wails relies on for window and
lifecycle handling. It also offers no way to query the icon's screen rectangle,
which the popup needs in order to hang underneath it. A native `NSStatusItem`
avoids both problems. Windows has neither issue, so it uses the library.

**The popup is positioned by moving the window directly, not through Wails.**
`WindowSetPosition` takes coordinates relative to the screen the window already
occupies, so asking it for the top-left of another display just moves the window
to the top-left of its own. `internal/window` finds the framework's window --
by AppKit class on macOS, by window class and process id on Windows -- and sets
its frame in the global space spanning every display. Every position is computed
both ways, so a failed lookup falls back to the Wails call, which is correct
whenever the target is the window's current screen.

**Change detection uses the OS clipboard change counter, not content diffing.**
Copying the same text twice does not change the content but is still two copies,
and the UI reports a per-entry copy count. Tray creation is also dispatched
asynchronously to the main queue, because Wails invokes `OnStartup` on a
goroutine that races `[NSApp run]`.

## Known gaps

- **Preferences share the popup's window.** Wails v2 supports a single window,
  so preferences swap the view and resize rather than opening a second window.
- **No source-app icon on Windows.** Extracting an executable's icon needs
  `HICON`-to-bitmap conversion; the UI omits the icon when it is unavailable.
- **The Windows tray anchor is approximate.** Windows exposes no supported way
  to query a notification icon's rectangle, so the cursor position at click time
  is used instead.
- **Windows has no interactive testing.** CI builds and tests it on a Windows
  host, but nobody has used it on a Windows desktop. The `INPUT` struct
  SendInput depends on is pinned by compile-time size and
  offset assertions, since getting it wrong fails silently at runtime.
- **The Windows save dialog is unverified.** Save as File hides the popup and
  opens the common save dialog without an owner window. Windows may refuse to
  bring it to the front, leaving it behind the app the user came from; this
  needs checking on a Windows host.
- **Multi-monitor popup placement is unverified on Windows.** The popup is
  positioned in global coordinates and the window is moved there directly, so
  it should follow the pointer onto any display; only the macOS path has been
  tested against a second screen.

## Cutting a release

The version appears in two files and a test fails if they disagree:

| File | Field |
| --- | --- |
| `main.go` | `appVersion` — reported in the About panel |
| `wails.json` | `info.productVersion` — templated into the macOS `Info.plist` and the Windows resource block |

1. Bump both to the same bare semver (`1.2.3`, no leading `v`).
2. Move the `Unreleased` entries in [CHANGELOG.md](CHANGELOG.md) under the new
   version with today's date, and update the link definitions at the bottom.
3. Merge to `main` and wait for CI to pass on both platforms.
4. Tag and push. The [release workflow](.github/workflows/release.yml) takes it
   from there: it refuses a tag that disagrees with `wails.json`, builds a
   universal macOS bundle and x64/arm64 Windows executables, publishes them
   with the changelog section for that version as the release notes, and
   pushes an updated Homebrew cask to
   [thienanblog/homebrew-tap](https://github.com/thienanblog/homebrew-tap).

   ```bash
   git tag -a v1.2.3 -m "v1.2.3"
   git push origin v1.2.3
   ```

Running the workflow manually from the Actions tab builds the same archives and
leaves them as artifacts without publishing anything, which is how to test a
packaging change without burning a tag.

`appVersion` can also be overridden at build time without editing the source,
which is useful for nightly builds:

```bash
wails build -ldflags "-X main.appVersion=1.2.3-nightly"
```
