<script lang="ts" setup>
/** The menu for one history row: the right-click menu (paste, copy, pin, save,
 *  delete) or, opened from a row's save button, the list of save formats on
 *  its own. Drawn inside the web view rather than as a native menu so the
 *  frameless popup keeps focus in its search field and the menu can be driven
 *  by the same keyboard handler as the list. */
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import type { savefile, store } from '../../wailsjs/go/models'
import * as App from '../../wailsjs/go/main/App'
import { SAVED_FILE_PREFIX } from '../lib/brand'
import { combo, sym } from '../lib/keys'

export type RowAction = 'use' | 'copy' | 'pin' | 'delete'

const props = defineProps<{
  item: store.Item
  /** Viewport point the menu opens from: the pointer, or the save button. */
  x: number
  y: number
  /** 'context' is the full menu; 'save' lists only the save formats. */
  mode: 'context' | 'save'
  /** Whether choosing an entry pastes it, which decides the primary label. */
  pasteOnSelect: boolean
}>()

const emit = defineEmits<{
  (event: 'action', action: RowAction): void
  (event: 'save', format: string): void
  (event: 'close'): void
}>()

type Entry =
  | { kind: 'item'; id: RowAction; label: string; shortcut: string }
  | { kind: 'submenu'; label: string }
  | { kind: 'separator' }

const options = ref<savefile.Option[] | null>(null)
const canSave = computed(() => props.item.kind === 'image' || props.item.kind === 'text')

const entries = computed<Entry[]>(() => {
  const list: Entry[] = [
    {
      kind: 'item',
      id: 'use',
      label: props.pasteOnSelect ? 'Paste' : 'Copy',
      shortcut: sym.enter,
    },
  ]
  if (props.pasteOnSelect) list.push({ kind: 'item', id: 'copy', label: 'Copy', shortcut: combo(sym.cmd, 'C') })
  list.push({
    kind: 'item',
    id: 'pin',
    label: props.item.pinned ? 'Unpin' : 'Pin',
    shortcut: combo(sym.alt, 'P'),
  })
  if (canSave.value) {
    list.push({ kind: 'separator' }, { kind: 'submenu', label: 'Save as File' })
  }
  list.push({ kind: 'separator' }, { kind: 'item', id: 'delete', label: 'Delete', shortcut: combo(sym.alt, sym.del) })
  return list
})

/** Indexes of entries the keyboard can land on. */
const focusable = computed(() =>
  entries.value.flatMap((entry, index) => (entry.kind === 'separator' ? [] : [index])),
)

const active = ref(-1)
const subOpen = ref(props.mode === 'save')
const subActive = ref(props.mode === 'save' ? 0 : -1)

const menuEl = ref<HTMLElement | null>(null)
const subEl = ref<HTMLElement | null>(null)
// Refs inside v-for arrive as arrays; there is only ever one submenu row.
const submenuRow = ref<HTMLElement | HTMLElement[] | null>(null)
const menuPos = ref({ left: props.x, top: props.y })
const subPos = ref({ left: props.x, top: props.y })

/** The name the file would get if saved now, as a preview of the timestamp. */
const openedAt = new Date()
const previewName = computed(() => {
  const option = options.value?.[Math.max(0, subActive.value)]
  if (!option) return ''
  const pad = (n: number) => String(n).padStart(2, '0')
  const d = openedAt
  const stamp = `${d.getFullYear()}${pad(d.getMonth() + 1)}${pad(d.getDate())}-${pad(d.getHours())}${pad(d.getMinutes())}${pad(d.getSeconds())}`
  return `${SAVED_FILE_PREFIX}${stamp}.${option.extension}`
})

function optionLabel(option: savefile.Option): string {
  return props.item.kind === 'image' ? option.label : `${option.label} (.${option.extension})`
}

const edge = 4

/** Keeps the menu inside the window: it flips left of or above its anchor
 *  when it would run off the right or bottom edge, as native menus do. */
function placeMenu(): void {
  const el = props.mode === 'save' ? subEl.value : menuEl.value
  if (!el) return
  const { width, height } = el.getBoundingClientRect()
  let left = props.x
  let top = props.y
  if (left + width > window.innerWidth - edge) left = Math.max(edge, props.x - width)
  if (top + height > window.innerHeight - edge) top = Math.max(edge, props.y - height)
  if (props.mode === 'save') subPos.value = { left, top }
  else menuPos.value = { left, top }
}

/** Opens the format list beside the "Save as File" row: to the right when it
 *  fits, otherwise to the left, since the popup usually sits against the
 *  right edge of the screen. */
function placeSubmenu(): void {
  const row = Array.isArray(submenuRow.value) ? submenuRow.value[0] : submenuRow.value
  const sub = subEl.value
  const menu = menuEl.value
  if (!row || !sub || !menu) return
  const rowRect = row.getBoundingClientRect()
  const menuRect = menu.getBoundingClientRect()
  const { width, height } = sub.getBoundingClientRect()
  let left = menuRect.right - 2
  if (left + width > window.innerWidth - edge) left = menuRect.left - width + 2
  left = Math.max(edge, Math.min(left, window.innerWidth - width - edge))
  const top = Math.max(edge, Math.min(rowRect.top - 5, window.innerHeight - height - edge))
  subPos.value = { left, top }
}

function openSubmenu(selectFirst: boolean): void {
  if (!canSave.value) return
  subOpen.value = true
  if (selectFirst) subActive.value = 0
  void nextTick(placeSubmenu)
}

function closeSubmenu(): void {
  if (props.mode === 'save') return
  subOpen.value = false
  subActive.value = -1
}

function choose(index: number): void {
  const entry = entries.value[index]
  if (!entry || entry.kind === 'separator') return
  if (entry.kind === 'submenu') {
    openSubmenu(true)
    return
  }
  emit('action', entry.id)
}

function chooseFormat(index: number): void {
  const option = options.value?.[index]
  if (option) emit('save', option.format)
}

function step(list: number[], current: number, delta: number): number {
  if (list.length === 0) return -1
  const at = list.indexOf(current)
  if (at < 0) return delta > 0 ? list[0] : list[list.length - 1]
  return list[(at + delta + list.length) % list.length]
}

/** Handles a key while the menu is open. Returns false for keys the menu does
 *  not own, after closing itself, so typing goes back to the search field. */
function handleKey(event: KeyboardEvent): boolean {
  const inSub = subOpen.value && subActive.value >= 0
  const formatCount = options.value?.length ?? 0
  const formatIndexes = Array.from({ length: formatCount }, (_, i) => i)
  switch (event.key) {
    case 'ArrowDown':
    case 'ArrowUp': {
      const delta = event.key === 'ArrowDown' ? 1 : -1
      if (inSub || props.mode === 'save') subActive.value = step(formatIndexes, subActive.value, delta)
      else active.value = step(focusable.value, active.value, delta)
      break
    }
    case 'ArrowRight':
      if (!inSub && entries.value[active.value]?.kind === 'submenu') openSubmenu(true)
      break
    case 'ArrowLeft':
      if (inSub) closeSubmenu()
      break
    case 'Enter':
    case ' ':
      if (inSub || props.mode === 'save') chooseFormat(Math.max(0, subActive.value))
      else if (active.value >= 0) choose(active.value)
      break
    case 'Escape':
      if (inSub && props.mode === 'context') closeSubmenu()
      else emit('close')
      break
    case 'Tab':
      break
    default:
      // Modifier presses alone must not dismiss the menu on their way to a chord.
      if (['Shift', 'Alt', 'Meta', 'Control'].includes(event.key)) return true
      emit('close')
      return false
  }
  event.preventDefault()
  return true
}

defineExpose({ handleKey })

function hoverEntry(index: number): void {
  active.value = index
  if (entries.value[index]?.kind === 'submenu') openSubmenu(false)
  else closeSubmenu()
}

/** Mouse-down must not move focus out of the search field. */
function keep(event: MouseEvent): void {
  event.preventDefault()
}

onMounted(async () => {
  void nextTick(placeMenu)
  if (!canSave.value) {
    options.value = []
    return
  }
  try {
    options.value = await App.SaveOptions(props.item.id)
  } catch {
    options.value = []
  }
  await nextTick()
  if (props.mode === 'save') placeMenu()
  else if (subOpen.value) placeSubmenu()
})

watch(() => [props.x, props.y], () => void nextTick(placeMenu))
</script>

<template>
  <div class="row-menu-layer" @contextmenu.prevent>
    <div
      v-if="mode === 'context'"
      ref="menuEl"
      class="menu"
      role="menu"
      aria-label="Entry actions"
      :style="{ left: menuPos.left + 'px', top: menuPos.top + 'px' }"
      @mousedown="keep"
    >
      <template v-for="(entry, index) in entries" :key="index">
        <div v-if="entry.kind === 'separator'" class="separator" role="separator" />
        <button
          v-else-if="entry.kind === 'submenu'"
          ref="submenuRow"
          type="button"
          class="entry"
          :class="{ active: active === index || subOpen }"
          role="menuitem"
          aria-haspopup="menu"
          :aria-expanded="subOpen"
          tabindex="-1"
          @mouseenter="hoverEntry(index)"
          @click="openSubmenu(true)"
        >
          <span>{{ entry.label }}</span>
          <span class="chevron" aria-hidden="true">›</span>
        </button>
        <button
          v-else
          type="button"
          class="entry"
          :class="{ active: active === index, danger: entry.id === 'delete' }"
          role="menuitem"
          tabindex="-1"
          @mouseenter="hoverEntry(index)"
          @click="choose(index)"
        >
          <span>{{ entry.label }}</span>
          <span class="shortcut">{{ entry.shortcut }}</span>
        </button>
      </template>
    </div>

    <div
      v-if="subOpen"
      ref="subEl"
      class="menu formats"
      role="menu"
      aria-label="Save as File"
      :style="{ left: subPos.left + 'px', top: subPos.top + 'px' }"
      @mousedown="keep"
    >
      <p class="caption">Save as File</p>
      <p v-if="options === null" class="caption">Loading…</p>
      <button
        v-for="(option, index) in options ?? []"
        :key="option.format"
        type="button"
        class="entry"
        :class="{ active: subActive === index }"
        role="menuitem"
        tabindex="-1"
        @mouseenter="subActive = index"
        @click="chooseFormat(index)"
      >
        <span>{{ optionLabel(option) }}</span>
        <span v-if="item.kind === 'image' && option.original" class="tag">original</span>
        <span v-if="index === 0" class="shortcut">{{ combo(sym.alt, 'S') }}</span>
      </button>
      <template v-if="previewName">
        <div class="separator" role="separator" />
        <p class="file-name">{{ previewName }}</p>
      </template>
    </div>
  </div>
</template>

<style scoped>
.row-menu-layer {
  position: fixed;
  inset: 0;
  z-index: 20;
  /* The layer only hosts the menus; clicks elsewhere reach the popup, whose
     own handler closes the menu. */
  pointer-events: none;
}

.menu {
  position: fixed;
  min-width: 180px;
  max-width: 260px;
  padding: 5px;
  background: var(--card-bg);
  border: 1px solid var(--panel-border);
  border-radius: 8px;
  box-shadow: var(--panel-shadow);
  pointer-events: auto;
  font-size: 13px;
}

.entry {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  height: 24px;
  padding: 0 9px;
  border: 0;
  border-radius: 5px;
  background: transparent;
  color: var(--fg);
  font: inherit;
  text-align: left;
  cursor: default;
}

.entry > span:first-child {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.entry.active {
  background: var(--accent);
  color: var(--accent-fg);
}

.shortcut,
.chevron {
  color: var(--fg-dim);
  font-size: 12px;
}

.entry.active .shortcut,
.entry.active .chevron {
  color: inherit;
  opacity: 0.85;
}

.tag {
  padding: 1px 5px;
  border-radius: 4px;
  background: color-mix(in srgb, var(--accent) 22%, transparent);
  font-size: 10px;
}

.entry.active .tag {
  background: color-mix(in srgb, currentColor 22%, transparent);
}

.separator {
  height: 1px;
  margin: 4px 6px;
  background: var(--hairline);
}

.caption {
  margin: 0;
  padding: 3px 9px 2px;
  color: var(--fg-dim);
  font-size: 11px;
}

.file-name {
  margin: 0;
  padding: 3px 9px 2px;
  color: var(--fg-dim);
  font-family: var(--font-mono);
  font-size: 11px;
}
</style>
