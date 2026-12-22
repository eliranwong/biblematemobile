<template>
  <q-input
    ref="field"
    v-model="text"
    dense
    dark
    standout
    :placeholder="store.t('Quick search')"
    class="col q-mx-sm bm-quick-search"
    enterkeyhint="search"
    @keydown="onKey"
    @focus="menu = suggestions.length > 0"
    @blur="menu = false"
  >
    <template #append>
      <q-btn flat dense round icon="search" size="sm" @mousedown.prevent @click="run">
        <q-tooltip>{{ store.t('Search') }}</q-tooltip>
      </q-btn>
    </template>
    <q-menu v-model="menu" no-focus no-refocus fit anchor="bottom left" self="top left">
      <q-list ref="listEl" dense style="min-width: 260px">
        <q-item
          v-for="(item, i) in suggestions"
          :key="item"
          clickable
          :active="i === suggestIndex"
          active-class="bg-primary text-white"
          @mousedown.prevent
          @mouseenter="suggestIndex = i"
          @click="pick(item)"
        >
          <q-item-section>{{ item }}</q-item-section>
        </q-item>
      </q-list>
    </q-menu>
  </q-input>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { callGo } from '../../bridge/wails'
import { selectionForSearchWithArea } from '../../composables/useBibleEvents'
import { useAppStore } from '../../stores/appStore'
import { verseComparisonBibles } from '../../utils/bibleOptions'
import { shareActiveArea } from '../../utils/print'
import { isMacPlatform, shortcutKeyFor, tooltipWithShortcut } from '../../utils/shortcuts'
import { noteTabPayload, toolLabel, toolOptions } from '../../utils/toolMenu'

const store = useAppStore()
const text = ref('')
const menu = ref(false)
const suggestIndex = ref(-1)
const listEl = ref<{ $el?: HTMLElement } | null>(null)
const field = ref<{ $el?: HTMLElement; focus?: () => void } | null>(null)
const searchTitle = computed(() =>
  tooltipWithShortcut(store.t('Quick search'), shortcutKeyFor(store.settings, 'quickSearch'), isMacPlatform()),
)

function applyTitle() {
  field.value?.$el?.setAttribute('title', searchTitle.value)
}

onMounted(applyTitle)
watch(searchTitle, applyTitle)

function focus() {
  const input = field.value?.$el?.querySelector('input')
  if (input instanceof HTMLInputElement) {
    input.focus()
    input.select()
    return
  }
  field.value?.focus?.()
}

defineExpose({ focus })

const toolTitles: Record<string, string> = {
  analysis: 'Analysis',
  summary: 'Summary',
  comparechapter: 'CompareChapter',
  multitool: 'MultiTool',
  notes: 'Notes',
  notepad: 'Notepad',
  parousia: 'Parousia',
  parousia_zh: 'Parousia',
  wordstudy: 'WordStudy',
  chat: 'Agents',
  partner: 'Agents',
  agent: 'Agents',
  agents: 'Agents',
  studio: 'Agents',
  workspace: 'Agents',
  morphology: 'Morphology',
  indexes: 'Indexes',
  chapterindexes: 'ChapterIndex',
  bookindexes: 'BookIndex',
  podcast: 'Podcast',
  audio: 'Audio',
  verses: 'Verses',
  treasury: 'Treasury',
  commentary: 'Commentary',
  books: 'Books',
  chronology: 'Chronology',
  reading: 'ReadingPlan',
  timelines: 'Timelines',
  xrefs: 'Xrefs',
  promises: 'Promises',
  promises_: 'Promises',
  parallels: 'Parallels',
  parallels_: 'Parallels',
  topics: 'Topics',
  characters: 'Characters',
  locations: 'Locations',
  dictionaries: 'Dictionaries',
  encyclopedias: 'Encyclopedias',
  lexicons: 'Lexicons',
  maps: 'Maps',
  relationships: 'Relationships',
}

function compactKeyword(name: string) {
  return name.toLowerCase().replace(/[^a-z0-9]+/g, '')
}

for (const id of toolOptions) {
  for (const name of [id, toolLabel[id] || '']) {
    const key = compactKeyword(name)
    if (key && !toolTitles[key]) toolTitles[key] = id
  }
}
toolTitles.parousiazh = toolTitles.parousiazh || 'Parousia'

const analysisSections = [
  'Overview',
  'Structural Outline',
  'Logical Flow',
  'Historical Setting',
  'Themes',
  'Keywords',
  'Theology',
  'Canonical Placement',
  'Practical Living',
  'Summary',
]

const catalog = computed(() => {
  const books: string[] = []
  const seen = new Set<string>()
  const add = (name: string) => {
    const trimmed = name.trim()
    const key = trimmed.toLowerCase()
    if (!trimmed || trimmed.startsWith('Book ') || seen.has(key)) return
    seen.add(key)
    books.push(trimmed)
  }
  for (const names of Object.values(store.booksData.abbrev || {})) {
    for (const pair of Object.values(names || {})) {
      for (const name of pair || []) add(name)
    }
  }
  if (!books.length) {
    for (let i = 1; i <= 132; i++) {
      add(store.bookName(i))
      add(store.bookName(i, true))
    }
  }
  return [
    ...(store.resources.bibles || []),
    ...books,
    ...Object.keys(toolTitles).filter((name) => !name.startsWith('parousia') && !['chat', 'partner', 'agent', 'studio'].includes(name)).map((name) => `${name}:::`),
  ]
})

interface PaletteCmd {
  label: string
  run: () => void
}

const paletteCommands = computed<PaletteCmd[]>(() => [
  { label: '> Dark Mode', run: () => { store.settings.dark_mode = !store.settings.dark_mode; store.applyTheme(); void store.saveSettings() } },
  { label: '> Focus Mode', run: () => { store.toggleMinimalMode() } },
  { label: '> Fullscreen', run: () => { void callGo('ToggleFullscreen') } },
  { label: '> Settings', run: () => { store.settingsDialogOpen = true } },
  { label: '> Study Hub (Highlights & Notes)', run: () => { store.openInArea2('StudyHub', { label: store.t('Study Hub') }, true) } },
  { label: '> Memory Verses', run: () => { store.openInArea2('StudyHub', { query: 'memory', label: store.t('Memory Verses') }, true) } },
  { label: '> Study Sessions', run: () => { store.openInArea2('StudyHub', { query: 'sessions', label: store.t('Sessions') }, true) } },
  { label: '> Passage Overview', run: () => { store.openInArea2('MultiTool', { query: 'Passage Overview', label: store.t('Passage Overview') }, true) } },
  { label: '> Add Verse Note', run: () => { const here = store.currentBCV; store.focusNotes(noteTabPayload('VerseNote', here, store.bookName(here.b), store.t(toolLabel.VerseNote))) } },
  { label: '> BibleMate Agents', run: () => { store.openInArea2('Agents', { label: store.t('BibleMate Agents') }, true) } },
  { label: '> Keyboard Shortcuts', run: () => { store.shortcutsDialogOpen = true } },
  { label: '> Rescan Data', run: () => { void store.rescanResources() } },
])

const suggestions = computed(() => {
  const raw = text.value.trim()
  const q = raw.toLowerCase()
  if (q.length < 1) return []
  if (q.startsWith('>')) {
    const needle = q.slice(1).trim()
    return paletteCommands.value
      .filter((c) => !needle || c.label.toLowerCase().includes(needle))
      .map((c) => c.label)
      .slice(0, 10)
  }
  const seen = new Set<string>()
  const out: string[] = []
  for (const item of catalog.value) {
    const key = item.toLowerCase()
    if (!key.startsWith(q) || seen.has(key)) continue
    seen.add(key)
    out.push(item)
    if (out.length >= 8) break
  }
  return out
})

let suppressMenu = false

watch(suggestions, (items) => {
  suggestIndex.value = -1
  if (suppressMenu) return
  menu.value = items.length > 0 && text.value.trim().length > 0
})

function scrollActive() {
  const root = listEl.value?.$el
  const row = root?.querySelectorAll('.q-item')[suggestIndex.value] as HTMLElement | undefined
  row?.scrollIntoView({ block: 'nearest' })
}

function onKey(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    menu.value = false
    suggestIndex.value = -1
    return
  }
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    const n = suggestions.value.length
    if (!n) return
    e.preventDefault()
    menu.value = true
    if (e.key === 'ArrowDown') {
      suggestIndex.value = suggestIndex.value < 0 ? 0 : (suggestIndex.value + 1) % n
    } else {
      suggestIndex.value = suggestIndex.value <= 0 ? n - 1 : suggestIndex.value - 1
    }
    void nextTick(scrollActive)
    return
  }
  if (e.key === 'Tab') {
    const item = menu.value && suggestIndex.value >= 0 ? suggestions.value[suggestIndex.value] : ''
    if (!item) return
    e.preventDefault()
    const filled = item.endsWith(' ') ? item : `${item} `
    suppressMenu = true
    text.value = filled
    menu.value = false
    suggestIndex.value = -1
    void nextTick(() => {
      suppressMenu = false
      const input = field.value?.$el?.querySelector('input')
      if (input instanceof HTMLInputElement) {
        input.focus()
        input.setSelectionRange(filled.length, filled.length)
      }
    })
    return
  }
  if (e.key !== 'Enter') return
  e.preventDefault()
  const item = menu.value ? suggestions.value[suggestIndex.value] : ''
  if (item) pick(item)
  else void run()
}

function bookNumber(name: string) {
  const key = name.trim().toLowerCase()
  for (const names of Object.values(store.booksData.abbrev || {})) {
    for (const [id, pair] of Object.entries(names || {})) {
      if ((pair || []).some((item) => item.trim().toLowerCase() === key)) return Number(id)
    }
  }
  for (let i = 1; i <= 132; i++) {
    if (store.bookName(i).toLowerCase() === key || store.bookName(i, true).toLowerCase() === key) return i
  }
  return 0
}

async function findRefs(query: string) {
  const raw = query.trim()
  if (!raw) return []
  try {
    return (await callGo<{ b: number; c: number; v: number }[]>('FindReferences', raw)) || []
  } catch {
    return []
  }
}

function lookupTool(head: string) {
  const exact = head.trim().toLowerCase()
  if (toolTitles[exact]) return exact
  const compact = compactKeyword(exact)
  return toolTitles[compact] ? compact : ''
}

function analysisSection(text: string) {
  const key = compactKeyword(text)
  if (!key) return ''
  return analysisSections.find((label) => compactKeyword(label) === key) || ''
}

function splitBook(rest: string) {
  const whole = bookNumber(rest)
  if (whole) return { book: whole, extra: '' }
  const parts = rest.split(/\s+/)
  for (let i = parts.length - 1; i >= 1; i--) {
    const book = bookNumber(parts.slice(0, i).join(' '))
    if (book) return { book, extra: parts.slice(i).join(' ') }
  }
  return { book: 0, extra: rest }
}

function canonicalBible(token: string) {
  const want = token.trim().toLowerCase()
  return (store.resources.bibles || []).find((code) => code.toLowerCase() === want) || ''
}

async function run() {
  let raw = text.value.trim().replace(/\uFF1A/g, ':')
  let fromArea: 'bible' | 'tool' | '' = ''
  if (!raw) {
    const picked = selectionForSearchWithArea()
    raw = picked.text
    fromArea = picked.area
  }
  if (!raw) return
  suppressMenu = true
  menu.value = false
  try {
    const lower = raw.toLowerCase()
    if (lower.startsWith('>')) {
      const needle = lower.slice(1).trim()
      const hit = paletteCommands.value.find((c) => c.label.toLowerCase() === lower)
        || paletteCommands.value.find((c) => needle && c.label.toLowerCase().includes(needle))
      if (hit) {
        hit.run()
        text.value = ''
        return
      }
    }
    if (lower === '.shortcuts' || lower === '.keys') {
      store.shortcutsDialogOpen = true
      text.value = ''
      return
    }
    if (lower === '.print' || lower === '.share') {
      const layout = store.settings.layout || 2
      const scope = layout === 1 ? 'bible' : layout === 3 ? 'tool' : 'both'
      void shareActiveArea(scope, {
        bible: store.activeTab1 ? store.tabCaption(store.activeTab1) : store.t('Bible'),
        tool: store.activeTab2 ? store.tabCaption(store.activeTab2) : store.t('Tools'),
      })
      text.value = ''
      return
    }
    const typedBible = canonicalBible(raw)
    if (typedBible) {
      const here = store.currentBCV
      store.openInArea1(typedBible, here.b, here.c, here.v)
      text.value = ''
      return
    }
    const colon = raw.indexOf(':::')
    const bare = colon > 0 ? '' : lookupTool(raw)
    if (colon > 0 || bare) {
      const head = colon > 0 ? raw.slice(0, colon).trim() : raw
      const rest = colon > 0 ? raw.slice(colon + 3).trim() : ''
      const key = lookupTool(head)
      if (key === 'bible' || head.toLowerCase() === 'bible') {
        let version = store.settings.secondary_bible || 'KJV'
        let passage = rest
        const nested = rest.indexOf(':::')
        const nestedBible = nested > 0 ? canonicalBible(rest.slice(0, nested)) : ''
        if (nestedBible) {
          version = nestedBible
          passage = rest.slice(nested + 3).trim()
        }
        const refs = await findRefs(passage)
        const ref = refs[0] || store.currentBCV
        store.openInArea2('Bible', {
          bible: version,
          b: ref.b,
          c: ref.c,
          v: ref.v,
          label: `${version} ${store.bookName(ref.b)} ${ref.c}`,
        }, true)
        text.value = ''
        return
      }
      const tool = key ? toolTitles[key] : ''
      if (tool) {
        await openTool(key, tool, rest)
        text.value = ''
        return
      }
      const headBible = canonicalBible(head)
      if (headBible) {
        const refs = await findRefs(rest)
        if (refs.length === 1) {
          store.openInArea1(headBible, refs[0].b, refs[0].c, refs[0].v)
          text.value = ''
          return
        }
      }
    }
    const refs = await findRefs(raw)
    if (refs.length === 1) {
      store.openInArea1(store.bibleForPassage(store.currentBible, refs[0].b), refs[0].b, refs[0].c, refs[0].v)
    } else {
      const toolTab = fromArea === 'tool' ? store.activeTab2 : undefined
      const isToolBible = !!(toolTab?.bible && ['Bible', 'AHGB', 'AHGB-Int', 'AHGB-Par', 'AHGB-Dis', 'AHGB-Lin'].includes(toolTab.title))
      store.openInArea2('Verses', {
        query: raw,
        label: `${store.t('Search')}: ${raw.slice(0, 32)}`,
        ...(isToolBible ? { bible: toolTab!.bible } : {}),
      }, true)
    }
    text.value = ''
  } finally {
    suppressMenu = false
  }
}

async function openTool(key: string, tool: string, rest: string) {
  const outline = key === 'promises_' || key === 'parallels_'
  const chinese = key === 'parousia_zh' || key === 'parousiazh'
  const refs = outline || chinese ? [] : await findRefs(rest)
  let passage = refs[0]
  let query = outline ? '' : chinese ? 'zh' : rest
  if (!outline && !chinese && rest && !passage) {
    const split = splitBook(rest)
    if (split.book && (split.extra === '' || tool === 'Analysis')) {
      if (tool === 'Notes' && split.extra === '') {
        passage = { b: split.book, c: 0, v: 0 }
      } else {
        const chapters = await store.chapterIdsFor(store.currentBible, split.book)
        const chapter = chapters[0] ?? 1
        passage = { b: split.book, c: chapter, v: await store.openingVerse(store.currentBible, split.book, chapter) }
      }
      if (tool === 'Analysis') query = analysisSection(split.extra)
    }
  }
  if (tool === 'Analysis') {
    const section = analysisSection(query)
    if (section) query = section
  }
  if (tool === 'Notes' && passage) query = ''
  const friendly = store.t(toolLabel[tool] || tool)
  const outlineLabel = key === 'promises_' ? 'Bible Promises' : 'Bible Parallels'
  if (tool === 'VerseComparison') {
    const bcv = passage || store.currentBCV
    const ref = passage && rest ? rest : `${store.bookName(bcv.b, true)} ${bcv.c}:${bcv.v}`
    const versions = verseComparisonBibles({
      bibles: store.resources.bibles || [],
      mode: store.settings.verse_comparison_mode,
      custom: store.settings.verse_comparison_bibles || [],
      active: store.currentBible,
      primary: store.settings.primary_bible,
    })
    store.openInArea2('Verses', {
      b: bcv.b,
      c: bcv.c,
      v: bcv.v,
      query: versions.length ? `${versions.join(',')}:::${ref}` : ref,
      label: store.t('Verse Comparison'),
    }, true)
    return
  }
  store.openInArea2(tool, {
    query,
    ...(passage || {}),
    label: outline ? store.t(outlineLabel) : rest && !chinese ? `${friendly}: ${rest.slice(0, 28)}` : friendly,
  }, true)
}

async function pick(item: string) {
  if (item.startsWith('>')) {
    text.value = item
    void run()
    return
  }
  if (item.endsWith(':::')) {
    suppressMenu = true
    text.value = item
    void run()
    return
  }
  const book = bookNumber(item)
  if (book) {
    const chapters = await store.chapterIdsFor(store.currentBible, book)
    const chapter = chapters[0] ?? 1
    const verse = await store.openingVerse(store.currentBible, book, chapter)
    store.openInArea1(store.currentBible, book, chapter, verse)
    text.value = ''
    menu.value = false
    return
  }
  text.value = item
  void run()
}

function onPaletteKey(ev: KeyboardEvent) {
  if ((ev.metaKey || ev.ctrlKey) && !ev.altKey && !ev.shiftKey && ev.key.toLowerCase() === 'k') {
    ev.preventDefault()
    text.value = '> '
    menu.value = true
    void nextTick(() => {
      document.querySelector<HTMLInputElement>('.bm-quick-search input')?.focus()
    })
  }
}

onMounted(() => window.addEventListener('keydown', onPaletteKey, true))
onUnmounted(() => window.removeEventListener('keydown', onPaletteKey, true))
</script>
