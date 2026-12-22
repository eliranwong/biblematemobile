<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-btn-toggle
        v-model="section"
        dense
        no-caps
        toggle-color="primary"
        :options="[
          { label: store.t('Highlights'), value: 'highlights' },
          { label: store.t('Notes & Tags'), value: 'notes' },
          { label: store.t('Memory Verses'), value: 'memory' },
          { label: store.t('Sessions'), value: 'sessions' },
        ]"
      />
      <q-space />
      <q-btn flat dense round icon="refresh" @click="refreshCurrent">
        <q-tooltip>{{ store.t('Refresh') }}</q-tooltip>
      </q-btn>
    </div>

    <!-- 1. Highlights Hub -->
    <div v-if="section === 'highlights'" class="column col no-wrap" style="min-height: 0">
      <div class="row items-center q-pa-xs q-gutter-xs" style="border-bottom: 1px solid rgba(128,128,128,0.15)">
        <q-chip
          clickable
          dense
          :color="!colorFilter ? 'primary' : undefined"
          :text-color="!colorFilter ? 'white' : undefined"
          @click="colorFilter = ''"
        >
          {{ store.t('All') }} ({{ allHighlights.length }})
        </q-chip>
        <q-chip
          v-for="c in highlightColors"
          :key="c"
          clickable
          dense
          :outline="colorFilter !== c"
          :style="{ borderColor: swatchColor(c), backgroundColor: colorFilter === c ? swatchColor(c) : undefined, color: colorFilter === c ? '#111' : undefined }"
          @click="colorFilter = colorFilter === c ? '' : c"
        >
          <span class="bm-hl-dot q-mr-xs" :style="{ backgroundColor: swatchColor(c) }" />
          {{ store.highlightCategoryLabel(c) }} ({{ countByColor(c) }})
        </q-chip>
        <q-input v-model="hlFilter" dense outlined clearable class="col" style="min-width: 120px" :placeholder="store.t('Filter highlights...')" />
      </div>
      <q-scroll-area class="col q-pa-sm">
        <div v-if="!filteredHighlights.length" class="text-grey text-center q-pa-lg">
          {{ store.t('No highlighted verses yet. Highlight any verse from Verse Tools.') }}
        </div>
        <q-card v-for="item in filteredHighlights" :key="item.key" flat bordered class="q-mb-sm">
          <q-card-section class="q-py-xs">
            <div class="row items-center q-gutter-xs">
              <span class="bm-hl-dot" :style="{ backgroundColor: swatchColor(item.color) }" />
              <q-chip clickable dense color="primary" text-color="white" icon="menu_book" @click="openVerse(item.b, item.c, item.v)">
                {{ item.ref }}
              </q-chip>
              <q-chip dense size="sm" outline :style="{ borderColor: swatchColor(item.color) }">
                {{ store.highlightCategoryLabel(item.color) }}
              </q-chip>
              <q-space />
              <q-btn flat dense round size="xs" icon="volume_up" v-if="item.text" @click="speak(item.text)">
                <q-tooltip>{{ store.t('Pronounce') }}</q-tooltip>
              </q-btn>
              <q-btn flat dense round size="xs" icon="format_color_reset" @click="removeHighlight(item)">
                <q-tooltip>{{ store.t('Remove highlight') }}</q-tooltip>
              </q-btn>
            </div>
            <div class="q-mt-xs bm-chapter" v-if="item.text">{{ item.text }}</div>
          </q-card-section>
        </q-card>
      </q-scroll-area>
    </div>

    <!-- 2. Notes & Tags Hub -->
    <div v-else-if="section === 'notes'" class="column col no-wrap" style="min-height: 0">
      <div class="row items-center q-pa-xs q-gutter-xs" style="border-bottom: 1px solid rgba(128,128,128,0.15)">
        <q-input
          v-model="noteQuery"
          dense
          outlined
          clearable
          class="col"
          :placeholder="store.t('Search all notes or #tags...')"
          @keydown.enter.prevent="searchNotes"
        />
        <q-btn color="primary" dense icon="search" :loading="loadingNotes" @click="searchNotes" />
      </div>
      <div v-if="discoveredTags.length" class="row items-center q-px-sm q-py-xs q-gutter-xs">
        <span class="text-caption text-grey-6">{{ store.t('Tags') }}:</span>
        <q-chip
          v-for="tag in discoveredTags"
          :key="tag"
          clickable
          dense
          size="sm"
          :color="noteQuery.trim() === tag ? 'primary' : undefined"
          :text-color="noteQuery.trim() === tag ? 'white' : undefined"
          @click="pickTag(tag)"
        >
          {{ tag }}
        </q-chip>
      </div>
      <q-scroll-area class="col q-pa-sm">
        <div v-if="!noteHits.length && !loadingNotes" class="text-grey text-center q-pa-lg">
          {{ store.t('No matching notes found.') }}
        </div>
        <q-card v-for="(hit, idx) in noteHits" :key="hit.key + ':' + idx" flat bordered class="q-mb-sm cursor-pointer" @click="openNoteHit(hit)">
          <q-card-section class="q-py-xs">
            <div class="row items-center q-gutter-xs">
              <q-icon name="edit_note" size="18px" color="primary" />
              <span class="text-weight-bold">{{ hit.label || hit.key }}</span>
              <q-space />
              <q-chip v-for="t in extractTags(hit.snippet || hit.content || '')" :key="t" dense size="xs" outline color="secondary">{{ t }}</q-chip>
            </div>
            <div v-if="hit.snippet" class="text-caption q-mt-xs" style="white-space: pre-wrap; opacity: 0.85">{{ hit.snippet }}</div>
          </q-card-section>
        </q-card>
      </q-scroll-area>
    </div>

    <!-- 3. Memory Verses Practice -->
    <div v-else-if="section === 'memory'" class="column col no-wrap" style="min-height: 0">
      <div class="row items-center q-pa-xs q-gutter-sm" style="border-bottom: 1px solid rgba(128,128,128,0.15)">
        <q-btn flat dense round icon="chevron_left" :disable="memoryCards.length < 2" @click="stepMemory(-1)" />
        <span class="text-caption text-weight-medium">
          {{ memoryCards.length ? `${memoryIdx + 1} / ${memoryCards.length}` : '0 / 0' }}
        </span>
        <q-btn flat dense round icon="chevron_right" :disable="memoryCards.length < 2" @click="stepMemory(1)" />
        <q-btn flat dense round icon="shuffle" :disable="memoryCards.length < 2" @click="shuffleMemory">
          <q-tooltip>{{ store.t('Shuffle') }}</q-tooltip>
        </q-btn>
        <q-space />
        <span class="text-caption">{{ store.t('Hide') }}: {{ hideLevel }}%</span>
        <q-slider
          v-model="hideLevel"
          :min="0"
          :max="100"
          :step="20"
          dense
          style="width: 110px"
          @update:model-value="resetRevealed"
        />
        <q-btn flat dense no-caps size="sm" :label="store.t(revealAll ? 'Practice' : 'Reveal')" @click="revealAll = !revealAll" />
      </div>
      <q-scroll-area class="col q-pa-md">
        <div v-if="!currentMemory" class="text-grey text-center q-pa-lg">
          {{ store.t('Bookmark or highlight verses to practice memorizing them here.') }}
        </div>
        <q-card v-else flat bordered class="q-pa-md bm-memory-card">
          <div class="row items-center q-gutter-xs q-mb-sm">
            <q-chip clickable dense color="primary" text-color="white" icon="menu_book" @click="openVerse(currentMemory.b, currentMemory.c, currentMemory.v)">
              {{ currentMemory.ref }}
            </q-chip>
            <q-space />
            <q-btn v-if="currentMemory.text" flat dense round icon="volume_up" @click="speak(currentMemory.text)">
              <q-tooltip>{{ store.t('Pronounce') }}</q-tooltip>
            </q-btn>
          </div>
          <div class="bm-memory-text">
            <template v-for="(tok, ti) in memoryTokens" :key="ti">
              <span v-if="!tok.word">{{ tok.raw }}</span>
              <button
                v-else-if="tok.hidden && !revealAll && !revealedIdx.has(ti)"
                type="button"
                class="bm-mem-blank"
                @click="revealWord(ti)"
              >
                {{ tok.hint }}
              </button>
              <span v-else>{{ tok.raw }}</span>
            </template>
          </div>
          <div class="row items-center q-gutter-xs q-mt-md">
            <q-btn outline dense no-caps size="sm" color="negative" icon="replay" :label="store.t('Again')" @click="rateMemory('again')" />
            <q-btn outline dense no-caps size="sm" color="primary" icon="thumb_up" :label="store.t('Good')" @click="rateMemory('good')" />
            <q-btn outline dense no-caps size="sm" color="positive" icon="bolt" :label="store.t('Easy')" @click="rateMemory('easy')" />
            <q-space />
            <span v-if="currentMemorySRS" class="text-caption text-grey-6">
              {{ store.t('Streak') }}: {{ currentMemorySRS.streak }} · {{ formatNextReview(currentMemorySRS.nextReview) }}
            </span>
          </div>
          <div class="text-caption text-grey-6 q-mt-sm">
            {{ store.t('Tap any blank to reveal that word, or raise the Hide slider for first-letter recall.') }}
          </div>
        </q-card>
      </q-scroll-area>
    </div>

    <!-- 4. Named Study Sessions -->
    <div v-else class="column col no-wrap" style="min-height: 0">
      <div class="row items-center q-pa-xs q-gutter-xs" style="border-bottom: 1px solid rgba(128,128,128,0.15)">
        <q-input
          v-model="sessionName"
          dense
          outlined
          clearable
          class="col"
          :placeholder="store.t('Session name (e.g. Romans 8 Sermon)...')"
          @keydown.enter.prevent="saveCurrentSession"
        />
        <q-btn color="primary" dense no-caps icon="save" :label="store.t('Save Session')" @click="saveCurrentSession" />
      </div>
      <q-scroll-area class="col q-pa-sm">
        <div v-if="!studySessions.length" class="text-grey text-center q-pa-lg">
          {{ store.t('Save your open Bible tabs, Tool tabs, and layout as named sessions to switch workspaces in one click.') }}
        </div>
        <q-card v-for="sess in studySessions" :key="sess.id" flat bordered class="q-mb-sm">
          <q-card-section class="row items-center q-py-xs q-gutter-xs">
            <q-icon name="workspaces" color="primary" size="20px" />
            <div class="col" style="min-width: 0">
              <div class="text-weight-bold ellipsis">{{ sess.name }}</div>
              <div class="text-caption text-grey-6 ellipsis">{{ sess.summary }}</div>
            </div>
            <q-btn flat dense no-caps color="primary" icon="open_in_new" :label="store.t('Restore')" @click="restoreSession(sess)" />
            <q-btn flat dense round size="sm" icon="delete" color="negative" @click="deleteSession(sess.id)">
              <q-tooltip>{{ store.t('Delete') }}</q-tooltip>
            </q-btn>
          </q-card-section>
        </q-card>
      </q-scroll-area>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'
import { noteTabPayload, toolLabel } from '../../utils/toolMenu'
import { speakText } from '../../utils/tts'

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()

const section = ref<'highlights' | 'notes' | 'memory' | 'sessions'>(
  props.tab.query === 'memory'
    ? 'memory'
    : props.tab.query === 'notes'
      ? 'notes'
      : props.tab.query === 'sessions'
        ? 'sessions'
        : 'highlights',
)
const colorFilter = ref('')
const hlFilter = ref('')
const verseTextMap = ref<Record<string, string>>({})

const noteQuery = ref('')
const loadingNotes = ref(false)
const noteHits = ref<{ key: string; label?: string; snippet?: string; content?: string; b?: number; c?: number; v?: number }[]>([])

const memoryIdx = ref(0)
const hideLevel = ref(40)
const revealAll = ref(false)
const revealedIdx = ref<Set<number>>(new Set())
const memoryOrder = ref<number[]>([])

interface SRSRecord {
  streak: number
  intervalDays: number
  nextReview: number
}
const SRS_KEY = 'bm_memory_srs'
function loadSRS(): Record<string, SRSRecord> {
  try {
    const raw = localStorage.getItem(SRS_KEY)
    const obj = raw ? JSON.parse(raw) : {}
    return obj && typeof obj === 'object' ? obj : {}
  } catch {
    return {}
  }
}
const srsMap = ref<Record<string, SRSRecord>>(loadSRS())
const currentMemorySRS = computed(() => {
  const cur = currentMemory.value
  return cur ? srsMap.value[cur.key] || null : null
})
function rateMemory(rating: 'again' | 'good' | 'easy') {
  const cur = currentMemory.value
  if (!cur) return
  const prev = srsMap.value[cur.key] || { streak: 0, intervalDays: 0, nextReview: 0 }
  let streak = prev.streak
  let intervalDays = prev.intervalDays
  if (rating === 'again') {
    streak = 0
    intervalDays = 0
  } else if (rating === 'good') {
    streak += 1
    intervalDays = streak === 1 ? 1 : streak === 2 ? 3 : Math.round(Math.max(3, intervalDays) * 2)
  } else {
    streak += 1
    intervalDays = streak === 1 ? 3 : Math.round(Math.max(4, intervalDays) * 2.5)
  }
  srsMap.value = {
    ...srsMap.value,
    [cur.key]: {
      streak,
      intervalDays,
      nextReview: Date.now() + intervalDays * 86400_000,
    },
  }
  try {
    localStorage.setItem(SRS_KEY, JSON.stringify(srsMap.value))
  } catch {}
  revealAll.value = false
  if (memoryCards.value.length > 1) stepMemory(1)
}
function formatNextReview(ts: number): string {
  if (!ts || ts <= Date.now()) return store.t('Due now')
  const days = Math.max(1, Math.round((ts - Date.now()) / 86400_000))
  return `${store.t('Next')}: ${days}d`
}

interface SavedSession {
  id: string
  name: string
  savedAt: number
  summary: string
  area1Tabs: TabItem[]
  area2Tabs: TabItem[]
  activeArea1Tab: string
  activeArea2Tab: string
  layout: number
  sync: boolean
}
const SESSIONS_KEY = 'bm_study_sessions'
function loadSessions(): SavedSession[] {
  try {
    const raw = localStorage.getItem(SESSIONS_KEY)
    const arr = raw ? JSON.parse(raw) : []
    return Array.isArray(arr) ? arr : []
  } catch {
    return []
  }
}
const studySessions = ref<SavedSession[]>(loadSessions())
const sessionName = ref('')
function persistSessions() {
  try {
    localStorage.setItem(SESSIONS_KEY, JSON.stringify(studySessions.value))
  } catch {}
}
function saveCurrentSession() {
  const bcv = store.currentBCV
  const defaultName = `${store.bookName(bcv.b, true)} ${bcv.c}:${bcv.v}`
  const name = sessionName.value.trim() || defaultName
  const summary = `${store.area1Tabs.length} ${store.t('Bible')} · ${store.area2Tabs.length} ${store.t('Tools')} · ${defaultName}`
  const snap: SavedSession = {
    id: `${Date.now()}`,
    name,
    savedAt: Date.now(),
    summary,
    area1Tabs: JSON.parse(JSON.stringify(store.area1Tabs)),
    area2Tabs: JSON.parse(JSON.stringify(store.area2Tabs)),
    activeArea1Tab: store.activeArea1Tab,
    activeArea2Tab: store.activeArea2Tab,
    layout: Number(store.settings.layout) || 0,
    sync: store.syncScrollEnabled,
  }
  studySessions.value = [snap, ...studySessions.value.filter((s) => s.name !== name)].slice(0, 30)
  persistSessions()
  sessionName.value = ''
}
function restoreSession(sess: SavedSession) {
  if (!sess.area1Tabs?.length) return
  store.area1Tabs = JSON.parse(JSON.stringify(sess.area1Tabs))
  store.area2Tabs = JSON.parse(JSON.stringify(sess.area2Tabs || []))
  store.activeArea1Tab = sess.activeArea1Tab || store.area1Tabs[0]?.id || ''
  store.activeArea2Tab = sess.activeArea2Tab || store.area2Tabs[0]?.id || ''
  store.settings.layout = sess.layout
  store.syncScrollEnabled = sess.sync
  store.settings.sync = sess.sync
  store.settings.tabs_state = { area1: store.area1Tabs, area2: store.area2Tabs }
  store.saveSettings()
}
function deleteSession(id: string) {
  studySessions.value = studySessions.value.filter((s) => s.id !== id)
  persistSessions()
}

interface HighlightItem {
  key: string
  b: number
  c: number
  v: number
  color: string
  ref: string
  text: string
}

const SWATCH_MAP: Record<string, string> = {
  blue: '#42a5f5',
  green: '#4caf50',
  pink: '#ec407a',
  yellow: '#ffca28',
  gold: '#ffca28',
  hl1: '#42a5f5',
  hl2: '#4caf50',
  hl3: '#ec407a',
  hl4: '#ffca28',
}

function swatchColor(c: string) {
  return SWATCH_MAP[c] || c || '#ffca28'
}

function parseBCV(key: string): [number, number, number] | null {
  const m = key.match(/^(\d+)[._](\d+)[._](\d+)$/)
  if (!m) return null
  return [Number(m[1]), Number(m[2]), Number(m[3])]
}

const allHighlights = computed<HighlightItem[]>(() => {
  const raw = store.settings.verse_highlights || {}
  const list: HighlightItem[] = []
  for (const [key, color] of Object.entries(raw)) {
    const bcv = parseBCV(key)
    if (!bcv || !color) continue
    const [b, c, v] = bcv
    list.push({
      key,
      b,
      c,
      v,
      color: String(color),
      ref: `${store.bookName(b)} ${c}:${v}`,
      text: verseTextMap.value[key] || '',
    })
  }
  list.sort((a, b) => a.b - b.b || a.c - b.c || a.v - b.v)
  return list
})

const highlightColors = computed(() => {
  const set = new Set<string>()
  for (const h of allHighlights.value) set.add(h.color)
  return Array.from(set)
})

function countByColor(c: string) {
  return allHighlights.value.filter((h) => h.color === c).length
}

const filteredHighlights = computed(() => {
  const q = hlFilter.value.trim().toLowerCase()
  return allHighlights.value.filter((h) => {
    if (colorFilter.value && h.color !== colorFilter.value) return false
    if (!q) return true
    return h.ref.toLowerCase().includes(q) || h.text.toLowerCase().includes(q)
  })
})

async function hydrateVerseTexts(coords: { b: number; c: number; v: number }[]) {
  const bible = store.currentBible || store.settings.primary_bible || 'NET'
  const byChapter = new Map<string, { b: number; c: number; vs: number[] }>()
  for (const item of coords) {
    const k = `${item.b}.${item.c}.${item.v}`
    if (verseTextMap.value[k]) continue
    const ck = `${item.b}:${item.c}`
    if (!byChapter.has(ck)) byChapter.set(ck, { b: item.b, c: item.c, vs: [] })
    byChapter.get(ck)!.vs.push(item.v)
  }
  for (const ch of byChapter.values()) {
    try {
      const verses = (await callGo<{ verse?: number; v?: number; text?: string; content?: string }[]>(
        'GetBibleChapterVerses',
        bible,
        ch.b,
        ch.c,
      )) || []
      for (const row of verses) {
        const vn = Number(row.verse ?? row.v ?? 0)
        if (!vn || !ch.vs.includes(vn)) continue
        const raw = String(row.text ?? row.content ?? '')
        const plain = raw.replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
        verseTextMap.value[`${ch.b}.${ch.c}.${vn}`] = plain
      }
    } catch {}
  }
}

function removeHighlight(item: HighlightItem) {
  store.setVerseHighlight(item.b, item.c, item.v, '')
}

function openVerse(b: number, c: number, v: number) {
  store.openInArea1(store.currentBible || store.settings.primary_bible || 'NET', b, c, v)
}

function speak(text: string) {
  void speakText(text, store.settings.english_accent, store.settings.chinese_accent)
}

function extractTags(text: string): string[] {
  const matches = text.match(/#[A-Za-z0-9_\u4e00-\u9fff]+/g) || []
  return Array.from(new Set(matches)).slice(0, 8)
}

const discoveredTags = computed(() => {
  const set = new Set<string>()
  for (const h of noteHits.value) {
    for (const t of extractTags(h.snippet || h.content || '')) set.add(t)
  }
  return Array.from(set).slice(0, 16)
})

function formatNoteLabel(b: number, c: number, v: number): string {
  const book = store.bookName(b)
  if (v > 0) return `${book} ${c}:${v}`
  if (c > 0) return `${book} ${c} (${store.t('Chapter Note')})`
  return `${book} (${store.t('Book Note')})`
}

async function searchNotes() {
  loadingNotes.value = true
  try {
    const q = noteQuery.value.trim()
    if (q) {
      const hits = (await callGo<any[]>('SearchNotes', q)) || []
      noteHits.value = hits.map((h) => {
        const key = String(h.path || h.key || h.ref || '')
        const parsed = parseBCV(key.replace(/^v/, '').replace(/\.md$/, ''))
        const b = Number(h.b || parsed?.[0] || 0)
        const c = Number(h.c ?? parsed?.[1] ?? 0)
        const v = Number(h.v ?? parsed?.[2] ?? 0)
        const label = b > 0 ? formatNoteLabel(b, c, v) : (h.label || h.ref || key)
        return {
          key,
          label,
          snippet: h.snippet || h.preview || '',
          b,
          c,
          v,
        }
      })
    } else {
      const keys = (await callGo<string[]>('ListAllNotes')) || []
      const list: typeof noteHits.value = []
      for (const k of keys.slice(0, 60)) {
        const bcv = parseBCV(k.replace(/^v/, '').replace(/\.md$/, ''))
        if (bcv) {
          const [b, c, v] = bcv
          const content = (await callGo<string>('GetNote', b, c, v)) || ''
          list.push({
            key: k,
            label: formatNoteLabel(b, c, v),
            snippet: content.slice(0, 180),
            content,
            b,
            c,
            v,
          })
        } else {
          list.push({ key: k, label: k })
        }
      }
      noteHits.value = list
    }
  } finally {
    loadingNotes.value = false
  }
}

function pickTag(tag: string) {
  noteQuery.value = noteQuery.value.trim() === tag ? '' : tag
  void searchNotes()
}

function openNoteHit(hit: { key?: string; b?: number; c?: number; v?: number }) {
  if (hit.b) {
    const tool = hit.v ? 'VerseNote' : hit.c ? 'ChapterNote' : 'BookNote'
    const coord = { b: hit.b, c: hit.c || 0, v: hit.v || 0 }
    store.focusNotes(noteTabPayload(tool, coord, store.bookName(hit.b), store.t(toolLabel[tool])))
  } else {
    store.openInArea2('Notepad', { label: store.t('Notepad') }, true)
  }
}

const memoryCards = computed(() => {
  const seen = new Set<string>()
  const cards: { key: string; b: number; c: number; v: number; ref: string; text: string }[] = []
  for (const bm of store.settings.bookmarks || []) {
    if (!bm.b || !bm.c || !bm.v || bm.chapter) continue
    const k = `${bm.b}.${bm.c}.${bm.v}`
    if (seen.has(k)) continue
    seen.add(k)
    cards.push({ key: k, b: bm.b, c: bm.c, v: bm.v, ref: `${store.bookName(bm.b)} ${bm.c}:${bm.v}`, text: verseTextMap.value[k] || '' })
  }
  for (const hl of allHighlights.value) {
    if (seen.has(hl.key)) continue
    seen.add(hl.key)
    cards.push({ key: hl.key, b: hl.b, c: hl.c, v: hl.v, ref: hl.ref, text: hl.text })
  }
  return cards
})

const currentMemory = computed(() => {
  if (!memoryCards.value.length) return null
  const idx = memoryOrder.value.length === memoryCards.value.length ? memoryOrder.value[memoryIdx.value] : memoryIdx.value
  return memoryCards.value[idx] || memoryCards.value[0]
})

function resetRevealed() {
  revealedIdx.value = new Set()
}

function revealWord(i: number) {
  const next = new Set(revealedIdx.value)
  next.add(i)
  revealedIdx.value = next
}

function stepMemory(delta: number) {
  const n = memoryCards.value.length
  if (!n) return
  memoryIdx.value = (memoryIdx.value + delta + n) % n
  revealAll.value = false
  resetRevealed()
}

function shuffleMemory() {
  const arr = memoryCards.value.map((_, i) => i)
  for (let i = arr.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1))
    ;[arr[i], arr[j]] = [arr[j], arr[i]]
  }
  memoryOrder.value = arr
  memoryIdx.value = 0
  revealAll.value = false
  resetRevealed()
}

const memoryTokens = computed(() => {
  const text = currentMemory.value?.text || ''
  if (!text) return []
  const parts = text.split(/(\s+)/)
  const level = hideLevel.value
  let wordCounter = 0
  return parts.map((raw) => {
    const isWord = /\p{L}/u.test(raw)
    if (!isWord) return { raw, word: false, hidden: false, hint: '' }
    wordCounter++
    // Deterministic hash so hiding is stable as you reveal individual words
    const bucket = ((wordCounter * 37 + raw.length * 13) % 100)
    const hidden = level >= 100 || (level > 0 && bucket < level)
    const first = Array.from(raw)[0] || '_'
    const hint = level >= 80 ? `${first}___` : '____'
    return { raw, word: true, hidden, hint }
  })
})

function refreshCurrent() {
  if (section.value === 'notes') {
    void searchNotes()
  } else {
    void hydrateVerseTexts(memoryCards.value)
  }
}

watch(section, () => refreshCurrent())
watch(() => store.currentBible, () => {
  verseTextMap.value = {}
  void hydrateVerseTexts(memoryCards.value)
})

onMounted(() => {
  void hydrateVerseTexts(memoryCards.value)
  if (section.value === 'notes') void searchNotes()
})
</script>

<style scoped>
.bm-hl-dot {
  display: inline-block;
  width: 10px;
  height: 10px;
  border-radius: 50%;
}
.bm-memory-text {
  font-size: 1.15em;
  line-height: 1.9;
}
.bm-mem-blank {
  display: inline-block;
  padding: 0 6px;
  margin: 0 1px;
  border: 1px dashed rgba(184, 177, 88, 0.7);
  border-radius: 4px;
  background: rgba(184, 177, 88, 0.12);
  color: inherit;
  cursor: pointer;
  font-family: inherit;
  font-size: 0.92em;
}
.bm-mem-blank:hover {
  background: rgba(184, 177, 88, 0.25);
}
</style>
