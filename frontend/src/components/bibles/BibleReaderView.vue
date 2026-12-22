<template>
  <div class="column full-height no-wrap">
    <BibleSelector
      ref="selector"
      class="bm-minimal-hide"
      :area="area"
      :bible="tab.bible || 'NET'"
      :b="tab.b"
      :c="tab.c"
      :v="tab.v"
      @change="onNavigate"
      @verse="onVerseSelect"
    >
      <template #actions>
        <q-btn
          v-if="area === 1"
          flat
          dense
          round
          icon="vertical_split"
          size="sm"
          @click="openParallelInArea2"
        >
          <q-tooltip>{{ store.t('Open Parallel Bible in Tool Area') }}</q-tooltip>
        </q-btn>
        <q-btn
          v-else
          flat
          dense
          round
          icon="swap_horiz"
          size="sm"
          @click="swapBibleVersions"
        >
          <q-tooltip>{{ store.t('Swap Bible Versions') }}</q-tooltip>
        </q-btn>
        <q-btn flat dense round icon="collections_bookmark" size="sm" :color="bookHasNote ? 'secondary' : undefined">
          <q-tooltip>{{ store.t(bookHasNote ? 'Book Tools (note saved)' : 'Book Tools') }}</q-tooltip>
          <q-menu>
            <q-list dense style="min-width: 220px">
              <q-item clickable v-close-popup @click="openChapterTool('Timelines', 'Bible Timelines')">
                <q-item-section>{{ store.t('Bible Timelines') }}</q-item-section>
              </q-item>
              <q-item v-if="hasStudyArticle" clickable v-close-popup @click="openStudy">
                <q-item-section>{{ store.t('Introduction') }}</q-item-section>
              </q-item>
              <q-separator />
              <q-item v-for="section in analysisSections" :key="section" clickable v-close-popup @click="openAnalysis(section)">
                <q-item-section>{{ store.t(section) }}</q-item-section>
              </q-item>
              <q-separator />
              <q-item clickable v-close-popup @click="openBookStudy">
                <q-item-section>{{ store.t('Book Study') }}</q-item-section>
              </q-item>
              <q-item clickable v-close-popup @click="openChapterTool('BookIndex', 'Book Indexes')">
                <q-item-section>{{ store.t('Book Indexes') }}</q-item-section>
              </q-item>
              <q-item clickable v-close-popup @click="openBookNote">
                <q-item-section>{{ store.t('Book Note') }}</q-item-section>
              </q-item>
            </q-list>
          </q-menu>
        </q-btn>
        <q-btn flat dense round icon="list_alt" size="sm" :color="chapterHasNote ? 'secondary' : undefined">
          <q-tooltip>{{ store.t(chapterHasNote ? 'Chapter Tools (note saved)' : 'Chapter Tools') }}</q-tooltip>
          <q-menu>
            <q-list dense style="min-width: 240px">
              <q-item clickable v-close-popup @click="copyChapter">
                <q-item-section>{{ store.t('Copy Chapter') }}</q-item-section>
              </q-item>
              <q-item clickable v-close-popup @click="bookmarkChapter">
                <q-item-section>{{ chapterBookmarked ? store.t('Remove chapter bookmark') : store.t('Bookmark Chapter') }}</q-item-section>
              </q-item>
              <q-item clickable v-close-popup @click="openChapterTool('Audio', 'Bible Audio')">
                <q-item-section>{{ store.t('Bible Audio') }}</q-item-section>
              </q-item>
              <q-item clickable v-close-popup @click="openChapterTool('Podcast', 'Bible Podcast')">
                <q-item-section>{{ store.t('Bible Podcast') }}</q-item-section>
              </q-item>
              <q-item clickable v-close-popup @click="openChapterTool('CompareChapter', 'Chapter Comparison')">
                <q-item-section>{{ store.t('Chapter Comparison') }}</q-item-section>
              </q-item>
              <q-item clickable v-close-popup @click="openChapterTool('Summary', 'Chapter Summary')">
                <q-item-section>{{ store.t('Chapter Summary') }}</q-item-section>
              </q-item>
              <q-item clickable v-close-popup @click="openChapterMap">
                <q-item-section>{{ store.t('Chapter Map') }}</q-item-section>
              </q-item>
              <q-item clickable v-close-popup @click="openChapterJourney">
                <q-item-section>{{ store.t('Chapter Journey') }}</q-item-section>
              </q-item>
              <q-item clickable v-close-popup @click="openChapterStudy">
                <q-item-section>{{ store.t('Chapter Study') }}</q-item-section>
              </q-item>
              <q-item clickable v-close-popup @click="openChapterTool('ChapterIndex', 'Chapter Indexes')">
                <q-item-section>{{ store.t('Chapter Indexes') }}</q-item-section>
              </q-item>
              <q-item clickable v-close-popup @click="openChapterNote">
                <q-item-section>{{ store.t('Chapter Note') }}</q-item-section>
              </q-item>
              <q-item clickable v-close-popup @click="addChapterToNotepad">
                <q-item-section>{{ store.t('Add to Notepad') }}</q-item-section>
              </q-item>
            </q-list>
          </q-menu>
        </q-btn>
        <q-btn flat dense round icon="format_list_bulleted" size="sm" @click="openVerseTools">
          <q-tooltip>{{ store.t('Verse Tools') }}</q-tooltip>
        </q-btn>
        <q-btn v-if="area === 1" flat dense round icon="search" size="sm">
          <q-tooltip>{{ store.t('Search selection') }}</q-tooltip>
          <q-menu>
            <q-list dense style="min-width: 220px">
              <q-item clickable v-close-popup @click="searchSelection('bible')">
                <q-item-section>{{ store.t('Search') }} {{ searchBibleCode() }}</q-item-section>
              </q-item>
              <q-item clickable v-close-popup @click="searchSelection('ot')">
                <q-item-section>{{ store.t('Search') }} {{ store.t('OT') }}</q-item-section>
              </q-item>
              <q-item clickable v-close-popup @click="searchSelection('nt')">
                <q-item-section>{{ store.t('Search') }} {{ store.t('NT') }}</q-item-section>
              </q-item>
              <q-item clickable v-close-popup @click="searchSelection('book')">
                <q-item-section>{{ store.t('Search') }} {{ store.bookName(tab.b, true) }}</q-item-section>
              </q-item>
            </q-list>
          </q-menu>
        </q-btn>
        <q-btn flat dense round icon="download" size="sm">
          <q-tooltip>{{ store.t('Download') }}</q-tooltip>
          <q-menu>
            <q-list dense>
              <q-item clickable v-close-popup @click="exportFile('txt')">
                <q-item-section>{{ store.t('Export TXT') }}</q-item-section>
              </q-item>
              <q-item clickable v-close-popup @click="exportFile('docx')">
                <q-item-section>{{ store.t('Export DOCX') }}</q-item-section>
              </q-item>
              <q-item clickable v-close-popup @click="exportFile('xlsx')">
                <q-item-section>{{ store.t('Export XLSX') }}</q-item-section>
              </q-item>
            </q-list>
          </q-menu>
        </q-btn>
      </template>
    </BibleSelector>

    <q-scroll-area
      class="col q-pa-md"
      :class="tab.id + '_scroll'"
      @touchstart.passive="onSwipeStart"
      @touchend.passive="onSwipeEnd"
    >
      <div
        v-if="htmlContent"
        :class="[tab.id + '_chapter', 'bm-chapter']"
        :data-bm-original="isOriginalChapterBible(tab.bible || '') ? '1' : '0'"
        :data-bm-heb="tab.b < 40 && !isLXXBible(tab.bible || '') ? '1' : '0'"
        :data-bm-bible="tab.bible || store.settings.primary_bible || 'NET'"
        :data-bm-book="tab.b"
        :data-bm-chapter="tab.c"
        v-html="htmlContent"
      />
      <div v-if="htmlContent" class="row justify-center q-gutter-sm q-pt-lg bm-chapter-end">
        <q-btn outline no-caps icon="chevron_left" :label="store.t('Prev Chapter')" @click="selector?.prevChapter()" />
        <q-btn outline no-caps icon-right="chevron_right" :label="store.t('Next Chapter')" @click="selector?.nextChapter()" />
      </div>
      <div v-else class="text-grey text-center q-pa-xl">
        {{ store.resources.data_available ? store.t('No content found for this chapter.') : store.t('Please place Bible data in ~/biblemate/data/ or configure a custom data folder in Settings.') }}
      </div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'
import { requestVerseMenu, scrollToVerse, selectionForSearch } from '../../composables/useBibleEvents'
import { setupSyncScrollForActiveTabs } from '../../composables/useSyncScroll'
import BibleSelector from '../common/BibleSelector.vue'
import { isOriginalChapterBible, originalBibleOrder, readerTitle, searchableBible } from '../../utils/bibleOptions'
import { decorateLXXWords, decorateReverseInterlinear, isLXXAlternate, isLXXBible, lxxMinConf, setLXXPairs, type LXXMappedVerse, type LXXPair, type RevGloss } from '../../composables/lxxHighlight'

const props = defineProps<{
  tab: TabItem
  area: 1 | 2
}>()

const store = useAppStore()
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
const $q = useQuasar()
const selector = ref<{ prevChapter: () => void; nextChapter: () => void } | null>(null)
let swipeStartX = 0
let swipeStartY = 0
let swipeStartTime = 0

function onSwipeStart(ev: TouchEvent) {
  if (ev.touches.length !== 1) return
  swipeStartX = ev.touches[0].clientX
  swipeStartY = ev.touches[0].clientY
  swipeStartTime = Date.now()
}

function onSwipeEnd(ev: TouchEvent) {
  if (!swipeStartTime || ev.changedTouches.length !== 1) return
  const dt = Date.now() - swipeStartTime
  swipeStartTime = 0
  if (dt > 600) return
  const sel = window.getSelection()
  if (sel && !sel.isCollapsed && sel.toString().trim()) return
  const dx = ev.changedTouches[0].clientX - swipeStartX
  const dy = ev.changedTouches[0].clientY - swipeStartY
  if (Math.abs(dx) >= 75 && Math.abs(dx) > Math.abs(dy) * 1.8) {
    if (dx < 0) selector.value?.nextChapter()
    else selector.value?.prevChapter()
  }
}
const htmlContent = ref('')
const loadedChapter = ref('')
const bookHasNote = ref(false)
const chapterHasNote = ref(false)
const hasStudyArticle = ref(false)
let chapterLoad = 0
let originalLookupWarmed = false

function chapterKeyNow() {
  const bible = props.tab.bible || store.settings.primary_bible || 'NET'
  return `${bible}:${props.tab.b}:${props.tab.c}`
}

function chapterScroller() {
  return document.querySelector(`.${props.tab.id}_scroll .q-scrollarea__container`) as HTMLElement | null
}

async function afterPaint() {
  await nextTick()
  await new Promise<void>((resolve) => requestAnimationFrame(() => requestAnimationFrame(() => resolve())))
}

async function alignSeptuagintVerse() {
  if (props.area !== 2 || !store.syncScrollEnabled) return false
  const leader = store.activeTab1
  if (!leader) return false
  const row = store.area2Tabs.find((t) => t.id === props.tab.id)
  if (!row) return false
  const mine = row.bible || ''
  const theirs = leader.bible || store.currentBible
  if (isLXXBible(mine) === isLXXBible(theirs)) return false
  if ((leader.b || 0) < 1 || (leader.b || 0) > 39) return false
  const leaderVerse = leader.v === 0 ? 0 : (leader.v || 1)
  const rowVerse = row.v === 0 ? 0 : (row.v || 1)
  if (row.b !== leader.b || row.c !== leader.c || rowVerse !== leaderVerse) return false
  const mapped = await callGo<LXXMappedVerse>(
    'GetLXXMappedVerse',
    leader.b,
    leader.c,
    leaderVerse,
    isLXXBible(theirs),
    isLXXAlternate(isLXXBible(mine) ? mine : theirs),
    lxxMinConf(store.settings.lxx_pair_min_conf),
  )
  if (!mapped?.chapter || !mapped.verse) return false
  if (mapped.chapter === row.c && mapped.verse === rowVerse) return false
  const chapterChanged = mapped.chapter !== row.c
  row.c = mapped.chapter
  row.v = mapped.verse
  row.label = `${mine} ${store.bookName(leader.b)} ${mapped.chapter}`
  return chapterChanged
}

async function loadChapter() {
  const gen = ++chapterLoad
  if (await alignSeptuagintVerse()) return
  const bible = props.tab.bible || store.settings.primary_bible || 'NET'
  const chapterKey = `${bible}:${props.tab.b}:${props.tab.c}`
  const chapterChanged = loadedChapter.value !== chapterKey
  const verseAtStart = props.tab.v
  const keptTop = !chapterChanged ? (chapterScroller()?.scrollTop || 0) : 0
  const html = await callGo<string>('GetBibleChapterHTML', bible, props.tab.b, props.tab.c)
  if (gen !== chapterLoad) return
  loadedChapter.value = chapterKey
  htmlContent.value = html || ''
  if (!originalLookupWarmed && (originalBibleOrder.includes(bible) || /AHGB|ARLXX|BHS|OGNT|LXX|SBL|WLC|OHGB/i.test(bible))) {
    originalLookupWarmed = true
    void callGo('WarmOriginalLookup').catch(() => {})
  }
  if (props.tab.b >= 1 && props.tab.b <= 39) {
    const conf = lxxMinConf(store.settings.lxx_pair_min_conf)
    const pairs = (await callGo<LXXPair[]>('GetLXXHebrewPairs', props.tab.b, props.tab.c, conf)) || []
    if (gen !== chapterLoad) return
    setLXXPairs(props.tab.b, props.tab.c, conf, pairs)
  }
  const noted = (await callGo<string[]>('GetChapterNotesVerses', props.tab.b, props.tab.c)) || []
  if (gen !== chapterLoad) return
  // Chapter 0 verse 0 is the book note. The book button already shows it.
  chapterHasNote.value = props.tab.c > 0 && noted.includes('0')
  bookHasNote.value = await callGo<boolean>('HasBookNote', props.tab.b)
  if (gen !== chapterLoad) return
  hasStudyArticle.value = await callGo<boolean>('HasStudyArticle', bible, props.tab.b)
  if (gen !== chapterLoad) return
  await afterPaint()
  if (gen !== chapterLoad) return
  const root = chapterScroller()
  if (!chapterChanged && props.tab.v === verseAtStart) {
    if (root) root.scrollTop = keptTop
  } else if (props.tab.v > 1 || props.tab.v === 0) {
    scrollPaneTo(props.tab.v)
  } else if (root) {
    root.scrollTop = 0
  }
  setupSyncScrollForActiveTabs()
  decorateLXXWords(paneChapter(), store.settings.lxx_show_mapped_words === true)
  const revRoot = paneChapter()
  if (store.settings.reverse_interlinear === true) {
    const forms = (await callGo<RevGloss[]>('GetReverseInterlinear', bible, props.tab.b, props.tab.c)) || []
    if (gen !== chapterLoad) return
    decorateReverseInterlinear(revRoot, forms, true, bible)
  } else {
    decorateReverseInterlinear(revRoot, [], false)
  }
}

function onNavigate(p: { bible: string; b: number; c: number; v: number }) {
  if (props.area === 1) {
    store.openInArea1(p.bible, p.b, p.c, p.v)
  } else {
    store.openInArea2(readerTitle(p.bible), {
      bible: p.bible,
      b: p.b,
      c: p.c,
      v: p.v,
      label: `${p.bible} ${store.bookName(p.b)} ${p.c}`,
    })
  }
}

function onVerseSelect(v: number) {
  store.selectVerse(props.tab.id, v)
  if (props.area === 1 || !store.syncScrollEnabled) return
  const bible = store.activeTab1
  if (bible && bible.b === props.tab.b && bible.c === props.tab.c) store.selectVerse(bible.id, v)
}

function paneChapter() {
  return document.querySelector(`.${props.tab.id}_chapter`)
}

function scrollPaneTo(v: number) {
  const root = paneChapter()
  const id = `v${props.tab.b}.${props.tab.c}.${v}`
  const el = root?.querySelector(`[id="${id}"]`) as HTMLElement | null
  const scroller = chapterScroller()
  if (el && scroller) {
    const top = el.getBoundingClientRect().top - scroller.getBoundingClientRect().top + scroller.scrollTop
    scroller.scrollTop = Math.max(0, top - 8)
    el.classList.add('verse-flash')
    window.setTimeout(() => el.classList.remove('verse-flash'), 1800)
    return
  }
  scrollToVerse(id, root)
}

watch(
  () => props.tab.v,
  (v) => {
    if (!htmlContent.value || v == null || v < 0) return
    if (loadedChapter.value !== chapterKeyNow()) return
    scrollPaneTo(v)
  },
)

function searchBibleCode() {
  const installed = (store.resources.bibles || []).filter((name) => !originalBibleOrder.includes(name))
  return searchableBible(props.tab.bible || store.currentBible, installed, store.settings.primary_bible || 'NET')
}

function searchWords() {
  const picked = selectionForSearch()
  if (picked) return picked
  const verses = [...store.area2Tabs].reverse().find((tab) => tab.title === 'Verses' && (tab.query || '').trim())
  const raw = verses?.query || ''
  const idx = raw.indexOf(':::')
  return (idx >= 0 ? raw.slice(idx + 3) : raw).trim()
}

function searchSelection(kind: 'bible' | 'ot' | 'nt' | 'book') {
  const bible = searchBibleCode()
  const words = searchWords()
  let head = `${bible},ALL`
  if (kind === 'ot') head = `${bible},OT`
  else if (kind === 'nt') head = `${bible},NT`
  else if (kind === 'book') head = `${bible},${store.bookName(props.tab.b, true)}`
  store.openInArea2('Verses', {
    bible,
    b: props.tab.b,
    c: props.tab.c,
    v: props.tab.v === 0 ? 0 : (props.tab.v || 1),
    query: words ? `${head}:::${words}` : `${head}:::`,
    label: store.t('Verses'),
  }, true)
}

function openVerseTools() {
  const root = document.querySelector(`.${props.tab.id}_chapter`) as HTMLElement | null
  const verse = props.tab.v === 0 ? 0 : (props.tab.v || 1)
  requestVerseMenu(props.tab.b, props.tab.c, verse, props.tab.bible || store.currentBible, root)
}

function openParallelInArea2() {
  const pri = store.settings.primary_bible || 'NET'
  const sec = store.settings.secondary_bible || 'KJV'
  const active = props.tab.bible || store.currentBible
  const target = active === pri ? sec : pri
  store.openInArea2(readerTitle(target), {
    bible: target,
    b: props.tab.b,
    c: props.tab.c,
    v: props.tab.v,
    label: `${target} ${store.bookName(props.tab.b)} ${props.tab.c}`,
  }, true)
}

function swapBibleVersions() {
  const tab1 = store.activeTab1
  const bible1 = tab1?.bible || store.currentBible
  const bible2 = props.tab.bible || store.settings.secondary_bible || 'KJV'
  if (bible1 === bible2) return
  const area1Verse = tab1?.v === 0 ? 0 : (tab1?.v || props.tab.v)
  store.openInArea1(bible2, tab1?.b || props.tab.b, tab1?.c || props.tab.c, area1Verse, false, false, false)
  store.openInArea2(readerTitle(bible1), {
    bible: bible1,
    b: props.tab.b,
    c: props.tab.c,
    v: props.tab.v,
    label: `${bible1} ${store.bookName(props.tab.b)} ${props.tab.c}`,
  }, false, false)
}

function chapterPlain() {
  const tmp = document.createElement('div')
  tmp.innerHTML = htmlContent.value
  tmp.querySelectorAll('.bm-note-mark').forEach((el) => el.remove())
  const verses = Array.from(tmp.querySelectorAll('verse'))
  const ref = `${store.bookName(props.tab.b, true)} ${props.tab.c}`
  if (!verses.length) {
    const text = (tmp.innerText || '').replace(/[ \t]+\n/g, '\n').trim()
    return text ? `# ${ref}\n\n${text}` : `# ${ref}`
  }
  const lines: string[] = []
  for (const verse of verses) {
    const vid = verse.querySelector('vid')
    const n = (vid?.textContent || '').trim()
    let heading = ''
    if (vid) {
      const range = document.createRange()
      range.setStart(verse, 0)
      range.setEndBefore(vid)
      heading = range.toString().replace(/\s+/g, ' ').trim()
      vid.remove()
    }
    const body = (verse.textContent || '').replace(/\s+/g, ' ').trim()
    if (heading) lines.push(heading)
    if (n && body) lines.push(`[${n}] ${body}`)
    else if (body) lines.push(body)
  }
  return `# ${ref}\n\n${lines.join('\n')}`
}

async function copyChapter() {
  const text = chapterPlain()
  try {
    await navigator.clipboard.writeText(text)
    $q.notify({ message: store.t('Chapter copied'), type: 'positive', timeout: 1200 })
  } catch {
    $q.notify({ message: store.t('Could not copy the chapter'), type: 'warning' })
  }
}

const chapterBookmarked = computed(() => store.isBookmarked(props.tab.b, props.tab.c, 0, props.tab.bible || store.currentBible))

function bookmarkChapter() {
  const added = store.addBookmark(props.tab.b, props.tab.c, 0, props.tab.bible || store.currentBible)
  $q.notify({ message: store.t(added ? 'Chapter bookmarked' : 'Bookmark removed'), type: added ? 'positive' : 'info', timeout: 1200 })
}

async function addChapterToNotepad() {
  const block = chapterPlain()
  const current = (await callGo<string>('GetNotepad')) || ''
  const sep = current && !current.endsWith('\n') ? '\n\n' : current ? '\n' : ''
  await callGo('SaveNotepad', `${current}${sep}${block}\n`)
  store.openInArea2('Notepad', { label: store.t('Notepad') }, true)
}

function openChapterTool(title: string, label: string, extra: Record<string, unknown> = {}) {
  store.openInArea2(title, {
    bible: props.tab.bible,
    b: props.tab.b,
    c: props.tab.c,
    v: props.tab.v,
    label: store.t(label),
    ...extra,
  }, true)
}

function openBookAnalysis() {
  openChapterTool('Analysis', 'Book Analysis', { query: '' })
}

function openChapterMap() {
  const ref = `${store.bookName(props.tab.b, true)} ${props.tab.c}`
  openChapterTool('Maps', 'Chapter Map', { query: `${ref}:1-180` })
}

function openChapterJourney() {
  const ref = `${store.bookName(props.tab.b, true)} ${props.tab.c}`
  openChapterTool('Journey', 'Chapter Journey', { query: ref, v: 0 })
}

function openStudy() {
  const name = store.bookName(props.tab.b)
  store.openInArea2('Study', {
    bible: props.tab.bible,
    b: props.tab.b,
    c: 0,
    v: 0,
    query: String(props.tab.b),
    label: `${name} ${store.t('Introduction')}`,
  }, true)
}

function openBookNote() {
  store.focusNotes({
    b: props.tab.b,
    c: 0,
    v: 0,
    label: `${store.bookName(props.tab.b)} ${store.t('Book Note')}`,
  })
}

function openChapterNote() {
  store.focusNotes({
    b: props.tab.b,
    c: props.tab.c,
    v: 0,
    label: `${store.bookName(props.tab.b)} ${props.tab.c} ${store.t('Chapter Note')}`,
  })
}

function openVerseNote() {
  store.focusNotes({
    b: props.tab.b,
    c: props.tab.c,
    v: props.tab.v || 1,
    label: `${store.bookName(props.tab.b)} ${props.tab.c}:${props.tab.v || 1} ${store.t('Verse Note')}`,
  })
}

function openAnalysis(section: string) {
  store.openInArea2('Analysis', {
    b: props.tab.b,
    c: props.tab.c,
    v: props.tab.v,
    query: section,
    label: `${store.bookName(props.tab.b)} · ${store.t(section)}`,
  }, true)
}

function openBookStudy() {
  store.openInArea2('MultiTool', {
    bible: props.tab.bible,
    b: props.tab.b,
    c: props.tab.c,
    v: props.tab.v,
    query: 'Book Study',
    label: store.t('Book Study'),
  }, true)
}

function openChapterStudy() {
  store.openInArea2('MultiTool', {
    bible: props.tab.bible,
    b: props.tab.b,
    c: props.tab.c,
    v: props.tab.v,
    query: 'Chapter Study',
    label: store.t('Chapter Study'),
  }, true)
}

async function exportFile(ext: 'txt' | 'docx' | 'xlsx') {
  const bible = props.tab.bible || store.currentBible
  const pack = await callGo<{ markdown: string; text: string; headers: string[]; rows: string[][]; sheet: string }>(
    'GetChapterExport',
    bible,
    props.tab.b,
    props.tab.c,
  )
  const name = `${bible}_${store.bookName(props.tab.b)}_${props.tab.c}`
  let saved = ''
  if (ext === 'xlsx') {
    if (!pack?.rows?.length) {
      $q.notify({ message: store.t('Nothing to export'), type: 'warning' })
      return
    }
    saved = await callGo<string>('ExportXLSX', name, pack.headers, pack.rows, pack.sheet)
  } else if (ext === 'docx') {
    saved = await callGo<string>('ExportDOCX', name, pack?.markdown || '')
  } else {
    saved = await callGo<string>('ExportTXT', name, pack?.text || '')
  }
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

watch(
  () => [
    props.tab.bible,
    props.tab.b,
    props.tab.c,
    store.settings.verse_highlights,
    store.settings.dark_mode,
    store.settings.notes,
    store.noteRevision,
    store.settings.opb_ot_trans1,
    store.settings.opb_ot_trans2,
    store.settings.opb_nt_trans1,
    store.settings.opb_nt_trans2,
    store.settings.odb_ot_trans,
    store.settings.odb_nt_trans,
    store.settings.arlxx_par_trans1,
    store.settings.arlxx_par_trans2,
    store.settings.arlxx_par_a_trans1,
    store.settings.arlxx_par_a_trans2,
    store.settings.lxx_pair_min_conf,
    store.settings.lxx_show_mapped_words,
    store.settings.reverse_interlinear,
  ],
  loadChapter,
  { deep: true }
)
onMounted(loadChapter)

defineExpose({ reload: loadChapter })
</script>
