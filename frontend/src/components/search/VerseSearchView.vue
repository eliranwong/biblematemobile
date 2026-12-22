<template>
  <div class="column full-height no-wrap">
    <div class="column bm-verse-toolbar bm-minimal-hide">
      <div class="row items-center no-wrap q-gutter-xs q-px-xs q-pt-xs">
      <q-input
        v-model="query"
        dense
        outlined
        :placeholder="store.t('Search for words or refs')"
        class="col bm-search-field"
        enterkeyhint="search"
        @keydown.enter.prevent="runSearch"
        @keyup.up="restoreLast"
        @focus="queryFocused = true"
        @blur="queryFocused = false; suggestOpen = false"
      >
        <template #append>
          <q-btn flat dense round size="sm" icon="history">
            <q-tooltip>{{ store.t('Search history') }}</q-tooltip>
            <q-menu>
              <q-list dense style="min-width: 220px; max-width: 320px">
                <q-item v-if="!searchHistory.length" dense>
                  <q-item-section class="text-caption text-grey">{{ store.t('No recent searches') }}</q-item-section>
                </q-item>
                <q-item
                  v-for="(item, hi) in searchHistory"
                  :key="hi + ':' + item"
                  clickable
                  v-close-popup
                  @click="pickHistory(item)"
                >
                  <q-item-section class="ellipsis">{{ item }}</q-item-section>
                </q-item>
                <template v-if="searchHistory.length">
                  <q-separator />
                  <q-item clickable v-close-popup @click="clearSearchHistory">
                    <q-item-section class="text-caption text-grey text-center">{{ store.t('Clear history') }}</q-item-section>
                  </q-item>
                </template>
              </q-list>
            </q-menu>
          </q-btn>
        </template>
        <q-menu v-model="suggestOpen" no-focus no-refocus fit anchor="bottom left" self="top left">
          <q-list dense style="min-width: 220px">
            <q-item v-for="name in bookSuggestions" :key="name" clickable @mousedown.prevent @click="pickBook(name)">
              <q-item-section>{{ name }}</q-item-section>
            </q-item>
          </q-list>
        </q-menu>
      </q-input>
      <q-select
        v-model="searchMode"
        :options="[
          { label: store.t('Literal'), value: 1 },
          { label: store.t('Regex'), value: 2 },
          { label: store.t('Smart'), value: 3 },
        ]"
        emit-value
        map-options
        dense
        outlined
        style="width: 100px"
      />
      <q-btn color="primary" dense icon="search" @click="runSearch" :loading="loading">
        <q-tooltip>{{ store.t('Search') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="download" size="sm">
        <q-tooltip>{{ store.t('Download') }}</q-tooltip>
        <q-menu>
          <q-list dense>
            <q-item-label header>{{ store.t('Displayed verses') }}</q-item-label>
            <q-item clickable v-close-popup @click="exportResults('txt', false)">
              <q-item-section>TXT</q-item-section>
            </q-item>
            <q-item clickable v-close-popup @click="exportResults('docx', false)">
              <q-item-section>DOCX</q-item-section>
            </q-item>
            <q-item clickable v-close-popup @click="exportResults('xlsx', false)">
              <q-item-section>XLSX</q-item-section>
            </q-item>
            <q-separator />
            <q-item-label header>{{ store.t('All matches') }}</q-item-label>
            <q-item clickable v-close-popup @click="exportResults('txt', true)">
              <q-item-section>TXT</q-item-section>
            </q-item>
            <q-item clickable v-close-popup @click="exportResults('docx', true)">
              <q-item-section>DOCX</q-item-section>
            </q-item>
            <q-item clickable v-close-popup @click="exportResults('xlsx', true)">
              <q-item-section>XLSX</q-item-section>
            </q-item>
          </q-list>
        </q-menu>
      </q-btn>
      </div>
      <div class="row items-center no-wrap q-gutter-xs q-px-xs q-pb-xs">
      <q-select
        v-model="selectedBibles"
        :options="filteredBibles"
        multiple
        use-chips
        emit-value
        map-options
        use-input
        input-debounce="0"
        dense
        outlined
        options-dense
        class="col bm-version-picks"
        @filter="filterBibles"
      >
        <template #selected-item="scope">
          <q-chip removable dense :tabindex="scope.tabindex" @remove="scope.removeAtIndex(scope.index)">{{ optionCode(scope.opt) }}</q-chip>
        </template>
      </q-select>
      <q-checkbox v-model="caseSensitive" dense :label="store.t('Case-sensitive')" />
      </div>
      <div class="row items-center no-wrap q-gutter-xs q-px-xs q-pb-xs">
      <q-btn-toggle
        v-model="scope"
        dense
        no-caps
        toggle-color="primary"
        :options="[
          { label: store.t('All'), value: 'all' },
          { label: store.t('OT'), value: 'ot' },
          { label: store.t('NT'), value: 'nt' },
        ]"
        @update:model-value="onScopePick"
      />
      <q-select
        v-model="pickedBooks"
        :options="bookChoices"
        multiple
        use-chips
        use-input
        emit-value
        map-options
        dense
        outlined
        clearable
        options-dense
        input-debounce="0"
        :label="store.t('Select Book')"
        class="col bm-one-line"
        @filter="filterBooks"
        @update:model-value="onBooksPicked"
      >
        <template #option="scope">
          <q-item v-bind="scope.itemProps">
            <q-item-section side>
              <q-icon :name="scope.selected ? 'check_box' : 'check_box_outline_blank'" />
            </q-item-section>
            <q-item-section>{{ bookListLabel(scope.opt.label, store.bookName(scope.opt.value, true)) }}</q-item-section>
          </q-item>
        </template>
      </q-select>
      </div>
    </div>

    <div v-if="searchMode === 3 && smartExpansions.length" class="row items-center q-px-sm q-pb-xs q-gutter-xs bm-smart-chips">
      <span class="text-caption text-grey-6">{{ store.t('Expanded') }}:</span>
      <template v-for="grp in smartExpansions" :key="grp.term">
        <span class="text-caption text-weight-medium">{{ grp.term }} →</span>
        <q-chip
          v-for="exp in grp.expansions"
          :key="grp.term + ':' + exp"
          dense
          removable
          outline
          size="sm"
          color="secondary"
          @remove="excludeSmartTerm(exp)"
        >
          {{ exp }}
        </q-chip>
      </template>
    </div>

    <div v-if="hasHits" class="row items-center q-px-sm q-py-xs q-gutter-xs">
      <q-btn
        v-if="chartBars.length"
        flat
        dense
        no-caps
        size="sm"
        icon="bar_chart"
        :color="showChart ? 'primary' : undefined"
        :label="store.t(showChart ? 'Hide' : 'Distribution')"
        @click="toggleDistribution"
      />
      <span class="text-caption text-secondary">{{ store.t('OT') }} {{ otCount }} · {{ store.t('NT') }} {{ ntCount }}<template v-if="dcCount"> · {{ store.t('Apocrypha') }} {{ dcCount }}</template> · {{ matchTotal }} {{ store.t('verses') }} · {{ hitTotal }} {{ store.t('hits') }}</span>
      <q-btn v-if="bookFilter" flat dense no-caps icon="filter_alt_off" :label="store.t('Reset Filter')" @click="clearChartFilter" />
      <q-btn v-if="showChart && chartBars.length" flat dense round icon="image" @click="exportChart">
        <q-tooltip>{{ store.t('Export image') }}</q-tooltip>
      </q-btn>
      <q-btn
        v-if="morphBars.length"
        flat
        dense
        no-caps
        size="sm"
        icon="analytics"
        :color="showMorphChart ? 'primary' : undefined"
        :label="`${store.t('Morphology Breakdown')} · ${morphTotal}`"
        @click="showMorphChart = !showMorphChart"
      />
      <q-btn v-if="showMorphChart && morphBars.length" flat dense round size="sm" icon="image" @click="exportMorphChart">
        <q-tooltip>{{ store.t('Export image') }}</q-tooltip>
      </q-btn>
      <q-toggle v-if="canDiff" v-model="diffMode" dense :label="store.t('Highlight Differences')" />
    </div>

    <div v-if="hasHits && showChart && chartBars.length" class="q-px-md q-pb-sm" style="max-height: 220px; overflow: auto">
      <div
        v-for="bar in chartBars"
        :key="bar.key"
        class="row items-center no-wrap q-mb-xs cursor-pointer"
        @click="clickBar(bar)"
      >
        <div class="text-caption bm-xref-label q-pr-sm">{{ bar.label }}</div>
        <div class="col bm-xref-track">
          <div class="bm-xref-fill" :style="{ width: bar.pct + '%' }" />
        </div>
        <div class="text-caption bm-xref-count q-pl-sm">{{ bar.count }}</div>
      </div>
    </div>

    <div v-if="showMorphChart && morphBars.length" class="q-px-md q-pb-sm" style="max-height: 220px; overflow: auto">
      <div
        v-for="bar in morphBars"
        :key="bar.morphology"
        class="row items-center no-wrap q-mb-xs cursor-pointer"
        @click="applyMorph(bar.morphology)"
      >
        <div class="text-caption ellipsis q-pr-sm" style="width: min(55%, 280px)" :title="bar.morphology">{{ bar.morphology }}</div>
        <div class="col bm-xref-track">
          <div class="bm-xref-fill" :style="{ width: bar.pct + '%', background: '#f97316' }" />
        </div>
        <div class="text-caption q-pl-sm" style="width: 48px">{{ bar.count }}</div>
      </div>
    </div>

    <q-input
      v-if="hasHits"
      v-model="filterText"
      dense
      outlined
      class="q-ma-xs"
      :placeholder="`${store.t('Type to filter')} ${visible.length} ${store.t('results')}...`"
      clearable
    />

    <q-scroll-area class="col q-pa-sm">
      <div class="q-gutter-sm">
        <q-card v-for="(r, idx) in paged" :key="idx" flat bordered>
          <q-card-section class="q-py-xs">
            <div class="row items-center">
            <q-chip dense clickable color="primary" text-color="white" icon="menu_book">
              {{ r.bible }} {{ r.ref }}
              <q-menu>
                <q-list dense style="min-width: 180px">
                  <q-item clickable v-close-popup @click="copyVerse(r)">
                    <q-item-section>{{ store.t('Copy') }}</q-item-section>
                  </q-item>
                  <q-item clickable v-close-popup @click="store.openInArea1(r.bible || store.currentBible, r.b, r.c, r.v)">
                    <q-item-section>{{ store.t('Open in Bible') }}</q-item-section>
                  </q-item>
                  <q-item clickable v-close-popup @click="openHere(r, false)">
                    <q-item-section>{{ store.t('Open here') }}</q-item-section>
                  </q-item>
                  <q-item clickable v-close-popup @click="store.openBibleInNextTab(r.bible || store.currentBible, r.b, r.c, r.v)">
                    <q-item-section>{{ store.t('Open in next tab') }}</q-item-section>
                  </q-item>
                  <q-item clickable v-close-popup @click="openHere(r, true)">
                    <q-item-section>{{ store.t('Open in new tab') }}</q-item-section>
                  </q-item>
                  <q-item clickable v-close-popup @click="askAbout(r)">
                    <q-item-section>{{ store.t('Quote in Agents') }}</q-item-section>
                  </q-item>
                  <q-item clickable v-close-popup @click="compareTranslations(r)">
                    <q-item-section>{{ store.t('Compare Translations') }}</q-item-section>
                  </q-item>
                </q-list>
              </q-menu>
            </q-chip>
            <q-space />
            <q-btn flat dense round size="sm" icon="close" @click="removeHit(r)">
              <q-tooltip>{{ store.t('Remove') }}</q-tooltip>
            </q-btn>
            </div>
            <div class="q-mt-xs bm-chapter" v-html="displayHtml(r)" />
          </q-card-section>
        </q-card>
        <div v-if="hasHits && !visible.length" class="text-grey text-center q-pa-lg">{{ store.t('No verses in this filter.') }}</div>
        <div v-if="moreCount" class="row justify-center q-pt-sm">
          <q-btn outline no-caps color="primary" :label="`${store.t('Load more')} (${moreCount} / ${visible.length - paged.length} ${store.t('remaining')})`" @click="showMore" />
        </div>
      </div>
    </q-scroll-area>

    <q-dialog v-model="compareOpen">
      <q-card style="min-width: 520px; max-width: 720px">
        <q-card-section class="text-h6">{{ compareTitle }}</q-card-section>
        <q-card-section class="q-gutter-sm scroll" style="max-height: 60vh">
          <div v-if="alignRows.length" class="bm-lxx-align q-mb-sm">
            <div class="text-caption text-weight-medium q-mb-xs">{{ store.t('Hebrew and Septuagint') }}</div>
            <div v-for="(row, i) in alignRows" :key="i" class="bm-lxx-align-row" :class="'is-' + row.kind">
              <span class="bm-lxx-side">
                <span v-if="row.hebrew">{{ row.hebrew }}</span>
                <span v-else class="bm-lxx-missing">—</span>
                <span v-if="row.hebrewGloss" class="bm-lxx-gloss">{{ row.hebrewGloss }}</span>
              </span>
              <span class="bm-lxx-arrow">→</span>
              <span class="bm-lxx-side">
                <template v-if="row.greek && row.greek.length">
                  <span v-for="(word, n) in row.greek" :key="n">
                    <span v-if="n"> · </span>{{ word }}
                    <span v-if="row.greekGloss && row.greekGloss[n]" class="bm-lxx-gloss">{{ row.greekGloss[n] }}</span>
                  </span>
                </template>
                <span v-else class="bm-lxx-missing">—</span>
              </span>
            </div>
          </div>
          <div v-if="!compareRows.length" class="text-grey">{{ store.t('No verses found.') }}</div>
          <div v-for="(row, idx) in compareRows" :key="row.bible" class="q-pa-sm rounded-borders" style="border: 1px solid rgba(128,128,128,0.35)">
            <q-badge :color="idx === 0 ? 'primary' : 'secondary'">{{ row.bible }}</q-badge>
            <span v-if="row.chapter && row.verse && (row.chapter !== compareChapter || row.verse !== compareVerse)" class="text-caption q-ml-xs">{{ row.chapter }}:{{ row.verse }}</span>
            <div class="q-mt-xs bm-chapter" v-html="compareHtml(row, idx)" />
          </div>
        </q-card-section>
        <q-card-actions align="right">
          <q-btn flat :label="store.t('Close')" v-close-popup />
        </q-card-actions>
      </q-card>
    </q-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'
import { bookListLabel, bookMatches, isSeptuagintReader, labeledBibleOptions, optionCode, originalBibleOrder, readerTitle, renameBible, searchableBible, verseComparisonBibles } from '../../utils/bibleOptions'
import { downloadBarChart } from '../../utils/chartImage'
import { wordDiff } from '../../utils/wordDiff'
import { isLXXAlternate, isLXXBible, type LXXAlignRow } from '../../composables/lxxHighlight'
import { foldApostrophes } from '../../utils/textFold'
import { bookNameSuggestions } from '../../utils/bookSuggest'

interface VerseHit {
  ref: string
  content: string
  bible: string
  b: number
  c: number
  v: number
  hits?: string[]
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()
const showChart = ref($q.screen.width >= 768)
const showMorphChart = ref($q.screen.width >= 768)
function toggleDistribution() {
  showChart.value = !showChart.value
  if (!showChart.value) showMorphChart.value = false
}

const query = ref(props.tab.query || '')
const queryFocused = ref(false)
const suggestOpen = ref(false)
const bookSuggestions = computed(() => bookNameSuggestions(store.booksData.abbrev, store.settings.ui_language, query.value))
watch(bookSuggestions, (rows) => { suggestOpen.value = queryFocused.value && rows.length > 0 })
function pickBook(name: string) {
  query.value = name
  suggestOpen.value = false
}
const bibleOptions = computed(() => store.resources.bibles || [])
const filteredBibles = ref<{ label: string; value: string }[]>([])
function filterBibles(val: string, update: (fn: () => void) => void) {
  update(() => {
    filteredBibles.value = labeledBibleOptions(bibleOptions.value, store.resources.bible_names, val)
  })
}
watch(bibleOptions, (codes) => {
  filteredBibles.value = labeledBibleOptions(codes, store.resources.bible_names)
}, { immediate: true })
function preferredSearchBible() {
  const requested = renameBible(props.tab.bible || '')
  if (originalBibleOrder.includes(requested) || isSeptuagintReader(requested)) return requested
  const installed = (store.resources.bibles || []).filter((name) => !originalBibleOrder.includes(name))
  const fallback = store.windowBible()
  const seed = requested && requested !== 'BHS5' && requested !== 'OGNT' ? requested : fallback
  return searchableBible(seed, installed, fallback)
}
const selectedBibles = ref<string[]>([preferredSearchBible()])
const savedMode = Number(store.settings.search_mode)
const searchMode = ref(savedMode === 2 || savedMode === 3 ? savedMode : 1)
const caseSensitive = ref(!!store.settings.search_case_sensitivity)
const SEARCH_SCOPE_KEY = 'bm_verse_search_scope'
interface SavedSearchScope {
  scope: 'all' | 'ot' | 'nt'
  books: number[]
}
function loadSavedScope(): SavedSearchScope {
  try {
    const raw = localStorage.getItem(SEARCH_SCOPE_KEY)
    if (raw) {
      const parsed = JSON.parse(raw)
      const s = parsed?.scope === 'ot' || parsed?.scope === 'nt' ? parsed.scope : 'all'
      const books = Array.isArray(parsed?.books)
        ? [...new Set(parsed.books.map((n: unknown) => Number(n)).filter((n: number) => Number.isInteger(n) && n > 0))] as number[]
        : []
      return { scope: s, books }
    }
  } catch {}
  return { scope: 'all', books: [] }
}
function saveSearchScope() {
  try {
    const payload: SavedSearchScope = {
      scope: scope.value,
      books: pinnedBooks.value ? [...pinnedBooks.value] : [],
    }
    localStorage.setItem(SEARCH_SCOPE_KEY, JSON.stringify(payload))
  } catch {}
}

const initialScope = loadSavedScope()
const scope = ref<'all' | 'ot' | 'nt'>(initialScope.scope)
const pinnedBooks = ref<number[] | null>(initialScope.books.length ? initialScope.books : null)
const pickedBooks = ref<number[]>([...initialScope.books])
const bookChoices = ref<{ label: string; value: number }[]>([])
const SEARCH_HISTORY_KEY = 'bm_verse_search_history'
function loadSearchHistory(): string[] {
  try {
    const raw = localStorage.getItem(SEARCH_HISTORY_KEY)
    const arr = raw ? JSON.parse(raw) : []
    if (Array.isArray(arr)) return arr.map((s) => String(s || '').trim()).filter(Boolean).slice(0, 20)
  } catch {}
  return []
}
const searchHistory = ref<string[]>(loadSearchHistory())
function pushSearchHistory(q: string) {
  const clean = q.trim()
  if (!clean) return
  const next = [clean, ...searchHistory.value.filter((x) => x !== clean)].slice(0, 20)
  searchHistory.value = next
  try {
    localStorage.setItem(SEARCH_HISTORY_KEY, JSON.stringify(next))
  } catch {}
}
function pickHistory(item: string) {
  query.value = item
  void runSearch()
}
function clearSearchHistory() {
  searchHistory.value = []
  try {
    localStorage.removeItem(SEARCH_HISTORY_KEY)
  } catch {}
}
const lastQuery = ref(searchHistory.value[0] || '')
let ignoreScopeEvent = 0
const loading = ref(false)
const results = ref<VerseHit[]>([])
const focused = ref<VerseHit[] | null>(null)
const bookCounts = ref<Record<number, number>>({})
const hitCounts = ref<Record<number, number>>({})
const hitChapterCounts = ref<Record<string, number>>({})
const chapterCounts = ref<Record<string, number>>({})
const limitReached = ref(false)
const bookFilter = ref<number | null>(null)
const chapterFilter = ref<number | null>(null)
const filterText = ref('')
const diffMode = ref(false)

const shown = computed(() => focused.value ?? results.value)
const canDiff = computed(() => {
  const seen = new Map<string, string>()
  for (const row of results.value) {
    const key = `${row.b}.${row.c}.${row.v}`
    const prev = seen.get(key)
    if (prev && prev !== row.bible) return true
    if (!prev) seen.set(key, row.bible)
  }
  return false
})
const baseByVerse = computed(() => {
  const map = new Map<string, VerseHit>()
  for (const row of results.value) {
    const key = `${row.b}.${row.c}.${row.v}`
    if (!map.has(key)) map.set(key, row)
  }
  return map
})
const hasHits = computed(() => results.value.length > 0 || Object.keys(bookCounts.value).length > 0)

const otCount = computed(() => sumBooks((b) => b >= 1 && b <= 39))
const ntCount = computed(() => sumBooks((b) => b >= 40 && b <= 66))
const dcCount = computed(() => sumBooks((b) => b > 66))
const matchTotal = computed(() => otCount.value + ntCount.value + dcCount.value)

function matchesFilter(row: VerseHit, needle: string) {
  const raw = foldApostrophes(`${row.ref} ${row.content.replace(/<[^>]+>/g, '')}`)
  const hay = caseSensitive.value ? raw : raw.toLowerCase()
  const term = caseSensitive.value ? foldApostrophes(needle) : foldApostrophes(needle).toLowerCase()
  if (searchMode.value === 2) {
    try {
      return new RegExp(term).test(hay)
    } catch {
      return hay.includes(term)
    }
  }
  return hay.includes(term)
}

const visible = computed(() => {
  const needle = (filterText.value || '').trim()
  return shown.value.filter((r) => {
    if (bookFilter.value != null && r.b !== bookFilter.value) return false
    if (chapterFilter.value != null && r.c !== chapterFilter.value) return false
    if (!needle) return true
    return matchesFilter(r, needle)
  })
})

const pageSize = 100
const shownCount = ref(pageSize)
const paged = computed(() => visible.value.slice(0, shownCount.value))
const moreCount = computed(() => Math.min(pageSize, Math.max(0, visible.value.length - shownCount.value)))

watch([results, focused, bookFilter, chapterFilter, filterText], () => {
  shownCount.value = pageSize
})

function showMore() {
  shownCount.value += pageSize
}

function withPct<T extends { count: number }>(pairs: T[]) {
  const max = Math.max(1, ...pairs.map((p) => p.count))
  return pairs.map((p) => ({ ...p, pct: Math.round((p.count / max) * 100) }))
}

const chartBars = computed(() => {
  if (filterText.value.trim()) {
    const rows = visible.value
    const books = new Set(rows.map((row) => row.b))
    if ((books.size <= 1 || chapterFilter.value != null) && rows.length) {
      const book = bookFilter.value ?? rows[0].b
      const counts = new Map<number, number>()
      for (const row of rows) {
        if (row.b !== book) continue
        if (chapterFilter.value != null && row.c !== chapterFilter.value) continue
        counts.set(row.c, (counts.get(row.c) || 0) + 1)
      }
      return withPct([...counts.entries()].sort((a, b) => a[0] - b[0]).map(([chapter, count]) => ({
        key: `c${chapter}`,
        label: `${store.bookName(book)} ${chapter}`,
        count,
        book,
        chapter,
      })))
    }
    const counts = new Map<number, number>()
    for (const row of rows) counts.set(row.b, (counts.get(row.b) || 0) + 1)
    return withPct([...counts.entries()].sort((a, b) => a[0] - b[0]).map(([book, count]) => ({
      key: `b${book}`,
      label: store.bookName(book),
      count,
      book,
      chapter: undefined as number | undefined,
    })))
  }
  const books = activeBooks()
  const book = bookFilter.value ?? (books.length === 1 ? books[0] : null)
  if (book != null) {
    const prefix = `${book}:`
    const chapters: { chapter: number; count: number }[] = []
    for (const [key, count] of Object.entries(chapterCounts.value)) {
      if (!key.startsWith(prefix) || count <= 0) continue
      const chapter = Number(key.slice(prefix.length))
      if (!Number.isFinite(chapter) || key !== `${book}:${chapter}`) continue
      if (chapterFilter.value != null && chapter !== chapterFilter.value) continue
      chapters.push({ chapter, count })
    }
    chapters.sort((a, b) => a.chapter - b.chapter)
    return withPct(chapters.map((c) => ({
      key: `c${c.chapter}`,
      label: `${store.bookName(book)} ${c.chapter}`,
      count: c.count,
      book,
      chapter: c.chapter,
    })))
  }
  return withPct(books.sort((a, b) => a - b).map((b) => ({
    key: `b${b}`,
    label: store.bookName(b),
    count: bookCounts.value[b] || 0,
    book: b,
    chapter: undefined as number | undefined,
  })))
})

function plain(html: string) {
  return (html || '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
}

function shortQuery(q: string) {
  const chars = [...q]
  if (chars.length === 0) return true
  if (chars.length >= 2) return false
  return chars[0].charCodeAt(0) <= 127
}

function highlightQuery(html: string, q: string) {
  const needle = q.trim()
  if (shortQuery(needle) || needle.includes(':::')) return html
  if (searchMode.value !== 2 && needle.includes(':')) return html

  if (searchMode.value === 3 && (smartExactTerms.value.length || smartExpandedTerms.value.length)) {
    let out = html
    if (smartExactTerms.value.length) {
      out = highlightTermList(out, smartExactTerms.value, 'bm-hit')
    }
    if (smartExpandedTerms.value.length) {
      out = highlightTermList(out, smartExpandedTerms.value, 'bm-hit bm-hit-soft')
    }
    return out
  }

  let re: RegExp
  try {
    if (searchMode.value === 2) {
      re = new RegExp(needle, caseSensitive.value ? 'g' : 'gi')
      if (re.test('')) return html
    } else {
      const esc = needle.replace(/[.*+?^${}()|[\]\\]/g, '\\$&').replace(/['’‘ʼ`]/g, "['’‘ʼ`]")
      re = new RegExp(esc, caseSensitive.value ? 'g' : 'gi')
    }
  } catch {
    return html
  }
  return applyRegexHighlight(html, re, 'bm-hit')
}

function highlightTermList(html: string, terms: string[], cls: string) {
  const parts = terms
    .filter((t) => t && t.length >= 2)
    .sort((a, b) => b.length - a.length)
    .map((t) => {
      const esc = t.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
      return /^[a-z0-9]+$/i.test(t) ? `\\b${esc}\\b` : esc
    })
  if (!parts.length) return html
  try {
    return applyRegexHighlight(html, new RegExp(parts.join('|'), 'gi'), cls)
  } catch {
    return html
  }
}

function applyRegexHighlight(html: string, re: RegExp, cls: string) {
  const host = document.createElement('div')
  host.innerHTML = html
  const nodes: Text[] = []
  const walker = document.createTreeWalker(host, NodeFilter.SHOW_TEXT)
  let current: Node | null
  while ((current = walker.nextNode())) {
    if ((current as Text).parentElement?.closest('mark')) continue
    nodes.push(current as Text)
  }
  if (!nodes.length) return html
  const full = nodes.map((node) => node.data).join('')
  const ranges: { start: number; end: number }[] = []
  re.lastIndex = 0
  let found: RegExpExecArray | null
  while ((found = re.exec(full))) {
    if (!found[0]) {
      re.lastIndex += 1
      continue
    }
    const start = found.index
    const end = start + found[0].length
    const prev = ranges[ranges.length - 1]
    if (prev && start <= prev.end) prev.end = Math.max(prev.end, end)
    else ranges.push({ start, end })
  }
  if (!ranges.length) return html
  for (let i = ranges.length - 1; i >= 0; i--) wrapTextRange(nodes, ranges[i].start, ranges[i].end, cls)
  return host.innerHTML
}

function wrapTextRange(nodes: Text[], start: number, end: number, cls = 'bm-hit') {
  let offset = 0
  for (const node of nodes) {
    const len = node.data.length
    const nodeStart = offset
    offset += len
    const parent = node.parentNode
    if (end <= nodeStart || start >= offset || !parent) continue
    const localStart = Math.max(0, start - nodeStart)
    const localEnd = Math.min(len, end - nodeStart)
    let target = node
    if (localStart > 0) target = target.splitText(localStart)
    const cut = localEnd - localStart
    if (cut < target.data.length) target.splitText(cut)
    const mark = document.createElement('mark')
    mark.className = cls
    parent.insertBefore(mark, target)
    mark.appendChild(target)
  }
}

function highlightTaggedWords(html: string, ids: string[] | undefined) {
  if (!ids?.length) return html
  const host = document.createElement('div')
  host.innerHTML = html
  const want = new Set(ids)
  host.querySelectorAll<HTMLElement>('[id]').forEach((el) => {
    if (!want.has(el.id) || el.closest('mark.bm-hit')) return
    const mark = document.createElement('mark')
    mark.className = 'bm-hit'
    el.parentNode?.insertBefore(mark, el)
    mark.appendChild(el)
  })
  return host.innerHTML
}

function displayHtml(row: VerseHit) {
  if (diffMode.value) {
    const base = baseByVerse.value.get(`${row.b}.${row.c}.${row.v}`)
    if (base && base.bible !== row.bible) return wordDiff(base.content, row.content, (word) => `<mark class="bm-diff">${word}</mark>`)
  }
  return highlightTaggedWords(highlightQuery(row.content, query.value), row.hits)
}

function versePlain(row: VerseHit) {
  return `[${row.bible} ${row.ref}] ${plain(row.content)}`
}

async function copyVerse(row: VerseHit) {
  const text = versePlain(row)
  try {
    await navigator.clipboard.writeText(text)
    $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
  } catch {
    $q.notify({ message: text, timeout: 4000 })
  }
}

function askAbout(row: VerseHit) {
  store.focusAgents({
    quotes: [{ label: `${row.bible} ${row.ref}`, text: versePlain(row) }],
  })
}

function activeBooks() {
  return Object.entries(bookCounts.value).filter(([, count]) => count > 0).map(([b]) => Number(b))
}

function occurrenceCount(html: string, q: string) {
  const needle = q.trim()
  if (!needle || shortQuery(needle) || needle.includes(':::')) return 0
  if (searchMode.value !== 2 && needle.includes(':')) return 0
  let re: RegExp
  try {
    if (searchMode.value === 2) {
      re = new RegExp(needle, caseSensitive.value ? 'g' : 'gi')
      if (re.test('')) return 0
    } else {
      const esc = needle.replace(/[.*+?^${}()|[\]\\]/g, '\\$&').replace(/['’‘ʼ`]/g, "['’‘ʼ`]")
      re = new RegExp(esc, caseSensitive.value ? 'g' : 'gi')
    }
  } catch {
    return 0
  }
  const text = plain(html)
  let n = 0
  re.lastIndex = 0
  let found: RegExpExecArray | null
  while ((found = re.exec(text))) {
    n++
    if (!found[0]) re.lastIndex += 1
  }
  return n
}

function sumHits(pred: (book: number) => boolean) {
  if (filterText.value.trim()) return visible.value.reduce((n, row) => (pred(row.b) ? n + occurrenceCount(row.content, query.value) : n), 0)
  const books = Object.entries(hitCounts.value).filter(([, count]) => count > 0).map(([b]) => Number(b))
  const book = bookFilter.value ?? (chapterFilter.value != null && books.length === 1 ? books[0] : null)
  if (book != null && chapterFilter.value != null) {
    return pred(book) ? Number(hitChapterCounts.value[`${book}:${chapterFilter.value}`] || 0) : 0
  }
  if (bookFilter.value != null) return pred(bookFilter.value) ? (hitCounts.value[bookFilter.value] || 0) : 0
  return books.reduce((n, b) => (pred(b) ? n + (hitCounts.value[b] || 0) : n), 0)
}

function sumBooks(pred: (book: number) => boolean) {
  if (filterText.value.trim()) return visible.value.reduce((n, row) => (pred(row.b) ? n + 1 : n), 0)
  const books = activeBooks()
  const book = bookFilter.value ?? (chapterFilter.value != null && books.length === 1 ? books[0] : null)
  if (book != null && chapterFilter.value != null) {
    return pred(book) ? Number(chapterCounts.value[`${book}:${chapterFilter.value}`] || 0) : 0
  }
  if (bookFilter.value != null) return pred(bookFilter.value) ? (bookCounts.value[bookFilter.value] || 0) : 0
  return books.reduce((n, b) => (pred(b) ? n + (bookCounts.value[b] || 0) : n), 0)
}

const searchableBooks = ref<number[]>(Array.from({ length: 66 }, (_, i) => i + 1))

async function loadSearchBooks() {
  const lists = await Promise.all(selectedBibles.value.map((bible) => callGo<number[]>('GetBibleBookList', bible)))
  const ids = new Set<number>()
  for (const list of lists) {
    for (const id of list || []) if (id > 0) ids.add(id)
  }
  searchableBooks.value = ids.size ? [...ids].sort((a, b) => a - b) : Array.from({ length: 66 }, (_, i) => i + 1)
  bookChoices.value = allBookChoices()
}

function allBookChoices() {
  return searchableBooks.value.map((id) => ({ label: store.bookName(id) || `Book ${id}`, value: id }))
}
bookChoices.value = allBookChoices()

function filterBooks(val: string, update: (fn: () => void) => void) {
  update(() => {
    const all = allBookChoices()
    bookChoices.value = all.filter((opt) => bookMatches(store.booksData.abbrev, opt.value, val))
  })
}

function onBooksPicked(val: number[] | null) {
  const ids = (val || []).filter((id) => id > 0)
  pickedBooks.value = ids
  pinnedBooks.value = ids.length ? ids : null
  saveSearchScope()
  if (query.value.trim()) void runSearch()
}

function restoreLast() {
  if (!query.value.trim() && lastQuery.value) query.value = lastQuery.value
}

function scopeBooks() {
  if (pinnedBooks.value?.length) return pinnedBooks.value
  if (scope.value === 'ot') return Array.from({ length: 39 }, (_, i) => i + 1)
  if (scope.value === 'nt') return Array.from({ length: 27 }, (_, i) => i + 40)
  return [] as number[]
}

function bookIdsByName() {
  const map = new Map<string, number>()
  const abbrev = store.booksData.abbrev || {}
  const tables = [abbrev.eng, abbrev.tc, abbrev.sc, abbrev[store.settings.ui_language || 'eng']]
  for (const table of tables) {
    if (!table) continue
    for (const [id, pair] of Object.entries(table)) {
      const book = Number(id)
      if (!book) continue
      for (const name of pair || []) {
        if (name) map.set(String(name).toLowerCase(), book)
      }
    }
  }
  return map
}

function installedBible(token: string) {
  const raw = token.trim()
  const legacy: Record<string, string> = {
    orb: 'AHGB', ohgb: 'AHGB', oib: 'AHGB-Int', ohgbi: 'AHGB-Int',
    opb: 'AHGB-Par', odb: 'AHGB-Dis', olb: 'AHGB-Lin', bhs5: 'AHGB', ognt: 'AHGB',
  }
  const named = legacy[raw.toLowerCase()] || renameBible(raw)
  return bibleOptions.value.find((code) => code.toLowerCase() === named.toLowerCase()) || ''
}

function applyIncomingQuery(raw: string) {
  ignoreScopeEvent++
  const idx = raw.indexOf(':::')
  if (idx <= 0) {
    query.value = raw
    queueMicrotask(() => { ignoreScopeEvent = Math.max(0, ignoreScopeEvent - 1) })
    return
  }
  const head = raw.slice(0, idx).split(',').map((s) => s.trim()).filter(Boolean)
  const names = bookIdsByName()
  const bibles: string[] = []
  const books: number[] = []
  let ot = false
  let nt = false
  let all = false
  let known = head.length > 0
  for (const token of head) {
    const key = token.toLowerCase()
    const bible = installedBible(token)
    if (key === 'ot') ot = true
    else if (key === 'nt') nt = true
    else if (key === 'all') all = true
    else if (bible) bibles.push(bible)
    else if (names.has(key)) books.push(names.get(key) as number)
    else known = false
  }
  if (!known) {
    query.value = raw
    queueMicrotask(() => { ignoreScopeEvent = Math.max(0, ignoreScopeEvent - 1) })
    return
  }
  if (bibles.length) selectedBibles.value = [...new Set(bibles)]
  query.value = raw.slice(idx + 3).trim()
  const uniqueBooks = [...new Set(books)]
  const hasExplicitScope = uniqueBooks.length > 0 || ot || nt || all
  if (hasExplicitScope) {
    pinnedBooks.value = null
    pickedBooks.value = []
    scope.value = 'all'
    if (uniqueBooks.length && !ot && !nt && !all) {
      pinnedBooks.value = uniqueBooks
      pickedBooks.value = uniqueBooks
    } else if (ot && !nt) scope.value = 'ot'
    else if (nt && !ot) scope.value = 'nt'
    else if (!all && uniqueBooks.length) {
      pinnedBooks.value = uniqueBooks
      pickedBooks.value = uniqueBooks
    }
    saveSearchScope()
  }
  queueMicrotask(() => { ignoreScopeEvent = Math.max(0, ignoreScopeEvent - 1) })
}

function onScopePick() {
  if (ignoreScopeEvent > 0) return
  pinnedBooks.value = null
  pickedBooks.value = []
  saveSearchScope()
  runSearch()
}

function asCountMap(raw: Record<string, number> | undefined) {
  const out: Record<number, number> = {}
  for (const [k, v] of Object.entries(raw || {})) out[Number(k)] = Number(v) || 0
  return out
}

function ensureSeptuagintBible() {
  if (!/^L\d+\|/i.test(query.value.trim())) return
  if (selectedBibles.value.some((name) => isLXXBible(name))) return
  const installed = store.resources.bibles || []
  const open = store.activeTab1?.bible || ''
  const pick = isLXXBible(open) && installed.includes(open)
    ? open
    : installed.includes('ARLXX')
      ? 'ARLXX'
      : installed.includes('LXX')
        ? 'LXX'
        : installed.find((name) => isLXXBible(name)) || ''
  if (pick) selectedBibles.value = [pick]
}

const smartExpansions = ref<{ term: string; expansions: string[] }[]>([])
const smartExactTerms = ref<string[]>([])
const smartExpandedTerms = ref<string[]>([])

function excludeSmartTerm(term: string) {
  const token = `-${term}`
  if (!query.value.split(/\s+/).includes(token)) {
    query.value = `${query.value.trim()} ${token}`.trim()
  }
  void runSearch()
}

async function runSearch() {
  const raw = query.value.trim()
  if (!raw) return
  if (raw.includes(':::')) applyIncomingQuery(raw)
  ensureSeptuagintBible()
  const q = query.value.trim()
  if (!q) return
  lastQuery.value = q
  pushSearchHistory(q)
  loading.value = true
  bookFilter.value = null
  chapterFilter.value = null
  focused.value = null
  try {
    const res = await callGo<any>('SearchBible', q, selectedBibles.value, scopeBooks(), searchMode.value, caseSensitive.value)
    results.value = res?.results || []
    smartExpansions.value = res?.smart_expansions || []
    smartExactTerms.value = res?.smart_exact_terms || []
    smartExpandedTerms.value = res?.smart_expanded_terms || []
    bookCounts.value = asCountMap(res?.book_counts)
    chapterCounts.value = res?.chapter_counts || {}
    hitCounts.value = asCountMap(res?.hit_counts)
    hitChapterCounts.value = res?.hit_chapter_counts || {}
    limitReached.value = !!res?.limit_reached
    if (limitReached.value && matchTotal.value > results.value.length) {
      $q.notify({
        message: `${store.t('Showing first')} ${results.value.length} ${store.t('of')} ${matchTotal.value} ${store.t('matches — click any book in Distribution Analysis to load that book')}`,
        type: 'warning',
        timeout: 4500,
      })
    }
    if (searchMode.value === 3 && !results.value.length) {
      $q.notify({ message: store.t('No matching verses found.'), type: 'warning' })
    }
    await loadMorphology()
  } finally {
    loading.value = false
  }
}

interface MorphBar { morphology: string; count: number; pct: number }
const morphBars = ref<MorphBar[]>([])
const morphTotal = computed(() => morphBars.value.reduce((n, bar) => n + bar.count, 0))
const hitTotal = computed(() => {
  if (filterText.value.trim()) return sumHits(() => true)
  if (morphBars.value.length) return morphTotal.value
  return sumHits(() => true)
})

async function loadMorphology() {
  if (!/^[EGHL]\d+\|/i.test(query.value.trim())) {
    morphBars.value = []
    return
  }
  const books = bookFilter.value ? [bookFilter.value] : scopeBooks()
  const edition = selectedBibles.value.find((name) => isLXXBible(name)) || selectedBibles.value[0] || ''
  const rows = (await callGo<{ morphology: string; count: number }[]>('GetMorphologyBreakdown', query.value, books, chapterFilter.value || 0, edition)) || []
  const max = rows[0]?.count || 1
  morphBars.value = rows.map((row) => ({ ...row, pct: Math.round((100 * row.count) / max) }))
}

function applyMorph(morphology: string) {
  const match = query.value.trim().match(/^([EGHL]\d+)\|/i)
  if (!match) return
  query.value = `${match[1]}|${morphology},%`
  runSearch()
}

async function exportChart() {
  const saved = await downloadBarChart({
    title: `${query.value.trim()} (${matchTotal.value})`,
    bars: chartBars.value.map((bar) => ({ label: bar.label, count: bar.count })),
    filename: 'verse_distribution',
    dark: !!store.settings.dark_mode,
  })
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

function exportMorphChart() {
  downloadBarChart({
    title: `${store.t('Morphology Breakdown')} (${morphTotal.value})`,
    bars: morphBars.value.map((bar) => ({ label: bar.morphology, count: bar.count })),
    filename: 'morphology_breakdown',
    color: '#f97316',
    dark: !!store.settings.dark_mode,
  })
}

function clearChartFilter() {
  bookFilter.value = null
  chapterFilter.value = null
  focused.value = null
  void loadMorphology()
}

async function ensureBookLoaded(book: number) {
  const loaded = (focused.value ?? results.value).filter((row) => row.b === book).length
  const expected = bookCounts.value[book] || 0
  if (loaded >= expected) return
  loading.value = true
  try {
    const res = await callGo<any>('SearchBible', query.value, selectedBibles.value, [book], searchMode.value, caseSensitive.value)
    focused.value = res?.results || []
  } finally {
    loading.value = false
  }
}

async function clickBar(bar: { book?: number | null; chapter?: number }) {
  if (bar.chapter != null) {
    if (chapterFilter.value === bar.chapter && (bookFilter.value == null || bookFilter.value === bar.book)) {
      clearChartFilter()
      return
    }
    if (bar.book != null) {
      bookFilter.value = bar.book
      await ensureBookLoaded(bar.book)
    }
    chapterFilter.value = bar.chapter
    void loadMorphology()
    return
  }
  if (bar.book == null) return
  if (bookFilter.value === bar.book && chapterFilter.value == null) {
    clearChartFilter()
    return
  }
  bookFilter.value = bar.book
  chapterFilter.value = null
  await ensureBookLoaded(bar.book)
  void loadMorphology()
}

const compareOpen = ref(false)
const compareTitle = ref('')
const compareChapter = ref(0)
const compareVerse = ref(0)
const compareRows = ref<{ bible: string; text: string; html: string; chapter?: number; verse?: number }[]>([])
const alignRows = ref<LXXAlignRow[]>([])

function comparisonBibles(active: string) {
  const installed = new Set(store.resources.bibles || [])
  const custom = ((store.settings.verse_comparison_bibles || []) as string[]).filter((name) => installed.has(name))
  const preferred = store.settings.verse_comparison_mode === 'custom' && custom.length
    ? custom
    : [store.settings.primary_bible || 'NET', 'AHGB-Int', active]
  const out: string[] = []
  for (const name of [active, ...preferred, store.settings.secondary_bible || 'KJV', ...selectedBibles.value]) {
    if (name && installed.has(name) && !out.includes(name)) out.push(name)
  }
  return out.slice(0, 6)
}

function compareHtml(row: { html: string }, idx: number) {
  if (idx === 0) return row.html
  return wordDiff(compareRows.value[0]?.html || '', row.html, (word) => `<mark class="bm-diff">${word}</mark>`)
}

async function compareTranslations(r: VerseHit) {
  compareTitle.value = `${r.ref} — ${store.t('Compare Translations')}`
  compareChapter.value = r.c
  compareVerse.value = r.v
  const [rows, align] = await Promise.all([
    callGo<{ bible: string; text: string; html: string; chapter?: number; verse?: number }[]>('CompareVerse', comparisonBibles(r.bible), r.b, r.c, r.v),
    r.b >= 1 && r.b <= 39
      ? callGo<LXXAlignRow[]>('GetLXXVerseAlign', r.b, r.c, r.v, isLXXBible(r.bible), isLXXAlternate(r.bible))
      : Promise.resolve([]),
  ])
  compareRows.value = rows || []
  alignRows.value = align || []
  compareOpen.value = true
}

function removeHit(r: VerseHit) {
  const same = (x: VerseHit) => x.bible === r.bible && x.b === r.b && x.c === r.c && x.v === r.v
  results.value = results.value.filter((x) => !same(x))
  if (focused.value) focused.value = focused.value.filter((x) => !same(x))
  const books = { ...bookCounts.value }
  books[r.b] = Math.max(0, (books[r.b] || 0) - 1)
  if (!books[r.b]) delete books[r.b]
  bookCounts.value = books
  const key = `${r.b}:${r.c}`
  const chapters = { ...chapterCounts.value }
  chapters[key] = Math.max(0, (chapters[key] || 0) - 1)
  if (!chapters[key]) delete chapters[key]
  chapterCounts.value = chapters
  const dropped = occurrenceCount(r.content, query.value)
  const hits = { ...hitCounts.value }
  hits[r.b] = Math.max(0, (hits[r.b] || 0) - dropped)
  if (!hits[r.b]) delete hits[r.b]
  hitCounts.value = hits
  const hitChapters = { ...hitChapterCounts.value }
  hitChapters[key] = Math.max(0, (hitChapters[key] || 0) - dropped)
  if (!hitChapters[key]) delete hitChapters[key]
  hitChapterCounts.value = hitChapters
  $q.notify({ message: `${store.t('Removed')}: ${r.ref}`, type: 'warning', timeout: 1200 })
}

function openHere(r: VerseHit, newTab: boolean) {
  store.openInArea2(readerTitle(r.bible || store.currentBible), {
    bible: r.bible || store.currentBible,
    b: r.b,
    c: r.c,
    v: r.v,
    label: `${r.bible || store.currentBible} ${store.bookName(r.b)} ${r.c}`,
  }, newTab || props.tab.id.includes('__'))
}

function verseExportText(list: VerseHit[] = visible.value) {
  const multi = new Set(list.map((r) => r.bible).filter(Boolean)).size > 1
  return list
    .map((r) => {
      const prefix = multi && r.bible ? `[${r.ref} ${r.bible}]` : `[${r.ref}]`
      return `${prefix} ${r.content.replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()}`
    })
    .join('\n\n')
}

function verseExportTable(list: VerseHit[] = visible.value) {
  const versions: string[] = []
  const grouped = new Map<string, { ref: string; texts: Record<string, string> }>()
  for (const r of list) {
    const bible = r.bible || ''
    if (bible && !versions.includes(bible)) versions.push(bible)
    const key = `${r.b}:${r.c}:${r.v}:${r.ref}`
    const row = grouped.get(key) || { ref: r.ref, texts: {} }
    row.texts[bible] = r.content.replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
    grouped.set(key, row)
  }
  if (versions.length > 1) {
    return {
      headers: ['Reference', ...versions],
      rows: [...grouped.values()].map((row) => [row.ref, ...versions.map((bible) => row.texts[bible] || '')]),
    }
  }
  return {
    headers: ['Reference', 'Content'],
    rows: list.map((r) => [r.ref, r.content.replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()]),
  }
}

async function exportResults(fmt: 'txt' | 'docx' | 'xlsx', allMatches = false) {
  let list = visible.value
  if (allMatches) {
    const q = query.value.trim()
    if (!q) {
      $q.notify({ message: store.t('Nothing to export'), type: 'warning' })
      return
    }
    const res = await callGo<any>('SearchBibleAll', q, selectedBibles.value, scopeBooks(), searchMode.value, caseSensitive.value)
    list = res?.results || []
  }
  if (!list.length) {
    $q.notify({ message: store.t('Nothing to export'), type: 'warning' })
    return
  }
  const table = verseExportTable(list)
  const saved = fmt === 'xlsx'
    ? await callGo<string>('ExportXLSX', 'BibleSearch', table.headers, table.rows, 'Verses')
    : await callGo<string>(fmt === 'docx' ? 'ExportDOCX' : 'ExportTXT', 'BibleSearch', verseExportText(list))
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

watch([searchMode, caseSensitive], () => {
  store.settings.search_mode = searchMode.value
  store.settings.search_case_sensitivity = caseSensitive.value
  store.saveSettings()
  if (query.value.trim()) runSearch()
})

function syncSearchBible() {
  if ((props.tab.query || '').includes(':::')) return
  const next = preferredSearchBible()
  if (next) selectedBibles.value = [next]
}

watch(
  () => `${props.tab.bible || ''}\0${props.tab.query || ''}`,
  () => {
    const q = props.tab.query
    if (!q) return
    syncSearchBible()
    applyIncomingQuery(q)
    runSearch()
  }
)
watch(() => props.tab.bible, () => {
  syncSearchBible()
})
watch(() => selectedBibles.value.join(','), () => {
  void loadSearchBooks()
})
onMounted(() => {
  if (!selectedBibles.value.length) selectedBibles.value = bibleOptions.value.slice(0, 1)
  void loadSearchBooks()
  if (query.value) {
    applyIncomingQuery(query.value)
    runSearch()
  }
})
</script>

<style scoped>
:deep(.bm-hit) {
  background-color: orange;
  color: #1f2937;
  border-radius: 3px;
}
:deep(.bm-hit-soft) {
  background-color: rgba(184, 177, 88, 0.38);
  color: inherit;
  border-radius: 3px;
}
.bm-smart-chips {
  flex-wrap: wrap;
}
:deep(.bm-diff) {
  background-color: rgba(245, 158, 11, 0.3);
  padding: 0 2px;
  border-radius: 3px;
}
.bm-verse-toolbar {
  border-bottom: 1px solid rgba(128, 128, 128, 0.2);
}
.bm-verse-toolbar .row {
  overflow-x: auto;
}
.bm-search-field {
  flex: 1 1 auto;
  min-width: 180px;
}
.bm-version-picks {
  flex: 1 1 auto;
  min-width: 0;
}
.bm-version-picks :deep(.q-field__bottom) {
  display: none;
}
.bm-version-picks :deep(.q-field--auto-height .q-field__control),
.bm-version-picks :deep(.q-field--auto-height .q-field__native),
.bm-version-picks :deep(.q-field--dense .q-field__control),
.bm-version-picks :deep(.q-field--dense .q-field__marginal) {
  min-height: 32px;
  height: 32px;
  max-height: 32px;
}
.bm-version-picks :deep(.q-field__native) {
  flex-wrap: nowrap;
  align-items: center;
  overflow-x: auto;
  overflow-y: hidden;
}
.bm-version-picks :deep(.q-field__input) {
  min-width: 1px !important;
  width: 8px;
  flex: 0 0 8px;
}
.bm-version-picks :deep(.q-field--focused .q-field__input) {
  min-width: 36px !important;
  width: 36px;
  flex: 1 0 36px;
}
.bm-version-picks :deep(.q-chip) {
  height: 20px;
  font-size: 12px;
  margin: 1px 2px;
  flex: 0 0 auto;
}
</style>
