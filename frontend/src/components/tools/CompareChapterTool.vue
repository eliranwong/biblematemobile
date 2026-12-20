<template>
  <div class="column full-height no-wrap">
    <div class="column bm-compare-toolbar bm-minimal-hide">
      <div class="row items-center no-wrap q-gutter-xs q-px-xs q-pt-xs">
      <q-btn flat dense round icon="chevron_left" size="sm" @click="shiftChapter(-1)">
        <q-tooltip>{{ store.t('Prev Chapter') }}</q-tooltip>
      </q-btn>
      <q-select
        :model-value="tab.b"
        :options="filteredBooks"
        emit-value
        map-options
        use-input
        input-debounce="0"
        dense
        outlined
        options-dense
        class="col bm-one-line"
        style="min-width: 96px; max-width: 240px"
        @filter="filterBooks"
        @update:model-value="goBook"
      >
        <template #option="scope">
          <q-item v-bind="scope.itemProps">
            <q-item-section>{{ bookListLabel(scope.opt.label, store.bookName(scope.opt.value, true)) }}</q-item-section>
          </q-item>
        </template>
      </q-select>
      <q-select
        :model-value="tab.c"
        :options="chapterOptions"
        dense
        outlined
        options-dense
        style="width: 76px"
        @update:model-value="goChapter"
      />
      <q-btn flat dense round icon="chevron_right" size="sm" @click="shiftChapter(1)">
        <q-tooltip>{{ store.t('Next Chapter') }}</q-tooltip>
      </q-btn>
      <q-toggle v-model="verseByVerse" dense :label="store.t('Verse-by-Verse')" @update:model-value="onMode" />
      <q-toggle v-if="verseByVerse" v-model="showDiff" dense :label="store.t('Diff')" @update:model-value="persist" />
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
        @update:model-value="onBibles"
      >
        <template #selected-item="scope">
          <q-chip removable dense :tabindex="scope.tabindex" @remove="scope.removeAtIndex(scope.index)">{{ optionCode(scope.opt) }}</q-chip>
        </template>
      </q-select>
      <q-btn flat dense round icon="download" :title="store.t('Export Verses')" @click="exportAs('txt')">
        <q-tooltip>{{ store.t('Export Verses') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="description" title="DOCX" @click="exportAs('docx')">
        <q-tooltip>DOCX</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="table_chart" :title="store.t('Export Table')" @click="exportAs('xlsx')">
        <q-tooltip>{{ store.t('Export Table') }}</q-tooltip>
      </q-btn>
      </div>
    </div>

    <div class="col bm-compare-scroll">
      <div ref="compareRoot">
      <div v-if="!selectedBibles.length" class="text-grey text-center q-pa-xl">{{ store.t('Choose at least one translation.') }}</div>

      <div v-else-if="verseByVerse" class="q-pa-sm bm-compare-wrap">
        <div v-if="showDiff" class="text-caption text-grey q-mb-xs">
          {{ store.t('Highlight Differences') }}: {{ selectedBibles[0] }}
        </div>
        <table class="bm-compare" :style="{ minWidth: `max(100%, ${48 + selectedBibles.length * 240}px)` }">
          <thead>
            <tr>
              <th class="num">#</th>
              <th v-for="b in selectedBibles" :key="b" class="version">{{ b }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="vNum in verseNumbers" :key="vNum" class="verse-row">
              <td class="num" :data-verse="vNum" @click="openVerse(vNum)">{{ vNum }}</td>
              <td v-for="(b, idx) in selectedBibles" :key="b" class="version bm-chapter" :data-bm-bible="b" v-html="cellHtml(b, idx, vNum)" />
            </tr>
          </tbody>
        </table>
      </div>

      <div v-else class="row no-wrap q-pa-sm q-gutter-sm">
        <div v-for="b in selectedBibles" :key="b" class="bm-compare-col">
          <div class="text-subtitle2 q-mb-sm">{{ b }}</div>
          <div class="bm-study-html bm-chapter" :data-bm-bible="b" v-html="chapterHtml[b] || ''" />
        </div>
      </div>

      <div v-if="selectedBibles.length" class="row justify-center q-gutter-sm q-pt-lg bm-chapter-end">
        <q-btn outline no-caps icon="chevron_left" :label="store.t('Prev Chapter')" @click="shiftChapter(-1)" />
        <q-btn outline no-caps icon-right="chevron_right" :label="store.t('Next Chapter')" @click="shiftChapter(1)" />
      </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'
import { bookListLabel, bookMatches, chapterComparisonBibles, labeledBibleOptions, optionCode, renameBible } from '../../utils/bibleOptions'
import { wordDiff } from '../../utils/wordDiff'
import { decorateLXXWords, decorateReverseInterlinear, lxxMinConf, setLXXPairs, type LXXPair, type RevGloss } from '../../composables/lxxHighlight'

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()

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

function usable(list: string[]) {
  const allowed = new Set(bibleOptions.value)
  return list.filter((b, i) => allowed.has(b) && list.indexOf(b) === i)
}

function versionsFromQuery(raw: string) {
  if (!raw || raw.includes(':::') || /\d/.test(raw)) return []
  return usable(raw.split(','))
}

function comparisonFor(active: string) {
  return chapterComparisonBibles({
    bibles: store.resources.bibles || [],
    mode: store.settings.chapter_comparison_mode,
    custom: store.settings.chapter_comparison_bibles || [],
    active,
    primary: store.settings.primary_bible,
    secondary: store.settings.secondary_bible,
  })
}

const selectedBibles = ref<string[]>(
  versionsFromQuery(props.tab.query || '').length
    ? versionsFromQuery(props.tab.query || '')
    : comparisonFor(renameBible(props.tab.bible || store.currentBible))
)
const verseByVerse = ref(!!store.settings.compare_chapter_verse_by_verse)
const showDiff = ref(!!store.settings.compare_chapter_diff)
const verseMap = ref<Record<string, Record<number, string>>>({})
const chapterHtml = ref<Record<string, string>>({})
const compareRoot = ref<HTMLElement | null>(null)

const verseNumbers = computed(() => {
  const set = new Set<number>()
  for (const b of selectedBibles.value) {
    for (const key of Object.keys(verseMap.value[b] || {})) set.add(Number(key))
  }
  return [...set].sort((a, b) => a - b)
})

function plain(html: string) {
  return (html || '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
}

function highlightWrap(vNum: number, body: string) {
  const color = (store.settings.verse_highlights || {})[`${props.tab.b}.${props.tab.c}.${vNum}`]
  const item = color ? store.highlightPalette?.[color] : null
  if (!item) return body
  const style = store.settings.dark_mode ? item.dark : item.light
  if (!style) return body
  return `<span style="${style} border-radius: 4px; padding: 1px 3px;">${body}</span>`
}

function cellHtml(bible: string, idx: number, vNum: number) {
  const raw = verseMap.value[bible]?.[vNum] || ''
  if (!raw) return ''
  if (showDiff.value && idx > 0) {
    const base = verseMap.value[selectedBibles.value[0]]?.[vNum] || ''
    return highlightWrap(vNum, wordDiff(base, raw, (word) => `<span class="bm-diff">${word}</span>`))
  }
  return highlightWrap(vNum, raw)
}

function persist() {
  if (store.settings.chapter_comparison_mode === 'custom') {
    store.settings.chapter_comparison_bibles = [...selectedBibles.value]
  }
  store.settings.compare_chapter_verse_by_verse = verseByVerse.value
  store.settings.compare_chapter_diff = showDiff.value
  store.saveSettings()
}

async function load() {
  if (!selectedBibles.value.length) {
    verseMap.value = {}
    chapterHtml.value = {}
    return
  }
  if (props.tab.b >= 1 && props.tab.b <= 39) {
    const conf = lxxMinConf(store.settings.lxx_pair_min_conf)
    const pairs = (await callGo<LXXPair[]>('GetLXXHebrewPairs', props.tab.b, props.tab.c, conf)) || []
    setLXXPairs(props.tab.b, props.tab.c, conf, pairs)
  }
  if (!verseByVerse.value) {
    const out: Record<string, string> = {}
    await Promise.all(
      selectedBibles.value.map(async (b) => {
        out[b] = (await callGo<string>('GetBibleChapterHTML', b, props.tab.b, props.tab.c)) || ''
      })
    )
    chapterHtml.value = out
    scrollToOpenVerse()
    void nextTick(() => decorateCompareWords())
    return
  }
  const out: Record<string, Record<number, string>> = {}
  await Promise.all(
    selectedBibles.value.map(async (b) => {
      const rows = (await callGo<{ v: number; text: string }[]>('GetBibleChapterVerses', b, props.tab.b, props.tab.c)) || []
      const m: Record<number, string> = {}
      for (const r of rows) m[r.v] = r.text
      out[b] = m
    })
  )
  verseMap.value = out
  scrollToOpenVerse()
  void nextTick(() => decorateCompareWords())
}

async function decorateCompareWords() {
  decorateLXXWords(compareRoot.value, store.settings.lxx_show_mapped_words === true)
  decorateReverseInterlinear(compareRoot.value, [], false)
  if (store.settings.reverse_interlinear !== true) return
  await Promise.all(selectedBibles.value.map(async (bible) => {
    const forms = (await callGo<RevGloss[]>('GetReverseInterlinear', bible, props.tab.b, props.tab.c)) || []
    decorateReverseInterlinear(compareRoot.value, forms, true, bible)
  }))
}

function scrollToOpenVerse() {
  const v = Number(props.tab.v || 0)
  if (v < 1) return
  const id = `v${props.tab.b}.${props.tab.c}.${v}`
  void nextTick(() => {
    const el = compareRoot.value?.querySelector(`[data-verse="${v}"], [id="${id}"]`) as HTMLElement | null
    el?.scrollIntoView({ block: 'center' })
  })
}

function onBibles() {
  selectedBibles.value = usable(selectedBibles.value)
  persist()
  load()
}

function onMode() {
  persist()
  load()
}

const fallbackBooks = Array.from({ length: 66 }, (_, i) => i + 1)
const bookIds = ref<number[]>(fallbackBooks)
const chapterIds = ref<number[]>([])

const bookOptions = computed(() =>
  bookIds.value.map((id) => ({ label: store.bookName(id) || `Book ${id}`, value: id }))
)
const filteredBooks = ref<{ label: string; value: number }[]>([])
function filterBooks(val: string, update: (fn: () => void) => void) {
  update(() => {
    filteredBooks.value = bookOptions.value.filter((book) => bookMatches(store.booksData.abbrev, book.value, val))
  })
}
watch(bookOptions, (books) => {
  filteredBooks.value = books
}, { immediate: true })
const chapterOptions = computed(() => (chapterIds.value.length ? chapterIds.value : [1]))

async function loadOutline() {
  const lists = await Promise.all(
    selectedBibles.value.map((bible) => callGo<number[]>('GetBibleBookList', bible))
  )
  const ids = new Set<number>()
  for (const list of lists) {
    for (const id of list || []) ids.add(id)
  }
  bookIds.value = ids.size ? [...ids].sort((a, b) => a - b) : fallbackBooks
  await loadChapters()
}

async function loadChapters() {
  for (const bible of selectedBibles.value) {
    const chapters = (await callGo<number[]>('GetBibleChapterList', bible, props.tab.b)) || []
    if (chapters.length) {
      chapterIds.value = chapters
      return
    }
  }
  const count = Number(store.booksData.chapters[String(props.tab.b)] || 1)
  chapterIds.value = Array.from({ length: count }, (_, i) => i + 1)
}

async function goTo(b: number, c: number) {
  if (b < 1 || c < 0) return
  const bible = selectedBibles.value[0] || store.currentBible
  const verse = await store.openingVerse(bible, b, c)
  props.tab.b = b
  props.tab.c = c
  props.tab.v = verse
  props.tab.label = `${store.t('Chapter Comparison')} ${store.bookName(b)} ${c}`
  store.followFromTool(b, c, verse)
  store.saveSettings()
}

async function goBook(b: number) {
  const book = Number(b)
  let first = 1
  for (const bible of selectedBibles.value) {
    const list = (await callGo<number[]>('GetBibleChapterList', bible, book)) || []
    if (list.length) {
      first = list[0]
      break
    }
  }
  await goTo(book, first)
}

function goChapter(c: number) {
  goTo(props.tab.b, Number(c))
}

async function shiftChapter(delta: number) {
  const chapters = chapterOptions.value
  const idx = chapters.indexOf(props.tab.c)
  if (delta > 0 && idx >= 0 && idx < chapters.length - 1) {
    goTo(props.tab.b, chapters[idx + 1])
    return
  }
  if (delta < 0 && idx > 0) {
    goTo(props.tab.b, chapters[idx - 1])
    return
  }
  const books = bookIds.value.length ? bookIds.value : fallbackBooks
  const bi = books.indexOf(props.tab.b)
  if (delta > 0) {
    const next = bi >= 0 && bi < books.length - 1 ? books[bi + 1] : books[0]
    let first = 1
    for (const bible of selectedBibles.value) {
      const list = (await callGo<number[]>('GetBibleChapterList', bible, next)) || []
      if (list.length) {
        first = list[0]
        break
      }
    }
    goTo(next, first)
    return
  }
  const prev = bi > 0 ? books[bi - 1] : books[books.length - 1]
  let last = Number(store.booksData.chapters[String(prev)] || 1)
  for (const bible of selectedBibles.value) {
    const list = (await callGo<number[]>('GetBibleChapterList', bible, prev)) || []
    if (list.length) {
      last = list[list.length - 1]
      break
    }
  }
  goTo(prev, last)
}

function openVerse(v: number) {
  store.openInArea1(store.currentBible, props.tab.b, props.tab.c, v)
}

function cleanCell(html: string) {
  return plain(html)
    .replace(/&nbsp;/g, ' ')
    .replace(/&amp;/g, '&')
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .replace(/&quot;/g, '"')
    .replace(/&#39;/g, "'")
    .replace(/\s+/g, ' ')
    .trim()
}

async function mapsForExport() {
  if (verseByVerse.value && Object.keys(verseMap.value).length) return verseMap.value
  const out: Record<string, Record<number, string>> = {}
  await Promise.all(
    selectedBibles.value.map(async (bible) => {
      const rows = (await callGo<{ v: number; text: string }[]>('GetBibleChapterVerses', bible, props.tab.b, props.tab.c)) || []
      const m: Record<number, string> = {}
      for (const row of rows) m[row.v] = row.text
      out[bible] = m
    })
  )
  return out
}

function markdownTable(headers: string[], rows: string[][]) {
  const esc = (cell: string) => cell.replace(/\|/g, '\\|')
  const head = `| ${headers.map(esc).join(' | ')} |`
  const rule = `| ${headers.map(() => '---').join(' | ')} |`
  const body = rows.map((row) => `| ${row.map(esc).join(' | ')} |`)
  return [head, rule, ...body].join('\n')
}

async function exportAs(fmt: 'txt' | 'docx' | 'xlsx') {
  if (!selectedBibles.value.length) {
    $q.notify({ message: store.t('Nothing to export'), type: 'warning' })
    return
  }
  const maps = await mapsForExport()
  const numbers = [...new Set(selectedBibles.value.flatMap((bible) => Object.keys(maps[bible] || {}).map(Number)))].sort((a, b) => a - b)
  const title = `${store.bookName(props.tab.b, true)} ${props.tab.c}`
  const name = `Compare_${store.bookName(props.tab.b)}_${props.tab.c}`
  let saved = ''
  if (fmt === 'txt') {
    const sections = [`# ${title}`]
    for (const bible of selectedBibles.value) {
      const lines = numbers.map((v) => `[${v}] ${cleanCell(maps[bible]?.[v] || '')}`)
      sections.push(`## ${bible}`, lines.join('\n'))
    }
    saved = (await callGo<string>('ExportTXT', name, sections.join('\n\n'))) || ''
  } else if (fmt === 'xlsx' && !verseByVerse.value) {
    const headers = [...selectedBibles.value]
    const row = selectedBibles.value.map((bible) => numbers.map((v) => `[${v}] ${cleanCell(maps[bible]?.[v] || '')}`).join('\n'))
    saved = (await callGo<string>('ExportXLSX', name, headers, [row], title)) || ''
  } else if (fmt === 'xlsx') {
    const headers = ['#', ...selectedBibles.value]
    const rows = numbers.map((v) => [String(v), ...selectedBibles.value.map((bible) => cleanCell(maps[bible]?.[v] || ''))])
    saved = (await callGo<string>('ExportXLSX', name, headers, rows, title)) || ''
  } else if (!verseByVerse.value) {
    const cells = selectedBibles.value.map((bible) => numbers.map((v) => `**${v}** ${cleanCell(maps[bible]?.[v] || '')}`).join(' '))
    const body = `# ${title}\n\n${markdownTable(selectedBibles.value, [cells])}`
    saved = (await callGo<string>('ExportDOCX', name, body)) || ''
  } else {
    const rows = numbers.map((v) => [String(v), ...selectedBibles.value.map((bible) => cleanCell(maps[bible]?.[v] || ''))])
    const body = `# ${title}\n\n${markdownTable(['#', ...selectedBibles.value], rows)}`
    saved = (await callGo<string>('ExportDOCX', name, body)) || ''
  }
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

watch(
  () => [props.tab.b, props.tab.c, store.settings.dark_mode, store.settings.verse_highlights, store.settings.lxx_pair_min_conf, store.settings.lxx_show_mapped_words, store.settings.reverse_interlinear],
  load,
  { deep: true },
)
watch(() => props.tab.v, () => scrollToOpenVerse())
watch(() => selectedBibles.value.join(','), () => {
  void loadOutline()
})
watch(() => props.tab.b, () => {
  void loadChapters()
})
watch(() => renameBible(props.tab.bible || ''), (next, prev) => {
  if (!next || next === prev || versionsFromQuery(props.tab.query || '').length) return
  selectedBibles.value = comparisonFor(next)
  void loadOutline()
  void load()
})
onMounted(() => {
  void loadOutline()
  void load()
})
</script>

<style scoped>
.bm-compare-toolbar {
  border-bottom: 1px solid rgba(128, 128, 128, 0.2);
}
.bm-compare-toolbar .row {
  overflow-x: auto;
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
.bm-compare-scroll {
  overflow: auto;
  min-height: 0;
}
.bm-compare {
  border-collapse: separate;
  border-spacing: 0;
  width: 100%;
  table-layout: fixed;
}
.bm-compare th,
.bm-compare td {
  border: 1px solid rgba(128, 128, 128, 0.35);
  padding: 8px 10px;
  vertical-align: top;
  text-align: left;
  overflow-wrap: anywhere;
}
.bm-compare th {
  position: sticky;
  top: 0;
  color: #111827;
  background: #f3f4f6;
  z-index: 2;
  font-weight: 600;
}
.bm-compare .version {
  min-width: 240px;
}
.bm-compare .num {
  width: 48px;
  min-width: 48px;
  max-width: 48px;
  text-align: center;
  font-weight: 600;
  position: sticky;
  left: 0;
  color: #111827;
  background: #f3f4f6;
  cursor: pointer;
  z-index: 1;
}
.bm-compare th.num {
  z-index: 3;
}
.bm-compare tbody tr.verse-row:hover td.version,
.bm-compare tbody tr.verse-row:hover td.num {
  background: rgba(34, 197, 94, 0.16);
}
.bm-compare :deep(.bm-diff) {
  background-color: rgba(245, 158, 11, 0.35);
  border-radius: 3px;
  padding: 0 2px;
}
.bm-compare-col {
  min-width: 320px;
  flex: 1 0 320px;
}
</style>
