# App Store Connect submission sheet

Everything App Store Connect asks for, written out so a submission is a matter
of copying fields across rather than re-inventing the wording each time.

Kept in the repository, next to the entitlements and the packaging script, so
the text that ships and the build that ships move together. Character counts
below are Apple's limits; `scripts/asc/` enforces the version rules, and
`go test ./...` enforces the bundle keys.

App name: **Copy That** (formerly Geda Clipboard) · Bundle ID: `com.geda.clipboard` · Team: `88BTYX26S4`

---

## 1. App information

| Field | Value |
| --- | --- |
| Name (≤30) | `Copy That: Clipboard History` |
| Subtitle (≤30) | `Paste manager for the menu bar` |
| Bundle ID | `com.geda.clipboard` |
| SKU | `geda-clipboard-mac` |
| Primary category | Productivity |
| Secondary category | Utilities |
| Primary language | English (U.S.) |
| Content rights | Does not contain, show, or access third-party content |
| Age rating | 4+ (every question in the questionnaire answered *None* or *No*, including Shared Location and Dating and Relationships) |

The name and subtitle share no words, and neither repeats a keyword below:
Apple indexes all three, so a repeated word only wastes characters. The bundle
name on the device is `Copy That`, close enough to the store name for review.
The bundle ID, SKU and the `geda` keyword keep the former name findable and the
existing App Store record intact.

`LSApplicationCategoryType` in the bundle is `public.app-category.productivity`
and has to agree with the primary category above. A test in the root package
fails if the key goes missing.

## 2. Copyright

```
2026 Ân Vũ
```

No `©` symbol and no company suffix: App Store Connect adds the symbol itself,
and the field is rejected if the name does not match the legal entity on the
developer account.

## 3. URLs

| Field | Value |
| --- | --- |
| Privacy Policy URL (required) | `https://thienanblog.github.io/geda-clipboard/privacy.html` |
| Support URL (required) | `https://thienanblog.github.io/geda-clipboard/support.html` |
| Marketing URL (optional) | `https://thienanblog.github.io/geda-clipboard/` |
| EULA | Leave blank to use Apple's standard EULA. `terms.html` mirrors it plus the MIT licence for the GitHub build. |

All three are served by GitHub Pages from `docs/` on `main`, the same place the
Sparkle appcast is served from. **Confirm each one loads before submitting** —
a privacy policy URL that 404s is an automatic rejection.

## 4. Promotional text (≤170)

Editable without a new build, so this is the field to use for anything
time-sensitive.

```
Everything you copy, one shortcut away. Search it, preview it, and put it back on your clipboard in the app you were working in. Nothing ever leaves your Mac.
```

## 5. Description (≤4000)

```
Copy That keeps a searchable history of everything you copy, and puts it one keystroke away.

Press ⇧⌘V and the popup opens right where your pointer is, on whichever display it happens to be on. Type to narrow the list and press Return: the entry is on your clipboard and you are back in the app you were working in, one ⌘V from having it there.

It also tells you what it caught. Every copy, and every entry you pick out of the history, can post a notification with the app name and an optional content preview. Hide previews to keep clipboard text and file names out of alerts.

FEATURES

• Searchable history of text, images and file groups, filterable by content type or source application
• The popup opens at the pointer, or under the menu bar icon, whichever you prefer
• Notifications on copy and on reuse, with optional content previews and sound
• Search preferences across categories and jump directly to a setting
• Switch image and file capture independently without deleting existing history
• Chosen entries move to the top of their history group by default; Preferences can keep their position instead, while manual pin priority stays unchanged
• Choosing an entry returns you to the app you came from, so pasting is one ⌘V
• Copying the same thing again bumps the entry you already have and raises its counter, instead of filling the list with duplicates
• One combined day, week, month or year chart compares all copies, text, images and repeated copies, with independently hideable series and bounded counters rather than per-copy events
• Every entry records the app it came from, with its icon, and when you first and last copied it
• Point at any row for a card with a content preview, metadata, and copy history
• Pin the entries you use every day, arrange their priority, and keep them safe when clearing routine history
• Save any image as PNG, JPEG or WebP, and any text as plain text or Markdown (SVG markup also as SVG), from the right-click menu, the save button on each row, or ⌥S
• Export your statistics, and optionally your history, to a backup file and import it on a new Mac
• Keyboard throughout: ⌘1 to ⌘9 to pick an entry, ⌥P to pin, ⌥S to save as a file, ⌥⌫ to delete, Esc to dismiss
• A global shortcut you can rebind to whatever is free on your Mac
• Launch at login, and no Dock icon unless you ask for one

PRIVATE BY DESIGN

Nothing Copy That records ever leaves your Mac on its own. There is no account, no sync, no telemetry, no third-party analytics, and no network connection of any kind. History and bounded usage counters live in the app's own sandboxed folder, and removing the app removes them. A backup or a saved file is written only when you ask for one, to the place you choose.

Password managers are skipped automatically. They mark what they put on the clipboard as confidential, and Copy That honours that convention. You can also name any application whose copies should never be recorded, cap how much history is kept, and clear the lot whenever you like.

PERMISSIONS

One, and it is optional: Notifications, so the copy and reuse alerts can reach you. Decline it and everything else still works; the alerts are simply not shown. Copy That asks for nothing else. It does not use Accessibility, it reads no other application, and the keyboard shortcut that opens the popup needs no permission at all, so it works from first launch.

REQUIREMENTS

macOS 13 Ventura or later, on Apple silicon or Intel.

Copy That is free, with no in-app purchases and no advertising. It is open source, and the code behind every claim above can be read at github.com/thienanblog/geda-clipboard.
```

## 6. Keywords (≤100 characters including commas)

Commas with no spaces after them: the spaces count against the limit. Do not
repeat the app name or the category name; Apple already indexes both.

```
geda,pasteboard,snippet,menubar,shortcut,clip,clips,image,text,recent,buffer,stack,saver,organizer
```

## 7. What's New in This Version (≤4000)

For the first submission this field is not shown. From the second version on,
paste that release's section from `CHANGELOG.md`, rewritten for users rather
than for the repository.

For version 0.18.0:

```
• Notifications for copied and reused entries now play the system notification sound. Turn it off in Preferences › General › Notifications.
• Notifications, including Send a test notification, now appear while the Copy That window is open.
• The detail card shows the full copy time again in months with long names.
```

For version 0.17.0:

```
• Geda Clipboard is now called Copy That. Your history, pinned entries and settings carry over unchanged.
• Save any image as PNG, JPEG or WebP, and any text as plain text or Markdown, straight from your history. Text that is SVG markup can also be saved as an SVG image.
• Right-click an entry, use the save button beside the pin, or press ⌥S.
• Choose in Preferences › Clipboard whether to pick a location each time or save straight to a folder, with a link to show the file in Finder.
```

For version 0.16.0:

```
• Each entry now shows the icon of the app it was copied from, so you can tell where it came from at a glance.
• Pinned entries have a light background that sets them apart from the rest of your history.
• Pressing Down right after opening the popup now moves straight to the next entry.
• Back up your statistics, and optionally your clipboard history, from Preferences › Privacy, then import the file on another Mac. Importing merges with what is already there.
```

## 8. App Privacy

Answer **"No, we do not collect data from this app."** That is the whole
questionnaire. It is accurate: the App Store build compiles without the
`sparkle` tag, links no framework that opens a socket, and contains no
telemetry, analytics or advertising SDK.

The build does declare `com.apple.security.network.client`, and it sends
nothing. WKWebView will not start under the sandbox without it, so the
entitlement buys the user interface rather than a connection; the frontend is
embedded in the binary and served over a custom scheme that never leaves the
process. Nothing here contradicts the answer above.

| Section | Answer |
| --- | --- |
| Data collection | None |
| Tracking | No |
| Third-party SDKs | None |

The nutrition label will read **Data Not Collected**.

## 9. Accessibility Nutrition Label

Claim only what the app actually does. Apple does not reject an app for
supporting few of these; it does reject one for claiming support it lacks, and
a reviewer with VoiceOver on will find out in under a minute.

Published for Mac on 1 December 2026 with Dark Interface and Reduced Motion
only. A published label cannot be unpublished, so add a feature only after it
meets the condition its row in the table below sets.

| Feature | Declare | Why |
| --- | --- | --- |
| Reduced Motion | **Yes** | `prefers-reduced-motion: reduce` collapses every transition in the app, declared globally in `style.css` so it reaches the scoped component styles too. Deterministic from the stylesheet; no runtime testing needed to be sure of it. |
| Dark Interface | **Yes** | The interface is drawn dark and legible against the system dark appearance. |
| VoiceOver | **Test first** | The semantics are now correct — see below — but nobody has run VoiceOver against the app. Do not tick this box until somebody has. |
| Voice Control | **Test first** | Rides on the same labels VoiceOver uses, so the same test settles it. |
| Larger Text | **No** | Type sizes are fixed; the UI does not follow the system text size. |
| Sufficient Contrast | **No** | Not measured. Do not claim it until every foreground/background pair in `style.css` has been checked against 4.5:1. |
| Differentiate Without Colour | **No** | The selected row is still distinguished visually by fill colour alone. Its current-state semantics help assistive technology, not a sighted user who cannot separate the two colours. |
| Captions / Audio Descriptions | N/A | The app plays no media. |

**Current implementation.** The search field has an accessible name and
publishes the highlighted primary row action through `aria-activedescendant`,
so selection can be spoken while the caret stays in search. History is an
explicit list whose rows describe image dimensions and source applications.
Each row exposes paste/copy, save as file and pin/unpin as separate labelled
buttons, avoiding nested interactive controls. The entry menu opens from the
keyboard with `Shift+F10` and is driven with the arrow keys.

**The two-minute test before ticking VoiceOver or Voice Control.** Press
`⌘F5`, open the popup, and check that: the search field announces itself; the
arrow keys move the selection and each row is read out, including the image
row; `⌘1` activates the right entry; the footer buttons and the whole of
Preferences are reachable and announced. If all of that holds, the claim is
honest. If any of it does not, fix it or leave the box unticked — Apple does
not reject an app for supporting few of these, and does reject one for claiming
support it lacks.

## 10. Pricing and Availability

| Field | Value |
| --- | --- |
| Price | Free (Price Tier 0) |
| Availability | All territories except China mainland |
| Pre-orders | No |
| Distribution | Public on the Mac App Store |
| Educational discount | Not applicable to free apps |

China mainland was removed on 1 December 2026. Distribution there requires a
Security Assessment report and an AI-generated content declaration filed with
Chinese regulators (deadline 31 January 2027 for existing apps). The app is
free and earns nothing there, so the filing cost is not justified. Re-adding the
territory means completing App Compliance first.

## 11. Screenshots

macOS accepts 1280×800, 1440×900, 2560×1600 or 2880×1800, between one and ten
of them. Seven are supplied at **2880×1800**, generated by
`scripts/screenshot-fixture` plus the composition step described in
`scripts/README.md`:

| File | Shows |
| --- | --- |
| `01-history.png` | The popup with a full history, pinned entries at the top |
| `02-preview.png` | The detail card floating beside the list |
| `03-search.png` | Searching by source application |
| `04-save.png` | Saving an image entry as PNG, JPEG or WebP from its right-click menu |
| `05-preferences.png` | General settings, including notifications, their sound and the shortcut |
| `06-privacy.png` | Confidential-copy skips, the ignore list and backups |
| `07-statistics.png` | Synthetic local copy totals and the Statistics line chart |

Every entry in them comes from a synthetic fixture. No real clipboard content
appears in any screenshot, which is not a nicety: a clipboard manager's
screenshots are exactly where a real secret would end up on a public store page.

The app icon is taken from the bundle's `iconfile.icns`, built from
`build/appicon.png` at 1024×1024. macOS icons may carry alpha, unlike iOS.

## 12. App Review Information

| Field | Value |
| --- | --- |
| Sign-in required | No |
| Demo account | Not needed |
| Contact | The developer account's own name, email and phone |

Notes for the reviewer:

```
Copy That is a menu bar utility with no Dock icon. Its first launch opens a short Welcome window that identifies the menu bar icon and the Shift-Command-V shortcut. After the introduction, it starts quietly with its icon in the menu bar at the top right of the screen. Click that icon, press Shift-Command-V, or open the app again while it is already running to show the popup.

Copy some text in any app first so the history has something in it.

The app asks for one optional permission: Notifications, for the alert shown when something is copied or reused. It can be declined and the app remains fully functional apart from that alert.

This build requests no Accessibility permission and contains no Accessibility code. Submission 989d447d (version 0.7.0, build 5) was rejected under guideline 2.4.5 because the app used Accessibility to send a Command-V keystroke. That feature has been removed from this build entirely, along with the preferences that offered it: the keystroke path is compiled out, and the binary references no Accessibility API. Choosing an entry now copies it to the clipboard and returns the user to the application they were working in, and they press Command-V themselves.

The read-write user-selected files entitlement is used by two features. Save as File writes a clipboard entry to the location chosen in the standard save panel, or to a folder the user chose in Preferences > Clipboard > Saving files; an app-scoped bookmark keeps access to that folder. Preferences > Privacy > Backup saves a backup file to the location chosen in the save panel and imports one chosen in the open panel.

The app makes no network connections. It has no account, no telemetry, no third-party analytics and no third-party SDKs, and this build contains no auto-update mechanism. The Statistics tab aggregates copy counts entirely on the device. It stores no clipboard content, hashes, source-application names or per-copy event log, automatically discards totals older than 370 days, and can be reset independently under Preferences. This on-device processing is not transmitted to us or any third party.
```

## 13. Export compliance

`ITSAppUsesNonExemptEncryption` is already `false` in the bundle's `Info.plist`,
so App Store Connect stops asking on every upload. The app ships no
cryptography of its own and opens no sockets.

## 14. Version and build rules

The rule that costs the most to learn the hard way: **a marketing version that
has already been released can never be submitted again.** Raising only the
build number does not reopen it. `scripts/package-appstore.sh` runs
`scripts/asc` before it builds, which asks App Store Connect and refuses early.

- `CFBundleShortVersionString` comes from `wails.json` and must match `appVersion`.
- `CFBundleVersion` comes from `BUILD_NUMBER` and must be strictly higher than
  every build already uploaded for this macOS app, including builds under older
  marketing versions. It does not reset for a new version.

```bash
AC_API_KEY_P8=~/path/AuthKey_XXXXXXXXXX.p8 \
AC_API_KEY_ID=XXXXXXXXXX \
AC_API_ISSUER_ID=<issuer uuid from Users and Access, Integrations> \
BUILD_NUMBER=NEXT_BUILD_NUMBER \
APP_IDENTITY="3rd Party Mac Developer Application: An Vu (88BTYX26S4)" \
INSTALLER_IDENTITY="3rd Party Mac Developer Installer: An Vu (88BTYX26S4)" \
PROFILE=~/path/Geda_Clipboard_MAS.provisionprofile \
  ./scripts/package-appstore.sh
```

Upload the resulting `.pkg` with Transporter.
