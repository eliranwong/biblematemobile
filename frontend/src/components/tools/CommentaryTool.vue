<template>
  <div class="column full-height no-wrap">
    <div class="row items-center no-wrap q-gutter-xs q-pa-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-select
        v-model="selectedComm"
        :options="filteredComm"
        emit-value
        map-options
        use-input
        input-debounce="0"
        dense
        outlined
        options-dense
        :display-value="selectedComm"
        class="bm-one-line"
        style="width: 96px; min-width: 84px"
        @filter="filterComm"
        @update:model-value="chooseModule"
      />
      <q-input
        v-model="passage"
        dense
        outlined
        class="col"
        style="min-width: 72px"
        :placeholder="store.t('Enter bible verse reference(s) here...')"
        enterkeyhint="search"
        @keydown.enter.prevent="load(true)"
        @keyup.up="restoreLast"
        @focus="passageFocused = true"
        @blur="passageFocused = false; suggestOpen = false"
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
      <q-btn color="primary" dense icon="search" @click="load(true)">
        <q-tooltip>{{ store.t('Search') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="download" size="sm">
        <q-tooltip>{{ store.t('Export Commentary') }}</q-tooltip>
        <q-menu>
          <q-list dense>
            <q-item clickable v-close-popup @click="copyCommentary">
              <q-item-section>{{ store.t('Copy') }}</q-item-section>
            </q-item>
            <q-item clickable v-close-popup @click="exportFile('txt')">
              <q-item-section>{{ store.t('Export Commentary') }}</q-item-section>
            </q-item>
            <q-item clickable v-close-popup @click="exportFile('docx')">
              <q-item-section>DOCX</q-item-section>
            </q-item>
          </q-list>
        </q-menu>
      </q-btn>
    </div>
    <div v-if="quickMods.length" class="row items-center q-gutter-xs q-px-xs q-py-xs">
      <q-chip
        v-for="mod in quickMods"
        :key="mod"
        clickable
        dense
        :outline="mod !== selectedComm"
        :color="mod === selectedComm ? 'primary' : undefined"
        :text-color="mod === selectedComm ? 'white' : undefined"
        @click="pickModule(mod)"
      >
        {{ chipLabel(mod) }}
      </q-chip>
    </div>
    <q-scroll-area ref="readerScroll" class="col q-pa-md">
      <div v-if="html" class="bm-study-html" v-html="html" />
      <div v-else class="text-grey text-center q-pa-lg">{{ store.t('No entry found.') }}</div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { marked } from 'marked'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'
import { bookNameSuggestions } from '../../utils/bookSuggest'

const commentaryTitles: Record<string, string> = {
  AIC: 'AI Commentary (English)',
  AICTC: 'AI 註釋（繁體）',
  AICSC: 'AI 注释（简体）',
  Barnes: 'Notes on the Old and New Testaments (Barnes)',
  Benson: 'Commentary on the Old and New Testaments (Benson)',
  BI: 'Biblical Illustrator (Exell)',
  Brooks: 'Complete Summary of the Bible (Brooks)',
  Calvin: "John Calvin's Commentaries",
  Clarke: 'Commentary on the Bible (Clarke)',
  CBSC: 'Cambridge Bible for Schools and Colleges',
  CECNT: 'Critical and Exegetical Commentary on the NT (Meyer)',
  CGrk: 'Cambridge Greek Testament',
  CHP: 'Church Pulpit Commentary',
  CPBST: 'College Press Bible Study Textbook Series',
  EBC: "Expositor's Bible Commentary (Nicoll)",
  ECER: 'Commentary for English Readers (Ellicott)',
  EGNT: "Expositor's Greek New Testament",
  GCT: 'Greek Testament Commentary (Alford)',
  Gill: 'Exposition of the Entire Bible (Gill)',
  Henry: 'Exposition of the Old and New Testaments (Henry)',
  HH: 'Horæ Homileticæ (Simeon)',
  ICCNT: 'International Critical Commentary, NT',
  JFB: 'Jamieson, Fausset, and Brown',
  KD: 'Keil & Delitzsch',
  Lange: 'Lange Commentary',
  MacL: 'Expositions of Holy Scripture (MacLaren)',
  PHC: "Preacher's Complete Homiletical Commentary",
  Pulpit: 'Pulpit Commentary',
  Rob: 'Word Pictures in the New Testament (Robertson)',
  Spur: "Spurgeon's Expositions",
  Vincent: 'Word Studies in the New Testament (Vincent)',
  Wesley: "John Wesley's Notes",
  Whedon: 'Whedon Commentary',
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()
const selectedComm = ref(defaultModule())
const filteredComm = ref<{ label: string; value: string }[]>([])
const passage = ref('')
const passageFocused = ref(false)
const suggestOpen = ref(false)
const bookSuggestions = computed(() => bookNameSuggestions(store.booksData.abbrev, store.settings.ui_language, passage.value))
watch(bookSuggestions, (rows) => { suggestOpen.value = passageFocused.value && rows.length > 0 })
function pickBook(name: string) {
  passage.value = name
  suggestOpen.value = false
}
const lastPassage = ref('')
const html = ref('')
const readerScroll = ref<{ setScrollPosition?: (axis: 'vertical' | 'horizontal', offset: number, duration?: number) => void } | null>(null)
function scrollStudyTop() {
  void nextTick(() => readerScroll.value?.setScrollPosition?.('vertical', 0, 0))
}
const aiModules = new Set(['AIC', 'AICTC', 'AICSC'])

function commentaryName(code: string) {
  const fromLibrary = store.resources.commentary_names?.[code]
  if (fromLibrary && fromLibrary !== code) return fromLibrary
  return commentaryTitles[code] || ''
}

function moduleOptions() {
  return (store.resources.commentaries || []).map((code) => {
    const name = commentaryName(code)
    return { label: name ? `${code} — ${name}` : code, value: code }
  })
}

function defaultModule() {
  const list = store.resources.commentaries || []
  const fav = store.settings.favorite_commentary
  if (fav && list.includes(fav)) return fav
  const lang = store.settings.ui_language
  const ai = lang === 'tc' ? 'AICTC' : lang === 'sc' ? 'AICSC' : 'AIC'
  if (list.includes(ai)) return ai
  return list[0] || 'AIC'
}

function filterComm(val: string, update: (fn: () => void) => void) {
  update(() => {
    const q = val.trim().toLowerCase()
    const all = moduleOptions()
    filteredComm.value = q ? all.filter((opt) => opt.label.toLowerCase().includes(q) || opt.value.toLowerCase().includes(q)) : all
  })
}

function defaultPassage() {
  return `${store.bookName(props.tab.b, true)} ${props.tab.c}:${props.tab.v || 1}`
}

function applyQuery(raw: string) {
  const text = raw.trim()
  const idx = text.indexOf(':::')
  if (idx > 0) {
    const head = text.slice(0, idx).trim().toLowerCase()
    const match = (store.resources.commentaries || []).find((code) => code.toLowerCase() === head)
    if (match) {
      selectedComm.value = match
      return text.slice(idx + 3).trim()
    }
  }
  return text
}

const quickMods = computed(() => {
  const installed = new Set(store.resources.commentaries || [])
  const lang = store.settings.ui_language
  const ai = lang === 'tc' ? 'AICTC' : lang === 'sc' ? 'AICSC' : 'AIC'
  const saved = ((store.settings.favorite_commentaries || []) as string[]).filter((m) => installed.has(m))
  const preferred = saved.length ? saved : [ai, 'CBSC', 'BI']
  const out: string[] = []
  for (const mod of preferred) {
    if (installed.has(mod) && !out.includes(mod)) out.push(mod)
  }
  if (selectedComm.value && installed.has(selectedComm.value) && !out.includes(selectedComm.value)) out.unshift(selectedComm.value)
  return out.slice(0, 6)
})

function chipLabel(mod: string) {
  const lang = store.settings.ui_language
  const ai = lang === 'tc' ? 'AICTC' : lang === 'sc' ? 'AICSC' : 'AIC'
  if (mod === ai) return store.t('AI Commentary')
  return mod
}

function pickModule(mod: string) {
  if (mod === selectedComm.value) return
  selectedComm.value = mod
  chooseModule()
}

function chooseModule() {
  store.settings.favorite_commentary = selectedComm.value
  store.saveSettings()
  load(true)
}

function restoreLast() {
  if (!passage.value.trim() && lastPassage.value) passage.value = lastPassage.value
}

async function load(scroll = false) {
  const q = passage.value.trim() || defaultPassage()
  if (passage.value.trim()) lastPassage.value = passage.value.trim()
  const rows = (await callGo<{ b: number; c: number; v: number }[]>('CommentaryPassages', q)) || []
  const targets = rows.length ? rows : [{ b: props.tab.b, c: props.tab.c, v: props.tab.v }]
  const groups: { b: number; c: number; verses: number[] }[] = []
  for (const row of targets) {
    const last = groups[groups.length - 1]
    if (last && last.b === row.b && last.c === row.c) {
      if (!last.verses.includes(row.v)) last.verses.push(row.v)
      continue
    }
    groups.push({ b: row.b, c: row.c, verses: [row.v] })
  }
  const pieces: string[] = []
  for (const group of groups) {
    const raw = (await callGo<string>('GetCommentarySpan', selectedComm.value, group.b, group.c, group.verses)) || ''
    if (!raw.trim()) continue
    const body = aiModules.has(selectedComm.value)
      ? raw
          .split(/<hr\s*\/?>/i)
          .map((part) => marked.parse(part.trim()) as string)
          .join('<hr>')
      : raw
    const verses = group.verses.filter((v) => v > 0)
    const label = verses.length
      ? `${store.bookName(group.b, true)} ${group.c}:${verses.join(',')}`
      : `${store.bookName(group.b, true)} ${group.c}`
    pieces.push(groups.length > 1 ? `<h3>${label}</h3>${body}` : body)
  }
  html.value = pieces.join('<hr>')
  if (scroll) scrollStudyTop()
}

function commentaryPlain() {
  const tmp = document.createElement('div')
  tmp.innerHTML = html.value
  const plain = tmp.innerText.trim()
  const title = `# ${passage.value || 'Commentary'} (${selectedComm.value})`
  return plain ? `${title}\n\n${plain}` : ''
}

async function copyCommentary() {
  const text = commentaryPlain()
  if (!text) return
  try {
    await navigator.clipboard.writeText(text)
    $q.notify({ message: store.t('Commentary copied'), type: 'positive', timeout: 1200 })
  } catch {
    $q.notify({ message: store.t('Could not copy the commentary'), type: 'warning' })
  }
}

async function exportFile(ext: 'txt' | 'docx') {
  const text = commentaryPlain()
  if (!text) {
    $q.notify({ message: store.t('Nothing to export'), type: 'warning' })
    return
  }
  const name = `${selectedComm.value}_${passage.value || 'commentary'}`
  const saved = await callGo<string>(ext === 'docx' ? 'ExportDOCX' : 'ExportTXT', name, text)
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

watch(
  () => [props.tab.b, props.tab.c, props.tab.v, props.tab.query],
  () => {
    passage.value = applyQuery(props.tab.query || '') || defaultPassage()
    load(true)
  }
)
watch(() => store.settings.dark_mode, () => load())
onMounted(() => {
  filteredComm.value = moduleOptions()
  selectedComm.value = defaultModule()
  passage.value = applyQuery(props.tab.query || '') || defaultPassage()
  load()
})
</script>
