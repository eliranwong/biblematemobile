<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs bm-minimal-hide">
      <q-btn flat dense round icon="chevron_left" @click="step(-1)">
        <q-tooltip>{{ store.t('Previous') }}</q-tooltip>
      </q-btn>
      <q-input v-model="passage" dense outlined style="min-width: 68px; flex: 1 1 90px; max-width: 240px" :placeholder="store.bookName(43, true) + (isChapter ? ' 3' : '')" enterkeyhint="go" @keydown.enter.prevent="jump" />
      <q-btn dense color="primary" icon="search" @click="jump">
        <q-tooltip>{{ store.t('Search') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="chevron_right" @click="step(1)">
        <q-tooltip>{{ store.t('Next') }}</q-tooltip>
      </q-btn>
      <q-input v-model="chipFilter" dense outlined clearable class="col" style="min-width: 90px; max-width: 220px" :placeholder="store.t('Type to filter')" />
      <q-space />
      <q-btn flat dense round icon="map" :title="store.t('Map these')" @click="openMap">
        <q-tooltip>{{ store.t('Map these') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="download" :title="store.t('Export Study Sheet')">
        <q-tooltip>{{ store.t('Export Study Sheet') }}</q-tooltip>
        <q-menu>
          <q-list dense>
            <q-item clickable v-close-popup @click="copySheet"><q-item-section>{{ store.t('Copy') }}</q-item-section></q-item>
            <q-item clickable v-close-popup @click="exportSheet"><q-item-section>{{ store.t('Export Study Sheet') }}</q-item-section></q-item>
          </q-list>
        </q-menu>
      </q-btn>
    </div>
    <q-scroll-area class="col q-pa-sm">
      <q-expansion-item
        v-model="mapOpen"
        icon="map"
        :label="mapLabel"
        header-class="bg-primary text-white text-weight-bold"
        expand-icon-class="text-white"
        class="bm-index-section q-mb-sm"
      >
        <div v-if="mapOpen">
          <div v-if="mapBusy" class="text-grey q-pa-sm">{{ store.t('Loading...') }}</div>
          <template v-else-if="pins.length">
            <div ref="mapEl" class="bm-leaflet" style="height: 320px" />
            <div class="text-caption text-grey q-pa-xs">{{ store.t('Click a place to open its article.') }}</div>
          </template>
          <div v-else class="text-grey q-pa-sm">{{ store.t('No entries found for this category.') }}</div>
        </div>
      </q-expansion-item>
      <q-expansion-item
        v-for="group in visibleGroups"
        :key="group.key"
        :model-value="!!sectionOpen[group.key]"
        :icon="group.icon"
        :label="groupHeading(group)"
        header-class="bg-primary text-white text-weight-bold"
        expand-icon-class="text-white"
        class="bm-index-section q-mb-sm"
        @update:model-value="openSection(group.key, $event)"
      >
        <div v-if="sectionOpen[group.key]" class="q-pa-sm">
          <div v-if="!sectionLoaded[group.key]" class="text-grey">{{ store.t('Loading...') }}</div>
          <template v-else>
          <div v-for="section in group.sections" :key="section.title || group.key" class="q-mb-xs">
            <div v-if="section.title" class="text-caption text-weight-bold text-secondary">{{ section.title }}</div>
            <q-chip
              v-for="chip in section.chips"
              :key="chip.id"
              clickable
              outline
              color="primary"
              :icon="group.icon"
              @click="openChip(group.key, chip)"
            >
              {{ chip.label || chip.id }}
            </q-chip>
          </div>
          <div v-if="group.chips.length === 0" class="text-grey">{{ store.t('No entries found for this category.') }}</div>
          </template>
        </div>
      </q-expansion-item>

      <q-expansion-item
        :model-value="!!sectionOpen.graph"
        icon="hub"
        :label="graphLabel"
        header-class="bg-primary text-white text-weight-bold"
        expand-icon-class="text-white"
        class="bm-index-section q-mb-sm"
        @update:model-value="openGraph"
      >
        <div v-if="sectionOpen.graph && !graphLoaded" class="text-grey q-pa-sm">{{ store.t('Loading...') }}</div>
        <template v-else-if="sectionOpen.graph && peopleGraph.people.length">
        <RelationGraph :nodes="peopleGraph.people" :links="peopleLinks" @select="openPersonId" />
        <div class="q-pa-sm">
          <q-input v-model="peopleFilter" dense outlined clearable :placeholder="store.t('Filter people or relationships')" class="q-mb-sm" />
          <div class="row q-gutter-xs q-mb-sm">
            <q-btn
              v-for="person in shownPeople"
              :key="person.id"
              dense
              no-caps
              outline
              :color="person.sex === 'F' ? 'pink' : 'primary'"
              :label="person.name"
              @click="openPerson(person)"
            />
          </div>
          <q-list v-if="shownEdges.length" dense separator>
            <q-item v-for="(edge, idx) in shownEdges" :key="idx">
              <q-item-section>
                <div>
                  <span class="cursor-pointer text-primary" @click="openPerson(personById(edge.from))">{{ personName(edge.from) }}</span>
                  <span class="text-grey"> {{ relLabel(edge.relationship) }} </span>
                  <span class="cursor-pointer text-primary" @click="openPerson(personById(edge.to))">{{ personName(edge.to) }}</span>
                </div>
              </q-item-section>
            </q-item>
          </q-list>
          <div v-else class="text-grey">{{ store.t('No relationship is recorded between these people.') }}</div>
        </div>
        </template>
        <div v-else-if="sectionOpen.graph" class="text-grey q-pa-sm">{{ store.t('No relationship is recorded between these people.') }}</div>
      </q-expansion-item>

      <q-expansion-item
        v-if="isChapter && chapterCollections.promises.length"
        :model-value="!!sectionOpen.promises"
        icon="verified"
        :label="`${store.t('Promises')} (${chapterCollections.promises.length})`"
        header-class="bg-primary text-white text-weight-bold"
        expand-icon-class="text-white"
        class="bm-index-section q-mb-sm"
        @update:model-value="sectionOpen.promises = $event"
      >
        <div v-if="sectionOpen.promises" class="q-pa-sm">
          <q-chip v-for="item in chapterCollections.promises" :key="'p' + item.key" clickable outline color="primary" icon="verified" @click="openCollection('Promises', item)">{{ item.topic }}</q-chip>
        </div>
      </q-expansion-item>
      <q-expansion-item
        v-if="isChapter && chapterCollections.parallels.length"
        :model-value="!!sectionOpen.parallels"
        icon="compare_arrows"
        :label="`${store.t('Parallels')} (${chapterCollections.parallels.length})`"
        header-class="bg-primary text-white text-weight-bold"
        expand-icon-class="text-white"
        class="bm-index-section q-mb-sm"
        @update:model-value="sectionOpen.parallels = $event"
      >
        <div v-if="sectionOpen.parallels" class="q-pa-sm">
          <q-chip v-for="item in chapterCollections.parallels" :key="'a' + item.key" clickable outline color="primary" icon="compare_arrows" @click="openCollection('Parallels', item)">{{ item.topic }}</q-chip>
        </div>
      </q-expansion-item>

      <q-expansion-item
        v-if="!vocabLoaded || vocab.top.length || vocab.rare.length"
        :model-value="!!sectionOpen.vocab"
        icon="analytics"
        :label="store.t(isChapter ? 'Chapter Vocabulary & Rare Words' : 'Book Vocabulary & Rare Words')"
        header-class="bg-primary text-white text-weight-bold"
        expand-icon-class="text-white"
        class="bm-index-section q-mb-sm"
        @update:model-value="openVocab"
      >
        <div v-if="sectionOpen.vocab" class="q-pa-sm">
          <div v-if="!vocabLoaded" class="text-grey">{{ store.t('Loading...') }}</div>
          <template v-else>
          <div class="row items-center q-mb-xs">
            <div class="text-caption text-weight-bold">{{ store.t(isChapter ? 'Top Chapter Lemmas' : 'Top Book Lemmas') }}</div>
            <q-space />
            <q-btn
              v-if="vocabDeck.length"
              outline
              dense
              no-caps
              size="sm"
              color="primary"
              icon="style"
              :label="`${store.t('Flashcards')} (${vocabDeck.length})`"
              @click="openFlashcards"
            />
          </div>
          <q-chip
            v-for="word in vocab.top"
            :key="'top-' + word.entry"
            clickable outline color="primary" icon="translate"
            @click="openLemma(word.entry)"
          >
            {{ word.lexeme || word.entry }} ({{ word.count }})<template v-if="word.gloss"> — {{ word.gloss }}</template>
          </q-chip>
          <div v-if="vocab.rare.length" class="text-caption text-weight-bold q-mt-sm q-mb-xs">{{ store.t(isChapter ? 'Rare-Lemma Words in Chapter (<= 3x in Bible)' : 'Rare-Lemma Words in Book (<= 3x in Bible)') }}</div>
          <q-chip
            v-for="word in vocab.rare"
            :key="'rare-' + word.entry"
            clickable
            :color="word.rare_count === 1 ? 'deep-orange' : 'amber-8'"
            text-color="white"
            icon="translate"
            @click="openLemma(word.entry)"
          >
            {{ word.lexeme || word.entry }} [{{ rarity(word.rare_count) }}]<template v-if="word.gloss"> — {{ word.gloss }}</template>
          </q-chip>
          </template>
        </div>
      </q-expansion-item>

      <q-expansion-item
        v-if="showTranslationVocab"
        :model-value="!!sectionOpen.translation"
        icon="translate"
        :label="store.t(isChapter ? 'Chapter Translation Vocabulary' : 'Book Translation Vocabulary')"
        header-class="bg-primary text-white text-weight-bold"
        expand-icon-class="text-white"
        class="bm-index-section q-mb-sm"
        @update:model-value="openTranslation"
      >
        <div v-if="sectionOpen.translation" class="q-pa-sm">
          <div v-if="!vocabLoaded" class="text-grey">{{ store.t('Loading...') }}</div>
          <template v-else>
          <q-toggle v-model="hideCommon" dense color="primary" :label="store.t('Hide common words')" class="q-mb-sm" />
          <div v-if="!vocab.matched" class="text-caption text-grey q-mb-xs">
            {{ store.t('Showing') }} {{ vocab.version }} ({{ vocabBible() }} {{ store.t('is not in tagged translations') }})
          </div>
          <div class="text-caption text-weight-bold q-mb-xs">{{ store.t(isChapter ? 'Key Words in Chapter' : 'Key Words in Book') }}</div>
          <q-chip
            v-for="word in shownTranslation"
            :key="'tr-' + word.word"
            clickable outline color="primary" icon="search"
            @click="searchWord(word.word)"
          >
            {{ word.word }} ({{ word.count }})
            <q-tooltip>{{ wordTip(word) }}</q-tooltip>
          </q-chip>
          <div v-if="vocab.translation_rare.length" class="text-caption text-weight-bold q-mt-sm q-mb-xs">{{ store.t(isChapter ? 'Rare Words in Chapter (<= 3x in Bible)' : 'Rare Words in Book (<= 3x in Bible)') }}</div>
          <q-chip
            v-for="word in vocab.translation_rare"
            :key="'trare-' + word.word"
            clickable
            :color="word.rare_count === 1 ? 'deep-orange' : 'amber-8'"
            text-color="white"
            icon="search"
            @click="searchWord(word.word)"
          >
            {{ word.word }} [{{ rarity(word.rare_count) }}]
            <q-tooltip>{{ wordTip(word) }}</q-tooltip>
          </q-chip>
          </template>
        </div>
      </q-expansion-item>
      <div v-if="isChapter" class="row items-center q-gutter-xs q-mt-md">
        <span class="text-caption text-secondary">{{ store.t('Chapter Tools') }}</span>
        <q-btn flat dense no-caps icon="volume_up" :label="store.t('Bible Audio')" @click="openChapterTool('Audio')" />
        <q-btn flat dense no-caps icon="podcasts" :label="store.t('Bible Podcast')" @click="openChapterTool('Podcast')" />
        <q-btn flat dense no-caps icon="compare" :label="store.t('Chapter Comparison')" @click="openChapterTool('CompareChapter')" />
        <q-btn flat dense no-caps icon="diamond" :label="store.t('Chapter Summary')" @click="openChapterTool('Summary')" />
        <q-btn flat dense no-caps icon="map" :label="store.t('Chapter Map')" @click="openChapterMap" />
        <q-btn flat dense no-caps icon="route" :label="store.t('Chapter Journey')" @click="openChapterJourney" />
        <q-btn flat dense no-caps icon="dashboard" :label="store.t('Chapter Study')" @click="openChapterTool('MultiTool', { query: 'Chapter Study', label: store.t('Chapter Study') })" />
        <q-btn flat dense no-caps icon="format_list_numbered" :label="store.t('Verse Indexes')" @click="openChapterTool('Indexes', { v: props.tab.v === 0 ? 0 : (props.tab.v || 1) })" />
        <q-btn flat dense no-caps icon="collections_bookmark" :label="store.t('Book Indexes')" @click="openChapterTool('BookIndex')" />
        <q-btn flat dense no-caps icon="edit_note" :label="store.t('Chapter Note')" @click="openChapterNote" />
      </div>
      <div v-else class="row items-center q-gutter-xs q-mt-md">
        <span class="text-caption text-secondary">{{ store.t('Book Tools') }}</span>
        <q-btn flat dense no-caps icon="timeline" :label="store.t('Bible Timelines')" @click="openBookTool('Timelines')" />
        <q-btn v-for="section in bookSections" :key="section.label" flat dense no-caps :icon="section.icon" :label="store.t(section.label)" @click="openBookTool('Analysis', { query: section.label })" />
        <q-btn flat dense no-caps icon="dashboard" :label="store.t('Book Study')" @click="openBookTool('MultiTool', { query: 'Book Study', label: store.t('Book Study') })" />
        <q-btn flat dense no-caps icon="list_alt" :label="store.t('Chapter Indexes')" @click="openBookTool('ChapterIndex', { c: props.tab.c === 0 ? 0 : (props.tab.c || 1), v: props.tab.v === 0 ? 0 : (props.tab.v || 1) })" />
        <q-btn flat dense no-caps icon="edit_note" :label="store.t('Book Note')" @click="openBookTool('Notes', { c: 0, v: 0, label: `${store.bookName(props.tab.b)} ${store.t('Book Note')}` })" />
      </div>
    </q-scroll-area>

    <!-- Hebrew/Greek Vocabulary Flashcards Dialog -->
    <q-dialog v-model="flashcardOpen">
      <q-card style="width: min(92vw, 420px); max-width: 92vw">
        <q-card-section class="row items-center q-pb-xs">
          <div class="text-subtitle1 text-weight-bold">{{ store.t('Vocabulary Flashcards') }}</div>
          <q-space />
          <span class="text-caption text-grey-6 q-mr-sm">{{ flashcardMastered.size }} / {{ flashcardQueue.length }}</span>
          <q-btn icon="close" flat round dense v-close-popup />
        </q-card-section>
        <q-linear-progress :value="flashcardQueue.length ? flashcardMastered.size / flashcardQueue.length : 0" color="positive" />
        <q-card-section v-if="currentFlashcard" class="column items-center text-center q-py-lg cursor-pointer" @click="flashcardFlipped = !flashcardFlipped">
          <div class="row items-center justify-center q-gutter-xs q-mb-sm">
            <heb v-if="isHebrewText(currentFlashcard.lexeme)">{{ currentFlashcard.lexeme }}</heb>
            <grk v-else-if="isGreekText(currentFlashcard.lexeme)">{{ currentFlashcard.lexeme }}</grk>
            <span v-else class="text-h5 text-weight-bold">{{ currentFlashcard.lexeme || currentFlashcard.entry }}</span>
            <q-btn
              v-if="currentFlashcard.lexeme"
              flat
              dense
              round
              size="sm"
              icon="volume_up"
              @click.stop="speakText(currentFlashcard.lexeme)"
            >
              <q-tooltip>{{ store.t('Pronounce') }}</q-tooltip>
            </q-btn>
          </div>
          <div v-if="!flashcardFlipped" class="text-caption text-grey-6 q-mt-sm">
            {{ store.t('Tap card to reveal gloss') }}
          </div>
          <div v-else class="column items-center q-gutter-xs q-mt-sm">
            <div class="text-body1 text-weight-medium">{{ currentFlashcard.gloss || '—' }}</div>
            <div class="row items-center q-gutter-xs">
              <q-chip clickable dense size="sm" outline color="primary" @click.stop="openLemma(currentFlashcard.entry); flashcardOpen = false">
                {{ currentFlashcard.entry }}
              </q-chip>
              <span class="text-caption text-grey-6">{{ currentFlashcard.count }}×</span>
            </div>
          </div>
        </q-card-section>
        <q-separator />
        <q-card-actions align="between">
          <q-btn flat dense no-caps color="warning" icon="replay" :label="store.t('Still Learning')" @click="markFlashcard(false)" />
          <span class="text-caption text-grey-6">{{ flashcardIdx + 1 }} / {{ flashcardQueue.length }}</span>
          <q-btn flat dense no-caps color="positive" icon="check" :label="store.t('Got It')" @click="markFlashcard(true)" />
        </q-card-actions>
      </q-card>
    </q-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onActivated, onMounted, onUnmounted, ref, watch } from 'vue'
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'
import { isOriginalChapterBible, renameBible } from '../../utils/bibleOptions'
import { isGreekText, isHebrewText, speakText } from '../../utils/tts'
import RelationGraph, { RelLink } from './RelationGraph.vue'

interface Chip { id: string; label: string }
interface Lemma { entry: string; lexeme: string; gloss: string; count: number; rare_count?: number }
interface TransWord { word: string; count: number; verses: string[]; lemmas: string[]; rare_count?: number; stopword: boolean }
interface Vocab {
  top: Lemma[]
  rare: Lemma[]
  version: string
  matched: boolean
  translation_top: TransWord[]
  translation_all: TransWord[]
  translation_rare: TransWord[]
}
const emptyVocab = (): Vocab => ({ top: [], rare: [], version: '', matched: false, translation_top: [], translation_all: [], translation_rare: [] })

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()
const passage = ref('')
const isChapter = computed(() => props.tab.title === 'ChapterIndex')
const bookSections = [
  { label: 'Overview', icon: 'info' },
  { label: 'Structural Outline', icon: 'account_tree' },
  { label: 'Logical Flow', icon: 'low_priority' },
  { label: 'Historical Setting', icon: 'history_edu' },
  { label: 'Themes', icon: 'style' },
  { label: 'Keywords', icon: 'vpn_key' },
  { label: 'Theology', icon: 'auto_stories' },
  { label: 'Canonical Placement', icon: 'format_list_numbered' },
  { label: 'Practical Living', icon: 'volunteer_activism' },
  { label: 'Summary', icon: 'summarize' },
]
const data = ref<Record<string, Chip[]>>({})
const vocab = ref<Vocab>(emptyVocab())
const hideCommon = ref(true)
const shownTranslation = computed(() => (hideCommon.value && vocab.value.translation_top.length ? vocab.value.translation_top : vocab.value.translation_all))
function vocabBible() {
  return renameBible(store.currentBible) || store.windowBible()
}

interface ScopePerson { id: number; name: string; sex: string }
interface ScopeEdge { from: number; to: number; relationship: string }
interface ScopePeopleGraph { people: ScopePerson[]; edges: ScopeEdge[] }
interface CollectionTopic { tool: number; number: number; topic: string; key: string }
const chapterCollections = ref<{ promises: CollectionTopic[]; parallels: CollectionTopic[] }>({ promises: [], parallels: [] })
const peopleGraph = ref<ScopePeopleGraph>({ people: [], edges: [] })
const peopleFilter = ref('')
const peopleByIdMap = computed(() => {
  const map = new Map<number, ScopePerson>()
  for (const person of peopleGraph.value.people) map.set(person.id, person)
  return map
})
function personName(id: number) {
  return peopleByIdMap.value.get(id)?.name || String(id)
}
function personById(id: number) {
  return peopleByIdMap.value.get(id) || { id, name: String(id), sex: '' }
}
const shownPeople = computed(() => {
  const q = peopleFilter.value.trim().toLowerCase()
  if (!q) return peopleGraph.value.people
  return peopleGraph.value.people.filter((person) => person.name.toLowerCase().includes(q))
})
function relLabel(rel: string) {
  return rel ? store.t(rel) : store.t('related to')
}
const peopleLinks = computed<RelLink[]>(() => peopleGraph.value.edges.map((edge) => ({
  from: edge.from,
  to: edge.to,
  label: relLabel(edge.relationship),
})))
const shownEdges = computed(() => {
  const q = peopleFilter.value.trim().toLowerCase()
  const allowed = new Set(shownPeople.value.map((person) => person.id))
  return peopleGraph.value.edges.filter((edge) => {
    const rel = `${edge.relationship} ${relLabel(edge.relationship)}`.toLowerCase()
    if (q && !allowed.has(edge.from) && !allowed.has(edge.to) && !rel.includes(q)) return false
    if (!q) return true
    return allowed.has(edge.from) || allowed.has(edge.to) || rel.includes(q)
  })
})

function openCollection(title: string, item: CollectionTopic) {
  store.openInNextArea2(title, { query: item.key, b: props.tab.b, c: props.tab.c, v: 1, label: item.topic })
}

function openPerson(person: ScopePerson) {
  store.openInNextArea2('Characters', { query: `BP${person.id}`, label: person.name })
}
function openPersonId(id: number) {
  openPerson(personById(id))
}

interface Pin { id: string; name: string; lat: number; lng: number }
const pins = ref<Pin[]>([])
const mapEl = ref<HTMLElement | null>(null)
let placeMap: L.Map | null = null

function clearPlaceMap() {
  placeMap?.remove()
  placeMap = null
}

async function drawPlaceMap() {
  clearPlaceMap()
  await nextTick()
  if (!pins.value.length || !mapEl.value) return
  const lat = pins.value.reduce((sum, pin) => sum + pin.lat, 0) / pins.value.length
  const lng = pins.value.reduce((sum, pin) => sum + pin.lng, 0) / pins.value.length
  placeMap = L.map(mapEl.value, { center: [lat, lng], zoom: pins.value.length === 1 ? 9 : 6 })
  L.tileLayer(`${store.mediaBaseURL}/maptile/{z}/{x}/{y}.png`, {
    attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>',
    maxZoom: 19,
  }).addTo(placeMap)
  const icon = L.divIcon({
    className: '',
    html: '<span style="display:block;width:12px;height:12px;border-radius:50%;background:#1d4ed8;border:2px solid #fff;box-shadow:0 1px 4px rgba(0,0,0,0.45)"></span>',
    iconSize: [12, 12],
    iconAnchor: [6, 6],
  })
  const bounds: L.LatLngTuple[] = []
  for (const pin of pins.value) {
    bounds.push([pin.lat, pin.lng])
    const marker = L.marker([pin.lat, pin.lng], { icon }).addTo(placeMap)
    marker.bindTooltip(pin.name)
    marker.on('click', () => store.openInNextArea2('Locations', { query: pin.id, label: pin.name }))
  }
  if (bounds.length > 1) placeMap.fitBounds(bounds, { padding: [24, 24] })
  setTimeout(() => placeMap?.invalidateSize(), 200)
}

const chipFilter = ref('')
const mapOpen = ref(false)
const mapBusy = ref(false)
const sectionOpen = ref<Record<string, boolean>>({})
const sectionLoaded = ref<Record<string, boolean>>({})
const vocabLoaded = ref(false)
const showTranslationVocab = computed(() => {
  if (isOriginalChapterBible(vocabBible())) return false
  if (!vocabLoaded.value) return true
  return !!vocab.value.version
})
const graphLoaded = ref(false)
const indexKeys = ['people', 'locations', 'topics', 'dictionaries', 'encyclopedia']
let indexGeneration = 0
const sectionJobs = new Map<string, Promise<void>>()

const mapLabel = computed(() => {
  const name = store.t(isChapter.value ? 'Chapter Map' : 'Book Map')
  if (!sectionLoaded.value.locations) return name
  const count = pins.value.length || locations.value.length
  return `${name} (${count})`
})

const graphLabel = computed(() => {
  const name = store.t('People Relationship Graph')
  if (!graphLoaded.value) return name
  return `${name} (${peopleGraph.value.people.length})`
})

function groupHeading(group: { key: string; label: string; shown: number; total: number }) {
  if (!sectionLoaded.value[group.key]) return store.t(group.label)
  const count = group.shown === group.total ? String(group.shown) : `${group.shown} / ${group.total}`
  return `${store.t(group.label)} (${count})`
}
const locations = computed(() => data.value.locations || [])
function moduleOf(kind: string, id: string) {
  if (kind === 'encyclopedia') return id.split(':::')[0] || 'Encyclopedia'
  return id.match(/^[A-Za-z]+/)?.[0] || 'Other'
}

const groups = computed(() => {
  const raw = [
    { key: 'people', label: 'Bible People', icon: 'person', chips: data.value.people || [] },
    { key: 'locations', label: 'Bible Locations', icon: 'place', chips: data.value.locations || [] },
    { key: 'topics', label: 'Bible Topics', icon: 'topic', chips: data.value.topics || [] },
    { key: 'dictionaries', label: 'Bible Dictionaries', icon: 'import_contacts', chips: data.value.dictionaries || [] },
    { key: 'encyclopedia', label: 'Bible Encyclopedia', icon: 'school', chips: data.value.encyclopedia || [] },
  ]
  return raw.map((group) => {
    if (!['topics', 'dictionaries', 'encyclopedia'].includes(group.key)) {
      return { ...group, sections: [{ title: '', chips: group.chips }] }
    }
    const buckets = new Map<string, Chip[]>()
    for (const chip of group.chips) {
      const title = moduleOf(group.key, chip.id)
      buckets.set(title, [...(buckets.get(title) || []), chip])
    }
    const sections = [...buckets.entries()]
      .sort((a, b) => a[0].localeCompare(b[0]))
      .map(([title, chips]) => ({ title, chips }))
    return { ...group, sections }
  })
})

const visibleGroups = computed(() => {
  const q = chipFilter.value.trim().toLowerCase()
  return groups.value.flatMap((group) => {
    if (q && !sectionLoaded.value[group.key]) {
      return [{ ...group, sections: [], total: 0, shown: 0 }]
    }
    const sections = q
      ? group.sections
          .map((section) => ({
            ...section,
            chips: section.chips.filter((chip) => `${chip.label} ${chip.id}`.toLowerCase().includes(q)),
          }))
          .filter((section) => section.chips.length)
      : group.sections
    const shown = sections.reduce((n, section) => n + section.chips.length, 0)
    if (q && shown === 0) return []
    return [{ ...group, sections, total: group.chips.length, shown }]
  })
})

async function step(dir: 1 | -1) {
  const bible = props.tab.bible || store.currentBible
  if (isChapter.value) {
    const next = await store.stepPassage(bible, props.tab.b, props.tab.c, 1, dir, true)
    props.tab.b = next.b
    props.tab.c = next.c
    store.followFromTool(next.b, next.c, next.v)
    return
  }
  props.tab.b = await store.neighborBook(bible, props.tab.b, dir)
}

async function jump() {
  const raw = passage.value.trim()
  let refs = (await callGo<{ b: number; c: number; v: number }[]>('CommentaryPassages', raw)) || []
  if (!refs.length) refs = (await callGo<{ b: number; c: number; v: number }[]>('FindReferences', raw)) || []
  const bible = props.tab.bible || store.currentBible
  if (refs.length) {
    props.tab.b = refs[0].b
    if (isChapter.value) {
      props.tab.c = refs[0].c
      const verse = raw.includes(':') ? refs[0].v : await store.openingVerse(bible, props.tab.b, props.tab.c)
      store.followFromTool(props.tab.b, props.tab.c, verse)
    }
    return
  }
  if (raw && !/\d/.test(raw)) {
    const book = (await callGo<{ b: number; c: number; v: number }[]>('CommentaryPassages', `${raw} 1`)) || []
    if (book.length) {
      props.tab.b = book[0].b
      if (isChapter.value) {
        const chapters = await store.chapterIdsFor(bible, props.tab.b)
        props.tab.c = chapters[0] ?? 1
        store.followFromTool(props.tab.b, props.tab.c, await store.openingVerse(bible, props.tab.b, props.tab.c))
      }
      return
    }
  }
  $q.notify({ message: store.t('No passage in that reference'), type: 'warning' })
}

function sheetText() {
  const title = isChapter.value ? `${store.bookName(props.tab.b, true)} ${props.tab.c}` : store.bookName(props.tab.b, true)
  const lines = [`# ${title} — ${store.t('Study Sheet')}`, '']
  for (const group of groups.value) {
    if (!group.chips.length) continue
    lines.push(`## ${store.t(group.label)}`)
    for (const section of group.sections) {
      if (section.title) lines.push(`### ${section.title}`)
      for (const chip of section.chips) lines.push(`- ${chip.label || chip.id}`)
    }
    lines.push('')
  }
  if (isChapter.value && chapterCollections.value.promises.length) {
    lines.push(`## ${store.t('Promises')}`)
    for (const item of chapterCollections.value.promises) lines.push(`- ${item.topic}`)
    lines.push('')
  }
  if (isChapter.value && chapterCollections.value.parallels.length) {
    lines.push(`## ${store.t('Parallels')}`)
    for (const item of chapterCollections.value.parallels) lines.push(`- ${item.topic}`)
    lines.push('')
  }
  if (vocab.value.top.length) {
    lines.push(`## ${store.t(isChapter.value ? 'Top Chapter Lemmas' : 'Top Book Lemmas')}`)
    for (const word of vocab.value.top) lines.push(`- ${word.lexeme || word.entry} (${word.count}x): ${word.gloss || ''}`)
    lines.push('')
  }
  if (vocab.value.rare.length) {
    lines.push(`## ${store.t(isChapter.value ? 'Rare-Lemma Words in Chapter (<= 3x in Bible)' : 'Rare-Lemma Words in Book (<= 3x in Bible)')}`)
    for (const word of vocab.value.rare) lines.push(`- ${word.lexeme || word.entry} [${rarity(word.rare_count)}]: ${word.gloss || ''}`)
    lines.push('')
  }
  if (shownTranslation.value.length) {
    lines.push(`## ${store.t(isChapter.value ? 'Key Words in Chapter' : 'Key Words in Book')}`)
    for (const word of shownTranslation.value) {
      const verses = (word.verses || []).join(', ')
      lines.push(`- ${word.word} (${word.count}x)${verses ? ` [vv. ${verses}]` : ''}`)
    }
    lines.push('')
  }
  return lines.join('\n')
}

async function ensureStudyLists() {
  await Promise.all([...indexKeys.map((key) => ensureSection(key)), ensureVocab()])
  if (isChapter.value) await ensureCollections()
}

async function copySheet() {
  await ensureStudyLists()
  await navigator.clipboard.writeText(sheetText())
  $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
}

async function exportSheet() {
  await ensureStudyLists()
  const title = isChapter.value ? `${store.bookName(props.tab.b, true)} ${props.tab.c}` : store.bookName(props.tab.b, true)
  const saved = await callGo<string>('ExportTXT', `StudySheet_${title.replace(/\s+/g, '_')}`, sheetText())
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

function scopeChapter() {
  return isChapter.value ? props.tab.c : 0
}

async function ensureSection(key: string) {
  if (sectionLoaded.value[key]) return
  const pending = sectionJobs.get(key)
  if (pending) return pending
  const gen = indexGeneration
  const book = props.tab.b
  const chapter = scopeChapter()
  const job = (async () => {
    const chips = (await callGo<Chip[]>('GetScopeIndexSection', book, chapter, key)) || []
    if (gen !== indexGeneration) return
    data.value = { ...data.value, [key]: chips }
    sectionLoaded.value = { ...sectionLoaded.value, [key]: true }
  })()
  sectionJobs.set(key, job)
  try {
    await job
  } finally {
    if (sectionJobs.get(key) === job) sectionJobs.delete(key)
  }
}

async function ensureVocab() {
  if (vocabLoaded.value) return
  const gen = indexGeneration
  const words = (await callGo<Vocab>('GetScopeVocabulary', props.tab.b, scopeChapter(), vocabBible())) || emptyVocab()
  if (gen !== indexGeneration) return
  vocab.value = words
  vocabLoaded.value = true
}

async function ensureGraph() {
  if (graphLoaded.value) return
  const gen = indexGeneration
  const graph = (await callGo<ScopePeopleGraph>('GetScopePeopleGraph', props.tab.b, scopeChapter())) || { people: [], edges: [] }
  if (gen !== indexGeneration) return
  peopleGraph.value = graph.people ? graph : { people: [], edges: [] }
  graphLoaded.value = true
}

async function ensureCollections() {
  if (!isChapter.value) return
  const gen = indexGeneration
  const collections = (await callGo<{ promises: CollectionTopic[]; parallels: CollectionTopic[] }>('GetChapterCollections', props.tab.b, props.tab.c)) || { promises: [], parallels: [] }
  if (gen !== indexGeneration) return
  chapterCollections.value = collections
}

function openSection(key: string, open: boolean) {
  sectionOpen.value = { ...sectionOpen.value, [key]: open }
  if (open) void ensureSection(key)
}

function openVocab(open: boolean) {
  sectionOpen.value = { ...sectionOpen.value, vocab: open }
  if (open) void ensureVocab()
}

function openTranslation(open: boolean) {
  sectionOpen.value = { ...sectionOpen.value, translation: open }
  if (open) void ensureVocab()
}

async function openGraph(open: boolean) {
  sectionOpen.value = { ...sectionOpen.value, graph: open }
  if (open) await ensureGraph()
}

async function load() {
  indexGeneration += 1
  sectionJobs.clear()
  passage.value = isChapter.value ? `${store.bookName(props.tab.b, true)} ${props.tab.c}` : store.bookName(props.tab.b, true)
  data.value = {}
  sectionLoaded.value = {}
  vocab.value = emptyVocab()
  vocabLoaded.value = false
  graphLoaded.value = false
  peopleGraph.value = { people: [], edges: [] }
  peopleFilter.value = ''
  pins.value = []
  mapBusy.value = false
  chapterCollections.value = { promises: [], parallels: [] }
  sectionOpen.value = {}
  mapOpen.value = false
  clearPlaceMap()
  if (isChapter.value) void ensureCollections()
}

function rarity(count?: number) {
  return count === 1 ? '1x (hapax)' : `${count || 0}x`
}

function lexiconId(entry: string) {
  const parts = entry.split(',')
  if (entry.endsWith(',') && parts.length > 1) return parts[parts.length - 2] || parts[0]
  return parts[0] || entry
}

function openLemma(entry: string) {
  const id = lexiconId(entry)
  store.openInArea2('Lexicons', { query: id, label: `${store.t('Lexicon')}: ${id}` }, true)
}

const flashcardOpen = ref(false)
const flashcardIdx = ref(0)
const flashcardFlipped = ref(false)
const flashcardMastered = ref<Set<string>>(new Set())
const flashcardQueue = ref<Lemma[]>([])
const vocabDeck = computed<Lemma[]>(() => {
  const seen = new Set<string>()
  const out: Lemma[] = []
  for (const w of [...vocab.value.top, ...vocab.value.rare]) {
    const key = w.entry || w.lexeme
    if (!key || seen.has(key)) continue
    seen.add(key)
    out.push(w)
  }
  return out
})
const currentFlashcard = computed<Lemma | null>(() => flashcardQueue.value[flashcardIdx.value] || null)
function openFlashcards() {
  flashcardQueue.value = [...vocabDeck.value]
  flashcardIdx.value = 0
  flashcardFlipped.value = false
  flashcardMastered.value = new Set()
  flashcardOpen.value = true
}
function markFlashcard(known: boolean) {
  const cur = currentFlashcard.value
  if (cur) {
    const key = cur.entry || cur.lexeme
    const next = new Set(flashcardMastered.value)
    if (known) next.add(key)
    else next.delete(key)
    flashcardMastered.value = next
  }
  flashcardFlipped.value = false
  if (flashcardQueue.value.length > 0) {
    flashcardIdx.value = (flashcardIdx.value + 1) % flashcardQueue.value.length
  }
}

function searchWord(word: string) {
  let query = word
  if (Number(store.settings.search_mode) === 2 && /^[\x00-\x7F]+$/.test(word)) {
    query = `\\b${word.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}\\b`
  }
  store.openInArea2('Verses', { query, bible: vocab.value.version, label: word }, true)
}

function wordTip(word: TransWord) {
  const verses = (word.verses || []).slice(0, 10).join(', ')
  const lemmas = (word.lemmas || []).slice(0, 3).join('; ')
  return [`vv. ${verses}`, lemmas].filter(Boolean).join(' · ')
}

function openChip(kind: string, chip: Chip) {
  if (kind === 'people') store.openInArea2('Characters', { query: chip.id, label: chip.label }, true)
  else if (kind === 'locations') store.openInArea2('Locations', { query: chip.id, label: chip.label }, true)
  else if (kind === 'topics') store.openInArea2('Topics', { query: chip.id, label: chip.label }, true)
  else if (kind === 'dictionaries') store.openInArea2('Dictionaries', { query: chip.id, label: chip.label }, true)
  else store.openInArea2('Encyclopedias', { query: chip.id, label: chip.label }, true)
}

function openBookTool(title: string, extra: Partial<TabItem> = {}) {
  store.openInNextArea2(title, {
    b: props.tab.b,
    c: props.tab.c || 1,
    v: props.tab.v || 1,
    label: `${title} ${store.bookName(props.tab.b, true)}`,
    ...extra,
  })
}

function openChapterTool(title: string, extra: Partial<TabItem> = {}) {
  store.openInNextArea2(title, {
    b: props.tab.b,
    c: props.tab.c,
    v: props.tab.v || 1,
    bible: store.currentBible,
    label: `${title} ${store.bookName(props.tab.b)} ${props.tab.c}`,
    ...extra,
  })
}

function openChapterMap() {
  const ref = `${store.bookName(props.tab.b, true)} ${props.tab.c}`
  openChapterTool('Maps', { query: `${ref}:1-180`, label: store.t('Chapter Map') })
}

function openChapterJourney() {
  const ref = `${store.bookName(props.tab.b, true)} ${props.tab.c}`
  openChapterTool('Journey', { query: ref, v: 0, label: store.t('Chapter Journey') })
}

function openChapterNote() {
  openChapterTool('Notes', { v: 0, label: `${store.bookName(props.tab.b)} ${props.tab.c} ${store.t('Chapter Note')}` })
}

async function openMap() {
  await ensureSection('locations')
  if (!locations.value.length) {
    $q.notify({ message: store.t('No entries found for this category.'), type: 'info' })
    return
  }
  const ids = locations.value.map((c) => c.id).join(', ')
  store.openInArea2('Maps', { query: ids, label: store.t('Chapter Map') }, true)
}

watch(mapOpen, async (open) => {
  if (!open) return
  const gen = indexGeneration
  mapBusy.value = true
  await ensureSection('locations')
  if (gen !== indexGeneration || !mapOpen.value) return
  const ids = locations.value.map((chip) => chip.id)
  pins.value = ids.length ? (await callGo<Pin[]>('GetLocationPoints', ids)) || [] : []
  if (gen !== indexGeneration || !mapOpen.value) return
  mapBusy.value = false
  await nextTick()
  await drawPlaceMap()
})

watch(chipFilter, async () => {
  if (!chipFilter.value.trim()) return
  await Promise.all(indexKeys.map((key) => ensureSection(key)))
  if (!chipFilter.value.trim()) return
  const next = { ...sectionOpen.value }
  for (const group of visibleGroups.value) {
    if (group.shown > 0) next[group.key] = true
  }
  sectionOpen.value = next
})

watch(() => [props.tab.title, props.tab.b, props.tab.c, vocabBible()], load)
onMounted(load)
onActivated(() => {
  setTimeout(() => placeMap?.invalidateSize(), 50)
})
onUnmounted(clearPlaceMap)
</script>

<style scoped>
.bm-index-section {
  border: 1px solid rgba(128, 128, 128, 0.35);
  border-radius: 4px;
  overflow: hidden;
}
</style>
