<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-input
        v-model="query"
        dense
        outlined
        class="col"
        :placeholder="store.t('Enter bible verse reference(s) here...')"
        enterkeyhint="search"
        @keydown.enter.prevent="isTreasury ? runTreasury(true) : runQuery()"
        @keyup.up="restoreLast"
        @focus="queryFocused = true"
        @blur="queryFocused = false; suggestOpen = false"
      >
        <template #append>
          <q-btn flat dense round size="sm" icon="history" @click="restoreLast">
            <q-tooltip>{{ store.t('Restore last entry') }}</q-tooltip>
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
      <q-btn color="primary" dense icon="search" :loading="loading" @click="isTreasury ? runTreasury(true) : runQuery()">
        <q-tooltip>{{ store.t('Search') }}</q-tooltip>
      </q-btn>
    </div>

    <div v-if="isTreasury && tskeHtml" class="row items-center q-px-sm q-py-xs q-gutter-xs">
      <div class="text-subtitle2">{{ store.t('Treasury of Scripture Knowledge') }}</div>
      <q-space />
      <q-btn v-if="cited.length" flat dense round icon="open_in_new" :title="`${store.t('Open References in Verses')} (${cited.length})`" @click="openCited">
        <q-tooltip>{{ store.t('Open References in Verses') }} ({{ cited.length }})</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="content_copy" :title="store.t('Copy')" @click="copyTreasury">
        <q-tooltip>{{ store.t('Copy') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="download" :title="store.t('Export Treasury')" @click="exportTreasury('txt')">
        <q-tooltip>{{ store.t('Export Treasury') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="description" title="DOCX" @click="exportTreasury('docx')">
        <q-tooltip>DOCX</q-tooltip>
      </q-btn>
    </div>

    <div v-if="!isTreasury && verses.length" class="row items-center q-px-sm q-py-xs q-gutter-xs">
      <q-btn flat dense no-caps icon="bar_chart" :label="showChart ? store.t('Hide') : store.t('Distribution')" @click="showChart = !showChart" />
      <q-btn v-if="showChart && chartBars.length" flat dense round icon="image" @click="exportChart">
        <q-tooltip>{{ store.t('Export image') }}</q-tooltip>
      </q-btn>
      <span class="text-caption text-secondary">{{ store.t('OT') }} {{ otCount }} · {{ store.t('NT') }} {{ ntCount }}<template v-if="dcCount"> · {{ store.t('Apocrypha') }} {{ dcCount }}</template> · {{ matchTotal }}</span>
      <q-btn v-if="bookFilter" flat dense no-caps icon="filter_alt_off" :label="store.t('Reset Filter')" @click="clearChartFilter" />
      <q-space />
      <q-btn flat dense round icon="download" :title="store.t('Export')">
        <q-tooltip>{{ store.t('Export') }}</q-tooltip>
        <q-menu>
          <q-list dense>
            <q-item-label header>{{ store.t('Displayed verses') }}</q-item-label>
            <q-item clickable v-close-popup @click="exportAs('txt', false)"><q-item-section>TXT</q-item-section></q-item>
            <q-item clickable v-close-popup @click="exportAs('docx', false)"><q-item-section>DOCX</q-item-section></q-item>
            <q-item clickable v-close-popup @click="exportAs('xlsx', false)"><q-item-section>XLSX</q-item-section></q-item>
            <q-separator />
            <q-item-label header>{{ store.t('All matches') }}</q-item-label>
            <q-item clickable v-close-popup @click="exportAs('txt', true)"><q-item-section>TXT</q-item-section></q-item>
            <q-item clickable v-close-popup @click="exportAs('docx', true)"><q-item-section>DOCX</q-item-section></q-item>
            <q-item clickable v-close-popup @click="exportAs('xlsx', true)"><q-item-section>XLSX</q-item-section></q-item>
          </q-list>
        </q-menu>
      </q-btn>
    </div>

    <div v-if="!isTreasury && showChart && chartBars.length" class="q-px-md q-pb-sm" style="max-height: 220px; overflow: auto">
      <div
        v-for="bar in chartBars"
        :key="bar.key"
        class="row items-center no-wrap q-mb-xs cursor-pointer bm-xref-bar"
        @click="clickBar(bar)"
      >
        <div class="text-caption bm-xref-label q-pr-sm">{{ bar.label }}</div>
        <div class="col bm-xref-track">
          <div class="bm-xref-fill" :style="{ width: bar.pct + '%' }" />
        </div>
        <div class="text-caption bm-xref-count q-pl-sm">{{ bar.count }}</div>
      </div>
    </div>

    <q-input
      v-if="!isTreasury && verses.length"
      v-model="filterText"
      dense
      outlined
      class="q-ma-xs"
      :placeholder="`${store.t('Type to filter')} ${visible.length} ${store.t('results')}...`"
      clearable
    />

    <q-scroll-area ref="readerScroll" class="col">
      <div v-if="isTreasury" class="q-pa-md bm-study-html">
        <div v-if="tskeHtml" v-html="tskeHtml" />
        <div v-else class="text-grey">{{ store.t('No TSKE entry for this verse.') }}</div>
      </div>
      <div v-else class="q-pa-sm q-gutter-sm">
        <div v-if="loading" class="text-center q-pa-lg"><q-spinner color="primary" size="32px" /></div>
        <q-card v-for="(v, idx) in visible" :key="v.b + ':' + v.c + ':' + v.v + ':' + idx" flat bordered :class="{ 'bm-xref-source': v.source }">
          <q-card-section class="q-py-sm">
            <div class="row items-center">
              <q-chip dense clickable color="primary" text-color="white" icon="menu_book">
                {{ v.ref }}
                <q-menu>
                  <q-list dense style="min-width: 180px">
                    <q-item clickable v-close-popup @click="copyVerse(v)">
                      <q-item-section>{{ store.t('Copy') }}</q-item-section>
                    </q-item>
                    <q-item clickable v-close-popup @click="store.openInArea1(v.bible || store.currentBible, v.b, v.c, v.v)">
                      <q-item-section>{{ store.t('Open in Bible') }}</q-item-section>
                    </q-item>
                    <q-item clickable v-close-popup @click="openBibleHere(v, false)">
                      <q-item-section>{{ store.t('Open here') }}</q-item-section>
                    </q-item>
                    <q-item clickable v-close-popup @click="store.openBibleInNextTab(v.bible || store.currentBible, v.b, v.c, v.v)">
                      <q-item-section>{{ store.t('Open in next tab') }}</q-item-section>
                    </q-item>
                    <q-item clickable v-close-popup @click="openBibleHere(v, true)">
                      <q-item-section>{{ store.t('Open in new tab') }}</q-item-section>
                    </q-item>
                    <q-item clickable v-close-popup @click="compareVerse(v)">
                      <q-item-section>{{ store.t('Compare Translations') }}</q-item-section>
                    </q-item>
                    <q-item clickable v-close-popup @click="quoteVerse(v)">
                      <q-item-section>{{ store.t('Quote in Agents') }}</q-item-section>
                    </q-item>
                  </q-list>
                </q-menu>
              </q-chip>
              <q-chip v-if="v.source" dense outline color="secondary" class="q-ml-sm">{{ store.t('This verse') }}</q-chip>
              <q-space />
              <q-btn flat dense round size="sm" icon="close" @click="removeVerse(v)">
                <q-tooltip>{{ store.t('Remove') }}</q-tooltip>
              </q-btn>
            </div>
            <div class="q-mt-xs bm-chapter" v-html="v.content" />
          </q-card-section>
        </q-card>
        <div v-if="!loading && verses.length === 0" class="text-grey text-center q-pa-lg">
          {{ store.t('No cross-references for this passage. Try another reference.') }}
        </div>
        <div v-else-if="!loading && visible.length === 0" class="text-grey text-center q-pa-lg">{{ store.t('No verses in this filter.') }}</div>
      </div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'
import { downloadBarChart } from '../../utils/chartImage'
import { verseComparisonBibles } from '../../utils/bibleOptions'
import { containsFolded } from '../../utils/textFold'
import { bookNameSuggestions } from '../../utils/bookSuggest'

interface XrefVerse {
  ref: string
  content: string
  bible: string
  b: number
  c: number
  v: number
  source?: boolean
}

const props = defineProps<{ tab: TabItem; compact?: boolean }>()
const store = useAppStore()
const $q = useQuasar()
const isTreasury = computed(() => props.tab.title === 'Treasury')
const tskeHtml = ref('')
const readerScroll = ref<{ setScrollPosition?: (axis: 'vertical' | 'horizontal', offset: number, duration?: number) => void } | null>(null)
function scrollStudyTop() {
  void nextTick(() => readerScroll.value?.setScrollPosition?.('vertical', 0, 0))
}
const verses = ref<XrefVerse[]>([])
const query = ref('')
const queryFocused = ref(false)
const suggestOpen = ref(false)
const bookSuggestions = computed(() => bookNameSuggestions(store.booksData.abbrev, store.settings.ui_language, query.value))
watch(bookSuggestions, (rows) => { suggestOpen.value = queryFocused.value && rows.length > 0 })
function pickBook(name: string) {
  query.value = name
  suggestOpen.value = false
}
const lastQuery = ref('')
const filterText = ref('')
const loading = ref(false)
const showChart = ref(!props.compact && $q.screen.width >= 768)
const bookFilter = ref<number | null>(null)
const chapterFilter = ref<number | null>(null)

const visible = computed(() => {
  const q = (filterText.value || '').trim()
  return verses.value.filter((v) => {
    if (bookFilter.value != null && v.b !== bookFilter.value) return false
    if (chapterFilter.value != null && v.c !== chapterFilter.value) return false
    if (!q) return true
    const plain = v.content.replace(/<[^>]+>/g, ' ')
    return containsFolded(v.ref, q) || containsFolded(plain, q)
  })
})

const cited = computed(() => {
  const seen = new Set<string>()
  const refs: string[] = []
  const re = /emitEvent\('(cr|bcv)',\s*\[(\d+)\s*,\s*(\d+)\s*,\s*(\d+)|(?:^|[^\w])(cr|bcv)\((\d+)\s*,\s*(\d+)\s*,\s*(\d+)/g
  let match: RegExpExecArray | null
  const html = tskeHtml.value || ''
  while ((match = re.exec(html))) {
    const kind = match[1] || match[5]
    let book = Number(match[2] || match[6])
    const chapter = Number(match[3] || match[7])
    const verse = Number(match[4] || match[8])
    if (kind === 'cr') book = Number(store.crBooks[String(book)] || book)
    const name = store.bookName(book)
    if (book < 1 || chapter < 1 || verse < 1 || !name || name.startsWith('Book ')) continue
    const after = html.slice(match.index + match[0].length)
    const label = (after.match(/^[^<]*>\s*([^<]+)/)?.[1] || '').trim()
    const ranged = /\d\s*[-–]\s*\d/.test(label)
    const key = ranged ? label.toLowerCase() : `${book}.${chapter}.${verse}`
    if (seen.has(key)) continue
    seen.add(key)
    refs.push(ranged ? label : `${store.bookName(book, true)} ${chapter}:${verse}`)
  }
  return refs
})

const citedVerses = computed(() => visible.value.filter((v) => !v.source))
const fullBookCounts = ref<Record<string, number>>({})
const fullChapterCounts = ref<Record<string, number>>({})
const limited = ref(false)
const chartUsesFull = computed(() => !filterText.value.trim() && Object.keys(fullBookCounts.value).length > 0)

function chapterBars(book: number) {
  return Object.entries(fullChapterCounts.value)
    .map(([key, count]) => {
      const [bk, ch] = key.split(':').map(Number)
      return { bk, ch, count: Number(count) }
    })
    .filter((row) => row.bk === book && row.ch > 0)
    .sort((a, b) => a.ch - b.ch)
    .map((row) => ({
      key: `c${row.ch}`,
      label: `${store.bookName(book)} ${row.ch}`,
      count: row.count,
      book,
      chapter: row.ch,
    }))
}

function testamentCount(pred: (book: number) => boolean) {
  if (!chartUsesFull.value) return citedVerses.value.filter((v) => pred(v.b)).length
  if (bookFilter.value != null && chapterFilter.value != null) {
    const n = Number(fullChapterCounts.value[`${bookFilter.value}:${chapterFilter.value}`] || 0)
    return pred(bookFilter.value) ? n : 0
  }
  if (bookFilter.value != null) return pred(bookFilter.value) ? Number(fullBookCounts.value[String(bookFilter.value)] || 0) : 0
  return Object.entries(fullBookCounts.value).reduce((n, [b, count]) => (Number(b) > 0 && pred(Number(b)) ? n + Number(count) : n), 0)
}
const otCount = computed(() => testamentCount((b) => b >= 1 && b <= 39))
const ntCount = computed(() => testamentCount((b) => b >= 40 && b <= 66))
const dcCount = computed(() => testamentCount((b) => b > 66))
const matchTotal = computed(() => otCount.value + ntCount.value + dcCount.value)

const chartBars = computed(() => {
  let pairs: { key: string; label: string; count: number; book?: number; chapter?: number }[] = []
  if (chartUsesFull.value) {
    const books = Object.keys(fullBookCounts.value).map(Number).filter((b) => b > 0 && Number(fullBookCounts.value[String(b)]) > 0)
    const book = bookFilter.value ?? (books.length === 1 ? books[0] : null)
    if (book != null) {
      pairs = chapterBars(book)
      if (chapterFilter.value != null) pairs = pairs.filter((bar) => bar.chapter === chapterFilter.value)
    } else {
      pairs = books
        .sort((a, b2) => a - b2)
        .map((b) => ({
          key: `b${b}`,
          label: store.bookName(b),
          count: Number(fullBookCounts.value[String(b)] || 0),
          book: b,
        }))
    }
  }
  if (pairs.length) {
    const max = Math.max(1, ...pairs.map((p) => p.count))
    return pairs.map((p) => ({ ...p, pct: Math.round((p.count / max) * 100) }))
  }
  const rows = citedVerses.value
  const books = new Set(rows.map((v) => v.b))
  if (books.size === 1 && rows.length > 0) {
    const b = rows[0].b
    const counts = new Map<number, number>()
    for (const v of rows) counts.set(v.c, (counts.get(v.c) || 0) + 1)
    pairs = [...counts.entries()]
      .sort((a, b2) => a[0] - b2[0])
      .map(([c, count]) => ({
        key: `c${c}`,
        label: `${store.bookName(b)} ${c}`,
        count,
        book: b,
        chapter: c,
      }))
  } else {
    const counts = new Map<number, number>()
    for (const v of rows) counts.set(v.b, (counts.get(v.b) || 0) + 1)
    pairs = [...counts.entries()]
      .sort((a, b2) => a[0] - b2[0])
      .map(([b, count]) => ({
        key: `b${b}`,
        label: store.bookName(b),
        count,
        book: b,
      }))
  }
  const max = Math.max(1, ...pairs.map((p) => p.count))
  return pairs.map((p) => ({ ...p, pct: Math.round((p.count / max) * 100) }))
})

function referenceForTab() {
  return `${store.bookName(props.tab.b)} ${props.tab.c}:${props.tab.v}`
}

async function load(q: string, scroll = false) {
  loading.value = true
  try {
    const res = await callGo<{ verses: XrefVerse[]; query?: string; book_counts?: Record<string, number>; chapter_counts?: Record<string, number>; limit_reached?: boolean }>('GetXrefs', store.windowBible(), props.tab.b, props.tab.c, props.tab.v, q)
    verses.value = res?.verses || []
    fullBookCounts.value = res?.book_counts || {}
    fullChapterCounts.value = res?.chapter_counts || {}
    limited.value = !!res?.limit_reached
    lastQuery.value = q
    bookFilter.value = null
    chapterFilter.value = null
    filterText.value = ''
    const total = matchTotal.value
    if (limited.value && total > citedVerses.value.length) {
      $q.notify({
        message: `${store.t('Showing first')} ${citedVerses.value.length} ${store.t('of')} ${total} ${store.t('matches — click any book in Distribution Analysis to load that book')}`,
        type: 'warning',
        timeout: 4500,
      })
    }
    if (scroll) scrollStudyTop()
  } finally {
    loading.value = false
  }
}

async function runQuery() {
  const q = query.value.trim()
  if (!q) return
  await load(q, true)
}

function restoreLast() {
  if (!query.value.trim() && lastQuery.value) query.value = lastQuery.value
}

function clearChartFilter() {
  bookFilter.value = null
  chapterFilter.value = null
}

async function loadEveryCitation() {
  if (!limited.value) return
  const res = await callGo<{ verses: XrefVerse[] }>('GetXrefsAll', store.windowBible(), props.tab.b, props.tab.c, props.tab.v, query.value.trim())
  if (res?.verses?.length) verses.value = res.verses
  limited.value = false
}

async function clickBar(bar: { book?: number; chapter?: number }) {
  if (limited.value) {
    loading.value = true
    try {
      await loadEveryCitation()
    } finally {
      loading.value = false
    }
  }
  if (bar.chapter != null) {
    if (chapterFilter.value === bar.chapter) clearChartFilter()
    else {
      bookFilter.value = bar.book ?? null
      chapterFilter.value = bar.chapter
    }
    return
  }
  if (bookFilter.value === bar.book && chapterFilter.value == null) clearChartFilter()
  else {
    bookFilter.value = bar.book ?? null
    chapterFilter.value = null
  }
}

function removeVerse(target: XrefVerse) {
  verses.value = verses.value.filter((v) => !(v.b === target.b && v.c === target.c && v.v === target.v && v.ref === target.ref))
}

function openBibleHere(v: XrefVerse, newTab: boolean) {
  const bible = v.bible || store.currentBible
  store.openInArea2('Bible', {
    bible,
    b: v.b,
    c: v.c,
    v: v.v,
    label: `${bible} ${store.bookName(v.b)} ${v.c}`,
  }, newTab || props.tab.id.includes('__'))
}

async function exportChart() {
  const title = query.value.trim() || referenceForTab()
  const saved = await downloadBarChart({
    title: `${title} (${chartBars.value.reduce((sum, bar) => sum + bar.count, 0)})`,
    bars: chartBars.value.map((bar) => ({ label: bar.label, count: bar.count })),
    filename: `xref_${title.replace(/[^\w\-]+/g, '_')}`,
    dark: !!store.settings.dark_mode,
  })
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

async function copyVerse(v: XrefVerse) {
  const text = `[${v.ref}] ${plain(v.content)}`
  await navigator.clipboard.writeText(text)
  $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
}

function quoteVerse(v: XrefVerse) {
  const bible = v.bible || store.currentBible
  store.focusAgents({
    quotes: [{ label: `${bible} ${v.ref}`, text: `[${bible} ${v.ref}] ${plain(v.content)}` }],
  })
}

function compareVerse(v: XrefVerse) {
  const versions = verseComparisonBibles({
    bibles: store.resources.bibles || [],
    mode: store.settings.verse_comparison_mode,
    custom: store.settings.verse_comparison_bibles || [],
    active: v.bible || store.currentBible,
    primary: store.settings.primary_bible,
  })
  store.openInArea2('Verses', {
    bible: versions[0] || v.bible || store.currentBible,
    b: v.b,
    c: v.c,
    v: v.v,
    query: versions.length ? `${versions.join(',')}:::${v.ref}` : v.ref,
    label: `${store.t('Compare Translations')} ${v.ref}`,
  }, true)
}

function plain(html: string) {
  const tmp = document.createElement('div')
  tmp.innerHTML = html
  return tmp.innerText
}

async function exportAs(fmt: 'txt' | 'docx' | 'xlsx', allMatches = false) {
  let rows = visible.value
  if (allMatches) {
    const res = await callGo<{ verses: XrefVerse[] }>('GetXrefsAll', store.windowBible(), props.tab.b, props.tab.c, props.tab.v, query.value.trim())
    rows = res?.verses || []
  }
  if (!rows.length) return
  const name = `CrossReferences_${(query.value || 'verses').replace(/[^\w\-]+/g, '_')}`
  if (fmt === 'xlsx') {
    const saved = await callGo<string>(
      'ExportXLSX',
      name,
      ['Reference', 'Bible', 'Text'],
      rows.map((v) => [v.ref, v.bible, plain(v.content)]),
      'Cross References'
    )
    if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
    return
  }
  const body = rows.map((v) => `${v.ref}\n${plain(v.content)}`).join('\n\n')
  const saved = await callGo<string>(fmt === 'docx' ? 'ExportDOCX' : 'ExportTXT', name, body)
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

async function runTreasury(scroll = false) {
  const q = query.value.trim() || referenceForTab()
  loading.value = true
  try {
    tskeHtml.value = (await callGo<string>('GetTreasury', q)) || ''
    lastQuery.value = q
    if (scroll) scrollStudyTop()
  } finally {
    loading.value = false
  }
}

function openCited() {
  if (!cited.value.length) return
  store.openInArea2('Verses', { query: cited.value.join('; '), label: store.t('Treasury verses') }, true)
}

function treasuryText() {
  const tmp = document.createElement('div')
  tmp.innerHTML = tskeHtml.value
  return tmp.innerText.trim()
}

async function copyTreasury() {
  const text = treasuryText()
  if (!text) return
  await navigator.clipboard.writeText(text)
  $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
}

async function exportTreasury(fmt: 'txt' | 'docx') {
  const name = `Treasury_${(query.value || 'verse').replace(/[^\w\-]+/g, '_')}`
  const saved = await callGo<string>(fmt === 'docx' ? 'ExportDOCX' : 'ExportTXT', name, treasuryText())
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

async function refreshFromTab(scroll = false) {
  query.value = props.tab.query?.trim() || referenceForTab()
  if (isTreasury.value) {
    await runTreasury(scroll)
    return
  }
  await load(query.value, scroll)
}

watch(
  () => [props.tab.title, props.tab.b, props.tab.c, props.tab.v, store.windowBible(), store.settings.dark_mode],
  (next, prev) => {
    const scroll = !prev || next[0] !== prev[0] || next[1] !== prev[1] || next[2] !== prev[2] || next[3] !== prev[3] || next[4] !== prev[4]
    refreshFromTab(scroll)
  },
)
onMounted(refreshFromTab)
</script>
