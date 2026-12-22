import { ref } from 'vue'
import { callGo } from '../bridge/wails'
import { useAppStore } from '../stores/appStore'
import { clearTooltipCache, hideTooltip, showAnchoredTooltip, tooltipBibleNow } from './useTooltip'
import { useAudioDownload } from './useAudioDownload'

export interface VerseClickContext {
  bible: string
  b: number
  c: number
  tabId: string
  root: HTMLElement | null
}

let verseSource: VerseClickContext | null = null
let verseMenuOpener: ((b: number, c: number, v: number, bible?: string, root?: HTMLElement | null) => void) | null = null
let clickRoot: VerseClickContext | null = null
let lastClickEl: Element | null = null
let lastSelection = ''
let biblePick = ''
let toolPick = ''
let biblePickBCV: { b: number; c: number; v: number } | null = null
let toolPickBCV: { b: number; c: number; v: number } | null = null
let lastLiveArea: 'bible' | 'tool' | '' = ''
let pointerDown = false
let downArea: 'bible' | 'tool' | '' = ''
let clauseMark: { root: HTMLElement; key: string } | null = null
let pinnedWord = ''

function lexiconId(raw: string) {
  const id = raw.trim().replace(/^['"]|['"]$/g, '')
  return id.replace(/^([HG])0+(\d+)(.*)$/i, (_, letter: string, digits: string, rest: string) => letter.toUpperCase() + digits + rest)
}

function clauseKey(raw: string) {
  const match = String(raw).match(/\d+/)
  return match ? match[0] : ''
}

function clearClauseMark() {
  document.querySelectorAll('.bm-clause-on').forEach((el) => el.classList.remove('bm-clause-on'))
  clauseMark = null
}

function clauseHeading(root: HTMLElement, key: string) {
  const exact = root.querySelector(`#c${key}`)
  if (exact) return exact as HTMLElement
  const nested = root.querySelector(`[id^="c${key}."]`)
  if (nested) return nested as HTMLElement
  for (const label of Array.from(root.querySelectorAll('clid'))) {
    if ((label.textContent || '').trim() === `c${key}`) {
      return (label.closest('.cdesc') as HTMLElement) || (label as HTMLElement)
    }
  }
  return null
}

function showClause(raw: string) {
  const key = clauseKey(raw)
  const root = clickRoot?.root
  if (!key || !root) return
  if (clauseMark && clauseMark.root === root && clauseMark.key === key) {
    clearClauseMark()
    return
  }
  clearClauseMark()
  root.querySelectorAll(`.ch${key}, .cl${key}, .c${key}`).forEach((el) => el.classList.add('bm-clause-on'))
  const heading = clauseHeading(root, key)
  const firstWord = root.querySelector(`.ch${key}, .cl${key}, .c${key}`)
  const target = heading || firstWord
  if (heading) heading.classList.add('bm-clause-on')
  target?.scrollIntoView({ block: 'start', behavior: 'smooth' })
  clauseMark = { root, key }
}

function showEqualWord(raw: string) {
  const id = String(raw).replace(/\D/g, '')
  if (!id) return
  const w = window as any
  if (pinnedWord) w.hl0?.(pinnedWord, '', '')
  if (pinnedWord === id) {
    pinnedWord = ''
    return
  }
  pinnedWord = id
  w.hl1?.(id, '', '')
  const root = clickRoot?.root || document
  const padded = id.padStart(6, '0')
  const bare = String(parseInt(id, 10))
  const el = root.querySelector(`[id="w${padded}"], [id="w${bare}"]`) as HTMLElement | null
  el?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })
}

function openDiscourseLexicon(wordKey: string) {
  const root = clickRoot?.root || document
  const id = `w${String(wordKey).replace(/\D/g, '')}`
  const el = root.querySelector(`#${id}`)
  const strong = (el?.getAttribute('class') || '').split(/\s+/).find((token) => /^[HG]\d+$/.test(token))
  if (!strong) return
  const app = useAppStore()
  app.openInArea2('Lexicons', { query: strong, label: `${app.t('Lexicon')}: ${strong}` }, true)
}

function areaOf(el: Element | null): 'bible' | 'tool' | '' {
  const pane = el?.closest?.('[data-bm-area]')
  if (!pane) return ''
  return pane.getAttribute('data-bm-area') === '1' ? 'bible' : 'tool'
}

function cleanSelection(raw: string) {
  return raw.replace(/\s+/g, ' ').trim().slice(0, 4000)
}

function usableSearchText(text: string) {
  if (!text) return false
  const chars = Array.from(text)
  if (chars.length === 1 && text.charCodeAt(0) < 128) return false
  return true
}

function currentPick(): { area: 'bible' | 'tool' | ''; text: string } {
  const field = document.activeElement
  const quoteField = field instanceof HTMLTextAreaElement || (field instanceof HTMLInputElement && field.type !== 'checkbox' && field.type !== 'radio' && field.type !== 'button' && field.type !== 'range')
  if (quoteField && !field.closest('.q-select')) {
    const start = field.selectionStart ?? 0
    const end = field.selectionEnd ?? 0
    if (end > start) {
      const text = cleanSelection(field.value.slice(start, end))
      if (text) return { area: areaOf(field), text }
    }
  }
  const sel = window.getSelection()
  if (!sel || sel.isCollapsed || !sel.rangeCount) return { area: '', text: '' }
  const node = sel.anchorNode
  const el = node instanceof Element ? node : node?.parentElement
  if (!el || el.closest('button, .q-btn, .q-tab, .q-menu, .q-toolbar')) return { area: '', text: '' }
  const text = cleanSelection(sel.toString())
  if (!text) return { area: '', text: '' }
  return { area: areaOf(el), text }
}

export const hasWordSelection = ref(false)

function updateSelectionFlag() {
  hasWordSelection.value = !!(usableSearchText(biblePick) || usableSearchText(toolPick))
}

function bcvFromNode(node: Node | null): { b: number; c: number; v: number } | null {
  if (!node) return null
  const el = node instanceof Element ? node : node.parentElement
  if (!el) return null
  const direct = el.closest('vid')?.id || ''
  const dm = direct.match(/^v(\d+)\.(\d+)\.(\d+)$/)
  if (dm) return { b: Number(dm[1]), c: Number(dm[2]), v: Number(dm[3]) }
  const root = el.closest('[data-bm-bible], .bm-chapter') as HTMLElement | null
  if (!root) return null
  const vids = root.querySelectorAll('vid[id^="v"]')
  let best: { b: number; c: number; v: number } | null = null
  for (let i = 0; i < vids.length; i++) {
    const vid = vids[i]
    const pos = vid.compareDocumentPosition(node)
    if (pos === 0 || (pos & Node.DOCUMENT_POSITION_FOLLOWING) !== 0 || (pos & Node.DOCUMENT_POSITION_CONTAINED_BY) !== 0) {
      const m = vid.id.match(/^v(\d+)\.(\d+)\.(\d+)$/)
      if (m) best = { b: Number(m[1]), c: Number(m[2]), v: Number(m[3]) }
    } else {
      break
    }
  }
  return best
}

function liveSelectionBCV(): { b: number; c: number; v: number } | null {
  const sel = window.getSelection()
  if (!sel || sel.isCollapsed || !sel.rangeCount) return null
  return bcvFromNode(sel.getRangeAt(0).startContainer)
}

function rememberSelection() {
  const live = currentPick()
  if (live.text) {
    const bcv = liveSelectionBCV()
    if (live.area === 'bible') {
      biblePick = live.text
      biblePickBCV = bcv
    } else if (live.area === 'tool') {
      toolPick = live.text
      toolPickBCV = bcv
    }
    if (live.area) lastLiveArea = live.area
    lastSelection = live.text
    updateSelectionFlag()
    return
  }
  // The click that opens a menu collapses the highlight. Keep the text
  // from each pane, and forget a pane only when the click landed in it.
  if (pointerDown) {
    if (downArea === 'bible') {
      biblePick = ''
      biblePickBCV = null
    } else if (downArea === 'tool') {
      toolPick = ''
      toolPickBCV = null
    }
    updateSelectionFlag()
    return
  }
  // Focusing the header search box or lookup controls collapses the highlight. Keep both panes.
  if (document.activeElement?.closest('.bm-quick-search, .q-header, .bm-lookup-fab, .bm-english-lookup')) return
  if (lastLiveArea === 'bible') {
    biblePick = ''
    biblePickBCV = null
  } else if (lastLiveArea === 'tool') {
    toolPick = ''
    toolPickBCV = null
  }
  lastLiveArea = ''
  updateSelectionFlag()
}

function liveSelectionRect(area: 'bible' | 'tool'): DOMRect | null {
  const sel = window.getSelection()
  if (!sel || sel.rangeCount === 0 || !sel.toString().trim()) return null
  const node = sel.anchorNode
  const el = node instanceof Element ? node : node?.parentElement || null
  if (areaOf(el) !== area) return null
  const rect = sel.getRangeAt(0).getBoundingClientRect()
  if (!rect || (rect.width === 0 && rect.height === 0)) return null
  return rect
}

// Bible text wins when both panes have a selection.
export function selectionForLookup(): { text: string; rect: DOMRect | null } {
  const live = currentPick()
  const bible = live.area === 'bible' && live.text ? live.text : biblePick
  const tool = live.area === 'tool' && live.text ? live.text : toolPick
  if (usableSearchText(bible)) {
    return { text: bible, rect: liveSelectionRect('bible') }
  }
  if (usableSearchText(tool)) {
    return { text: tool, rect: liveSelectionRect('tool') }
  }
  return { text: '', rect: null }
}

// Bible text wins when both panes have a selection. A single English letter
// is ignored, so a stray verse number does not become the search.
export function selectionForSearchWithArea(): { text: string; area: 'bible' | 'tool' | ''; bcv: { b: number; c: number; v: number } | null } {
  const live = currentPick()
  const bible = live.area === 'bible' && live.text ? live.text : biblePick
  const tool = live.area === 'tool' && live.text ? live.text : toolPick
  if (usableSearchText(bible)) {
    const bcv = (live.area === 'bible' && live.text ? liveSelectionBCV() : null) || biblePickBCV
    return { text: bible, area: 'bible', bcv }
  }
  if (usableSearchText(tool)) {
    const bcv = (live.area === 'tool' && live.text ? liveSelectionBCV() : null) || toolPickBCV
    return { text: tool, area: 'tool', bcv }
  }
  return { text: '', area: '', bcv: null }
}

export function selectionForSearch() {
  return selectionForSearchWithArea().text
}

export function selectedText() {
  rememberSelection()
  return lastSelection
}

function tabIdFrom(root: HTMLElement) {
  const classes = Array.from(root.classList)
  for (const cls of classes) {
    if (cls.endsWith('_chapter')) return cls.slice(0, -'_chapter'.length)
  }
  return ''
}

function contextFrom(el: Element | null): VerseClickContext | null {
  const root = el?.closest?.('[data-bm-bible], .bm-chapter') as HTMLElement | null
  if (!root) return null
  return {
    bible: root.dataset.bmBible || '',
    b: Number(root.dataset.bmBook || 0),
    c: Number(root.dataset.bmChapter || 0),
    tabId: tabIdFrom(root),
    root,
  }
}

function openExternalLink(ev: MouseEvent, target: Element | null) {
  const link = target?.closest?.('a[href]') as HTMLAnchorElement | null
  if (!link) return false
  const href = (link.getAttribute('href') || '').trim()
  if (!href || href.startsWith('#') || /^javascript:/i.test(href)) return false
  const inline = link.getAttribute('onclick') || ''
  if (inline.includes('emitEvent')) return false
  if (link.closest('.bm-agent-body, .bm-agent-log')) {
    ev.preventDefault()
    return false
  }
  ev.preventDefault()
  if (/^(https?:|mailto:)/i.test(href)) void callGo('OpenExternalURL', href)
  return true
}

function scrollStudyAnchor(ev: MouseEvent, target: Element | null) {
  const link = target?.closest?.('a[href^="#"]') as HTMLAnchorElement | null
  if (!link) return false
  const root = link.closest('.bm-study-html')
  if (!root) return false
  let id = ''
  try {
    id = decodeURIComponent((link.getAttribute('href') || '').slice(1)).trim()
  } catch {
    return false
  }
  // ISBE outline targets are names such as "fn-various forms". A quoted
  // attribute selector keeps the space, the comma, and the question mark.
  if (!id || id.length > 400 || /["'<>\\\n\r]/.test(id)) return false
  ev.preventDefault()
  let dest: Element | null = null
  try {
    dest = root.querySelector(`[id="${id}"], a[name="${id}"]`)
  } catch {
    return true
  }
  if (!dest) return true
  const mark = (dest.closest('sup, p, li, ind') as HTMLElement) || (dest as HTMLElement)
  mark.scrollIntoView({ block: 'center', behavior: 'smooth' })
  mark.classList.add('verse-flash')
  setTimeout(() => mark.classList.remove('verse-flash'), 1800)
  return true
}

function verseNumber(el: Element | null) {
  const id = el?.closest?.('vid')?.id || ''
  const match = id.match(/^v(\d+)\.(\d+)\.(\d+)$/)
  return match ? Number(match[3]) : 0
}

// Verse 0 is a real line in the Septuagint (Daniel's prologue, an Ode heading).
// A selected verse of 0 means the chapter note, so the click only shows the line.
function isVerseZero(vid: Element | null): vid is Element {
  return !!vid?.id && /^v\d+\.\d+\.0$/.test(vid.id)
}

function showVerseZero(vid: Element) {
  const el = vid as HTMLElement
  el.scrollIntoView({ block: 'center', inline: 'nearest' })
  el.classList.add('verse-flash')
  window.setTimeout(() => el.classList.remove('verse-flash'), 1800)
}

export function setupGlobalBibleEvents(onVerseContextMenu?: (b: number, c: number, v: number, bible?: string, root?: HTMLElement | null) => void) {
  const store = useAppStore()
  const { promptAudioDownload } = useAudioDownload()

  let lastTouchTime = 0
  let pointerEndTimer: number | null = null
  const onPointerStart = (target: Element | null) => {
    if (pointerEndTimer !== null) {
      window.clearTimeout(pointerEndTimer)
      pointerEndTimer = null
    }
    pointerDown = true
    // Clicking/tapping a button, toolbar, or floating lookup/launch control must
    // never wipe the saved selection that the button is about to search or look up.
    const keepSelection = !!target?.closest?.('.bm-tool-launch, .bm-lookup-fab, .bm-english-lookup, .bm-quick-search, .q-header, .q-footer, button, .q-btn')
    downArea = keepSelection ? '' : areaOf(target)
    const live = currentPick()
    if (live.area === 'bible' && live.text) biblePick = live.text
    else if (live.area === 'tool' && live.text) toolPick = live.text
  }
  const onPointerEnd = () => {
    if (pointerEndTimer !== null) window.clearTimeout(pointerEndTimer)
    pointerEndTimer = window.setTimeout(() => {
      pointerDown = false
      pointerEndTimer = null
    }, 120)
  }

  document.addEventListener('touchstart', (ev) => {
    lastTouchTime = Date.now()
    onPointerStart(ev.target as Element | null)
  }, { passive: true, capture: true })
  document.addEventListener('touchend', onPointerEnd, { passive: true, capture: true })
  document.addEventListener('touchcancel', onPointerEnd, { passive: true, capture: true })
  document.addEventListener('pointerdown', (ev) => {
    onPointerStart(ev.target as Element | null)
  }, true)
  document.addEventListener('pointerup', onPointerEnd, true)
  document.addEventListener('mousedown', (ev) => {
    onPointerStart(ev.target as Element | null)
  }, true)
  document.addEventListener('mouseup', onPointerEnd, true)
  document.addEventListener('selectionchange', rememberSelection)
  document.addEventListener('mouseup', rememberSelection)
  document.addEventListener('touchend', rememberSelection, { passive: true })
  document.addEventListener('keyup', rememberSelection)
  document.addEventListener('select', rememberSelection, true)

  document.addEventListener('click', (ev) => {
    const target = ev.target as Element | null
    lastClickEl = target
    if (scrollStudyAnchor(ev, target)) return
    if (openExternalLink(ev, target)) return
    const nextRoot = contextFrom(target)
    if (nextRoot) clickRoot = nextRoot
    else if (!target?.closest?.('.tooltip-content')) clickRoot = null
    const layer = target?.closest?.('wmorph, wlex, wsn')
    if (layer) {
      const block = layer.closest('.int, div.w, div.bhw')
      const word = block?.querySelector('wform heb[id], wform grk[id], wform kgrk[id]')
      const strong = (word?.getAttribute('class') || '').split(/\s+/).find((token) => /^[HG]\d+$/.test(token))
      if (strong) {
        ev.preventDefault()
        ev.stopPropagation()
        store.openInArea2('Lexicons', { query: strong, label: `${store.t('Lexicon')}: ${strong}` }, true)
        return
      }
    }
    const vid = target?.closest?.('vid')
    if (!vid) return
    const ctx = clickRoot
    if (ctx?.b && ctx.c) verseSource = ctx
    const verse = verseNumber(vid)
    if (isVerseZero(vid)) {
      ev.preventDefault()
      ev.stopPropagation()
      if (ctx?.tabId) store.selectVerse(ctx.tabId, 0)
      else showVerseZero(vid)
      return
    }
    if (ctx?.tabId && verse) store.selectVerse(ctx.tabId, verse)
  }, true)

  document.addEventListener('contextmenu', (ev) => {
    // On touch devices (Android/iOS), long-pressing a word fires `contextmenu`.
    // Do not hijack it so native text selection works; Verse Tools stays
    // accessible via the Verse Tools toolbar button (and mouse right-click).
    const pointerType = (ev as PointerEvent).pointerType
    if (pointerType === 'touch' || pointerType === 'pen' || (!pointerType && Date.now() - lastTouchTime < 1500)) {
      return
    }
    const target = ev.target as Element | null
    const verse = target?.closest?.('verse')
    if (!verse) return
    const vid = verse.querySelector('vid')
    const match = vid?.id?.match(/^v(\d+)\.(\d+)\.(\d+)$/)
    if (!match) return
    ev.preventDefault()
    const ctx = contextFrom(verse)
    if (ctx) verseSource = ctx
    if (ctx?.tabId) store.selectVerse(ctx.tabId, Number(match[3]))
    onVerseContextMenu?.(Number(match[1]), Number(match[2]), Number(match[3]), ctx?.bible, ctx?.root || null)
  })
  verseMenuOpener = onVerseContextMenu || null

  window.emitEvent = (name: string, args: any[]) => {
    switch (name) {
      case 'bcv': {
        const [b, c, v] = args.map(Number)
        if (b > 0 && c > 0) store.openReference(b, c, v || 1, clickRoot?.tabId || '')
        break
      }
      case 'lex':
      case 'wd':
      case 'gk': {
        const entry = lexiconId(String(args[0] || ''))
        store.openInArea2('Lexicons', { query: entry, label: `${store.t('Lexicon')}: ${entry}` }, true)
        break
      }
      case 'bdbid':
      case 'bdbeid':
      case 'bdagid':
      case 'halotid':
      case 'chalotid':
      case 'lsjid': {
        const id = String(args[0] || '')
        store.openInArea2('Lexicons', { query: id, label: id || 'Lexicon' }, true)
        break
      }
      case 'morph': {
        const query = String(args[0] || '')
        const inPane = !!lastClickEl?.closest?.('.bm-multi-panel') || (clickRoot?.tabId || '').includes('__')
        const fromTip = !!lastClickEl?.closest?.('.tooltip-content')
        const bible = (fromTip ? tooltipBibleNow() : '') || clickRoot?.bible || store.currentBible
        store.openInArea2('Verses', { query, bible, label: `${store.t('Search')}: ${query}` }, inPane)
        break
      }
      case 'downloadAudio': {
        const mod = String(args[0] || '')
        if (mod) {
          hideTooltip()
          clearTooltipCache()
          void promptAudioDownload(mod, true)
        }
        break
      }
      case 'studyArticle': {
        const raw = Number(args[0] || 0)
        const mapped = store.crBooks[String(raw)]
        const book = mapped ? Number(mapped) : raw
        const host = lastClickEl?.closest('.bm-study') as (HTMLElement & { __bmOpenStudy?: (book: number) => void }) | null
        if (host?.__bmOpenStudy && book > 0) {
          host.__bmOpenStudy(book)
          break
        }
        if (book > 0) {
          const label = book <= 66 ? `${store.bookName(book)} ${store.t('Introduction')}` : store.t('Introduction')
          store.openInArea2('Study', { b: book, c: 0, v: 0, query: String(book), label }, true)
        }
        break
      }
      case 'cr': {
        const rawBook = Number(args[0])
        const c = Number(args[1])
        const v = Number(args[2]) || 1
        const mapped = Number(store.crBooks[String(rawBook)] || rawBook)
        const name = store.bookName(mapped)
        if (mapped >= 1 && c > 0 && name && !name.startsWith('Book ')) store.openReference(mapped, c, v, clickRoot?.tabId || '')
        break
      }
      case 'note':
      case 'bn': {
        const [b, c, v] = args.map(Number)
        store.focusNotes({ b, c, v: Number.isFinite(v) ? v : 1, label: 'Notes' })
        break
      }
      case 'bibleDict': {
        const path = String(args[0] || '')
        store.openInArea2('Dictionaries', { query: path, label: path || 'Dictionary' }, true)
        break
      }
      case 'encyclopedia': {
        const table = String(args[0] || '')
        const path = String(args[1] || '')
        store.openInArea2('Encyclopedias', {
          query: path ? `${table}:::${path}` : table,
          label: path || 'Encyclopedia',
        }, true)
        break
      }
      case 'exlbl':
        store.openInArea2('Locations', { query: String(args[0] || ''), label: 'Locations' }, true)
        break
      case 'exlbp':
        store.openInArea2('Characters', { query: String(args[0] || ''), label: 'Characters' }, true)
        break
      case 'exlbt':
        store.openInArea2('Topics', { query: String(args[0] || ''), label: 'Topics' }, true)
        break
      case 'promise':
        store.openInArea2('Promises', { query: `${args[0]}.${args[1]}`, label: 'Promises' }, true)
        break
      case 'parallel':
      case 'harmony':
        store.openInArea2('Parallels', { query: `${args[0]}.${args[1]}`, label: 'Parallels' }, true)
        break
      case 'website':
        if (args[0]) void callGo('OpenExternalURL', String(args[0]))
        break
      case 'commentary': {
        const module = String(args[0] || '').trim()
        const ref = String(args[1] || '').trim()
        const b = Number(args[2] || 0)
        const c = Number(args[3] || 0)
        const query = module && ref ? `${module}:::${ref}` : ref
        store.openInArea2('Commentary', {
          b: b > 0 ? b : undefined,
          c: c > 0 ? c : undefined,
          v: 1,
          query,
          label: ref || store.t('Commentary'),
        }, true)
        break
      }
      case 'book': {
        const book = String(args[0] || '').trim()
        const chapter = String(args[1] || '').trim()
        const host = lastClickEl?.closest('.bm-book') as (HTMLElement & { __bmOpenBook?: (book: string, chapter: string) => void }) | null
        if (host?.__bmOpenBook) {
          host.__bmOpenBook(book, chapter)
          break
        }
        const query = chapter ? `${book}:::${chapter}` : book
        store.openInArea2('Books', { query, label: chapter || book || 'Books' }, true)
        break
      }
      case 'bookfn': {
        const n = String(args[0] || '').trim()
        if (!/^\d+$/.test(n)) break
        const which = Math.max(0, Number.parseInt(String(args[1] ?? '0'), 10) || 0)
        const root = lastClickEl?.closest('.bm-study-html') || document
        const all = root.querySelectorAll(`sup[data-bm-fn="${n}"]`)
        const el = all[which] || all[0]
        if (el) {
          el.scrollIntoView({ behavior: 'smooth', block: 'center' })
          el.classList.add('verse-flash')
          setTimeout(() => el.classList.remove('verse-flash'), 1800)
        }
        break
      }
      case 'page': {
        const id = String(args[0] || '').trim()
        if (!/^bm-pg-\d+$/.test(id)) break
        const root = lastClickEl?.closest('.bm-study-html') || document
        const el = root.querySelector(`[id="${id}"]`)
        if (el) {
          el.scrollIntoView({ behavior: 'smooth', block: 'start' })
          el.classList.add('verse-flash')
          setTimeout(() => el.classList.remove('verse-flash'), 1800)
        }
        break
      }
      case 'searchEntry': {
        const module = String(args[0] || '')
        const title = String(args[1] || args[0] || '')
        const dictionaries = ['AMT', 'BBD', 'BMC', 'BUC', 'CBA', 'DRE', 'EAS', 'FAU', 'FOS', 'HBN', 'MOR', 'PMD', 'SBD', 'USS', 'VNT']
        const encyclopedias = ['DAC', 'DCG', 'HAS', 'ISB', 'ISBE', 'KIT', 'MSC']
        const topics = ['HIT', 'NAV', 'TCR', 'TOR', 'TOP']
        if (dictionaries.includes(module)) {
          store.openInArea2('Dictionaries', {
            query: title ? `${module}:::${title}` : module,
            label: title || 'Dictionary',
          }, true)
        } else if (encyclopedias.includes(module)) {
          const table = module === 'ISBE' ? 'ISB' : module
          store.openInArea2('Encyclopedias', { query: `${table}:::${title}`, label: title || 'Encyclopedia' }, true)
        } else if (topics.includes(module)) {
          store.openInArea2('Topics', { query: title, label: title || 'Topic' }, true)
        } else if (module === 'EXLBL' || module === 'EXLBP' || module === 'EXLBT') {
          const tool = module === 'EXLBL' ? 'Locations' : module === 'EXLBP' ? 'Characters' : 'Topics'
          store.openInArea2(tool, { query: title, label: title || store.t(tool) }, true)
        } else if (title) {
          store.openInArea2('Dictionaries', { query: title, label: title }, true)
        }
        break
      }
      case 'cl':
        showClause(String(args[0] || ''))
        break
      case 'lgntdf':
        openDiscourseLexicon(String(args[0] || ''))
        break
      case 'word':
        showEqualWord(String(args[0] || ''))
        break
      case 'luV1':
      case 'luV2':
      case 'luV': {
        const raw = args[0]
        if (raw === 0 || raw === '0') {
          const ctx = verseSource
          if (ctx?.tabId) store.selectVerse(ctx.tabId, 0)
          else if (store.activeArea1Tab) store.selectVerse(store.activeArea1Tab, 0)
          else {
            const vid = lastClickEl?.closest?.('vid') || null
            if (isVerseZero(vid)) showVerseZero(vid)
          }
          break
        }
        const v = Number(raw || 1)
        const ctx = verseSource
        if (ctx?.tabId && v > 0) store.selectVerse(ctx.tabId, v)
        else if (v > 0) store.selectVerse(store.activeArea1Tab, v)
        break
      }
    }
  }

  // Also bind legacy global functions used inside SQLite HTML blobs
  const w = window as any
  w.bcv = (b: number, c: number, v: number) => window.emitEvent?.('bcv', [b, c, v])
  w.luV = (v: number) => window.emitEvent?.('luV', [v])
  w.luV1 = (v: number) => window.emitEvent?.('luV', [v])
  w.luV2 = (v: number) => window.emitEvent?.('luV', [v])
  w.lex = (s: string) => window.emitEvent?.('lex', [s])
  w.gk = (s: string) => window.emitEvent?.('gk', [s])
  w.bdbid = (s: string) => window.emitEvent?.('bdbid', [s])
  w.bdbeid = (s: string) => window.emitEvent?.('bdbeid', [s])
  w.bdagid = (s: string) => window.emitEvent?.('bdagid', [s])
  w.halotid = (s: string) => window.emitEvent?.('halotid', [s])
  w.chalotid = (s: string) => window.emitEvent?.('chalotid', [s])
  w.lsjid = (s: string) => window.emitEvent?.('lsjid', [s])
  w.cr = (b: number, c: number, v: number) => window.emitEvent?.('cr', [b, c, v])
  w.note = (b: number, c: number, v: number) => window.emitEvent?.('note', [b, c, v])
  w.bn = (b: number, c: number, v: number) => window.emitEvent?.('bn', [b, c, v])
  w.bibleDict = (id: string) => window.emitEvent?.('bibleDict', [id])
  w.encyclopedia = (table: string, path: string) => window.emitEvent?.('encyclopedia', [table, path])
  w.exlbl = (id: string) => window.emitEvent?.('exlbl', [id])
  w.exlbp = (id: string) => window.emitEvent?.('exlbp', [id])
  w.exlbt = (id: string) => window.emitEvent?.('exlbt', [id])
  w.promise = (tool: number, number: number) => window.emitEvent?.('promise', [tool, number])
  w.parallel = (tool: number, number: number) => window.emitEvent?.('parallel', [tool, number])
  w.harmony = (tool: number, number: number) => window.emitEvent?.('harmony', [tool, number])
  w.website = (url: string) => window.emitEvent?.('website', [url])
  w.cl = (id: string) => window.emitEvent?.('cl', [id])
  w.lgntdf = (id: string) => window.emitEvent?.('lgntdf', [id])
  w.word = (id: string) => window.emitEvent?.('word', [id])
  const wordBible = () => {
    const root = lastClickEl?.closest?.('[data-bm-bible]') as HTMLElement | null
    return root?.dataset.bmBible || store.currentBible || ''
  }
  const showWordNote = async (module: string, id: string | number) => {
    const html = await callGo<string>('GetBibleWordNote', String(module || ''), String(id ?? ''))
    if (html) await showAnchoredTooltip(lastClickEl, html)
  }
  w.wordnote = (module: string, id: string | number) => { void showWordNote(module, id) }
  w.biblenote = (module: string, id: string | number) => { void showWordNote(module, id) }
  w.lxxmorph = (code: string) => {
    void (async () => {
      const html = await callGo<string>('GetParsingDescription', wordBible(), String(code || ''))
      if (html) await showAnchoredTooltip(lastClickEl, html)
    })()
  }
  w.searchBible = (module: string, item: string) => {
    const query = String(item || '')
    if (!query) return
    store.openInArea2('Verses', { bible: String(module || ''), query, label: `${store.t('Search')}: ${query}` }, true)
  }
  w.searchVerse = (module: string, _item: string, b: number, c: number, v: number) => {
    const book = Number(b)
    const chapter = Number(c)
    if (book > 0 && chapter > 0) store.openInArea1(String(module || store.currentBible), book, chapter, Number(v) || 1)
  }
}

export function requestVerseMenu(b: number, c: number, v: number, bible?: string, root?: HTMLElement | null) {
  verseMenuOpener?.(b, c, v, bible, root)
}

export function scrollToVerse(verseId: string, root?: ParentNode | null) {
  // Two panes of the same chapter reuse the verse id, so a document-wide lookup
  // always lands in the first pane. Search the pane that changed.
  const el = (root?.querySelector(`[id="${verseId}"]`) as HTMLElement | null) || document.getElementById(verseId)
  if (el) {
    el.scrollIntoView({ behavior: 'smooth', block: 'start' })
    el.classList.add('verse-flash')
    setTimeout(() => el.classList.remove('verse-flash'), 1800)
  }
}
