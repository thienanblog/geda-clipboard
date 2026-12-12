<script lang="ts" setup>
/** Tabbed preferences and About. Changes are saved as soon as they are made,
 *  which is what a menu bar utility should do -- there is no OK/Cancel. */
import { computed, nextTick, onMounted, onUnmounted, ref } from 'vue'
import type { main, settings, store } from '../../wailsjs/go/models'
import * as App from '../../wailsjs/go/main/App'
import { BrowserOpenURL, EventsOn } from '../../wailsjs/runtime/runtime'
import { APP_NAME, SAVED_FILE_PREFIX } from '../lib/brand'
import { rowLabel } from '../lib/format'
import { combo, eventToSpec, formatHotkey, sym } from '../lib/keys'
import { searchSettings, settingsTabs, type SettingLink, type SettingsTab } from '../lib/settingsSearch'
import StatisticsView from './StatisticsView.vue'

const privacyURL = 'https://thienanblog.github.io/geda-clipboard/privacy.html'
const supportURL = 'https://thienanblog.github.io/geda-clipboard/support.html'
const termsURL = 'https://thienanblog.github.io/geda-clipboard/terms.html'

const props = defineProps<{
  tab: SettingsTab
  env: main.Environment | null
}>()

const emit = defineEmits<{
  (event: 'close'): void
  (event: 'tab', value: SettingsTab): void
}>()

const searchQuery = ref('')
const searchInput = ref<HTMLInputElement | null>(null)
const settingsBody = ref<HTMLElement | null>(null)
const highlightedSetting = ref('')
const searching = computed(() => searchQuery.value.trim().length > 0)
const searchResults = computed(() => searchSettings(searchQuery.value, {
  isMac: isMac.value,
  pasteSupported: pasteSupported.value,
  canPaste: canPaste.value,
  canUpdate: canUpdate.value,
}))

function selectTab(tab: SettingsTab): void {
  searchQuery.value = ''
  highlightedSetting.value = ''
  capturingHotkey.value = false
  emit('tab', tab)
  void nextTick(() => settingsBody.value?.scrollTo(0, 0))
}

async function revealSetting(item: SettingLink): Promise<void> {
  selectTab(item.tab)
  highlightedSetting.value = item.id
  await nextTick()
  const target = settingsBody.value?.querySelector<HTMLElement>(`[data-setting="${item.id}"]`)
  if (!target) return
  target.scrollIntoView({ block: 'center' })
  // A section can contain unrelated toggles before its advertised action.
  const control = target.querySelector<HTMLElement>('[data-search-focus]')
    ?? target.querySelector<HTMLElement>('input, select, textarea, button')
    ?? target
  control.focus({ preventScroll: true })
}

function clearSearch(): void {
  searchQuery.value = ''
  searchInput.value?.focus()
}

const cfg = ref<settings.Settings | null>(null)
const status = ref('')
const capturingHotkey = ref(false)
const canPaste = ref(true)
/** False in the Mac App Store build, which has no paste-back path: the
 *  Accessibility permission it would need may not be used to automate other
 *  applications. Every control that talks about that permission is hidden
 *  rather than shown as unavailable, because there is nothing to grant. */
const pasteSupported = ref(true)
const hotkeyError = ref('')
const notifyStatus = ref('unknown')
let statusTimer: number | undefined

/** Notifications are the point of the app, so a denied permission is worth
 *  calling out rather than letting alerts vanish silently. */
const notifyBlocked = computed(
  () => notifyStatus.value === 'denied' || notifyStatus.value === 'notDetermined',
)

const notifyMessage = computed(() =>
  notifyStatus.value === 'denied'
    ? `Notifications are turned off for ${APP_NAME}, so copy and paste alerts will not appear.`
    : 'Notification permission has not been granted yet, so copy and paste alerts may not appear.',
)

/** Newline-separated editing buffer for the ignored-apps list. */
const ignoredText = ref('')

const hotkeyLabel = computed(() =>
  capturingHotkey.value ? 'Press keys…' : formatHotkey(cfg.value?.hotkey ?? ''),
)

/** The icon lives in the menu bar on macOS and the notification area elsewhere,
 *  and the placement option has to name the one the user can actually see. */
const iconPlacementLabel = computed(() =>
  props.env?.platform === 'darwin' ? 'The menu bar icon' : 'The tray icon',
)

/** Only macOS has a Dock, so the option to leave it alone is hidden elsewhere. */
const isMac = computed(() => props.env?.platform === 'darwin')

/** False in the App Store build, which has no updater compiled in: updates
 *  arrive through the App Store instead. Hiding the control is the honest
 *  thing -- a button that cannot do anything is worse than no button. */
const canUpdate = ref(false)
const pinnedItems = ref<store.Item[]>([])
const draggedPinnedID = ref('')
const pinnedBusy = ref(false)
let pinnedLoadGeneration = 0

const priorityItems = computed(() => pinnedItems.value.filter((item) => (item.pinPriority ?? 0) > 0))
const automaticItems = computed(() => pinnedItems.value.filter((item) => (item.pinPriority ?? 0) === 0))

async function load(): Promise<void> {
  cfg.value = await App.GetSettings()
  ignoredText.value = (cfg.value.ignoredApps ?? []).join('\n')
  canPaste.value = props.env?.canPaste ?? true
  pasteSupported.value = props.env?.pasteSupported ?? true
  hotkeyError.value = props.env?.hotkeyError ?? ''
  try {
    notifyStatus.value = await App.NotificationStatus()
  } catch {
    notifyStatus.value = 'unknown'
  }
  canUpdate.value = await App.UpdatesSupported()
}

async function loadPinned(): Promise<void> {
  const generation = ++pinnedLoadGeneration
  try {
    const items = await App.ListPinned()
    if (generation === pinnedLoadGeneration) pinnedItems.value = items
  } catch (err) {
    if (generation === pinnedLoadGeneration) {
      pinnedItems.value = []
      flash(String(err))
    }
  }
}

function pinnedLabel(item: store.Item): string {
  const label = rowLabel(item, 80)
  return item.kind === 'image' && item.imageW && item.imageH
    ? `${label} · ${item.imageW} × ${item.imageH}`
    : label
}

async function savePinnedPriority(ids: string[]): Promise<void> {
  if (pinnedBusy.value) return
  pinnedBusy.value = true
  try {
    await App.SetPinnedPriority(ids)
    await loadPinned()
  } catch (err) {
    flash(String(err))
    await loadPinned()
  } finally {
    pinnedBusy.value = false
  }
}

function priorityIDs(): string[] {
  return priorityItems.value.map((item) => item.id)
}

function prioritise(item: store.Item): void {
  void savePinnedPriority([...priorityIDs(), item.id])
}

function movePriority(index: number, delta: number): void {
  const ids = priorityIDs()
  const target = index + delta
  if (target < 0 || target >= ids.length) return
  const moved = ids[index]
  ids[index] = ids[target]
  ids[target] = moved
  void savePinnedPriority(ids)
}

function returnToAutomatic(item: store.Item): void {
  void savePinnedPriority(priorityIDs().filter((id) => id !== item.id))
}

function resetPinnedPriority(): void {
  void savePinnedPriority([])
}

async function unpin(item: store.Item): Promise<void> {
  if (pinnedBusy.value) return
  pinnedBusy.value = true
  try {
    await App.TogglePin(item.id)
    await loadPinned()
  } catch (err) {
    flash(String(err))
    await loadPinned()
  } finally {
    pinnedBusy.value = false
  }
}

function onPinnedDragStart(item: store.Item, event: DragEvent): void {
  if (pinnedBusy.value) {
    event.preventDefault()
    return
  }
  draggedPinnedID.value = item.id
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = 'move'
    event.dataTransfer.setData('text/plain', item.id)
  }
}

function onPinnedDragEnd(): void {
  draggedPinnedID.value = ''
}

function draggedID(event: DragEvent): string {
  return draggedPinnedID.value || event.dataTransfer?.getData('text/plain') || ''
}

function dropIntoPriority(index: number, event: DragEvent): void {
  event.preventDefault()
  const id = draggedID(event)
  if (!pinnedItems.value.some((item) => item.id === id)) return
  const ids = priorityIDs().filter((current) => current !== id)
  ids.splice(Math.max(0, Math.min(index, ids.length)), 0, id)
  draggedPinnedID.value = ''
  void savePinnedPriority(ids)
}

function dropIntoAutomatic(event: DragEvent): void {
  event.preventDefault()
  const id = draggedID(event)
  if (!id) return
  draggedPinnedID.value = ''
  void savePinnedPriority(priorityIDs().filter((current) => current !== id))
}

/** macOS never tells a running application that a permission was granted, so
 *  both warnings would otherwise stay up until the next launch. Preferences are
 *  where the user goes to fix this and where they come back to, so re-reading
 *  the state on focus is enough to clear them at the moment they look. */
async function refreshPermissions(): Promise<void> {
  if (pasteSupported.value) {
    try {
      canPaste.value = await App.PastePermission()
    } catch {
      // Leave the last known answer in place; a failed check is not a denial.
    }
  }
  try {
    notifyStatus.value = await App.NotificationStatus()
  } catch {
    // As above.
  }
}

async function openPasteSettings(): Promise<void> {
  try {
    await App.OpenPastePermissionSettings()
    flash(`Add ${APP_NAME} to the Accessibility list, then return here`)
  } catch (err) {
    flash(String(err))
  }
}

async function fixNotifications(): Promise<void> {
  notifyStatus.value = await App.RequestNotificationPermission()
  if (notifyStatus.value === 'denied') {
    flash(`Enable ${APP_NAME} in System Settings › Notifications`)
  }
}

async function sendTest(): Promise<void> {
  try {
    await App.SendTestNotification()
    flash('Test notification sent')
  } catch (err) {
    flash(String(err))
  }
}

function flash(message: string): void {
  status.value = message
  window.clearTimeout(statusTimer)
  statusTimer = window.setTimeout(() => (status.value = ''), 2000)
}

async function save(): Promise<void> {
  if (!cfg.value) return
  try {
    // The Go side normalises and returns the stored values, so adopt its answer
    // rather than assuming ours was accepted verbatim.
    const stored = await App.SaveSettings(cfg.value)
    cfg.value = stored
    ignoredText.value = (stored.ignoredApps ?? []).join('\n')
    flash('Saved')
  } catch (err) {
    flash(String(err))
  }
}

/** Picks the folder "Save as File" writes into. The Go side opens the panel,
 *  keeps access to the folder and switches saving to it. */
async function chooseSaveFolder(): Promise<void> {
  try {
    const stored = await App.ChooseSaveFolder()
    cfg.value = stored
    ignoredText.value = (stored.ignoredApps ?? []).join('\n')
    if (stored.saveFolder) flash('Saved')
  } catch (err) {
    flash(String(err))
  }
}

const saveShortcut = computed(() => combo(sym.alt, 'S'))
const revealApp = computed(() => (isMac.value ? 'Finder' : 'Explorer'))

/** Commits a numeric field. Vue's `.number` modifier leaves the raw string in
 *  place when it cannot be parsed, so an emptied field would send "" where Go
 *  expects an int -- which fails to unmarshal and then blocks every later save
 *  too, because the bad value stays in cfg. Fall back to the stored value and
 *  let Go clamp the rest. */
function onNumberChange(field: 'maxItems' | 'popupWidth' | 'popupHeight'): void {
  if (!cfg.value) return
  // The runtime type is whatever the modifier produced, not necessarily number.
  const raw = cfg.value[field] as unknown
  const value = typeof raw === 'number' ? raw : Number(String(raw).trim())
  if (!Number.isFinite(value) || String(raw).trim() === '') {
    void load() // discard the unusable input, restore what is on disk
    return
  }
  cfg.value[field] = Math.round(value)
  void save()
}

function onIgnoredInput(): void {
  if (!cfg.value) return
  cfg.value.ignoredApps = ignoredText.value
    .split('\n')
    .map((line) => line.trim())
    .filter(Boolean)
  void save()
}

async function resetDefaults(): Promise<void> {
  if (!window.confirm('Reset all preferences to their defaults? Clipboard history and pins will be kept.')) return
  // Reset goes through its own call: an ordinary save keeps the save folder,
  // so the folder and its access grant would otherwise survive a reset.
  try {
    const stored = await App.ResetSettings()
    cfg.value = stored
    ignoredText.value = (stored.ignoredApps ?? []).join('\n')
    flash('Saved')
  } catch (err) {
    flash(String(err))
  }
}

const backupIncludeHistory = ref(false)
const backupIncludeImages = ref(true)
const backupBusy = ref(false)

async function exportBackup(): Promise<void> {
  if (backupBusy.value) return
  backupBusy.value = true
  try {
    const name = await App.ExportBackup({
      includeHistory: backupIncludeHistory.value,
      includeImages: backupIncludeHistory.value && backupIncludeImages.value,
    })
    if (name) flash(`Saved ${name}`)
  } catch (err) {
    flash(String(err))
  } finally {
    backupBusy.value = false
  }
}

function plural(count: number, noun: string): string {
  return `${count.toLocaleString()} ${noun}${count === 1 ? '' : 's'}`
}

async function importBackup(): Promise<void> {
  if (backupBusy.value) return
  backupBusy.value = true
  try {
    const preview = await App.ChooseBackup()
    if (!preview.name) return
    const manifest = preview.manifest
    const parts: string[] = []
    if (manifest.statistics) parts.push('statistics')
    if (manifest.history) {
      parts.push(
        manifest.images
          ? `${plural(manifest.historyCount, 'history entry')} with ${plural(manifest.imageCount, 'image')}`
          : `${plural(manifest.historyCount, 'history entry')} without images`,
      )
    }
    const created = new Date(manifest.createdAt).toLocaleString()
    const message =
      `Import ${parts.join(' and ') || 'nothing'} from ${preview.name} (created ${created})?\n\n` +
      'It is merged with what is already here: matching entries are combined and importing the same ' +
      'backup again changes nothing. If history then exceeds your history limit, the oldest unpinned ' +
      'entries are removed, as they would be when copying.'
    if (!window.confirm(message)) return
    const result = await App.ImportBackup()
    const history = result.history
    const summary: string[] = []
    if (history.added) summary.push(`${plural(history.added, 'new entry')} added`)
    if (history.merged) summary.push(`${plural(history.merged, 'entry')} already present`)
    if (history.evicted) summary.push(`${plural(history.evicted, 'older entry')} over the history limit removed`)
    if (result.statistics) summary.push('statistics merged')
    flash(summary.length ? `Imported: ${summary.join(', ')}` : 'Nothing to import')
    await loadPinned()
  } catch (err) {
    flash(String(err))
  } finally {
    backupBusy.value = false
  }
}

async function clearHistoryAndStatistics(): Promise<void> {
  if (!cfg.value) return
  const message = cfg.value.clearPinnedOnHistoryClear
    ? 'Clear all clipboard history, including pinned entries, and local statistics? This cannot be undone.'
    : 'Clear unpinned clipboard history and all local statistics? Pinned entries will be kept.'
  if (!window.confirm(message)) return
  try {
    await App.ClearHistoryAndStatistics()
    flash('History and statistics cleared')
  } catch (err) {
    flash(String(err))
  }
}

function startHotkeyCapture(): void {
  capturingHotkey.value = true
}

function onHotkeyKeydown(event: KeyboardEvent): void {
  if (!capturingHotkey.value || !cfg.value) return
  event.preventDefault()
  event.stopPropagation()

  if (event.key === 'Escape') {
    capturingHotkey.value = false
    return
  }

  const spec = eventToSpec(event)
  if (!spec) return // modifier-only press: keep waiting for a real key

  cfg.value.hotkey = spec
  capturingHotkey.value = false
  void saveHotkey()
}

/** Saving a shortcut is the one setting that can be refused by something
 *  outside the app -- another application already holding the combination --
 *  so the stored value alone does not say whether it took effect. Ask what the
 *  app actually holds now and report that instead. */
async function saveHotkey(): Promise<void> {
  await save()
  try {
    hotkeyError.value = (await App.Env()).hotkeyError
  } catch {
    hotkeyError.value = ''
  }
}

/** Raises the system prompt, then falls back to the settings pane. macOS only
 *  shows that prompt once per application, so on every later attempt this call
 *  returns false without displaying anything -- which is why the pane is opened
 *  rather than leaving a button that appears to do nothing. */
async function requestPastePermission(): Promise<void> {
  canPaste.value = await App.RequestPastePermission()
  if (!canPaste.value) {
    await openPasteSettings()
  }
}

function onKeydown(event: KeyboardEvent): void {
  if (capturingHotkey.value) {
    onHotkeyKeydown(event)
    return
  }
  if ((isMac.value ? event.metaKey : event.ctrlKey) && event.key.toLowerCase() === 'f') {
    event.preventDefault()
    searchInput.value?.focus()
    searchInput.value?.select()
    return
  }
  if (event.key === 'Escape') {
    event.preventDefault()
    if (searchQuery.value) {
      clearSearch()
      return
    }
    emit('close')
  }
}

let disposers: Array<() => void> = []

onMounted(() => {
  void load()
  void loadPinned()
  window.addEventListener('keydown', onKeydown, true)
  window.addEventListener('focus', refreshPermissions)
  disposers.push(EventsOn('history:changed', () => void loadPinned()))
})

onUnmounted(() => {
  window.removeEventListener('keydown', onKeydown, true)
  window.removeEventListener('focus', refreshPermissions)
  window.clearTimeout(statusTimer)
  disposers.forEach((dispose) => dispose())
  disposers = []
})
</script>

<template>
  <div class="panel">
    <header class="header">
      <div class="header-top">
        <h1 class="title">Preferences</h1>
        <div class="settings-search" role="search" aria-label="Preferences">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><circle cx="10.5" cy="10.5" r="6.5" /><path d="m16 16 5 5" /></svg>
          <input
            ref="searchInput"
            v-model="searchQuery"
            type="search"
            aria-label="Search settings"
            placeholder="Search settings…"
            :title="`${isMac ? '⌘' : 'Ctrl+'}F to search settings`"
            autocomplete="off"
            spellcheck="false"
            @focus="capturingHotkey = false"
            @keydown.enter.prevent="searchResults[0] && revealSetting(searchResults[0])"
          />
          <button v-if="searchQuery" type="button" aria-label="Clear settings search" @click="clearSearch">×</button>
          <kbd v-else aria-hidden="true">{{ isMac ? '⌘F' : 'Ctrl+F' }}</kbd>
        </div>
        <button class="close" type="button" title="Close" @click="emit('close')">Done</button>
      </div>
      <nav class="tabs" aria-label="Preferences categories">
        <button
          v-for="item in settingsTabs"
          :key="item.value"
          class="tab"
          :class="{ active: !searching && tab === item.value }"
          :aria-current="!searching && tab === item.value ? 'page' : undefined"
          type="button"
          @click="selectTab(item.value)"
        >
          {{ item.label }}
        </button>
      </nav>
      <span v-if="status" class="status" role="status">{{ status }}</span>
    </header>

    <div class="hairline" />

    <div ref="settingsBody" class="body scroll">
      <div v-if="searching" class="search-results">
        <p class="results-summary" role="status">{{ searchResults.length }} {{ searchResults.length === 1 ? 'result' : 'results' }} across all preferences</p>
        <ul v-if="searchResults.length" class="results-list">
          <li v-for="item in searchResults" :key="item.id">
            <button class="search-result" type="button" @click="revealSetting(item)">
              <span class="result-category">{{ settingsTabs.find((tab) => tab.value === item.tab)?.label }}</span>
              <strong>{{ item.label }}</strong>
              <span class="result-description">{{ item.description }}</span>
            </button>
          </li>
        </ul>
        <div v-else class="empty-search">
          <h2>No settings found</h2>
          <p>Try “notifications”, “shortcut”, “history” or “privacy”.</p>
          <button class="btn" type="button" @click="clearSearch">Clear search</button>
        </div>
      </div>
      <div v-show="!searching" class="settings-content">
      <template v-if="tab === 'general' && cfg">
        <section data-setting="notification-test" :class="{ 'setting-highlight': highlightedSetting === 'notification-test' }" tabindex="-1">
          <h2>Notifications</h2>
          <p v-if="notifyBlocked" class="hint warn">{{ notifyMessage }}</p>
          <div v-if="notifyBlocked" class="btn-row">
            <button data-search-focus class="btn" type="button" @click="fixNotifications">
              {{ notifyStatus === 'denied' ? 'Open notification settings…' : 'Allow notifications' }}
            </button>
          </div>
          <label data-setting="notify-copy" :class="{ 'setting-highlight': highlightedSetting === 'notify-copy' }" class="check">
            <input v-model="cfg.notifyOnCopy" type="checkbox" @change="save" />
            <span>Notify when something is copied<em>Shows the source app, with optional content preview.</em></span>
          </label>
          <label data-setting="notify-paste" :class="{ 'setting-highlight': highlightedSetting === 'notify-paste' }" class="check">
            <input v-model="cfg.notifyOnPaste" type="checkbox" @change="save" />
            <span v-if="pasteSupported">Notify when an entry is pasted<em>Confirms which app received the paste.</em></span>
            <span v-else>Notify when an entry is reused<em>Confirms the entry is ready to paste.</em></span>
          </label>
          <label data-setting="notification-preview" :class="{ 'setting-highlight': highlightedSetting === 'notification-preview' }" class="check">
            <input v-model="cfg.notificationPreview" type="checkbox" @change="save" />
            <span>Show content in notifications<em>When off, hides text, file names and image details. App names remain visible.</em></span>
          </label>
          <label data-setting="notification-sound" :class="{ 'setting-highlight': highlightedSetting === 'notification-sound' }" class="check">
            <input v-model="cfg.notificationSound" type="checkbox" @change="save" />
            <span>Play a sound with notifications<em>Uses the system notification sound.</em></span>
          </label>
          <div class="btn-row">
            <button data-search-focus class="btn" type="button" @click="sendTest">Send a test notification</button>
          </div>
          <p class="hint">Nothing appears or plays? Focus or Do Not Disturb in your system settings silences notifications.</p>
        </section>

        <section data-setting="hotkey" :class="{ 'setting-highlight': highlightedSetting === 'hotkey' }" tabindex="-1">
          <h2>Shortcut</h2>
          <div class="field">
            <span class="field-label">Toggle the popup</span>
            <button class="hotkey" :class="{ capturing: capturingHotkey }" type="button" @click="startHotkeyCapture">
              {{ hotkeyLabel }}
            </button>
          </div>
          <p v-if="hotkeyError" class="hint warn">
            This shortcut is not active: {{ hotkeyError }}. Pick a different combination;
            {{ iconPlacementLabel.toLowerCase() }} opens the popup in the meantime.
          </p>
          <p class="hint">Click the shortcut, then press the key combination you want.</p>
        </section>

        <section>
          <h2>Application</h2>
          <label data-setting="launch" :class="{ 'setting-highlight': highlightedSetting === 'launch' }" class="check">
            <input v-model="cfg.launchAtLogin" type="checkbox" @change="save" />
            <span>Launch at login</span>
          </label>
          <label data-setting="dock" :class="{ 'setting-highlight': highlightedSetting === 'dock' }" v-if="isMac" class="check">
            <input v-model="cfg.showDockIcon" type="checkbox" @change="save" />
            <span>Show icon in the Dock<em>Off keeps {{ APP_NAME }} in the menu bar.</em></span>
          </label>
        </section>

        <section>
          <h2>Window</h2>
          <label data-setting="hover" :class="{ 'setting-highlight': highlightedSetting === 'hover' }" class="check">
            <input v-model="cfg.previewOnHover" type="checkbox" @change="save" />
            <span>Show details when pointing at an entry<em>The card floats beside the popup.</em></span>
          </label>
          <div data-setting="placement" :class="{ 'setting-highlight': highlightedSetting === 'placement' }" class="field">
            <label class="field-label" for="popup-placement">Open the popup at</label>
            <select id="popup-placement" v-model="cfg.popupPlacement" class="select" @change="save">
              <option value="cursor">The mouse pointer</option>
              <option value="menubar">{{ iconPlacementLabel }}</option>
            </select>
          </div>
          <div data-setting="size" :class="{ 'setting-highlight': highlightedSetting === 'size' }" class="field">
            <span class="field-label">Popup size</span>
            <input aria-label="Popup width" v-model.number="cfg.popupWidth" class="num" type="number" min="300" max="1600" step="20" @change="onNumberChange('popupWidth')" />
            <span class="field-suffix">×</span>
            <input aria-label="Popup height" v-model.number="cfg.popupHeight" class="num" type="number" min="240" max="1200" step="20" @change="onNumberChange('popupHeight')" />
            <span class="field-suffix">px</span>
          </div>
          <div data-setting="image-size" :class="{ 'setting-highlight': highlightedSetting === 'image-size' }" class="field">
            <label class="field-label" for="image-preview-size">Image preview size</label>
            <select id="image-preview-size" v-model="cfg.imagePreviewSize" class="select" @change="save">
              <option value="compact">Compact</option>
              <option value="comfortable">Comfortable</option>
              <option value="large">Large</option>
            </select>
          </div>
        </section>

        <section>
          <button data-setting="reset" :class="{ 'setting-highlight': highlightedSetting === 'reset' }" class="btn subtle" type="button" @click="resetDefaults">Reset all preferences</button>
        </section>
      </template>

      <template v-else-if="tab === 'clipboard' && cfg">
        <section>
          <h2>Behaviour</h2>
          <label data-setting="paste" :class="{ 'setting-highlight': highlightedSetting === 'paste' }" v-if="pasteSupported" class="check">
            <input v-model="cfg.pasteOnSelect" type="checkbox" @change="save" />
            <span>Paste immediately when an entry is chosen<em>When off, choosing an entry only puts it on the clipboard.</em></span>
          </label>
          <p v-else class="hint">
            Choosing an entry copies it and returns you to the app you were working in,
            so it takes one {{ env?.modifierName ?? '⌘' }}V to paste.
          </p>
          <label data-setting="capture-images" :class="{ 'setting-highlight': highlightedSetting === 'capture-images' }" class="check">
            <input v-model="cfg.captureImages" type="checkbox" @change="save" />
            <span>Record images<em>Include new image copies in history.</em></span>
          </label>
          <label data-setting="capture-files" :class="{ 'setting-highlight': highlightedSetting === 'capture-files' }" class="check">
            <input v-model="cfg.captureFiles" type="checkbox" @change="save" />
            <span>Record files and folders<em>Stores file references, not file contents. Existing history is kept when turned off.</em></span>
          </label>
        </section>

        <section>
          <h2>History</h2>
          <label data-setting="move-top" :class="{ 'setting-highlight': highlightedSetting === 'move-top' }" class="check">
            <input v-model="cfg.moveToTopOnSelect" type="checkbox" @change="save" />
            <span>Move chosen entries to the top<em>When off, copying or pasting an entry keeps its position. Pinned entries stay above other history, and priority pins keep their order.</em></span>
          </label>
          <div data-setting="history-limit" :class="{ 'setting-highlight': highlightedSetting === 'history-limit' }" class="field">
            <span class="field-label">Keep at most</span>
            <input aria-label="Maximum history entries" v-model.number="cfg.maxItems" class="num" type="number" min="10" max="2000" step="10" @change="onNumberChange('maxItems')" />
            <span class="field-suffix">entries</span>
          </div>
          <p class="hint">Pinned entries are always kept, regardless of this limit.</p>
        </section>

        <section data-setting="paste-permission" :class="{ 'setting-highlight': highlightedSetting === 'paste-permission' }" tabindex="-1" v-if="pasteSupported && !canPaste">
          <h2>Permission needed</h2>
          <p class="hint warn">
            Pasting automatically requires Accessibility permission. Without it, choosing an
            entry still copies it to the clipboard and you paste it yourself.
          </p>
          <div class="btn-row">
            <button class="btn" type="button" @click="requestPastePermission">Grant Accessibility permission…</button>
            <button class="btn" type="button" @click="openPasteSettings">Open Accessibility settings…</button>
          </div>
        </section>
      </template>

      <template v-else-if="tab === 'pinned' && cfg">
        <section data-setting="pin-priority" :class="{ 'setting-highlight': highlightedSetting === 'pin-priority' }" tabindex="-1">
          <h2>Priority</h2>
          <p class="hint pinned-intro">
            Priority entries stay in your chosen order. Everything else pinned remains below
            them and follows the most recent copy or use when moving chosen entries to the top is enabled.
          </p>

          <div
            class="pinned-list priority-list"
            role="list"
            aria-label="Priority pinned clipboard entries"
            @dragover.prevent
            @drop="dropIntoPriority(priorityItems.length, $event)"
          >
            <p v-if="pinnedItems.length === 0" class="pinned-empty">No pinned clipboard entries yet.</p>
            <p v-else-if="priorityItems.length === 0" class="pinned-empty">
              Drag an automatic entry here or choose Prioritise.
            </p>
            <div
              v-for="(item, index) in priorityItems"
              :key="item.id"
              class="pinned-row"
              :class="{ dragging: draggedPinnedID === item.id }"
              role="listitem"
              :draggable="!pinnedBusy"
              @dragstart="onPinnedDragStart(item, $event)"
              @dragend="onPinnedDragEnd"
              @dragover.prevent
              @drop.stop="dropIntoPriority(index, $event)"
            >
              <span class="drag-handle" aria-hidden="true">⋮⋮</span>
              <img v-if="item.kind === 'image' && item.thumb" :src="item.thumb" class="pinned-thumb" alt="" />
              <span v-else class="pinned-kind" aria-hidden="true">{{ item.kind === 'file' ? '▤' : 'T' }}</span>
              <span class="pinned-copy">
                <strong>{{ pinnedLabel(item) }}</strong>
                <small>{{ item.sourceApp || 'Unknown application' }}</small>
              </span>
              <span class="pinned-actions">
                <button type="button" :disabled="pinnedBusy || index === 0" :aria-label="`Move ${pinnedLabel(item)} up`" @click="movePriority(index, -1)">↑</button>
                <button type="button" :disabled="pinnedBusy || index === priorityItems.length - 1" :aria-label="`Move ${pinnedLabel(item)} down`" @click="movePriority(index, 1)">↓</button>
                <button type="button" :disabled="pinnedBusy" :aria-label="`Return ${pinnedLabel(item)} to automatic order`" @click="returnToAutomatic(item)">Return to automatic</button>
                <button type="button" class="danger-text" :disabled="pinnedBusy" :aria-label="`Unpin ${pinnedLabel(item)}`" @click="unpin(item)">Unpin</button>
              </span>
            </div>
          </div>

          <div class="btn-row">
            <button class="btn subtle" type="button" :disabled="pinnedBusy || priorityItems.length === 0" @click="resetPinnedPriority">
              Reset automatic order
            </button>
          </div>
        </section>

        <section v-if="pinnedItems.length > 0">
          <h2>Automatic</h2>
          <div
            class="pinned-list automatic-list"
            role="list"
            aria-label="Automatically ordered pinned clipboard entries"
            @dragover.prevent
            @drop="dropIntoAutomatic"
          >
            <p v-if="automaticItems.length === 0" class="pinned-empty">Every pinned entry is prioritised.</p>
            <div
              v-for="item in automaticItems"
              :key="item.id"
              class="pinned-row"
              :class="{ dragging: draggedPinnedID === item.id }"
              role="listitem"
              :draggable="!pinnedBusy"
              @dragstart="onPinnedDragStart(item, $event)"
              @dragend="onPinnedDragEnd"
            >
              <span class="drag-handle" aria-hidden="true">⋮⋮</span>
              <img v-if="item.kind === 'image' && item.thumb" :src="item.thumb" class="pinned-thumb" alt="" />
              <span v-else class="pinned-kind" aria-hidden="true">{{ item.kind === 'file' ? '▤' : 'T' }}</span>
              <span class="pinned-copy">
                <strong>{{ pinnedLabel(item) }}</strong>
                <small>{{ item.sourceApp || 'Unknown application' }}</small>
              </span>
              <span class="pinned-actions">
                <button type="button" :disabled="pinnedBusy" :aria-label="`Prioritise ${pinnedLabel(item)}`" @click="prioritise(item)">Prioritise</button>
                <button type="button" class="danger-text" :disabled="pinnedBusy" :aria-label="`Unpin ${pinnedLabel(item)}`" @click="unpin(item)">Unpin</button>
              </span>
            </div>
          </div>
        </section>

        <section>
          <h2>History clearing</h2>
          <label data-setting="clear-pins" :class="{ 'setting-highlight': highlightedSetting === 'clear-pins' }" class="check">
            <input v-model="cfg.clearPinnedOnHistoryClear" type="checkbox" @change="save" />
            <span>
              Clear pinned entries when clearing history
              <em>Off by default, so routine history clearing keeps your pinned clipboard entries.</em>
            </span>
          </label>
        </section>

        <section data-setting="save-files" :class="{ 'setting-highlight': highlightedSetting === 'save-files' }" tabindex="-1">
          <h2>Saving files</h2>
          <div class="field">
            <label class="field-label" for="save-location">Save as File</label>
            <select id="save-location" v-model="cfg.saveLocation" class="select" data-search-focus @change="save">
              <option value="ask">Ask where to save each file</option>
              <option value="folder" :disabled="!cfg.saveFolder">Save straight to the folder below</option>
            </select>
          </div>
          <div class="field">
            <span class="field-label">Folder</span>
            <span class="folder-path" :title="cfg.saveFolder">{{ cfg.saveFolder || 'None chosen' }}</span>
            <button class="btn inline" type="button" @click="chooseSaveFolder">Choose…</button>
          </div>
          <p class="hint">
            Right-click an image or text entry, use its save button, or press {{ saveShortcut }}.
            Files are named by the time they are saved, such as {{ SAVED_FILE_PREFIX }}20261130-143205.png.
            Saving to a folder shows a confirmation with a link to {{ revealApp }}.
          </p>
        </section>
      </template>

      <template v-else-if="tab === 'privacy' && cfg">
        <section>
          <h2>Excluded copies</h2>
          <label data-setting="confidential" :class="{ 'setting-highlight': highlightedSetting === 'confidential' }" class="check">
            <input v-model="cfg.ignoreConcealed" type="checkbox" @change="save" />
            <span>Skip entries marked confidential<em>This is how password managers ask to be excluded.</em></span>
          </label>
          <label data-setting="transient" :class="{ 'setting-highlight': highlightedSetting === 'transient' }" class="check">
            <input v-model="cfg.ignoreTransient" type="checkbox" @change="save" />
            <span>Skip entries marked temporary by the source app</span>
          </label>
          <div data-setting="ignored-apps" :class="{ 'setting-highlight': highlightedSetting === 'ignored-apps' }" class="field stacked">
            <label class="field-label" for="ignored-apps">Never record copies from these apps</label>
            <textarea
              id="ignored-apps"
              v-model="ignoredText"
              rows="5"
              placeholder="One application name per line, e.g.&#10;1Password&#10;Keychain Access"
              spellcheck="false"
              @change="onIgnoredInput"
            />
          </div>
        </section>

        <section data-setting="backup" :class="{ 'setting-highlight': highlightedSetting === 'backup' }" tabindex="-1">
          <h2>Backup</h2>
          <p class="hint">
            Save your statistics, and optionally your clipboard history, to a file you can
            import on another computer. Importing merges with what is already here.
          </p>
          <label class="check">
            <input v-model="backupIncludeHistory" type="checkbox" />
            <span>
              Include clipboard history
              <em>Text, pinned entries and file references. File references only work where the same files exist.</em>
            </span>
          </label>
          <label class="check nested" :class="{ disabled: !backupIncludeHistory }">
            <input v-model="backupIncludeImages" type="checkbox" :disabled="!backupIncludeHistory" />
            <span>
              Include images
              <em>Images can make the backup much larger. Without them, image entries are left out.</em>
            </span>
          </label>
          <p v-if="backupIncludeHistory" class="hint warn" role="note">
            The backup file is not encrypted. Anyone who has it can read everything you copied,
            including passwords and personal details. Keep it somewhere private.
          </p>
          <div class="btn-row">
            <button class="btn" type="button" :disabled="backupBusy" @click="exportBackup">Export…</button>
            <button class="btn" type="button" :disabled="backupBusy" @click="importBackup">Import…</button>
          </div>
        </section>

        <section data-setting="clear-data" :class="{ 'setting-highlight': highlightedSetting === 'clear-data' }" tabindex="-1">
          <h2>Local data</h2>
          <p class="hint">
            Clipboard content and statistics stay on this device unless you export a backup.
            Statistics contain only hourly and daily counters — never content, hashes, or source
            applications — and are automatically limited to 370 days.
          </p>
          <div class="btn-row">
            <button class="btn danger" type="button" @click="clearHistoryAndStatistics">
              Clear history and statistics…
            </button>
          </div>
        </section>
      </template>

      <div v-else-if="tab === 'statistics'" data-setting="statistics" :class="{ 'setting-highlight': highlightedSetting === 'statistics' }" tabindex="-1"><StatisticsView /></div>

      <template v-else-if="tab === 'about'">
        <div data-setting="about" :class="{ 'setting-highlight': highlightedSetting === 'about' }" tabindex="-1" class="about">
          <h1>{{ APP_NAME }}</h1>
          <p class="version">Version {{ env?.version ?? '—' }}</p>
          <div v-if="canUpdate" data-setting="updates" :class="{ 'setting-highlight': highlightedSetting === 'updates' }" class="btn-row about-actions">
            <button class="btn" type="button" @click="App.CheckForUpdates()">Check for Updates…</button>
          </div>
          <p class="blurb">
            A menu bar clipboard manager: it keeps what you copy, tells you when it does, and
            brings any earlier entry back to the app you were using.
          </p>
          <dl class="about-meta">
            <dt>Platform</dt>
            <dd>{{ env?.platform ?? '—' }}</dd>
            <dt>Automatic paste</dt>
            <dd v-if="!pasteSupported">Not in this build</dd>
            <dd v-else>{{ canPaste ? 'Permitted' : 'Needs Accessibility permission' }}</dd>
            <dt>Notifications</dt>
            <dd>{{ notifyStatus === 'authorized' ? 'Permitted' : notifyStatus === 'denied' ? 'Turned off' : notifyStatus === 'notDetermined' ? 'Not granted yet' : 'Unknown' }}</dd>
          </dl>
          <div class="about-links" aria-label="Legal and support links">
            <button type="button" @click="BrowserOpenURL(privacyURL)">Privacy Policy</button>
            <button type="button" @click="BrowserOpenURL(supportURL)">Support</button>
            <button type="button" @click="BrowserOpenURL(termsURL)">Terms</button>
          </div>
          <p class="credit">Inspired by <span class="mono">Maccy</span>, built with Go and Wails.</p>
        </div>
      </template>
      </div>
    </div>
  </div>
</template>

<style scoped>

.header-top {
  display: flex;
  align-items: center;
  gap: 14px;
}
.title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
}
.settings-search {
  display: flex;
  align-items: center;
  gap: 7px;
  margin-left: auto;
  width: 290px;
  min-width: 0;
  padding: 5px 8px;
  border: 1px solid var(--panel-border);
  border-radius: 7px;
  background: var(--field-bg);
  color: var(--fg-dim);
}
.settings-search:focus-within {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}
.settings-search input {
  width: 100%;
  min-width: 0;
  padding: 0;
  border: 0;
  outline: 0;
  background: transparent;
  color: var(--fg);
  font-size: 12.5px;
  user-select: text;
  -webkit-user-select: text;
}
.settings-search input::-webkit-search-cancel-button {
  -webkit-appearance: none;
}
.settings-search button {
  border: 0;
  padding: 0 3px;
  background: transparent;
  color: var(--fg-dim);
  font-size: 16px;
}
.settings-search kbd {
  flex: none;
  font-family: var(--font-ui);
  font-size: 10px;
}
.settings-search svg {
  flex: none;
}
.results-summary {
  margin: 16px 0 10px;
  color: var(--fg-dim);
  font-size: 12px;
}
.results-list {
  margin: 0;
  padding: 0;
  list-style: none;
}
.search-result {
  display: flex;
  flex-direction: column;
  gap: 3px;
  width: 100%;
  padding: 12px;
  margin-bottom: 6px;
  text-align: left;
  border: 1px solid var(--panel-border);
  border-radius: 8px;
  background: var(--field-bg);
}
.search-result:hover {
  background: var(--hover-bg);
}
.search-result strong {
  font-size: 13px;
  font-weight: 600;
}
.result-category {
  color: var(--fg-dim);
  font-size: 11px;
}
.result-description {
  color: var(--fg-dim);
  font-size: 12px;
}
.empty-search {
  padding: 55px 12px;
  text-align: center;
  color: var(--fg-dim);
}
.empty-search h2 {
  font-size: 15px;
  text-transform: none;
  letter-spacing: normal;
  color: var(--fg);
}
.settings-content [data-setting] {
  scroll-margin: 16px;
  border-radius: 5px;
}
.setting-highlight {
  background: color-mix(in srgb, var(--accent) 12%, transparent);
  outline: 2px solid var(--accent);
  outline-offset: 3px;
}
button:focus-visible, input:focus-visible, select:focus-visible, textarea:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
}
.settings-search input:focus-visible {
  outline: none;
}
@media (max-width: 560px) {
  .header-top {
    flex-wrap: wrap;
    gap: 8px;
  }
  .settings-search {
    order: 3;
    width: 100%;
  }
  .close {
    margin-left: auto;
  }
}

.header {
  flex: none;
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 12px var(--pad-x) 9px;
}

.tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 2px;
  padding: 2px;
  border-radius: 7px;
  background: var(--field-bg);
}

.tab {
  padding: 4px 10px;
  border: 0;
  border-radius: 5px;
  background: transparent;
  font-size: 12.5px;
  cursor: default;
}

.tab.active {
  background: var(--accent);
  color: var(--accent-fg);
}

.status {
  font-size: 12px;
  color: var(--fg-dim);
}

.close {
  padding: 4px 12px;
  border: 1px solid var(--panel-border);
  border-radius: 6px;
  background: var(--field-bg);
  font-size: 12.5px;
  cursor: default;
}

.close:hover {
  background: var(--hover-bg);
}

.body {
  flex: 1;
  min-height: 0;
  padding: 4px 18px 20px;
}

section {
  padding: 14px 0;
  border-bottom: 1px solid var(--hairline);
}

section:last-child {
  border-bottom: 0;
}

h2 {
  margin: 0 0 10px;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: var(--fg-dim);
}

.check {
  display: flex;
  align-items: flex-start;
  gap: 9px;
  padding: 4px 0;
}

.check input {
  margin: 1px 0 0;
  flex: none;
}

.check span {
  display: flex;
  flex-direction: column;
  gap: 1px;
}

.check em {
  font-style: normal;
  font-size: 11.5px;
  color: var(--fg-dim);
}

.check.nested {
  padding-left: 22px;
}

.check.disabled {
  opacity: 0.5;
}

.field {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 0;
}

.field.stacked {
  flex-direction: column;
  align-items: stretch;
  gap: 6px;
}

.field-label {
  color: var(--fg);
}

.field-suffix {
  color: var(--fg-dim);
}

.num {
  width: 82px;
  padding: 4px 8px;
  border: 1px solid var(--panel-border);
  border-radius: 6px;
  background: var(--field-bg);
  outline: 0;
  user-select: text;
  -webkit-user-select: text;
}

.select {
  padding: 4px 8px;
  border: 1px solid var(--panel-border);
  border-radius: 6px;
  background: var(--field-bg);
  outline: 0;
}

textarea {
  width: 100%;
  padding: 7px 9px;
  border: 1px solid var(--panel-border);
  border-radius: 6px;
  background: var(--field-bg);
  outline: 0;
  resize: vertical;
  font-size: 12.5px;
  line-height: 1.5;
  user-select: text;
  -webkit-user-select: text;
}

.hotkey {
  min-width: 110px;
  padding: 4px 12px;
  border: 1px solid var(--panel-border);
  border-radius: 6px;
  background: var(--field-bg);
  font-size: 13px;
  cursor: default;
}

.hotkey.capturing {
  border-color: var(--accent);
  background: color-mix(in srgb, var(--accent) 22%, transparent);
}

.hint {
  margin: 6px 0 0;
  font-size: 11.5px;
  color: var(--fg-dim);
}

.hint.warn {
  color: var(--danger);
}

.btn-row {
  display: flex;
  gap: 8px;
  margin: 8px 0 4px;
}

.btn-row .btn {
  margin-top: 0;
}

.folder-path {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  color: var(--fg-dim);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.btn.inline {
  margin-top: 0;
}

.btn {
  margin-top: 10px;
  padding: 5px 13px;
  border: 1px solid var(--panel-border);
  border-radius: 6px;
  background: var(--field-bg);
  font-size: 12.5px;
  cursor: default;
}

.btn:hover {
  background: var(--hover-bg);
}

.btn.subtle {
  margin-top: 0;
  color: var(--fg-dim);
}

.btn.danger {
  color: var(--danger);
}

.pinned-intro {
  margin-bottom: 10px;
}

.pinned-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-height: 42px;
  padding: 5px;
  border: 1px solid var(--panel-border);
  border-radius: 8px;
  background: color-mix(in srgb, var(--field-bg) 72%, transparent);
}

.priority-list {
  border-color: color-mix(in srgb, var(--accent) 38%, var(--panel-border));
}

.pinned-empty {
  margin: 0;
  padding: 8px 10px;
  color: var(--fg-faint);
  font-size: 12px;
  text-align: center;
}

.pinned-row {
  display: grid;
  grid-template-columns: auto 36px minmax(0, 1fr) auto;
  align-items: center;
  gap: 8px;
  min-height: 42px;
  padding: 5px 7px;
  border-radius: 6px;
  background: var(--panel-bg);
}

.pinned-row.dragging {
  opacity: 0.45;
}

.drag-handle {
  color: var(--fg-faint);
  font-size: 13px;
  letter-spacing: -3px;
  cursor: grab;
}

.pinned-thumb {
  display: block;
  width: 36px;
  height: 30px;
  border-radius: 4px;
  object-fit: contain;
}

.pinned-kind {
  display: grid;
  width: 36px;
  height: 30px;
  place-items: center;
  border-radius: 4px;
  background: var(--field-bg);
  color: var(--fg-dim);
  font-family: var(--font-mono);
  font-size: 12px;
}

.pinned-copy {
  display: flex;
  min-width: 0;
  flex-direction: column;
}

.pinned-copy strong,
.pinned-copy small {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pinned-copy strong {
  font-size: 12.5px;
  font-weight: 500;
}

.pinned-copy small {
  color: var(--fg-dim);
  font-size: 11px;
}

.pinned-actions {
  display: flex;
  gap: 4px;
}

.pinned-actions button {
  padding: 3px 7px;
  border: 1px solid var(--panel-border);
  border-radius: 5px;
  background: var(--field-bg);
  color: var(--fg);
  font-size: 11.5px;
  cursor: default;
}

.pinned-actions button:hover:not(:disabled) {
  background: var(--hover-bg);
}

.pinned-actions button:disabled,
.btn:disabled {
  opacity: 0.42;
}

.pinned-actions .danger-text {
  color: var(--danger);
}

.about {
  padding: 22px 4px;
  text-align: center;
}

.about h1 {
  margin: 0;
  font-size: 21px;
  font-weight: 600;
}

.version {
  margin: 4px 0 0;
  font-size: 12.5px;
  color: var(--fg-dim);
}

.blurb {
  margin: 16px auto 0;
  max-width: 44ch;
  color: var(--fg-dim);
  line-height: 1.55;
}

.about-meta {
  display: grid;
  grid-template-columns: auto auto;
  justify-content: center;
  gap: 4px 14px;
  margin: 20px 0 0;
  font-size: 12.5px;
  text-align: left;
}

.about-meta dt {
  color: var(--fg-dim);
}

.about-meta dd {
  margin: 0;
}

.about-actions {
  justify-content: center;
}

.about-links {
  display: flex;
  justify-content: center;
  gap: 6px;
  margin-top: 18px;
}

.about-links button {
  padding: 3px 7px;
  border: 0;
  background: transparent;
  color: var(--accent);
  font-size: 11.5px;
}

.about-links button:hover {
  text-decoration: underline;
}

.credit {
  margin: 22px 0 0;
  font-size: 11.5px;
  color: var(--fg-faint);
}

.mono {
  font-family: var(--font-mono);
}
</style>
