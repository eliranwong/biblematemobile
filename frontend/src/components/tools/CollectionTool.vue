<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-btn-toggle
        v-model="view"
        dense
        no-caps
        toggle-color="primary"
        :options="[
          { label: store.t('Topics'), value: 'topics' },
          { label: store.t('Outline'), value: 'outline' },
        ]"
      />
      <q-input v-model="query" dense outlined class="col" style="min-width: 90px" :placeholder="store.t(tab.title === 'Promises' ? 'Search for bible promises' : 'Search for parallel passages')" enterkeyhint="search" @keydown.enter.prevent="applyQuery" @keyup.up="restoreLast">
        <template #append>
          <q-btn flat dense round size="sm" icon="history" @click="restoreLast">
            <q-tooltip>{{ store.t('Restore last entry') }}</q-tooltip>
          </q-btn>
        </template>
      </q-input>
      <q-btn color="primary" dense icon="search" :title="store.t('Search')" :loading="searching" @click="applyQuery">
        <q-tooltip>{{ store.t('Search') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round :icon="showEntries ? 'menu_open' : 'menu'" :title="store.t(showEntries ? 'Hide entries' : 'Show entries')" @click="showEntries = !showEntries">
        <q-tooltip>{{ store.t(showEntries ? 'Hide entries' : 'Show entries') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="content_copy" :title="store.t('Copy')" :disable="!visible.length" @click="copyVisible">
        <q-tooltip>{{ store.t('Copy') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="download" :title="store.t('Export')" :disable="!visible.length && !activeKey">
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
    <q-scroll-area v-if="view === 'outline'" class="col q-pa-sm">
      <q-expansion-item
        v-for="ch in outline"
        :key="ch.id"
        expand-separator
        icon="auto_stories"
        header-class="text-weight-bold text-secondary"
        :label="ch.title"
        @show="loadOutline(ch)"
      >
        <div class="bm-study-html q-pa-sm" v-html="ch.html || ''" />
      </q-expansion-item>
      <div v-if="!outline.length" class="text-grey text-center q-pa-lg">{{ store.t('No outline for this collection.') }}</div>
    </q-scroll-area>
    <div v-else class="row col no-wrap bm-entry-pane" :class="{ 'bm-entries-open': showEntries }" style="min-height: 0">
      <div v-show="showEntries" class="column bm-entry-list" style="width: 280px; min-width: 200px; min-height: 0; border-right: 1px solid rgba(128,128,128,0.25)">
        <div v-if="meaningHits" class="text-caption text-secondary q-px-sm q-pt-xs">{{ store.t('Similar articles') }}</div>
        <q-virtual-scroll class="col" :items="filteredTopics" :virtual-scroll-item-size="42" v-slot="{ item }">
          <q-item clickable dense :active="item.key === activeKey" active-class="bg-primary text-white" @click="openTopic(item)">
            <q-item-section>
              <q-item-label>{{ item.topic }}</q-item-label>
              <q-item-label caption :class="item.key === activeKey ? 'text-white' : ''">{{ item.key }}</q-item-label>
            </q-item-section>
          </q-item>
        </q-virtual-scroll>
      </div>
      <div class="column col full-height no-wrap" style="min-width: 0">
          <div class="row items-center q-px-sm q-pt-sm q-gutter-sm">
            <div class="text-subtitle1 col ellipsis">{{ topicTitle || store.t('Select an entry to view details.') }}</div>
            <q-input v-if="verses.length" v-model="filter" dense outlined class="col-4" :placeholder="store.t('Filter verses')" />
          </div>
          <div v-if="verses.length" class="row items-center q-px-sm q-gutter-xs">
            <q-btn flat dense no-caps icon="bar_chart" :label="showChart ? store.t('Hide') : store.t('Distribution')" @click="showChart = !showChart" />
            <q-btn v-if="showChart && chartBars.length" flat dense round icon="image" @click="exportChart">
              <q-tooltip>{{ store.t('Export image') }}</q-tooltip>
            </q-btn>
            <span class="text-caption text-secondary">{{ visible.length }}<template v-if="limited"> / {{ matchCount }}</template> {{ store.t('verses') }}</span>
            <q-btn v-if="bookFilter != null" flat dense no-caps icon="filter_alt_off" :label="store.t('Reset Filter')" @click="clearChartFilter" />
            <q-toggle v-if="isParallels && visible.length > 1" v-model="diffMode" dense :label="store.t('Highlight Differences')" />
            <q-toggle v-if="isParallels && visible.length > 1" v-model="sideBySide" dense :label="store.t('Side by Side')" />
          </div>
          <div v-if="showChart && chartBars.length" class="q-px-md q-pb-sm" style="max-height: 180px; overflow: auto">
            <div v-for="bar in chartBars" :key="bar.key" class="row items-center no-wrap q-mb-xs cursor-pointer" @click="clickBar(bar)">
              <div class="text-caption bm-xref-label q-pr-sm">{{ bar.label }}</div>
              <div class="col bm-xref-track"><div class="bm-xref-fill" :style="{ width: bar.pct + '%' }" /></div>
              <div class="text-caption bm-xref-count q-pl-sm">{{ bar.count }}</div>
            </div>
          </div>
          <q-scroll-area class="col q-pa-sm">
            <div :class="isParallels && sideBySide ? 'bm-synoptic-grid' : ''">
            <q-card v-for="(v, idx) in visible" :key="`${v.b}-${v.c}-${v.v}`" flat bordered class="q-mb-sm">
              <q-card-section class="q-py-xs">
                <div class="row items-center">
                  <q-chip clickable dense color="primary" text-color="white" icon="menu_book">
                    {{ v.ref }}
                    <q-menu>
                      <q-list dense style="min-width: 160px">
                        <q-item clickable v-close-popup @click="store.openInArea1(v.bible || store.currentBible, v.b, v.c, v.v)">
                          <q-item-section>{{ store.t('Open in Bible') }}</q-item-section>
                        </q-item>
                        <q-item clickable v-close-popup @click="openHere(v, false)">
                          <q-item-section>{{ store.t('Open here') }}</q-item-section>
                        </q-item>
                        <q-item clickable v-close-popup @click="store.openBibleInNextTab(v.bible || store.currentBible, v.b, v.c, v.v)">
                          <q-item-section>{{ store.t('Open in next tab') }}</q-item-section>
                        </q-item>
                        <q-item clickable v-close-popup @click="openHere(v, true)">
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
                  <q-space />
                  <q-btn flat dense round size="sm" icon="close" @click="removeVerse(v)">
                    <q-tooltip>{{ store.t('Remove') }}</q-tooltip>
                  </q-btn>
                </div>
                <div class="q-mt-xs bm-chapter" v-html="renderParallelVerse(v, idx)" />
              </q-card-section>
            </q-card>
            </div>
            <div v-if="!loading && !verses.length" class="text-grey text-center q-pa-lg">{{ store.t('Select an entry to view details.') }}</div>
            <div v-else-if="!loading && !visible.length" class="text-grey text-center q-pa-lg">{{ store.t('No verses match this filter.') }}</div>
          </q-scroll-area>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { downloadBarChart } from '../../utils/chartImage'
import { TabItem, useAppStore } from '../../stores/appStore'
import { renameBible, verseComparisonBibles } from '../../utils/bibleOptions'
import { containsFolded } from '../../utils/textFold'
import { wordDiff } from '../../utils/wordDiff'

interface Topic { tool: number; number: number; topic: string; key: string }
interface Verse { ref: string; content: string; bible: string; b: number; c: number; v: number }

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()
const query = ref(props.tab.query || '')
const lastQuery = ref('')
const topics = ref<Topic[]>([])
const meaningHits = ref<Topic[] | null>(null)
const searching = ref(false)
const activeKey = ref('')
const topicTitle = ref('')
const verses = ref<Verse[]>([])
const filter = ref('')
const loading = ref(false)
const showEntries = ref(false)
const showChart = ref(false)
const diffMode = ref(false)
const sideBySide = ref(false)
const isParallels = computed(() => props.tab.title === 'Parallels')
const limited = ref(false)

function renderParallelVerse(v: Verse, idx: number) {
  if (!isParallels.value || !diffMode.value || idx === 0 || !visible.value.length) {
    return v.content
  }
  return wordDiff(visible.value[0].content, v.content, (w) => `<mark class="bm-diff">${w}</mark>`)
}
const bookFilter = ref<number | null>(null)
const chapterFilter = ref<number | null>(null)
const fullBookCounts = ref<Record<string, number>>({})
const fullChapterCounts = ref<Record<string, number>>({})
const view = ref(props.tab.query ? 'topics' : 'outline')
interface OutlineChapter { id: number; title: string; html?: string }
const outline = ref<OutlineChapter[]>([])

const table = computed(() => (props.tab.title === 'Promises' ? 'PROMISES' : 'PARALLEL'))
function collectionBible() {
  return renameBible(store.currentBible) || store.windowBible()
}
function titleMatches(q: string) {
  const needle = q.trim()
  if (!needle || /^\d+\.\d+$/.test(needle)) return topics.value
  return topics.value.filter((t) => containsFolded(t.topic, needle) || t.key.includes(needle))
}

const filteredTopics = computed(() => meaningHits.value || titleMatches(query.value))
const visible = computed(() => {
  const q = filter.value.trim()
  return verses.value.filter((v) => {
    if (bookFilter.value != null && v.b !== bookFilter.value) return false
    if (chapterFilter.value != null && v.c !== chapterFilter.value) return false
    if (!q) return true
    return containsFolded(v.ref, q) || containsFolded(plain(v.content), q)
  })
})
const matchCount = computed(() => Object.values(fullBookCounts.value).reduce((sum, n) => sum + (Number(n) || 0), 0))
const chartBars = computed(() => {
  const pairs: { key: string; label: string; count: number; book?: number; chapter?: number }[] = []
  if (filter.value.trim()) {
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
      for (const [chapter, count] of [...counts.entries()].sort((a, b) => a[0] - b[0])) {
        pairs.push({ key: `c${chapter}`, label: `${store.bookName(book)} ${chapter}`, count, book, chapter })
      }
    } else {
      const counts = new Map<number, number>()
      for (const row of rows) counts.set(row.b, (counts.get(row.b) || 0) + 1)
      for (const [book, count] of [...counts.entries()].sort((a, b) => a[0] - b[0])) {
        pairs.push({ key: `b${book}`, label: store.bookName(book), count, book })
      }
    }
  } else {
    const books = Object.entries(fullBookCounts.value)
      .map(([key, count]) => ({ book: Number(key), count: Number(count) }))
      .filter((row) => row.book > 0 && row.count > 0)
    const book = bookFilter.value ?? (books.length === 1 ? books[0].book : null)
    if (book != null) {
      const prefix = `${book}:`
      for (const [key, count] of Object.entries(fullChapterCounts.value)) {
        if (!key.startsWith(prefix) || !count) continue
        const chapter = Number(key.slice(prefix.length))
        if (!Number.isFinite(chapter) || key !== `${book}:${chapter}`) continue
        if (chapterFilter.value != null && chapter !== chapterFilter.value) continue
        pairs.push({ key, label: `${store.bookName(book)} ${chapter}`, count: Number(count), book, chapter })
      }
      pairs.sort((a, b) => (a.chapter || 0) - (b.chapter || 0))
    } else {
      for (const row of books.sort((a, b) => a.book - b.book)) {
        pairs.push({ key: `b${row.book}`, label: store.bookName(row.book), count: row.count, book: row.book })
      }
    }
  }
  const max = Math.max(1, ...pairs.map((p) => p.count))
  return pairs.map((p) => ({ ...p, pct: Math.round((p.count / max) * 100) }))
})

async function loadTopics() {
  topics.value = (await callGo<Topic[]>('ListCollectionTopics', table.value, '')) || []
  const wanted = (props.tab.query || '').trim()
  const exact = topics.value.find((t) => t.key === wanted)
  if (exact) {
    await openTopic(exact)
    return
  }
  if (!wanted) {
    const first = filteredTopics.value[0]
    if (first) await openTopic(first)
    return
  }
  if (titleMatches(wanted).length) {
    await openTopic(filteredTopics.value[0])
    return
  }
  await applyQuery()
}

async function openTopic(item: Topic) {
  activeKey.value = item.key
  if ($q.screen.width < 768) showEntries.value = false
  loading.value = true
  filter.value = ''
  try {
    const res = await callGo<{ topic: string; verses: Verse[]; limit_reached?: boolean; book_counts?: Record<string, number>; chapter_counts?: Record<string, number> }>('GetCollectionVerses', table.value, item.key, collectionBible())
    topicTitle.value = res?.topic || item.topic
    verses.value = res?.verses || []
    limited.value = !!res?.limit_reached
    fullBookCounts.value = res?.book_counts || {}
    fullChapterCounts.value = res?.chapter_counts || {}
    bookFilter.value = null
    chapterFilter.value = null
  } finally {
    loading.value = false
  }
}

function restoreLast() {
  if (!query.value.trim() && lastQuery.value) query.value = lastQuery.value
}

function clearOpened() {
  activeKey.value = ''
  topicTitle.value = ''
  verses.value = []
  filter.value = ''
  limited.value = false
  fullBookCounts.value = {}
  fullChapterCounts.value = {}
  bookFilter.value = null
  chapterFilter.value = null
  showChart.value = false
}

function plainTopic(raw: string) {
  return raw.replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
}

async function applyQuery() {
  const typed = query.value.trim()
  if (typed) lastQuery.value = typed
  meaningHits.value = null
  if (!typed) return
  view.value = 'topics'
  const exact = topics.value.find((t) => t.key === typed)
  if (exact) {
    await openTopic(exact)
    return
  }
  const local = titleMatches(typed)
  if (local.length) {
    if (local.length === 1) await openTopic(local[0])
    else {
      showEntries.value = true
      clearOpened()
    }
    return
  }
  searching.value = true
  try {
    const found = (await callGo<{ entries?: { tool: number; number: number; topic: string }[]; similar?: boolean }>('GetCollectionList', table.value, typed)) || {}
    const list = found.entries || []
    const hits: Topic[] = list.map((e) => ({
      tool: e.tool,
      number: e.number,
      topic: plainTopic(e.topic || ''),
      key: `${e.tool}.${e.number}`,
    }))
    if (!hits.length) {
      $q.notify({ message: store.t('No matching articles. Meaning search uses the local paraphrase-multilingual model.'), type: 'warning' })
      return
    }
    meaningHits.value = hits
    if (found.similar) {
      showEntries.value = true
      clearOpened()
      $q.notify({ message: store.t("We couldn't find an exact match. Please select one of these topics:"), type: 'info' })
      return
    }
    await openTopic(hits[0])
  } finally {
    searching.value = false
  }
}

function removeVerse(target: Verse) {
  verses.value = verses.value.filter((v) => !(v.b === target.b && v.c === target.c && v.v === target.v))
}

function openHere(v: Verse, newTab: boolean) {
  const bible = v.bible || store.currentBible
  store.openInArea2('Bible', { bible, b: v.b, c: v.c, v: v.v, label: `${bible} ${store.bookName(v.b)} ${v.c}` }, newTab || props.tab.id.includes('__'))
}

function quoteVerse(v: Verse) {
  const bible = v.bible || store.currentBible
  store.focusAgents({
    quotes: [{ label: `${bible} ${v.ref}`, text: `[${bible} ${v.ref}] ${plain(v.content)}` }],
  })
}

function compareVerse(v: Verse) {
  const versions = verseComparisonBibles({
    bibles: store.resources.bibles || [],
    mode: store.settings.verse_comparison_mode,
    custom: store.settings.verse_comparison_bibles || [],
    active: v.bible || store.currentBible,
    primary: store.settings.primary_bible,
  })
  store.openInArea2('Verses', {
    bible: versions[0] || v.bible || store.currentBible,
    b: v.b, c: v.c, v: v.v,
    query: versions.length ? `${versions.join(',')}:::${v.ref}` : v.ref,
    label: `${store.t('Compare Translations')} ${v.ref}`,
  }, true)
}

function plain(html: string) {
  const tmp = document.createElement('div')
  tmp.innerHTML = html
  return tmp.innerText
}

async function copyVisible() {
  const rows = visible.value
  if (!rows.length) return
  const body = `# ${topicTitle.value}\n\n` + rows.map((v) => `${v.ref}\n${plain(v.content)}`).join('\n\n')
  await navigator.clipboard.writeText(body)
  $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
}

async function exportChart() {
  const saved = await downloadBarChart({
    title: `${topicTitle.value} (${chartBars.value.reduce((sum, bar) => sum + bar.count, 0)})`,
    bars: chartBars.value.map((bar) => ({ label: bar.label, count: bar.count })),
    filename: `${props.tab.title}_${(activeKey.value || 'topic').replace(/[^\w\-]+/g, '_')}`,
    dark: !!store.settings.dark_mode,
  })
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

function clearChartFilter() {
  bookFilter.value = null
  chapterFilter.value = null
}

async function clickBar(bar: { book?: number; chapter?: number }) {
  if (limited.value && activeKey.value) {
    const res = await callGo<{ verses: Verse[] }>('GetCollectionVersesAll', table.value, activeKey.value, collectionBible())
    verses.value = res?.verses || verses.value
    limited.value = false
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

async function exportAs(fmt: 'txt' | 'docx' | 'xlsx', allMatches = false) {
  let rows = visible.value
  if (allMatches && activeKey.value) {
    const res = await callGo<{ verses: Verse[] }>('GetCollectionVersesAll', table.value, activeKey.value, collectionBible())
    rows = res?.verses || []
  }
  if (!rows.length) return
  const name = `${props.tab.title}_${(activeKey.value || 'topic').replace(/[^\w\-]+/g, '_')}`
  if (fmt === 'xlsx') {
    const saved = await callGo<string>('ExportXLSX', name, ['Reference', 'Bible', 'Text'], rows.map((v) => [v.ref, v.bible, plain(v.content)]), topicTitle.value || props.tab.title)
    if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
    return
  }
  const body = `# ${topicTitle.value}\n\n` + rows.map((v) => `${v.ref}\n${plain(v.content)}`).join('\n\n')
  const saved = await callGo<string>(fmt === 'docx' ? 'ExportDOCX' : 'ExportTXT', name, body)
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

function outlineKind() {
  return props.tab.title === 'Parallels' ? 'parallels' : 'promises'
}

async function loadOutlineList() {
  const rows = (await callGo<OutlineChapter[]>('GetOutlineChapters', outlineKind())) || []
  outline.value = rows.map((ch) => ({ id: ch.id, title: ch.title, html: '' }))
}

async function loadOutline(ch: OutlineChapter) {
  if (ch.html) return
  ch.html = (await callGo<string>('GetOutlineChapter', outlineKind(), ch.id)) || ''
}

watch(query, (val) => {
  if (meaningHits.value && val.trim() !== lastQuery.value) meaningHits.value = null
})
watch(() => [props.tab.title, props.tab.query], () => {
  meaningHits.value = null
  query.value = props.tab.query || ''
  view.value = props.tab.query ? 'topics' : 'outline'
  void loadTopics()
  void loadOutlineList()
})
watch(() => collectionBible(), () => {
  const current = topics.value.find((t) => t.key === activeKey.value)
  if (current) void openTopic(current)
})
watch(() => store.settings.dark_mode, () => {
  for (const ch of outline.value) ch.html = ''
})
onMounted(() => {
  void loadTopics()
  void loadOutlineList()
})
</script>

<style scoped>
.bm-synoptic-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
  gap: 8px;
  align-items: start;
}
:deep(.bm-diff) {
  background-color: rgba(245, 158, 11, 0.3);
  padding: 0 2px;
  border-radius: 3px;
}
</style>
