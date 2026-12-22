export type ShortcutAction =
  | 'quickSearch'
  | 'layoutBible'
  | 'layoutBoth'
  | 'layoutTool'
  | 'fullscreen'
  | 'drawer'
  | 'bibleMenu'
  | 'wordLookup'
  | 'multiTool'
  | 'agents'
  | 'print'
  | 'shortcuts'

export interface ShortcutMeta {
  action: ShortcutAction
  label: string
  defaultKey: string
}

export const SHORTCUT_ITEMS: ShortcutMeta[] = [
  { action: 'quickSearch', label: 'Quick search', defaultKey: 'f' },
  { action: 'layoutBible', label: 'Bible Area Only', defaultKey: 'b' },
  { action: 'layoutBoth', label: 'Bible + Tool Areas', defaultKey: 'y' },
  { action: 'layoutTool', label: 'Tool Area Only', defaultKey: 't' },
  { action: 'fullscreen', label: 'Fullscreen', defaultKey: 'w' },
  { action: 'drawer', label: 'Left Menu Drawer', defaultKey: 'd' },
  { action: 'bibleMenu', label: 'Bible Menu', defaultKey: 'o' },
  { action: 'wordLookup', label: 'Word Lookup', defaultKey: 'e' },
  { action: 'multiTool', label: 'Multi-Tool Workspace', defaultKey: 'm' },
  { action: 'agents', label: 'BibleMate Agents', defaultKey: 'g' },
  { action: 'print', label: 'Share', defaultKey: 'p' },
  { action: 'shortcuts', label: 'Keyboard Shortcuts', defaultKey: '/' },
]

export const DEFAULT_SHORTCUTS: Record<ShortcutAction, string> = SHORTCUT_ITEMS.reduce(
  (acc, item) => {
    acc[item.action] = item.defaultKey
    return acc
  },
  {} as Record<ShortcutAction, string>,
)

export interface FixedShortcutMeta {
  combo: (mac: boolean) => string
  context: string
  action: string
}

export const FIXED_SHORTCUT_ITEMS: FixedShortcutMeta[] = [
  { combo: () => 'Alt + Left', context: 'Global', action: 'Back' },
  { combo: () => 'Alt + Right', context: 'Global', action: 'Forward' },
  { combo: () => '?', context: 'Global (outside inputs)', action: 'Keyboard Shortcuts' },
  { combo: (mac) => (mac ? '⌘S' : 'Ctrl+S'), context: 'Notes / Notepad / Agents Edit', action: 'Save current note' },
  { combo: (mac) => (mac ? '⌘S' : 'Ctrl+S'), context: 'BibleMate Agents Chat', action: 'Send prompt' },
  { combo: (mac) => (mac ? '⌘Enter' : 'Ctrl+Enter'), context: 'BibleMate Agents Chat', action: 'Send prompt' },
  { combo: () => 'Arrow Up / Arrow Down', context: 'Agents / Menu', action: 'Navigate slash-command suggestions' },
  { combo: () => 'Tab / Enter', context: 'Agents / Menu', action: 'Insert selected slash command' },
  { combo: () => 'Arrow Up', context: 'Tool Input Boxes', action: 'Restore previous search/reference query' },
]

export function isMacPlatform(): boolean {
  return typeof navigator !== 'undefined' && navigator.platform.toLowerCase().includes('mac')
}

export function normalizeShortcutKey(raw: string | undefined | null): string {
  const key = (raw || '').trim().toLowerCase()
  if (!key || key.length !== 1) return ''
  return /^[a-z0-9/.,;\-=[\]\\']$/.test(key) ? key : ''
}

export function shortcutKeyFor(settings: Record<string, any> | undefined, action: ShortcutAction): string {
  const map = settings?.shortcuts as Record<string, string> | undefined
  const custom = normalizeShortcutKey(map?.[action])
  return custom || DEFAULT_SHORTCUTS[action]
}

export function formatShortcutKey(key: string): string {
  const norm = normalizeShortcutKey(key)
  if (!norm) return ''
  return /^[a-z]$/.test(norm) ? norm.toUpperCase() : norm
}

export function formatShortcutCombo(key: string, mac = isMacPlatform()): string {
  const display = formatShortcutKey(key)
  if (!display) return ''
  return mac ? `⌘${display}` : `Ctrl+${display}`
}

export function tooltipWithShortcut(label: string, key: string, mac = isMacPlatform()): string {
  const combo = formatShortcutCombo(key, mac)
  return combo ? `${label} (${combo})` : label
}

export function isEditableTarget(target: EventTarget | null): boolean {
  if (!(target instanceof Element)) return false
  if (target.closest('input, textarea, select, [contenteditable="true"], [contenteditable=""]')) return true
  return (target as HTMLElement).isContentEditable === true
}
