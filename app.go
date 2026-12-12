package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"geda-clipboard/internal/appdir"
	"geda-clipboard/internal/autostart"
	"geda-clipboard/internal/backup"
	"geda-clipboard/internal/clipboard"
	"geda-clipboard/internal/hotkeys"
	"geda-clipboard/internal/imageutil"
	"geda-clipboard/internal/notify"
	"geda-clipboard/internal/savefile"
	"geda-clipboard/internal/settings"
	"geda-clipboard/internal/statistics"
	"geda-clipboard/internal/store"
	"geda-clipboard/internal/tray"
	"geda-clipboard/internal/updater"
	"geda-clipboard/internal/window"
)

const (
	// A thumbnail is shown both in a row and in the hover detail card. These
	// bounds keep the opt-in Large preset sharp without inflating the history
	// index with full-size image data on every save.
	thumbMaxW = 480
	thumbMaxH = 240

	// Size of the source-app icon captured alongside each entry.
	appIconPx = 32

	// Provenance shown for a copy that arrived from another device over
	// Universal Clipboard. The pasteboard never says which device it was, so
	// this is as specific as the label can honestly be, and there is no icon.
	remoteSourceName = "Universal Clipboard"

	// The settings view needs more room than the popup list.
	settingsWidth  = 760
	settingsHeight = 640

	// Welcome is deliberately smaller than Preferences: it has one focused job
	// and should read as an introduction, not another settings surface.
	welcomeWidth  = 600
	welcomeHeight = 462

	// previewGutter is the width of the transparent strip the popup window keeps
	// to the left of the list, so the hover preview card has somewhere to appear
	// beside the row it describes. The list panel itself stays PopupWidth wide;
	// the gutter only costs window area, not visible chrome.
	previewGutter = 300

	// panelRadius matches --radius-panel in the stylesheet: the frosted window
	// material is rounded to the same corners the panel draws for itself.
	panelRadius = 12

	// The native window shadow is unusable on a translucent WebView window (see
	// internal/window), so the panel casts its own in CSS -- and a shadow has
	// nowhere to fall unless the window is bigger than the panel. These are the
	// transparent margins the window keeps for it, sized to what the shadow
	// actually reaches: 0 8px 24px spreads half its blur, 12px, outwards, and
	// 8px of that is spent moving down. Keeping the top margin as small as it
	// can be is what lets the popup still sit close under the menu bar.
	// Matches --shadow-top, --shadow-side and --shadow-bottom in the stylesheet.
	shadowTop    = 8
	shadowSide   = 16
	shadowBottom = 24
)

// View identifies which screen the single window is currently showing.
type View string

const (
	ViewPopup    View = "popup"
	ViewSettings View = "settings"
	ViewWelcome  View = "welcome"
)

type popupCloseReason uint8

const (
	popupCloseRequested popupCloseReason = iota
	popupCloseBlurred
	popupCloseSelected
)

type popupFocusAction uint8

const (
	popupFocusNone popupFocusAction = iota
	popupFocusRestore
	popupFocusPaste
)

func focusActionForClose(reason popupCloseReason, pasteBack, pasteSupported bool) popupFocusAction {
	if reason == popupCloseBlurred {
		return popupFocusNone
	}
	if reason == popupCloseSelected && pasteBack && pasteSupported {
		return popupFocusPaste
	}
	return popupFocusRestore
}

// App is the Wails-bound application object. Every exported method is callable
// from the frontend.
type App struct {
	ctx    context.Context
	cancel context.CancelFunc

	trayIcon []byte

	settings *settings.Manager
	store    *store.Store
	stats    *statistics.Store
	watcher  *clipboard.Watcher
	hotkeys  *hotkeys.Manager

	mu         sync.Mutex
	visible    bool
	view       View
	popupEpoch uint64
	anchor     tray.Anchor
	iconCache  map[string]string

	// pendingImport is the backup the user picked in the open panel. Import
	// accepts only that file, so the frontend can never name an arbitrary path.
	pendingImport string

	// lastSaved is the file written by the most recent "Save as File". Reveal
	// accepts only that path, so the frontend can never name an arbitrary one.
	lastSaved string

	// hotkeyErr holds why the shortcut is not registered. A shortcut is the
	// only way into a menu bar app for most users, so a failure that only
	// reached the log left them with an app that looked broken and no way to
	// find out why; preferences now say so.
	hotkeyErr string
}

// NewApp constructs the application. Settings and history are loaded eagerly so
// the window can be sized correctly before Wails starts.
func NewApp(trayIcon []byte) *App {
	a := &App{
		trayIcon:  trayIcon,
		view:      ViewPopup,
		iconCache: make(map[string]string),
	}

	// Load always returns a usable Manager, so an error here means "running on
	// defaults, changes will not persist" rather than "cannot start".
	sm, err := settings.Load()
	if err != nil {
		log.Println("settings: falling back to defaults:", err)
	}
	a.settings = sm
	if a.settings.NeedsWelcome() {
		a.view = ViewWelcome
	}

	cfg := a.settings.Get()

	st, err := store.Open(cfg.MaxItems)
	if err != nil {
		log.Println("history: unavailable, running without persistence:", err)
	}
	a.store = st

	stats, err := statistics.Open()
	if err != nil {
		log.Println("statistics: unavailable, running without persistence:", err)
	}
	a.stats = stats

	return a
}

// PopupWidth is the configured popup width, used to size the window at startup.
func (a *App) PopupWidth() int { return a.settings.Get().PopupWidth }

// PopupHeight is the configured popup height.
func (a *App) PopupHeight() int { return a.settings.Get().PopupHeight }

// PopupGutter is the width of the transparent strip the popup window reserves
// on its left for the hover preview card, or 0 when previews are off. The
// frontend needs it to lay the panel out flush with the right of the window.
func (a *App) PopupGutter() int {
	if !a.settings.Get().PreviewOnHover {
		return 0
	}
	return previewGutter
}

// OnStartup wires up the tray, clipboard watcher and hotkey once Wails is ready.
func (a *App) OnStartup(ctx context.Context) {
	a.ctx = ctx

	watchCtx, cancel := context.WithCancel(ctx)
	a.cancel = cancel

	cfg := a.settings.Get()

	if err := tray.Start(a, a.trayIcon, appName); err != nil {
		log.Println("tray:", err)
	}

	a.watcher = clipboard.NewWatcher(a.onClipboardChange)
	go a.watcher.Run(watchCtx)

	a.hotkeys = hotkeys.New(a.TogglePopup)
	a.registerHotkey(cfg.Hotkey)

	a.settings.OnChange(a.onSettingsChanged)

	// SMAppService registers the bundle by identity rather than by path, so
	// this no longer has to repair a login item that a rename or a move had
	// left pointing at nothing. It stays because registration is per-user
	// state that lives outside the app: re-asserting the preference on launch
	// is what makes the two agree again after the app is reinstalled.
	if cfg.LaunchAtLogin {
		if err := autostart.Set(true); err != nil {
			log.Println("autostart:", err)
		}
	}

	window.SetDockIconVisible(cfg.ShowDockIcon)

	notify.RequestPermission()

	// A no-op in the App Store build, where no updater is compiled in. Sparkle
	// asks before its first automatic check, so this does not reach the
	// network without the user having agreed to it.
	updater.Start()
}

// UpdatesSupported reports whether this build can check for updates. The App
// Store build cannot, and updates there arrive through the App Store instead;
// the frontend hides the control rather than offering one that does nothing.
func (a *App) UpdatesSupported() bool { return updater.Available() }

// CheckForUpdates runs a user-initiated check, showing Sparkle's own UI.
func (a *App) CheckForUpdates() { updater.CheckNow() }

// OnShutdown releases resources.
func (a *App) OnShutdown(ctx context.Context) {
	if a.cancel != nil {
		a.cancel()
	}
	if a.hotkeys != nil {
		a.hotkeys.Unregister()
	}
	tray.Stop()
	if a.store != nil {
		if err := a.store.Close(); err != nil {
			log.Println("history: final save failed:", err)
		}
	}
	if a.stats != nil {
		if err := a.stats.Close(); err != nil {
			log.Println("statistics: final save failed:", err)
		}
	}
}

func (a *App) onSettingsChanged(cfg settings.Settings) {
	if a.store != nil {
		a.store.SetMaxItems(cfg.MaxItems)
	}

	if a.hotkeys != nil && a.hotkeys.Spec() != cfg.Hotkey {
		a.registerHotkey(cfg.Hotkey)
	}

	if err := autostart.Set(cfg.LaunchAtLogin); err != nil {
		log.Println("autostart:", err)
	}

	window.SetDockIconVisible(cfg.ShowDockIcon)
}

// registerHotkey claims spec and remembers why it could not be claimed, so
// preferences can say so instead of leaving the user to guess.
func (a *App) registerHotkey(spec string) {
	err := a.hotkeys.Register(spec)

	// Report the cause rather than the wrapper. The Manager prefixes the spec
	// it failed on, which the UI is already showing next to the message.
	message := ""
	if err != nil {
		message = err.Error()
		if cause := errors.Unwrap(err); cause != nil {
			message = cause.Error()
		}
	}

	a.mu.Lock()
	a.hotkeyErr = message
	a.mu.Unlock()

	if err != nil {
		log.Println("hotkey:", err)
	}
}

// ---------------------------------------------------------------------------
// Clipboard capture
// ---------------------------------------------------------------------------

func (a *App) onClipboardChange(snap clipboard.Snapshot, source clipboard.App) {
	if a.store == nil {
		return
	}
	cfg := a.settings.Get()

	if cfg.IgnoreConcealed && snap.Concealed {
		return
	}
	if cfg.IgnoreTransient && snap.Transient {
		return
	}
	if snap.Remote {
		// A copy handed over from another device has no app behind it on this
		// machine. Whatever happens to be frontmost here did not produce it, so
		// naming it would be a lie -- and matching it against the ignore list
		// would drop an unrelated copy.
		source = clipboard.App{Name: remoteSourceName}
	} else if cfg.IsIgnored(source.Name) {
		return
	}
	if (snap.Kind == clipboard.KindImage && !cfg.CaptureImages) ||
		(snap.Kind == clipboard.KindFile && !cfg.CaptureFiles) {
		return
	}

	capture := store.Capture{
		SourceApp:     source.Name,
		SourceIconKey: source.BundleID,
		SourceIcon:    a.appIcon(source.BundleID),
		At:            time.Now(),
	}

	switch snap.Kind {
	case clipboard.KindText:
		capture.Kind = store.KindText
		capture.Text = snap.Text
	case clipboard.KindImage:
		thumb, w, h, err := imageutil.Thumbnail(snap.Image, thumbMaxW, thumbMaxH)
		if err != nil {
			log.Println("thumbnail:", err)
			return
		}
		capture.Kind = store.KindImage
		capture.Image = snap.Image
		capture.Thumb = thumb
		capture.ImageW = w
		capture.ImageH = h
		// The decode above is the app's single largest allocation.
		defer releaseMemory()
	case clipboard.KindFile:
		capture.Kind = store.KindFile
		for _, file := range snap.Files {
			capture.Files = append(capture.Files, store.FileReference{
				Path: file.Path, Bookmark: file.Bookmark,
			})
		}
	default:
		return
	}

	item, isNew, err := a.store.Add(capture)
	if err != nil {
		log.Println("history add:", err)
		return
	}
	if a.stats != nil {
		if err := a.stats.RecordAt(string(capture.Kind), !isNew, capture.At); err != nil {
			log.Println("statistics record:", err)
		}
	}

	a.emitHistoryChanged()

	if cfg.NotifyOnCopy {
		a.notifyCopied(item, isNew)
	}
}

func (a *App) notifyCopied(item *store.Item, isNew bool) {
	title := "Copied"
	if !isNew && item.CopyCount > 1 {
		title = fmt.Sprintf("Copied again (%d×)", item.CopyCount)
	}

	subtitle := ""
	if item.SourceApp != "" {
		subtitle = "from " + item.SourceApp
	}

	a.notifyItem(item, title, subtitle)
}

// appIcon returns a cached data URL for an app's icon.
func (a *App) appIcon(bundleID string) string {
	if bundleID == "" {
		return ""
	}

	a.mu.Lock()
	cached, ok := a.iconCache[bundleID]
	a.mu.Unlock()
	if ok {
		return cached
	}

	url := imageutil.DataURL(clipboard.AppIconPNG(bundleID, appIconPx))
	if url == "" {
		// The lookup can fail for reasons that pass: an app on a volume that is
		// briefly unavailable, or one Launch Services has not indexed yet.
		// Caching the miss would hide that app's icon until the next restart.
		return ""
	}

	a.mu.Lock()
	a.iconCache[bundleID] = url
	a.mu.Unlock()

	return url
}

func (a *App) emitHistoryChanged() {
	if a.ctx == nil {
		return
	}
	wruntime.EventsEmit(a.ctx, "history:changed")
}

// ---------------------------------------------------------------------------
// Tray handling
// ---------------------------------------------------------------------------

// OnLeftClick toggles the popup, anchored under the tray icon.
func (a *App) OnLeftClick(anchor tray.Anchor) {
	if a.settings.NeedsWelcome() {
		a.showWelcome()
		return
	}

	a.mu.Lock()
	a.anchor = anchor
	visible := a.visible && a.view == ViewPopup
	a.mu.Unlock()

	if visible {
		a.HidePopup()
		return
	}
	a.showPopupAt(anchor)
}

// OnRightClick behaves the same as a left click; the popup itself carries the
// menu actions rather than a separate context menu.
func (a *App) OnRightClick(anchor tray.Anchor) {
	a.OnLeftClick(anchor)
}

// TogglePopup shows or hides the popup. Bound to the global hotkey and callable
// from the frontend.
func (a *App) TogglePopup() {
	if a.settings.NeedsWelcome() {
		a.showWelcome()
		return
	}

	a.mu.Lock()
	visible := a.visible && a.view == ViewPopup
	anchor := a.anchor
	a.mu.Unlock()

	if visible {
		a.HidePopup()
		return
	}
	a.showPopupAt(anchor)
}

// onSecondInstanceLaunch turns an otherwise invisible repeat launch into a
// useful action. Welcome remains authoritative until it has been completed;
// afterwards, opening the executable means "show my clipboard" and never
// toggles an already-visible popup off.
func (a *App) onSecondInstanceLaunch() {
	if a.settings.NeedsWelcome() {
		a.showWelcome()
		return
	}

	a.mu.Lock()
	anchor := a.anchor
	a.mu.Unlock()
	a.showPopupAt(anchor)
}

func (a *App) showPopupAt(anchor tray.Anchor) {
	if a.ctx == nil {
		return
	}

	// Capture the app the user was working in *before* our window takes focus,
	// so a later paste goes back to the right place.
	clipboard.RememberFrontmost()

	cfg := a.settings.Get()
	w, h := cfg.PopupWidth, cfg.PopupHeight
	gutter := 0
	if cfg.PreviewOnHover {
		gutter = previewGutter
	}

	a.mu.Lock()
	a.view = ViewPopup
	a.visible = true
	a.popupEpoch++
	if anchor.Work.W != 0 {
		a.anchor = anchor
	} else {
		anchor = a.anchor
	}
	a.mu.Unlock()

	wruntime.EventsEmit(a.ctx, "view:changed", string(ViewPopup))
	wruntime.WindowSetSize(a.ctx, w+gutter+2*shadowSide, h+shadowTop+shadowBottom)
	// The frosted material has to stop where the panel starts, or the gutter
	// and the shadow margins show as a grey slab instead of being see-through.
	window.SetPanelInset(gutter+shadowSide, shadowTop, shadowSide, shadowBottom, panelRadius)

	place, ok := popupPosition(cfg.PopupPlacement, anchor, w, h, gutter+shadowSide, shadowTop)
	switch {
	case !ok:
		// Neither the pointer nor the tray icon could be located.
		wruntime.WindowCenter(a.ctx)
	case moveWindow(place.GlobalX, place.GlobalY):
		// Placed in global coordinates, so the popup can open on whichever
		// display the pointer or the icon is on.
	default:
		// The window could not be found natively. Wails resolves these
		// coordinates against the screen the window already occupies, which is
		// right whenever that is also the screen being aimed at.
		wruntime.WindowSetPosition(a.ctx, place.RelX, place.RelY)
	}

	wruntime.WindowShow(a.ctx)
	window.Focus()

	// The web view can only take keyboard focus once the window is on screen
	// and focused, so the search field is claimed from here rather than from
	// the "view:changed" above -- focusing while the window is still hidden
	// leaves the caret nowhere and the first keystrokes go to the document.
	wruntime.EventsEmit(a.ctx, "popup:shown")
}

// placement is a resolved popup position, given both ways: relative to the work
// area of the screen it was computed for, which is what Wails takes, and in the
// global space spanning every display, which is what moveWindow takes.
type placement struct {
	RelX, RelY       int
	GlobalX, GlobalY int
}

// Both are variables so the placement logic can be tested without a window
// server to ask for the pointer or a window to move.
var (
	cursorAnchor = tray.CursorAnchor
	moveWindow   = window.MoveTo
)

// popupPosition resolves where the popup should open for the given placement
// mode. Each mode falls back to the other when its own source is unavailable:
// the tray anchor is unknown until the icon has been clicked once, and the
// pointer cannot be read on every platform. ok is false only when neither can
// answer, which leaves the caller to centre the window.
//
// w and h are the size of the visible list panel; insetX and insetY are how far
// inside the window the panel's top-left corner sits -- the preview gutter plus
// the side shadow margin across, the top shadow margin down. The placement is
// computed for the panel and then shifted back by those insets, so the list
// still lands where the user aimed -- unless that would push the window off the
// top or left edge, in which case the window stops there and the panel sits
// inset-deep in from where it was aimed.
func popupPosition(mode string, anchor tray.Anchor, w, h, insetX, insetY int) (placement, bool) {
	resolve := func(a tray.Anchor, at func(int, int) (int, int)) placement {
		x, y := at(w, h)
		if x -= insetX; x < 0 {
			x = 0
		}
		if y -= insetY; y < 0 {
			y = 0
		}
		globalX, globalY := a.Global(x, y)
		return placement{RelX: x, RelY: y, GlobalX: globalX, GlobalY: globalY}
	}

	atCursor := func() (placement, bool) {
		cursor, ok := cursorAnchor()
		if !ok {
			return placement{}, false
		}
		return resolve(cursor, cursor.CursorPopupPosition), true
	}

	atIcon := func() (placement, bool) {
		if anchor.Work.W == 0 {
			return placement{}, false
		}
		return resolve(anchor, anchor.PopupPosition), true
	}

	if mode == settings.PlacementCursor {
		if p, ok := atCursor(); ok {
			return p, true
		}
		return atIcon()
	}

	if p, ok := atIcon(); ok {
		return p, true
	}
	return atCursor()
}

// releasing keeps at most one release in flight, so a burst of copies cannot
// queue up a collection per item.
var releasing atomic.Bool

// releaseMemory hands the Go heap's free spans back to the operating system.
//
// Reserved for capturing an image, which is the one point where this app
// allocates enough for the difference to show: decoding a full-screen
// screenshot to build a thumbnail costs tens of megabytes for a moment, and the
// collector is in no hurry to return that arena, so a background utility ends
// up holding a high-water mark it will never need again. It is deliberately not
// called when the popup closes -- that path allocates little, and it closes
// often enough that a forced stop-the-world collection each time would cost
// more than the handful of bytes it recovers.
func releaseMemory() {
	if !releasing.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer releasing.Store(false)
		debug.FreeOSMemory()
	}()
}

// HidePopup handles a deliberate close from the shortcut, tray or frontend.
// It returns focus only when the popup was showing and the user has not moved
// into a different window.
func (a *App) HidePopup() {
	action, epoch, guard := a.closePopup(popupCloseRequested, false)
	if action == popupFocusRestore {
		a.restoreFocusAfterClose(epoch, guard)
	}
}

// closePopup hides whichever view is showing and resets it to the list. Blur
// and selection use the same state transition but decide focus differently.
func (a *App) closePopup(reason popupCloseReason, pasteBack bool) (popupFocusAction, uint64, clipboard.FocusGuard) {
	if a.ctx == nil {
		return popupFocusNone, 0, clipboard.FocusGuard{}
	}
	var guard clipboard.FocusGuard
	canRestore := false
	if reason != popupCloseBlurred {
		guard, canRestore = clipboard.CaptureFocusGuard()
	}
	a.mu.Lock()
	wasPopup := a.visible && a.view == ViewPopup
	epoch := a.popupEpoch
	a.visible = false
	wasNonPopup := a.view != ViewPopup
	a.view = ViewPopup
	a.mu.Unlock()

	wruntime.WindowHide(a.ctx)

	// Put the frontend back on the list only once the window is off screen,
	// and only when it was showing preferences. Doing it before the window
	// hides flashes the list inside the settings-sized panel; leaving it undone
	// means the next show paints one frame of stale preferences, because the
	// show path emits its own "view:changed" microseconds before the window
	// appears and the web view cannot repaint that fast.
	if wasNonPopup {
		wruntime.EventsEmit(a.ctx, "view:changed", string(ViewPopup))
	}
	if !wasPopup || !canRestore {
		return popupFocusNone, epoch, guard
	}
	return focusActionForClose(reason, pasteBack, clipboard.PasteSupported()), epoch, guard
}

func (a *App) popupStillClosed(epoch uint64) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.popupEpoch == epoch && !a.visible
}

func (a *App) canFinishPopupAction(epoch uint64, guard clipboard.FocusGuard) bool {
	return a.popupStillClosed(epoch) && guard.CanRestore()
}

func (a *App) restoreFocusAfterClose(epoch uint64, guard clipboard.FocusGuard) bool {
	// Wails hides the window asynchronously; let it release keyboard focus
	// before activating the target, and respect any intervening outside click.
	time.Sleep(80 * time.Millisecond)
	if !a.canFinishPopupAction(epoch, guard) {
		return false
	}
	return clipboard.RestoreFocus()
}

// OnWindowBlur is called by the frontend when the window loses focus. The popup
// dismisses itself, matching how menu bar popovers behave; the settings view
// stays put so the user can switch to another app while editing preferences.
func (a *App) OnWindowBlur() {
	a.mu.Lock()
	visiblePopup := a.visible && a.view == ViewPopup
	a.mu.Unlock()
	foreground := window.IsForeground()

	if shouldHideOnBlur(visiblePopup, foreground) {
		a.closePopup(popupCloseBlurred, false)
		return
	}

	// WebView2 can briefly blur while a StartHidden window transfers focus from
	// the native frame into the browser. Re-nudge the WebView instead of treating
	// that hand-off as an outside click and immediately hiding the popup.
	if visiblePopup && foreground {
		window.Focus()
	}
}

func shouldHideOnBlur(visiblePopup, foreground bool) bool {
	return visiblePopup && !foreground
}

// ---------------------------------------------------------------------------
// Frontend API: save as file
// ---------------------------------------------------------------------------

// SaveResult describes a saved file. Name is empty when the user cancelled
// the save panel.
type SaveResult struct {
	Name string `json:"name"`
	// Folder is the name of the folder the file went to, for the confirmation.
	Folder string `json:"folder"`
}

// SaveOptions lists the formats an entry can be saved as, default first. File
// entries get none: they already are files.
func (a *App) SaveOptions(id string) ([]savefile.Option, error) {
	if a.store == nil {
		return nil, fmt.Errorf("history unavailable")
	}
	item, ok := a.store.Get(id)
	if !ok {
		return nil, fmt.Errorf("history entry not found")
	}
	switch item.Kind {
	case store.KindImage:
		return savefile.ImageOptions(), nil
	case store.KindText:
		return savefile.TextOptions(item.Text), nil
	}
	return []savefile.Option{}, nil
}

// SaveAsFile writes an entry out as a file in the given format, or in the
// entry's default format when format is empty. Depending on the preference it
// either opens a save panel -- hiding the popup first -- or writes a
// timestamped file into the chosen folder.
func (a *App) SaveAsFile(id, format string) (SaveResult, error) {
	if a.store == nil {
		return SaveResult{}, fmt.Errorf("history unavailable")
	}
	item, ok := a.store.Get(id)
	if !ok {
		return SaveResult{}, fmt.Errorf("history entry not found")
	}

	f := savefile.Format(format)
	var (
		data  []byte
		title string
		err   error
	)
	switch item.Kind {
	case store.KindImage:
		if f == "" {
			f = savefile.ImageOptions()[0].Format
		}
		raw, readErr := a.store.ImageBytes(id)
		if readErr != nil {
			return SaveResult{}, fmt.Errorf("read image: %w", readErr)
		}
		data, err = savefile.EncodeImage(f, raw)
		title = "Save Image"
	case store.KindText:
		if f == "" {
			f = savefile.TextOptions(item.Text)[0].Format
		}
		data, err = savefile.EncodeText(f, item.Text)
		title = "Save Text"
	default:
		err = savefile.ErrUnsupported
	}
	if err != nil {
		return SaveResult{}, err
	}

	ext := savefile.Extension(f)
	name := savefile.FileName(time.Now(), ext)
	cfg := a.settings.Get()
	if cfg.SaveLocation == settings.SaveToFolder {
		return a.saveToFolder(cfg, name, data)
	}
	return a.saveWithPanel(title, name, ext, data)
}

// saveToFolder writes into the folder chosen in preferences. The popup stays
// open so it can confirm the save and offer to reveal the file.
func (a *App) saveToFolder(cfg settings.Settings, name string, data []byte) (SaveResult, error) {
	dir, stop, err := clipboard.StartFileAccess(cfg.SaveFolder, cfg.SaveFolderBookmark)
	if err != nil {
		return SaveResult{}, fmt.Errorf("the save folder is no longer available; choose it again in Preferences")
	}
	defer stop()
	path, err := savefile.CreateUnique(dir, name, data)
	if err != nil {
		return SaveResult{}, fmt.Errorf("save file: %w", err)
	}
	a.mu.Lock()
	a.lastSaved = path
	a.mu.Unlock()
	return SaveResult{Name: filepath.Base(path), Folder: filepath.Base(dir)}, nil
}

// saveWithPanel hides the popup and asks where to save. The panel is a window
// of its own: the popup would dismiss itself the moment the panel took focus,
// and a sheet attached to a hidden window never appears.
func (a *App) saveWithPanel(title, name, ext string, data []byte) (SaveResult, error) {
	_, epoch, _ := a.closePopup(popupCloseRequested, false)

	path, err := savefile.ChoosePath(title, name, ext)
	// Showing the panel activated the app; once the save is done, hand focus back
	// to the app the user came from -- unless they reopened the popup, clicked
	// elsewhere or switched apps while a slow write was still running.
	guard, canRestore := clipboard.CaptureFocusGuard()
	defer func() {
		if canRestore && a.canFinishPopupAction(epoch, guard) {
			clipboard.RestoreFocus()
		}
	}()
	if err == nil && path != "" {
		err = savefile.WriteChosen(path, data)
	}
	if err != nil {
		// The popup is already gone, so an error returned to it would never be
		// seen, and a notification may be turned off. A dialog always shows.
		if _, dialogErr := wruntime.MessageDialog(a.ctx, wruntime.MessageDialogOptions{
			Type:    wruntime.ErrorDialog,
			Title:   "Could not save the file",
			Message: err.Error(),
		}); dialogErr != nil {
			log.Println("save error dialog:", dialogErr)
		}
		return SaveResult{}, err
	}
	if path == "" {
		return SaveResult{}, nil
	}
	a.mu.Lock()
	a.lastSaved = path
	a.mu.Unlock()
	return SaveResult{Name: filepath.Base(path), Folder: filepath.Base(filepath.Dir(path))}, nil
}

// RevealSavedFile shows the most recently saved file in Finder or Explorer.
func (a *App) RevealSavedFile() error {
	a.mu.Lock()
	path := a.lastSaved
	a.mu.Unlock()
	if path == "" {
		return fmt.Errorf("no file has been saved yet")
	}
	// The file manager takes focus, which would dismiss the popup anyway; close
	// it first so it does not flash while the other app comes forward.
	a.closePopup(popupCloseRequested, false)
	// A file in the chosen folder lies outside the sandbox container, so hold
	// the folder's access while Finder is asked to show it.
	cfg := a.settings.Get()
	if cfg.SaveFolder != "" && filepath.Dir(path) == filepath.Clean(cfg.SaveFolder) {
		if _, stop, err := clipboard.StartFileAccess(cfg.SaveFolder, cfg.SaveFolderBookmark); err == nil {
			defer stop()
		}
	}
	return savefile.Reveal(path)
}

// ChooseSaveFolder asks for the folder "Save as File" writes into, remembers
// access to it and switches saving to that folder. It returns the stored
// preferences, unchanged when the user cancels.
func (a *App) ChooseSaveFolder() (settings.Settings, error) {
	if a.ctx == nil {
		return a.GetSettings(), fmt.Errorf("folder picker unavailable")
	}
	cfg := a.settings.Get()
	// Wails refuses to open the picker at all when the default directory is
	// missing, so a deleted or unmounted folder must not block choosing anew.
	start := cfg.SaveFolder
	if info, statErr := os.Stat(start); start != "" && (statErr != nil || !info.IsDir()) {
		start = ""
	}
	path, err := wruntime.OpenDirectoryDialog(a.ctx, wruntime.OpenDialogOptions{
		Title:                "Choose a Folder for Saved Files",
		DefaultDirectory:     start,
		CanCreateDirectories: true,
	})
	if err != nil || path == "" {
		return a.GetSettings(), err
	}
	bookmark, err := savefile.FolderBookmark(path)
	if err != nil {
		return a.GetSettings(), fmt.Errorf("remember access to %s: %w", filepath.Base(path), err)
	}
	cfg.SaveFolder = path
	cfg.SaveFolderBookmark = bookmark
	cfg.SaveLocation = settings.SaveToFolder
	saved, err := a.settings.Save(cfg)
	return frontendSettings(saved), err
}

// ---------------------------------------------------------------------------
// Frontend API: backup
// ---------------------------------------------------------------------------

var backupFilters = []wruntime.FileFilter{{
	DisplayName: appName + " Backup (*." + backup.Extension + ")",
	Pattern:     "*." + backup.Extension,
}}

// BackupPreview describes the file chosen for import before anything merges.
type BackupPreview struct {
	Name     string          `json:"name"`
	Manifest backup.Manifest `json:"manifest"`
}

// ExportBackup asks where to save a backup and writes it. It returns the saved
// file name, or an empty string when the user cancels the panel.
func (a *App) ExportBackup(opts backup.Options) (string, error) {
	if a.ctx == nil || a.stats == nil || a.store == nil {
		return "", fmt.Errorf("backup unavailable")
	}
	name := appName + " Backup " + time.Now().Format("2006-01-02") + "." + backup.Extension
	path, err := wruntime.SaveFileDialog(a.ctx, wruntime.SaveDialogOptions{
		Title:                "Export Backup",
		DefaultFilename:      name,
		Filters:              backupFilters,
		CanCreateDirectories: true,
	})
	if err != nil || path == "" {
		return "", err
	}
	if _, err := backup.WriteFile(path, opts, a.stats, a.store, appVersion); err != nil {
		return "", fmt.Errorf("export backup: %w", err)
	}
	return filepath.Base(path), nil
}

// ChooseBackup asks for a backup to import and returns what it contains. An
// empty name means the user cancelled.
func (a *App) ChooseBackup() (BackupPreview, error) {
	if a.ctx == nil {
		return BackupPreview{}, fmt.Errorf("backup unavailable")
	}
	path, err := wruntime.OpenFileDialog(a.ctx, wruntime.OpenDialogOptions{
		Title:   "Import Backup",
		Filters: backupFilters,
	})
	if err != nil || path == "" {
		return BackupPreview{}, err
	}
	manifest, err := backup.Inspect(path)
	if err != nil {
		return BackupPreview{}, err
	}
	a.mu.Lock()
	a.pendingImport = path
	a.mu.Unlock()
	return BackupPreview{Name: filepath.Base(path), Manifest: manifest}, nil
}

// ImportBackup merges the backup chosen by ChooseBackup into history and
// statistics.
func (a *App) ImportBackup() (backup.Result, error) {
	a.mu.Lock()
	path := a.pendingImport
	a.pendingImport = ""
	a.mu.Unlock()
	if path == "" {
		return backup.Result{}, fmt.Errorf("choose a backup to import first")
	}
	if a.stats == nil || a.store == nil {
		return backup.Result{}, fmt.Errorf("backup unavailable")
	}
	dataDir, err := appdir.Data()
	if err != nil {
		return backup.Result{}, err
	}
	result, err := backup.Import(path, dataDir, a.stats, a.store, func(png []byte) (string, int, int, error) {
		return imageutil.Thumbnail(png, thumbMaxW, thumbMaxH)
	})
	if result.History.Added > 0 || result.History.Merged > 0 || result.History.Evicted > 0 {
		a.emitHistoryChanged()
	}
	return result, err
}

// ---------------------------------------------------------------------------
// Frontend API: history
// ---------------------------------------------------------------------------

// List returns history entries matching query and optional filters, pinned
// entries first.
func (a *App) List(query, kind, source string) []*store.Item {
	if a.store == nil {
		return []*store.Item{}
	}
	items := a.store.ListPreviewFiltered(query, kind, source)
	if items == nil {
		return []*store.Item{}
	}
	return items
}

// GetFilterOptions returns filter values from the complete current history.
func (a *App) GetFilterOptions() store.FilterOptions {
	if a.store == nil {
		return store.FilterOptions{Sources: []store.SourceOption{}}
	}
	options := a.store.Options()
	if options.Sources == nil {
		options.Sources = []store.SourceOption{}
	}
	return options
}

// maxIconKeysPerRequest bounds one icon lookup. The popup asks only for rows
// within two viewports, which hold far fewer distinct applications.
const maxIconKeysPerRequest = 64

// GetSourceIcons returns source-application icons keyed by SourceIconKey for
// the rows the popup is about to show. Missing keys are omitted.
func (a *App) GetSourceIcons(keys []string) map[string]string {
	if a.store == nil || len(keys) == 0 {
		return map[string]string{}
	}
	if len(keys) > maxIconKeysPerRequest {
		keys = keys[:maxIconKeysPerRequest]
	}
	return a.store.SourceIcons(keys)
}

// GetItem returns bounded display data for one entry. The popup list uses
// lightweight summaries and calls this only for visible or inspected rows, so
// text payloads, thumbnails and source icons do not inflate list refreshes or
// block the WebView when a large text entry is hovered.
func (a *App) GetItem(id string) (*store.Item, error) {
	if a.store == nil {
		return nil, fmt.Errorf("history unavailable")
	}
	item, ok := a.store.GetPreview(id)
	if !ok {
		return nil, fmt.Errorf("history entry not found")
	}
	// These fields are storage implementation details, not display data.
	item.ImageFile = ""
	item.Hash = ""
	if item.Kind == store.KindFile {
		refs, _ := a.store.FileReferences(id)
		for idx := range item.Files {
			if idx >= len(refs) {
				item.Files[idx].Missing = true
				continue
			}
			resolved, stop, accessErr := clipboard.StartFileAccess(refs[idx].Path, refs[idx].Bookmark)
			if accessErr == nil {
				_, accessErr = os.Stat(resolved)
			}
			stop()
			item.Files[idx].Missing = accessErr != nil
		}
	}
	return item, nil
}

// ListPinned returns the pinned entries in their effective display order.
func (a *App) ListPinned() []*store.Item {
	if a.store == nil {
		return []*store.Item{}
	}
	items := a.store.ListPinned()
	if items == nil {
		return []*store.Item{}
	}
	return items
}

// Count returns the number of stored entries.
func (a *App) Count() int {
	if a.store == nil {
		return 0
	}
	return a.store.Count()
}

// FullImage returns the full-size PNG for an image entry as a data URL.
func (a *App) FullImage(id string) (string, error) {
	if a.store == nil {
		return "", fmt.Errorf("history unavailable")
	}
	raw, err := a.store.ImageBytes(id)
	if err != nil {
		return "", err
	}
	return imageutil.DataURL(raw), nil
}

// Select puts an entry on the clipboard and, depending on the preference,
// pastes it into the app the user came from. This is the primary action.
func (a *App) Select(id string) error {
	return a.use(id, a.settings.Get().PasteOnSelect)
}

// CopyOnly puts an entry on the clipboard without pasting.
func (a *App) CopyOnly(id string) error {
	return a.use(id, false)
}

// PasteItem puts an entry on the clipboard and always pastes it.
func (a *App) PasteItem(id string) error {
	return a.use(id, true)
}

func (a *App) use(id string, pasteBack bool) error {
	if a.store == nil {
		return fmt.Errorf("history unavailable")
	}
	item, ok := a.store.Get(id)
	if !ok {
		return fmt.Errorf("entry not found")
	}

	var (
		change int64
		err    error
	)
	switch item.Kind {
	case store.KindText:
		change, err = clipboard.WriteText(item.Text)
	case store.KindImage:
		var raw []byte
		raw, err = a.store.ImageBytes(id)
		if err != nil {
			return fmt.Errorf("read image: %w", err)
		}
		change, err = clipboard.WriteImage(raw)
	case store.KindFile:
		files, ok := a.store.FileReferences(id)
		if !ok {
			return fmt.Errorf("file entry not found")
		}
		paths := make([]string, 0, len(files))
		stops := make([]func(), 0, len(files))
		defer func() {
			for idx := len(stops) - 1; idx >= 0; idx-- {
				stops[idx]()
			}
		}()
		for _, file := range files {
			resolved, stop, accessErr := clipboard.StartFileAccess(file.Path, file.Bookmark)
			if accessErr != nil {
				return fmt.Errorf("file is no longer available: %s: %w", file.Name, accessErr)
			}
			stops = append(stops, stop)
			if _, statErr := os.Stat(resolved); statErr != nil {
				return fmt.Errorf("file is no longer available: %s", file.Name)
			}
			paths = append(paths, resolved)
		}
		change, err = clipboard.WriteFiles(paths)
	default:
		return fmt.Errorf("unsupported entry kind %q", item.Kind)
	}
	if err != nil {
		return fmt.Errorf("write clipboard: %w", err)
	}

	// Our own write must not be recorded as a fresh copy.
	if a.watcher != nil {
		a.watcher.Ignore(change)
	}

	// Hide first: the popup holds focus, and a paste or focus restore belongs
	// only to this popup session. An outside click may already have closed it.
	action, epoch, guard := a.closePopup(popupCloseSelected, pasteBack)

	cfg := a.settings.Get()
	if cfg.MoveToTopOnSelect && a.store.MoveToTop(id) {
		a.emitHistoryChanged()
	}

	if action != popupFocusPaste {
		if action == popupFocusRestore {
			a.restoreFocusAfterClose(epoch, guard)
		}
		if cfg.NotifyOnPaste {
			subtitle := ""
			if pasteBack {
				subtitle = "Press " + pasteChord() + " to paste"
			}
			a.notifyItem(item, "Copied to clipboard", subtitle)
		}
		return nil
	}

	// Give the window a moment to actually give up focus. A click elsewhere or
	// a newly opened popup during this delay cancels the pending paste.
	time.Sleep(80 * time.Millisecond)
	if !a.canFinishPopupAction(epoch, guard) {
		if cfg.NotifyOnPaste {
			a.notifyItem(item, "Copied to clipboard", "Press "+pasteChord()+" to paste")
		}
		return nil
	}

	if err := clipboard.Paste(guard); err != nil {
		// The permission check in the paste path can fail before it activates
		// the old app. Return focus so a manual paste still has a target.
		if a.canFinishPopupAction(epoch, guard) {
			clipboard.RestoreFocus()
		}
		// Content is on the clipboard even when the keystroke could not be
		// sent, so report the shortfall rather than failing silently.
		notify.Send(notify.Notification{
			Title: "Copied, but could not paste",
			Body:  pasteFailureHint(err),
			Sound: cfg.NotificationSound,
		})
		return fmt.Errorf("paste: %w", err)
	}

	if cfg.NotifyOnPaste {
		subtitle := ""
		if target := clipboard.Frontmost(); target.Name != "" {
			subtitle = "to " + target.Name
		}
		a.notifyItem(item, "Pasted", subtitle)
	}
	return nil
}

// pasteFailureHint explains what the user can do about a failed paste. Only
// macOS gates synthetic keystrokes behind a permission; elsewhere a failure
// means the target window would not take focus, which retrying usually fixes.
func pasteFailureHint(err error) string {
	if errors.Is(err, clipboard.ErrNoPastePermission) {
		return "Grant Accessibility permission in System Settings › Privacy & Security › Accessibility to paste automatically."
	}
	return "The entry is on your clipboard — press " + pasteChord() + " to paste it yourself."
}

func pasteChord() string {
	if runtime.GOOS == "darwin" {
		return "⌘V"
	}
	return "Ctrl+V"
}

// Keep both copy and reuse notifications behind the same content preference so
// disabling previews cannot expose an entry through a different action.
func notificationBody(item *store.Item, preview bool) string {
	if !preview {
		return "Clipboard content hidden"
	}
	if item.Kind == store.KindImage {
		return fmt.Sprintf("Image · %d × %d", item.ImageW, item.ImageH)
	}
	return notify.Summarise(item.Preview(), 120)
}

// itemNotification builds the alert for an entry. Copies and reuse share it so
// the content and sound preferences cannot apply to one and not the other.
func itemNotification(cfg settings.Settings, item *store.Item, title, subtitle string) notify.Notification {
	return notify.Notification{
		Title:    title,
		Subtitle: subtitle,
		Body:     notificationBody(item, cfg.NotificationPreview),
		Sound:    cfg.NotificationSound,
	}
}

func (a *App) notifyItem(item *store.Item, title, subtitle string) {
	if err := notify.Send(itemNotification(a.settings.Get(), item, title, subtitle)); err != nil {
		log.Println("notify:", err)
	}
}

// TogglePin pins or unpins an entry and returns the new state.
func (a *App) TogglePin(id string) (bool, error) {
	if a.store == nil {
		return false, fmt.Errorf("history unavailable")
	}
	pinned, err := a.store.TogglePin(id)
	if err != nil {
		return false, err
	}
	a.emitHistoryChanged()
	return pinned, nil
}

// SetPinnedPriority replaces the manually arranged pinned prefix.
func (a *App) SetPinnedPriority(ids []string) error {
	if a.store == nil {
		return fmt.Errorf("history unavailable")
	}
	if err := a.store.SetPinnedPriority(ids); err != nil {
		return err
	}
	a.emitHistoryChanged()
	return nil
}

// Delete removes a single entry.
func (a *App) Delete(id string) error {
	if a.store == nil {
		return fmt.Errorf("history unavailable")
	}
	if err := a.store.Delete(id); err != nil {
		return err
	}
	a.emitHistoryChanged()
	return nil
}

// ClearAll removes every history entry. Statistics are separate so users can
// clear either data set independently from Preferences.
func (a *App) ClearAll() error {
	if a.store == nil {
		return fmt.Errorf("history unavailable")
	}
	a.store.Clear(a.settings.Get().ClearPinnedOnHistoryClear)
	a.emitHistoryChanged()
	return nil
}

// GetStatistics returns bounded, content-free activity totals for period.
func (a *App) GetStatistics(period string) (statistics.Snapshot, error) {
	if a.stats == nil {
		return statistics.Snapshot{}, fmt.Errorf("statistics unavailable")
	}
	return a.stats.Snapshot(period)
}

// ResetStatistics removes aggregate activity totals without touching history.
func (a *App) ResetStatistics() error {
	if a.stats == nil {
		return fmt.Errorf("statistics unavailable")
	}
	return a.stats.Reset()
}

// ClearHistoryAndStatistics removes both user-data stores while preserving
// preferences.
func (a *App) ClearHistoryAndStatistics() error {
	if a.store == nil {
		return fmt.Errorf("history unavailable")
	}
	if a.stats == nil {
		return fmt.Errorf("statistics unavailable")
	}
	a.store.Clear(a.settings.Get().ClearPinnedOnHistoryClear)
	a.emitHistoryChanged()
	if err := a.stats.Reset(); err != nil {
		return err
	}
	return nil
}

// ---------------------------------------------------------------------------
// Frontend API: settings and app control
// ---------------------------------------------------------------------------

// InitialView lets the frontend render the correct screen before the hidden
// native window is first shown. Relying only on an event from OnStartup races
// Vue's listener registration and can flash the clipboard inside Welcome.
func (a *App) InitialView() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return string(a.view)
}

// FrontendReady is called after Vue has loaded the environment and installed
// its view listeners. Normal startup remains hidden; only a pending first-run
// introduction is shown automatically.
func (a *App) FrontendReady() {
	if a.settings.NeedsWelcome() {
		a.showWelcome()
	}
}

// showWelcome presents the first-run introduction in the centre of the active
// screen. It stays open on blur, like Preferences, so referring to another app
// or a menu-bar manager does not discard the explanation.
func (a *App) showWelcome() {
	if a.ctx == nil {
		return
	}
	a.mu.Lock()
	if !a.settings.NeedsWelcome() {
		anchor := a.anchor
		a.mu.Unlock()
		a.showPopupAt(anchor)
		return
	}
	a.view = ViewWelcome
	a.visible = true
	a.mu.Unlock()

	wruntime.EventsEmit(a.ctx, "view:changed", string(ViewWelcome))
	wruntime.WindowSetSize(a.ctx, welcomeWidth+2*shadowSide, welcomeHeight+shadowTop+shadowBottom)
	window.SetPanelInset(shadowSide, shadowTop, shadowSide, shadowBottom, panelRadius)
	wruntime.WindowCenter(a.ctx)
	wruntime.WindowShow(a.ctx)
	window.Focus()
	wruntime.EventsEmit(a.ctx, "welcome:shown")
}

// CompleteWelcome persists the introduction as seen, then takes the user to
// either the clipboard or Preferences. A persistence failure is logged but
// cannot trap the user on this screen for the rest of the current session.
func (a *App) CompleteWelcome(openSettings bool) {
	if err := a.settings.CompleteWelcome(); err != nil {
		log.Println("welcome:", err)
	}

	if openSettings {
		a.ShowSettings()
	} else {
		a.mu.Lock()
		anchor := a.anchor
		a.mu.Unlock()
		a.showPopupAt(anchor)
	}
}

// GetSettings returns the current preferences.
func (a *App) GetSettings() settings.Settings { return frontendSettings(a.settings.Get()) }

// SaveSettings validates and persists preferences, returning the stored values.
// The save folder and its access token are kept from the stored settings:
// only ChooseSaveFolder may change them, because only a folder the user picked
// in the panel can be written to from the sandbox.
func (a *App) SaveSettings(s settings.Settings) (settings.Settings, error) {
	current := a.settings.Get()
	s.SaveFolder = current.SaveFolder
	s.SaveFolderBookmark = current.SaveFolderBookmark
	saved, err := a.settings.Save(s)
	return frontendSettings(saved), err
}

// frontendSettings strips values the preferences UI has no use for. The folder
// bookmark is an opaque sandbox grant; it stays on the Go side.
func frontendSettings(s settings.Settings) settings.Settings {
	s.SaveFolderBookmark = ""
	return s
}

// ResetSettings restores every preference to its default, including clearing
// the save folder and the access grant kept for it.
func (a *App) ResetSettings() (settings.Settings, error) {
	saved, err := a.settings.Save(settings.Defaults())
	return frontendSettings(saved), err
}

// DefaultSettings returns a pristine preference set, for the "reset" action.
func (a *App) DefaultSettings() settings.Settings { return settings.Defaults() }

// ShowSettings switches the window to the preferences view.
func (a *App) ShowSettings() {
	if a.ctx == nil {
		return
	}
	a.mu.Lock()
	a.view = ViewSettings
	a.visible = true
	a.mu.Unlock()

	wruntime.EventsEmit(a.ctx, "view:changed", string(ViewSettings))
	wruntime.WindowSetSize(a.ctx, settingsWidth+2*shadowSide, settingsHeight+shadowTop+shadowBottom)
	// Preferences fill the window bar the shadow margins, and so does the
	// material.
	window.SetPanelInset(shadowSide, shadowTop, shadowSide, shadowBottom, panelRadius)
	wruntime.WindowCenter(a.ctx)
	wruntime.WindowShow(a.ctx)
}

// Environment describes the host, for UI that differs per platform.
type Environment struct {
	Platform     string `json:"platform"`
	ModifierName string `json:"modifierName"`
	Version      string `json:"version"`
	// CanPaste reports whether automatic paste-back is currently permitted.
	// It is always false when PasteSupported is false.
	CanPaste bool `json:"canPaste"`
	// PasteSupported reports whether this build has a paste-back path at all.
	// The Mac App Store build does not, so the UI must not offer a permission
	// that would never be used.
	PasteSupported bool `json:"pasteSupported"`
	// NotificationStatus is one of "authorized", "denied", "notDetermined" or
	// "unknown". Copy/paste alerts are silently dropped unless authorized.
	NotificationStatus string `json:"notificationStatus"`
	// HotkeyError is why the global shortcut is not registered, or "" when it
	// is. The shortcut is usually the only way to open the popup, so a silent
	// failure here reads as the whole app being broken.
	HotkeyError string `json:"hotkeyError"`
}

// Env returns host details for the frontend.
func (a *App) Env() Environment {
	mod := "Ctrl"
	if runtime.GOOS == "darwin" {
		mod = "⌘"
	}

	a.mu.Lock()
	hotkeyErr := a.hotkeyErr
	a.mu.Unlock()

	return Environment{
		Platform:           runtime.GOOS,
		ModifierName:       mod,
		Version:            appVersion,
		CanPaste:           clipboard.HasPastePermission(false),
		PasteSupported:     clipboard.PasteSupported(),
		NotificationStatus: string(notify.Permission()),
		HotkeyError:        hotkeyErr,
	}
}

// NotificationStatus reports whether notifications will be delivered.
func (a *App) NotificationStatus() string { return string(notify.Permission()) }

// RequestNotificationPermission re-prompts for notification permission. macOS
// only shows the prompt once, so when already denied this opens the settings
// pane instead.
func (a *App) RequestNotificationPermission() string {
	if notify.Permission() == notify.StatusDenied {
		if err := notify.OpenSettings(); err != nil {
			log.Println("notify: open settings:", err)
		}
		return string(notify.StatusDenied)
	}
	notify.RequestPermission()
	return string(notify.Permission())
}

// SendTestNotification posts a sample notification so the user can confirm the
// copy/paste alerts will actually reach them.
func (a *App) SendTestNotification() error {
	return notify.Send(notify.Notification{
		Title:    appName,
		Subtitle: "Notifications are working",
		Body:     "You will see an alert like this each time you copy or paste.",
		Sound:    a.settings.Get().NotificationSound,
	})
}

// PasteSupported reports whether this build pastes an entry back by itself.
// The Mac App Store build does not: App Review found that the Accessibility
// permission a synthetic keystroke needs may not be used to automate other
// applications, so that path is compiled out there. Selecting an entry copies
// it and returns focus to the app the user came from instead.
func (a *App) PasteSupported() bool { return clipboard.PasteSupported() }

// RequestPastePermission asks the OS for permission to synthesise keystrokes,
// prompting the user if necessary. Returns the resulting state.
func (a *App) RequestPastePermission() bool {
	return clipboard.HasPastePermission(true)
}

// PastePermission reports the current state without prompting, so the UI can
// clear its warning once the user has granted it. macOS does not tell the
// application when the grant lands, and it does not take effect on a running
// process until it does, so the only way to notice is to look again.
func (a *App) PastePermission() bool {
	return clipboard.HasPastePermission(false)
}

// OpenPastePermissionSettings takes the user straight to the Accessibility
// list. Granting the permission there is the only route left once the one-time
// prompt has been dismissed.
func (a *App) OpenPastePermissionSettings() error {
	return clipboard.OpenPastePermissionSettings()
}

// Quit shuts the application down.
func (a *App) Quit() {
	if a.ctx == nil {
		return
	}
	wruntime.Quit(a.ctx)
}
