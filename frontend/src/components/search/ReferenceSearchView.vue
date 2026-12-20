<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-btn v-if="tab.title !== 'API'" flat dense round :icon="showEntries ? 'menu_open' : 'menu'" @click="showEntries = !showEntries">
        <q-tooltip>{{ store.t(showEntries ? 'Hide entries' : 'Show entries') }}</q-tooltip>
      </q-btn>
      <q-select v-if="tab.title === 'Lexicons'" v-model="selectedLex" :options="store.resources.lexicons" dense outlined style="width: 96px; min-width: 84px" @update:model-value="browseLexicon" />
      <q-select
        v-if="tab.title === 'Encyclopedias'"
        v-model="selectedEnc"
        :options="filteredEncs"
        emit-value
        map-options
        use-input
        input-debounce="0"
        dense
        outlined
        options-dense
        :display-value="selectedEnc"
        class="bm-one-line"
        style="width: 96px; min-width: 84px"
        @filter="filterEncs"
        @update:model-value="chooseEncyclopedia"
      />
      <q-input v-model="query" dense outlined :placeholder="searchPlaceholder" class="col" style="min-width: 110px" enterkeyhint="search" @keydown.enter.prevent="search" @keyup.up="restoreLast" @keydown="onSuggestKey">
        <template #append>
          <q-btn flat dense round size="sm" icon="history" @click="restoreLast">
            <q-tooltip>{{ store.t('Restore last entry') }}</q-tooltip>
          </q-btn>
        </template>
      </q-input>
      <q-btn color="primary" dense icon="search" :title="store.t('Search')" @click="search">
        <q-tooltip>{{ store.t('Search') }}</q-tooltip>
      </q-btn>
      <q-btn v-if="verseQuery" flat dense round icon="auto_stories" :title="store.t('Show All Verses')" @click="openVerses">
        <q-tooltip>{{ store.t('Show All Verses') }}</q-tooltip>
      </q-btn>
      <q-btn v-if="tab.title === 'Characters' && activeKey" flat dense round icon="hub" :title="store.t('Relationships')" @click="openRelations">
        <q-tooltip>{{ store.t('Relationships') }}</q-tooltip>
      </q-btn>
      <q-btn v-if="tab.title === 'Locations' && activeKey" flat dense round icon="map" :title="store.t('Maps')" @click="openPlaceMap">
        <q-tooltip>{{ store.t('Maps') }}</q-tooltip>
      </q-btn>
      <q-btn v-if="canExport" flat dense round icon="download">
        <q-tooltip>{{ store.t('Download') }}</q-tooltip>
        <q-menu>
          <q-list dense>
            <q-item clickable v-close-popup @click="exportArticle('txt')">
              <q-item-section>{{ store.t('Export TXT') }}</q-item-section>
            </q-item>
            <q-item v-if="tab.title !== 'Names'" clickable v-close-popup @click="exportArticle('docx')">
              <q-item-section>{{ store.t('Export DOCX') }}</q-item-section>
            </q-item>
            <q-item v-if="tab.title === 'Names'" clickable v-close-popup @click="exportNamesSheet">
              <q-item-section>{{ store.t('Export XLSX') }}</q-item-section>
            </q-item>
          </q-list>
        </q-menu>
      </q-btn>
    </div>
    <div v-if="suggestions.length" ref="suggestListEl" class="q-px-xs q-pb-xs">
      <q-list dense bordered class="bm-suggest rounded-borders">
        <q-item
          v-for="(item, i) in suggestions"
          :key="item.key + i"
          clickable
          :active="i === suggestIndex"
          active-class="bg-primary text-white"
          @mousedown.prevent
          @click="pickSuggestion(item)"
        >
          <q-item-section class="ellipsis">{{ item.label }}</q-item-section>
        </q-item>
      </q-list>
    </div>

    <q-scroll-area v-if="tab.title === 'API'" class="col q-pa-md">
      <div v-if="detailHtml" class="bm-study-html" v-html="detailHtml" />
    </q-scroll-area>
    <div v-else class="row col no-wrap bm-entry-pane" :class="{ 'bm-entries-open': showEntries }" style="min-height: 0">
      <div v-show="showEntries" class="column bm-entry-list" style="width: 280px; min-width: 200px; min-height: 0; border-right: 1px solid rgba(128,128,128,0.25)">
        <q-scroll-area class="col">
          <div v-if="query.trim() && items.length" class="text-caption text-grey q-px-sm q-pt-xs">{{ items.length }} {{ store.t('results') }}</div>
          <q-list dense separator>
            <q-item
              v-for="item in items"
              :key="item.key"
              clickable
              :active="activeKey === item.key"
              active-class="bg-primary text-white"
              @click="selectItem(item)"
            >
              <q-item-section>{{ item.label }}</q-item-section>
              <q-item-section v-if="tab.title === 'Names'" side>
                <div class="row no-wrap">
                  <q-btn flat dense round size="sm" icon="manage_search" :color="activeKey === item.key ? 'white' : undefined" @click.stop>
                    <q-tooltip>{{ store.t('Search') }}</q-tooltip>
                    <q-menu>
                      <q-list dense>
                        <q-item v-for="tool in nameTools" :key="tool.id" clickable v-close-popup @click="openNameIn(tool.id, item.label)">
                          <q-item-section>{{ store.t(tool.label) }}</q-item-section>
                        </q-item>
                      </q-list>
                    </q-menu>
                  </q-btn>
                  <q-btn flat dense round size="sm" icon="close" :color="activeKey === item.key ? 'white' : undefined" @click.stop="removeName(item)">
                    <q-tooltip>{{ store.t('Remove') }}</q-tooltip>
                  </q-btn>
                </div>
              </q-item-section>
            </q-item>
          </q-list>
          <div v-if="browseMore" class="q-pa-sm">
            <q-btn flat dense no-caps color="primary" :label="store.t('More...')" @click="moreEntries" />
          </div>
        </q-scroll-area>
      </div>
      <q-scroll-area class="col q-pa-md" style="min-width: 0">
          <div v-if="location && location.lat" class="relative-position q-mb-sm">
            <div ref="locMapEl" class="bm-leaflet" style="height: 280px" />
            <q-btn class="absolute-top-right q-ma-sm" style="z-index: 500" round dense color="primary" icon="center_focus_strong" @click="restoreMapCenter">
              <q-tooltip>{{ store.t('Restore Center') }}</q-tooltip>
            </q-btn>
          </div>
          <div v-if="seeTarget" class="bm-study-html">
            <component :is="'ref'" @click="jumpToName(seeTarget)">{{ detailHtml }}</component>
          </div>
          <div v-else-if="detailHtml" class="bm-study-html" v-html="detailHtml" />
          <div v-if="verseQuery || (tab.title === 'Characters' && activeKey) || (tab.title === 'Locations' && activeKey)" class="row justify-center q-gutter-sm q-mt-md">
            <q-btn v-if="verseQuery" color="primary" no-caps icon="auto_stories" size="lg" rounded :label="store.t('Show All Verses')" @click="openVerses" />
            <q-btn v-if="tab.title === 'Characters' && activeKey" color="primary" no-caps icon="hub" size="lg" rounded :label="store.t('Relationships')" @click="openRelations" />
            <q-btn v-if="tab.title === 'Locations' && activeKey" color="primary" no-caps icon="map" size="lg" rounded :label="store.t('Maps')" @click="openPlaceMap" />
          </div>
          <div v-else-if="!detailHtml" class="text-grey text-center q-pa-lg">{{ store.t('Select an entry to view details.') }}</div>
      </q-scroll-area>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onActivated, onMounted, onUnmounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'
import { marked } from 'marked'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'

interface StudyHit {
  path: string
  title: string
}
interface StudySearch {
  hits?: StudyHit[]
  similar?: boolean
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()
const query = ref(props.tab.query || '')
const lastQuery = ref('')
interface SuggestItem { key: string; label: string; extra?: string }
const suggestions = ref<SuggestItem[]>([])
const suggestIndex = ref(0)
const suggestListEl = ref<HTMLElement | null>(null)
const suggestTools = new Set(['Lexicons', 'Dictionaries', 'Encyclopedias', 'Topics', 'Characters', 'Locations'])
let suggestTimer = 0
let suppressSuggest = false
const selectedLex = ref(initialLexicon())
const selectedEnc = ref(store.settings.favorite_encyclopedia || 'ISB')
const encyclopediaOptions = computed(() => {
  const names = store.resources.encyclopedias || {}
  return Object.keys(names).sort().map((code) => {
    const name = names[code]
    return { label: name && name !== code ? `${code} — ${name}` : code, value: code }
  })
})
const filteredEncs = ref<{ label: string; value: string }[]>([])
function filterEncs(val: string, update: (fn: () => void) => void) {
  update(() => {
    const q = val.trim().toLowerCase()
    filteredEncs.value = q
      ? encyclopediaOptions.value.filter((opt) => opt.label.toLowerCase().includes(q) || opt.value.toLowerCase().includes(q))
      : encyclopediaOptions.value
  })
}
watch(encyclopediaOptions, (opts) => {
  filteredEncs.value = opts
}, { immediate: true })
function chooseEncyclopedia() {
  if (selectedEnc.value && store.settings.favorite_encyclopedia !== selectedEnc.value) {
    store.settings.favorite_encyclopedia = selectedEnc.value
    store.saveSettings()
  }
  void search()
}
const items = ref<{ key: string; label: string; extra?: any }[]>([])
const browseMore = ref(false)
const lexiconPage = 80
const activeKey = ref('')
const detailHtml = ref('')
interface LocationArticle { html: string; name: string; lat: number; lng: number }
const location = ref<LocationArticle | null>(null)
const locMapEl = ref<HTMLElement | null>(null)
let locMap: L.Map | null = null
let locCenter: L.LatLngExpression | null = null
let locZoom = 9
const searchPlaceholder = computed(() => {
  switch (props.tab.title) {
    case 'Dictionaries': return store.t('Search Bible dictionaries')
    case 'Topics': return store.t('Search for a bible topic')
    case 'Locations':
    case 'Maps': return store.t('Search for a bible location')
    case 'Characters': return store.t('Search for a bible character')
    case 'Names': return store.t('Search for a name or meaning')
    case 'Promises': return store.t('Search for bible promises')
    case 'Parallels': return store.t('Search for parallel passages')
    case 'API': return '.help · verses:::John 3:16'
    case 'Lexicons': return `${store.t('Search')} ${selectedLex.value}`
    case 'Encyclopedias': {
      const name = store.resources.encyclopedias?.[selectedEnc.value]
      return `${store.t('Search')} ${name && name !== selectedEnc.value ? name : selectedEnc.value}`
    }
    default: return `${store.t('Search')} ${store.t(props.tab.title)}`
  }
})

function clearLocationMap() {
  locMap?.remove()
  locMap = null
  location.value = null
}

async function showLocationMap() {
  locMap?.remove()
  locMap = null
  await nextTick()
  const place = location.value
  if (!place?.lat || !locMapEl.value) return
  locCenter = [place.lat, place.lng]
  locZoom = 9
  locMap = L.map(locMapEl.value, { center: locCenter, zoom: locZoom })
  L.tileLayer(`${store.mediaBaseURL}/maptile/{z}/{x}/{y}.png`, {
    attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>',
    maxZoom: 19,
  }).addTo(locMap)
  const icon = L.divIcon({ className: 'bm-map-pin', html: '<span></span>', iconSize: [14, 14], iconAnchor: [7, 7] })
  const label = (place.name || store.t('Location')).replace(/[&<>"']/g, (ch) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[ch] || ch))
  const marker = L.marker([place.lat, place.lng], { icon }).addTo(locMap)
  marker.bindPopup(`<a href="#" class="bm-loc-open"><b>${label}</b></a>`)
  marker.on('popupopen', () => {
    const link = marker.getPopup()?.getElement()?.querySelector('a')
    if (!link) return
    link.onclick = (ev) => {
      ev.preventDefault()
      openPlaceMap()
    }
  })
  setTimeout(() => locMap?.invalidateSize(), 200)
}
const showEntries = ref(false)
const indexPrefixes = /^(BP|BL|HIT|NAV|TCR|TOR|TOP|AMT|BBD|BMC|BUC|CBA|DRE|EAS|FAU|FOS|HBN|MOR|PMD|SBD|USS|VNT|DAC|DCG|HAS|ISBE|ISB|KIT|MSC)\d+$/
const verseQuery = computed(() => {
  const q = (activeKey.value || query.value).trim()
  return indexPrefixes.test(q) ? q : ''
})

function installedLexicon(name: string) {
  const want = name.trim().toLowerCase()
  return (store.resources.lexicons || []).find((code) => code.toLowerCase() === want) || ''
}

function strongLexicon(q: string) {
  const id = q.trim()
  const upper = id.toUpperCase()
  if (/^E\d/.test(upper)) return installedLexicon('Morphology')
  if (/^L\d/.test(upper)) return installedLexicon('MorphologyLXX')
  if (upper.startsWith('BDBE')) return installedLexicon('BDBE')
  if (upper.startsWith('BDB')) return installedLexicon('BDB')
  for (const prefix of ['BDAG', 'HALOT', 'CHALOT', 'LSJ']) {
    if (upper.startsWith(prefix)) return installedLexicon(prefix)
  }
  if (/^H\d/.test(upper)) return installedLexicon(store.settings.hebrew_lexicon || 'TBESH')
  if (/^G\d/.test(upper)) return installedLexicon(store.settings.greek_lexicon || 'TBESG')
  return ''
}

function initialLexicon() {
  const fav = store.settings.favorite_lexicon
  if (fav && installedLexicon(fav)) return fav
  if (installedLexicon('Morphology')) return 'Morphology'
  return store.settings.hebrew_lexicon || 'TBESH'
}

function rememberLexicon(name: string) {
  if (!name || store.settings.favorite_lexicon === name) return
  store.settings.favorite_lexicon = name
  store.saveSettings()
}

// Opening a Strong's number from the Bible uses the lexicon chosen in Settings.
function openingLexicon(q: string) {
  return strongLexicon(q)
}

// Pressing Enter follows the same id rules, including a lower-case number.
function enterLexicon(q: string, current: string) {
  const morph = new Set(['Morphology', 'MorphologyLXX', 'ConcordanceMorphology', 'ConcordanceBook'])
  const next = strongLexicon(q)
  if (!next || next === current) return ''
  if ((next === 'Morphology' || next === 'MorphologyLXX') && morph.has(current)) return ''
  return next
}

const canExport = computed(() => (props.tab.title === 'Names' ? items.value.length > 0 : !!detailHtml.value.trim()))
const seeTarget = computed(() => {
  if (props.tab.title !== 'Names') return ''
  const match = String(detailHtml.value || '').match(/^See (.+)$/)
  return match ? match[1].trim() : ''
})
const nameTools = [
  { id: 'Characters', label: 'Search: Characters' },
  { id: 'Locations', label: 'Search: Locations' },
  { id: 'Dictionaries', label: 'Search: Dictionaries' },
  { id: 'Encyclopedias', label: 'Search: Encyclopedias' },
]

function openNameIn(title: string, name: string) {
  store.openInArea2(title, { query: name, label: name }, true)
}

function jumpToName(name: string) {
  if (!name) return
  query.value = name
  void search()
}

function removeName(item: { key: string; label: string }) {
  const idx = items.value.findIndex((row) => row.key === item.key)
  if (idx < 0) return
  items.value.splice(idx, 1)
  if (activeKey.value === item.key) {
    const next = items.value[idx] || items.value[idx - 1]
    if (next) void selectItem(next)
    else {
      activeKey.value = ''
      detailHtml.value = ''
    }
  }
  $q.notify({ message: `${store.t('Removed')}: ${item.label}`, type: 'warning', timeout: 1200 })
}

function htmlPlain(html: string) {
  const tmp = document.createElement('div')
  tmp.innerHTML = html || ''
  return tmp.innerText.trim()
}

function exportBody() {
  if (props.tab.title === 'Names') {
    return items.value.map((item) => `${item.label}: ${String(item.extra || '').trim()}`).join('\n')
  }
  const title = items.value.find((item) => item.key === activeKey.value)?.label || query.value || props.tab.title
  const body = htmlPlain(detailHtml.value)
  return body ? `# ${title}\n\n${body}` : ''
}

async function exportArticle(fmt: 'txt' | 'docx') {
  const text = exportBody()
  if (!text) {
    $q.notify({ message: store.t('Nothing to export'), type: 'warning' })
    return
  }
  const name = `${props.tab.title}_${(activeKey.value || 'entry').replace(/[^\w\-]+/g, '_')}`
  const saved = await callGo<string>(fmt === 'docx' ? 'ExportDOCX' : 'ExportTXT', name, text)
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

async function exportNamesSheet() {
  const rows = items.value.map((item) => [item.label, String(item.extra || '').trim()])
  if (!rows.length) return
  const saved = await callGo<string>('ExportXLSX', 'BibleNames', ['Name', 'Meaning'], rows, 'Names')
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

function restoreMapCenter() {
  if (locMap && locCenter) locMap.setView(locCenter, locZoom)
}

function openRelations() {
  if (!activeKey.value) return
  const label = items.value.find((item) => item.key === activeKey.value)?.label || activeKey.value
  store.openInNextArea2('Relationships', { query: activeKey.value, label })
}

function openPlaceMap() {
  if (!activeKey.value) return
  const label = location.value?.name || activeKey.value
  store.openInNextArea2('Maps', { query: activeKey.value, label })
}

function openVerses() {
  if (!verseQuery.value) return
  store.openInArea2('Verses', { query: verseQuery.value, label: verseQuery.value }, true)
}

function studyKind() {
  if (props.tab.title === 'Topics') return 'exlbt'
  if (props.tab.title === 'Characters') return 'exlbp'
  return 'exlbl'
}

function appendHits(list: { key: string; label: string; extra?: string }[]) {
  const seen = new Set(items.value.map((item) => item.key))
  for (const hit of list) {
    if (!seen.has(hit.key)) items.value.push(hit)
  }
}

async function moreEntries() {
  const offset = items.value.length
  if (props.tab.title === 'Lexicons') {
    const term = query.value.trim()
    const list = term
      ? (await callGo<{ topic: string; label: string }[]>('SearchLexiconTopics', selectedLex.value, term, offset, lexiconPage)) || []
      : (await callGo<{ topic: string; label: string }[]>('ListLexiconTopics', selectedLex.value, '', offset, lexiconPage)) || []
    appendHits(list.map((x) => ({ key: x.topic, label: x.label || x.topic })))
    browseMore.value = list.length === lexiconPage
    return
  }
  let hits: StudyHit[] = []
  if (props.tab.title === 'Dictionaries') {
    hits = (await callGo<StudyHit[]>('ListDictionaryTitles', offset, lexiconPage)) || []
  } else if (props.tab.title === 'Encyclopedias') {
    hits = (await callGo<StudyHit[]>('ListEncyclopediaTitles', selectedEnc.value, offset, lexiconPage)) || []
  } else {
    hits = (await callGo<StudyHit[]>('ListEXLBTitles', studyKind(), offset, lexiconPage)) || []
  }
  const extra = props.tab.title === 'Dictionaries' || props.tab.title === 'Encyclopedias' ? undefined : studyKind()
  appendHits(hits.map((h) => ({ key: h.path, label: h.title ? `${h.title} · ${h.path}` : h.path, extra })))
  browseMore.value = hits.length === lexiconPage
}

function restoreLast() {
  if (!query.value.trim() && lastQuery.value) query.value = lastQuery.value
}

function noteSimilar(similar: boolean) {
  if (!similar) return
  $q.notify({
    message: store.t("We couldn't find an exact match. Please select one of these topics:"),
    type: 'info',
  })
}

async function browseLexicon(name?: string) {
  if (name) selectedLex.value = name
  rememberLexicon(selectedLex.value)
  await searchLexicon('browse')
}

async function searchLexicon(mode: 'open' | 'enter' | 'browse') {
  detailHtml.value = ''
  browseMore.value = false
  let q = query.value.trim()
  if (mode !== 'browse' && q.includes(':::')) {
    const [lx, tp] = q.split(':::')
    const named = lx ? installedLexicon(lx) : ''
    if (named) selectedLex.value = named
    query.value = tp || ''
    q = query.value.trim()
  } else if (mode === 'open' && q) {
    const module = openingLexicon(q)
    if (module) selectedLex.value = module
  }
  if (mode !== 'browse') rememberLexicon(selectedLex.value)
  if (!query.value.trim()) {
    const list = (await callGo<{ topic: string; label: string }[]>('ListLexiconTopics', selectedLex.value, '', 0, lexiconPage)) || []
    items.value = list.map((x) => ({ key: x.topic, label: x.label || x.topic }))
    browseMore.value = list.length === lexiconPage
    return
  }
  let list = (await callGo<{ topic: string; label: string }[]>('SearchLexiconTopics', selectedLex.value, query.value, 0, lexiconPage)) || []
  if (mode === 'enter' && list.length === 0) {
    const fallback = enterLexicon(q, selectedLex.value)
    if (fallback) {
      selectedLex.value = fallback
      rememberLexicon(selectedLex.value)
      list = (await callGo<{ topic: string; label: string }[]>('SearchLexiconTopics', selectedLex.value, query.value, 0, lexiconPage)) || []
    }
  }
  items.value = list.map((x) => ({ key: x.topic, label: x.label || x.topic }))
  browseMore.value = list.length === lexiconPage
  if (list.length > 0) await selectItem(items.value[0])
}

async function loadSuggestions(raw: string) {
  if (suppressSuggest || !suggestTools.has(props.tab.title)) {
    suggestions.value = []
    return
  }
  const term = raw.trim()
  if (term.length < 2 || term.includes(':::')) {
    suggestions.value = []
    return
  }
  let rows: SuggestItem[] = []
  if (props.tab.title === 'Lexicons') {
    const list = (await callGo<{ topic: string; label: string }[]>('SearchLexiconTopics', selectedLex.value, term, 0, 12)) || []
    rows = list.slice(0, 12).map((x) => ({ key: x.topic, label: x.label || x.topic }))
  } else if (props.tab.title === 'Dictionaries') {
    const found = (await callGo<StudySearch>('SearchDictionaryTitles', term, 12)) || {}
    if (!found.similar) {
      rows = (found.hits || []).slice(0, 12).map((h) => ({ key: h.path, label: h.title ? `${h.title} · ${h.path}` : h.path }))
    }
  } else if (props.tab.title === 'Encyclopedias') {
    const found = (await callGo<StudySearch>('SearchEncyclopediaTitles', selectedEnc.value, term, 12)) || {}
    if (!found.similar) {
      rows = (found.hits || []).slice(0, 12).map((h) => ({ key: h.path, label: h.title ? `${h.title} · ${h.path}` : h.path }))
    }
  } else {
    const tbl = props.tab.title === 'Topics' ? 'exlbt' : props.tab.title === 'Characters' ? 'exlbp' : 'exlbl'
    const found = (await callGo<StudySearch>('SearchEXLBTitles', tbl, term, 12)) || {}
    if (!found.similar) {
      rows = (found.hits || []).slice(0, 12).map((h) => ({ key: h.path, label: h.title ? `${h.title} · ${h.path}` : h.path, extra: tbl }))
    }
  }
  if (query.value.trim() !== term) return
  suggestions.value = rows
  suggestIndex.value = 0
}

function scrollSuggest() {
  const row = suggestListEl.value?.querySelectorAll('.q-item')[suggestIndex.value] as HTMLElement | undefined
  row?.scrollIntoView({ block: 'nearest' })
}

function onSuggestKey(e: KeyboardEvent) {
  if (!suggestions.value.length) return
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    suggestIndex.value = (suggestIndex.value + 1) % suggestions.value.length
    scrollSuggest()
  } else if (e.key === 'ArrowUp' && query.value.trim()) {
    e.preventDefault()
    suggestIndex.value = (suggestIndex.value - 1 + suggestions.value.length) % suggestions.value.length
    scrollSuggest()
  } else if (e.key === 'Tab') {
    const item = suggestions.value[suggestIndex.value]
    if (!item) return
    e.preventDefault()
    void pickSuggestion(item)
  } else if (e.key === 'Escape') {
    suggestions.value = []
  }
}

async function pickSuggestion(item: SuggestItem) {
  suppressSuggest = true
  suggestions.value = []
  window.clearTimeout(suggestTimer)
  const typed = props.tab.title === 'Lexicons' ? item.key : (item.label.split(' · ')[0] || item.key)
  query.value = typed
  if (!items.value.some((row) => row.key === item.key)) items.value.unshift(item)
  await selectItem(item)
  window.setTimeout(() => {
    suppressSuggest = false
  }, 300)
}

async function search() {
  suggestions.value = []
  detailHtml.value = ''
  browseMore.value = false
  const q = query.value.trim()
  if (q) lastQuery.value = q
  switch (props.tab.title) {
    case 'Lexicons': {
      await searchLexicon('enter')
      break
    }
    case 'Dictionaries': {
      let prefer = ''
      let term = q
      const sep = q.indexOf(':::')
      if (sep > 0) {
        prefer = q.slice(0, sep)
        term = q.slice(sep + 3).trim()
        query.value = term
      }
      if (!term) {
        const hits = (await callGo<StudyHit[]>('ListDictionaryTitles', 0, lexiconPage)) || []
        items.value = hits.map((h) => ({ key: h.path, label: h.title ? `${h.title} · ${h.path}` : h.path }))
        browseMore.value = hits.length === lexiconPage
        break
      }
      const direct = await callGo<string>('GetDictionaryEntry', term)
      if (direct && !prefer) {
        items.value = [{ key: term, label: term }]
        detailHtml.value = direct
        activeKey.value = term
        break
      }
      const found = (await callGo<StudySearch>('SearchDictionaryTitles', term, 0)) || {}
      const hits = found.hits || []
      items.value = hits.map((h) => ({ key: h.path, label: h.title ? `${h.title} · ${h.path}` : h.path }))
      noteSimilar(!!found.similar && hits.length > 0)
      if (found.similar && hits.length > 0) showEntries.value = true
      if (hits.length > 0 && !found.similar) {
        const wanted = prefer.toUpperCase()
        const pick = (wanted && items.value.find((item) => item.key.toUpperCase().startsWith(wanted))) || items.value[0]
        await selectItem(pick)
      }
      break
    }
    case 'Encyclopedias': {
      let table = selectedEnc.value
      let term = q
      if (q.includes(':::')) {
        const [t, p] = q.split(':::')
        table = t || table
        selectedEnc.value = table
        term = p || ''
        query.value = term
      }
      if (!term) {
        const hits = (await callGo<StudyHit[]>('ListEncyclopediaTitles', table, 0, lexiconPage)) || []
        items.value = hits.map((h) => ({ key: h.path, label: h.title ? `${h.title} · ${h.path}` : h.path }))
        browseMore.value = hits.length === lexiconPage
        break
      }
      const direct = term ? await callGo<string>('GetEncyclopediaEntry', table, term) : ''
      if (direct) {
        items.value = [{ key: term, label: term }]
        detailHtml.value = direct
        activeKey.value = term
        break
      }
      const found = (await callGo<StudySearch>('SearchEncyclopediaTitles', table, term, 0)) || {}
      const hits = found.hits || []
      items.value = hits.map((h) => ({ key: h.path, label: h.title ? `${h.title} · ${h.path}` : h.path }))
      noteSimilar(!!found.similar && hits.length > 0)
      if (found.similar && hits.length > 0) showEntries.value = true
      if (hits.length > 0 && !found.similar) await selectItem(items.value[0])
      break
    }
    case 'Topics':
    case 'Characters':
    case 'Locations':
    case 'Maps': {
      const tbl = props.tab.title === 'Topics' ? 'exlbt' : props.tab.title === 'Characters' ? 'exlbp' : 'exlbl'
      if (!q && props.tab.title !== 'Maps') {
        const hits = (await callGo<StudyHit[]>('ListEXLBTitles', tbl, 0, lexiconPage)) || []
        items.value = hits.map((h) => ({ key: h.path, label: h.title ? `${h.title} · ${h.path}` : h.path, extra: tbl }))
        browseMore.value = hits.length === lexiconPage
        break
      }
      const direct = q ? await callGo<string>('GetEXLBEntry', tbl, q) : ''
      const found = q ? (await callGo<StudySearch>('SearchEXLBTitles', tbl, q, 0)) || {} : {}
      const hits = found.hits || []
      items.value = hits.map((h) => ({ key: h.path, label: h.title ? `${h.title} · ${h.path}` : h.path, extra: tbl }))
      if (direct) {
        if (!items.value.some((i) => i.key === q)) items.value.unshift({ key: q, label: q, extra: tbl })
        await selectItem(items.value.find((i) => i.key === q)!)
      } else if (hits.length > 0 && !found.similar) {
        await selectItem(items.value[0])
      } else {
        noteSimilar(!!found.similar && hits.length > 0)
        if (found.similar && hits.length > 0) showEntries.value = true
      }
      break
    }
    case 'Names': {
      const res = (await callGo<Record<string, string>>('GetBibleNames', q)) || {}
      const locale = store.settings.ui_language === 'sc' ? 'zh-Hans' : store.settings.ui_language === 'tc' ? 'zh-Hant' : 'en'
      items.value = Object.keys(res)
        .map((k) => ({ key: k, label: k, extra: res[k] }))
        .sort((a, b) => a.label.localeCompare(b.label, locale))
      let namesSimilar = false
      if (!items.value.length && q) {
        const hits = (await callGo<StudyHit[]>('SearchBibleNames', q)) || []
        items.value = hits.map((h) => ({ key: h.path, label: h.path, extra: h.title }))
        namesSimilar = items.value.length > 0
        noteSimilar(namesSimilar)
        if (namesSimilar) showEntries.value = true
      }
      if (items.value.length > 0 && !namesSimilar) await selectItem(items.value[0])
      break
    }
    case 'Relationships': {
      const res = (await callGo<any[]>('GetPeopleRelationships', q)) || []
      items.value = res.map((r, i) => ({
        key: String(i),
        label: `${r.name} (${r.relationship})`,
        extra: `<b>${r.name}</b> — ${r.relationship} (Related Person ID: ${r.related_person_id})`,
      }))
      if (items.value.length > 0) await selectItem(items.value[0])
      break
    }
    case 'Promises':
    case 'Parallels': {
      const tbl = props.tab.title === 'Promises' ? 'PROMISES' : 'PARALLEL'
      const found = (await callGo<{ entries?: any[]; similar?: boolean }>('GetCollectionList', tbl, q)) || {}
      const list = found.entries || []
      items.value = list.map((e) => ({ key: `${e.tool}.${e.number}`, label: `${e.tool}.${e.number} ${e.topic}`, extra: e.passages }))
      noteSimilar(!!found.similar && list.length > 0)
      if (found.similar && list.length > 0) showEntries.value = true
      if (items.value.length > 0 && !found.similar) await selectItem(items.value[0])
      break
    }
    case 'API': {
      const md = await callGo<string>('ExecuteAPIQuery', q || '.help')
      detailHtml.value = marked.parse(md || '') as string
      break
    }
  }
  const meaningSearch = ['Dictionaries', 'Encyclopedias', 'Topics', 'Characters', 'Locations', 'Maps', 'Names', 'Promises', 'Parallels']
  if (q && !items.value.length && meaningSearch.includes(props.tab.title)) {
    $q.notify({ message: store.t('No matching articles. Meaning search uses the local paraphrase-multilingual model.'), type: 'warning' })
  }
}

async function selectItem(item: { key: string; label: string; extra?: any }) {
  activeKey.value = item.key
  if ($q.screen.width < 768) showEntries.value = false
  if (props.tab.title !== 'Locations' && props.tab.title !== 'Maps') clearLocationMap()
  switch (props.tab.title) {
    case 'Lexicons':
      detailHtml.value = await callGo<string>('GetLexiconEntry', selectedLex.value, item.key)
      break
    case 'Dictionaries':
      detailHtml.value = await callGo<string>('GetDictionaryEntry', item.key)
      break
    case 'Encyclopedias':
      detailHtml.value = await callGo<string>('GetEncyclopediaEntry', selectedEnc.value, item.key)
      break
    case 'Topics':
    case 'Characters':
      detailHtml.value = await callGo<string>('GetEXLBEntry', item.extra, item.key)
      break
    case 'Locations':
    case 'Maps': {
      const article = (await callGo<LocationArticle>('GetLocationArticle', item.key)) || { html: '', name: '', lat: 0, lng: 0 }
      location.value = article.lat || article.lng ? article : null
      detailHtml.value = article.html
      await showLocationMap()
      break
    }
    case 'Names':
    case 'Relationships':
      detailHtml.value = item.extra
      break
    case 'Promises':
    case 'Parallels': {
      const table = props.tab.title === 'Promises' ? 'PROMISES' : 'PARALLEL'
      const res = await callGo<{ topic?: string; verses?: { b: number; c: number; v: number; ref: string; content: string }[] }>('GetCollectionVerses', table, item.key, store.currentBible || store.windowBible())
      const verses = res?.verses || []
      const topic = (res?.topic || '').replace(/[&<>]/g, (ch) => (ch === '&' ? '&amp;' : ch === '<' ? '&lt;' : '&gt;'))
      const heading = topic ? `<div class="text-h6 q-mb-sm">${topic}</div>` : ''
      detailHtml.value = verses.length
        ? heading + verses.map((v) => `<div class="q-mb-sm"><ref onclick="emitEvent('bcv', [${v.b},${v.c},${v.v}]); return false;">${v.ref}</ref><br>${v.content}</div>`).join('')
        : heading + `<div class="text-grey">${store.t('No verses for this topic.')}</div>`
      break
    }
  }
}

watch(query, (val) => {
  window.clearTimeout(suggestTimer)
  suggestTimer = window.setTimeout(() => {
    void loadSuggestions(val)
  }, 180)
})
watch(() => store.settings.dark_mode, () => {
  const current = items.value.find((item) => item.key === activeKey.value)
  if (current) void selectItem(current)
})
watch(() => [props.tab.title, props.tab.query || ''] as const, (next, prev) => {
  if (prev && next[0] === prev[0] && next[1] === prev[1]) return
  suggestions.value = []
  const [title, nq] = next
  if (title === 'Lexicons') {
    query.value = nq
    void searchLexicon(nq ? 'open' : 'browse')
    return
  }
  if (nq) query.value = nq
  void search()
})
onMounted(() => {
  if (props.tab.title === 'Lexicons') {
    void searchLexicon(query.value.trim() ? 'open' : 'browse')
    return
  }
  void search()
})
onActivated(() => {
  setTimeout(() => locMap?.invalidateSize(), 50)
})
onUnmounted(() => {
  window.clearTimeout(suggestTimer)
  locMap?.remove()
  locMap = null
})
</script>

<style scoped>
.bm-suggest {
  max-height: 220px;
  overflow: auto;
  background: var(--bm-panel, #fff);
}
</style>
