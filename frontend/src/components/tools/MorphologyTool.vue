<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-btn flat dense round icon="chevron_left" size="sm" @click="step(-1)">
        <q-tooltip>{{ store.t('Previous verse') }}</q-tooltip>
      </q-btn>
      <q-input v-model="passage" dense outlined class="col" :placeholder="store.bookName(43, true) + ' 1:1'" enterkeyhint="go" @keydown.enter.prevent="jump" />
      <q-btn color="primary" dense icon="search" @click="jump">
        <q-tooltip>{{ store.t('Search') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="chevron_right" size="sm" @click="step(1)">
        <q-tooltip>{{ store.t('Next verse') }}</q-tooltip>
      </q-btn>
      <div class="text-caption text-grey">{{ words.length }} {{ store.t('words') }}</div>
      <q-btn flat dense round icon="download" size="sm">
        <q-tooltip>{{ store.t('Download') }}</q-tooltip>
        <q-menu>
          <q-list dense>
            <q-item clickable v-close-popup @click="copyMorphology"><q-item-section>{{ store.t('Copy') }}</q-item-section></q-item>
            <q-item clickable v-close-popup @click="exportExcel"><q-item-section>XLSX</q-item-section></q-item>
          </q-list>
        </q-menu>
      </q-btn>
    </div>
    <q-scroll-area ref="readerScroll" class="col q-pa-sm">
      <q-card v-for="w in words" :key="w.word_id" flat bordered class="q-mb-sm">
        <q-card-section class="q-py-sm">
          <div class="row items-baseline q-gutter-sm">
            <heb v-if="isHebrew(w)" class="tooltip-word" :id="`wh${w.word_id}`" :data-word="`wh${w.word_id}`">{{ w.word }}</heb>
            <grk v-else class="tooltip-word" :id="wordDomId(w)" :data-word="wordDomId(w)">{{ w.word }}</grk>
            <component :is="'ref'" class="tooltip-word" data-bm-lex :data-word="strongId(w)" @click="openLex(strongLex(w), strongId(w))">
              <heb v-if="isHebrew(w)">{{ w.lexeme }}</heb>
              <grk v-else>{{ w.lexeme }}</grk>
            </component>
            <span class="text-body2">{{ w.interlinear || w.gloss }}</span>
            <span v-if="spoken(w)" class="text-body2 text-weight-medium">{{ spoken(w) }}</span>
          </div>
          <div v-if="w.transliteration || w.pronunciation" class="text-caption text-grey">
            {{ w.transliteration }}<span v-if="w.pronunciation"> · {{ w.pronunciation }}</span>
          </div>
          <div class="q-mt-xs">
            <q-chip
              v-for="(code, i) in codes(w)"
              :key="code + i"
              clickable
              dense
              color="orange"
              text-color="white"
              :outline="!isOn(w, i)"
              @click="toggle(w, i)"
            >
              {{ code }}
            </q-chip>
          </div>
          <div class="row q-gutter-xs q-mt-xs">
            <template v-if="septuagint">
              <q-btn v-for="bible in lxxSearchBibles" :key="bible" flat dense no-caps color="primary" :label="bible" @click="searchIn(w, bible)" />
            </template>
            <template v-else>
              <q-btn flat dense no-caps color="primary" label="AHGB" @click="searchIn(w, 'AHGB')" />
              <q-btn flat dense no-caps color="primary" label="AHGB-Int" @click="searchIn(w, 'AHGB-Int')" />
              <q-btn v-for="bible in searchBibles" :key="bible" flat dense no-caps color="primary" :label="bible" @click="searchIn(w, bible)" />
            </template>
            <q-btn flat dense no-caps color="secondary" :label="store.t('Forms')" @click="openLex(septuagint ? 'MorphologyLXX' : 'Morphology', formId(w))">
              <q-tooltip>{{ store.t('Word forms & morphology') }}</q-tooltip>
            </q-btn>
            <q-btn v-if="hasLex('ConcordanceMorphology')" flat dense no-caps color="secondary" :label="store.t('By Form')" @click="openLex('ConcordanceMorphology', formId(w))">
              <q-tooltip>{{ store.t('Concordance grouped by form') }}</q-tooltip>
            </q-btn>
            <q-btn v-if="hasLex('ConcordanceBook')" flat dense no-caps color="secondary" :label="store.t('By Book')" @click="openLex('ConcordanceBook', formId(w))">
              <q-tooltip>{{ store.t('Concordance grouped by book') }}</q-tooltip>
            </q-btn>
            <q-btn flat dense no-caps color="secondary" :label="store.t('Lexicon')" @click="openLex(strongLex(w), strongId(w))">
              <q-tooltip>{{ store.t('Open lexicon entry') }}</q-tooltip>
            </q-btn>
          </div>
        </q-card-section>
      </q-card>
      <div v-if="!words.length" class="text-grey text-center q-pa-lg">{{ store.t('No morphology for this verse.') }}</div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'
import { isLXXBible } from '../../composables/lxxHighlight'
import { originalBibleOrder } from '../../utils/bibleOptions'

interface MorphWord {
  word_id: number
  b: number
  word: string
  lexical_entry: string
  morphology: string
  lexeme: string
  transliteration: string
  pronunciation: string
  interlinear: string
  gloss: string
  clause_id: number
  morphology_code: string
  translation: string
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()
const words = ref<MorphWord[]>([])
const readerScroll = ref<{ setScrollPosition?: (axis: 'vertical' | 'horizontal', offset: number, duration?: number) => void } | null>(null)
function scrollStudyTop() {
  void nextTick(() => readerScroll.value?.setScrollPosition?.('vertical', 0, 0))
}
const passage = ref('')
const selected = reactive<Record<number, boolean[]>>({})
const readerBible = computed(() => store.activeTab1?.bible || props.tab.bible || store.settings.primary_bible || '')
const septuagint = computed(() => isLXXBible(readerBible.value))
const searchBibles = computed(() => {
  const names = [store.windowBible(), store.settings.primary_bible, store.settings.secondary_bible]
  const out: string[] = []
  for (const name of names) {
    if (name && !originalBibleOrder.includes(name) && !isLXXBible(name) && !out.includes(name)) out.push(name)
  }
  return out
})
const lxxSearchBibles = computed(() => {
  const installed = store.resources.bibles || []
  const preferred = ['ARLXX', 'ARLXX-a', 'ARLXX-Int', 'ARLXX-Int-a', 'ARLXX-Par', 'ARLXX-Par-a', 'ABT-LXX', 'ABT-LXX-a']
  const out: string[] = []
  const current = readerBible.value
  if (isLXXBible(current) && installed.includes(current)) out.push(current)
  for (const name of preferred) {
    if (installed.includes(name) && !out.includes(name)) out.push(name)
  }
  for (const name of installed) {
    if (isLXXBible(name) && !out.includes(name)) out.push(name)
  }
  return out.length ? out : ['ARLXX']
})

function isHebrew(w: MorphWord) {
  return !septuagint.value && w.b < 40
}

function wordDomId(w: MorphWord) {
  return septuagint.value ? `wl${w.word_id}` : `w${w.word_id}`
}

function spoken(w: MorphWord) {
  const gloss = (w.interlinear || w.gloss || '').trim()
  const said = (w.translation || '').trim()
  if (!said || said.toLowerCase() === gloss.toLowerCase()) return ''
  return said
}

function codes(w: MorphWord) {
  return String(w.morphology || '').replace(/,+$/, '').split(',').filter((c) => c && c !== 'unknown')
}

function lexicalIds(w: MorphWord) {
  return String(w.lexical_entry || '').split(',').map((part) => part.trim()).filter(Boolean)
}

function formId(w: MorphWord) {
  return lexicalIds(w)[0] || ''
}

function strongId(w: MorphWord) {
  const ids = lexicalIds(w)
  return ids[ids.length - 1] || ''
}

function hasLex(name: string) {
  return (store.resources.lexicons || []).includes(name)
}

function strongLex(w: MorphWord) {
  if (septuagint.value || w.b >= 40) return store.settings.greek_lexicon || 'TBESG'
  return store.settings.hebrew_lexicon || 'TBESH'
}

function isOn(w: MorphWord, i: number) {
  return selected[w.word_id]?.[i] !== false
}

function toggle(w: MorphWord, i: number) {
  const cur = selected[w.word_id] || codes(w).map(() => true)
  cur[i] = !isOn(w, i)
  selected[w.word_id] = cur
}

function queryFor(w: MorphWord) {
  const bits = [formId(w)]
  codes(w).forEach((el, i) => {
    if (!isOn(w, i)) return
    bits.push(i === 0 ? `${el},%` : `%,${el},%`)
  })
  return bits.join('|')
}

function searchIn(w: MorphWord, bible: string) {
  const tags = codes(w)
  if (!formId(w) || tags.every((_, i) => !isOn(w, i))) {
    $q.notify({ message: store.t('Select morphology to search for first!'), type: 'warning' })
    return
  }
  const q = queryFor(w)
  store.openInArea2('Verses', { query: q, bible, label: formId(w) }, true)
}

function openLex(module: string, id: string) {
  if (!id) return
  store.openInArea2('Lexicons', { query: `${module}:::${id}`, label: id }, true)
}

async function step(dir: 1 | -1) {
  const bible = props.tab.bible || store.currentBible
  let book = props.tab.b
  let chapter = props.tab.c
  let verse = props.tab.v + dir
  if (dir > 0 && verse > await store.verseCountFor(bible, book, chapter)) {
    verse = 1
    chapter += 1
    if (chapter > await store.chapterCountFor(bible, book)) {
      book = await store.neighborBook(bible, book, 1)
      chapter = 1
    }
  }
  if (dir < 0 && verse < 1) {
    chapter -= 1
    if (chapter < 1) {
      book = await store.neighborBook(bible, book, -1)
      chapter = await store.chapterCountFor(bible, book)
    }
    verse = await store.verseCountFor(bible, book, chapter)
  }
  props.tab.b = book
  props.tab.c = chapter
  props.tab.v = verse
  store.followFromTool(book, chapter, verse)
}

async function jump() {
  const refs = (await callGo<{ b: number; c: number; v: number }[]>('FindReferences', passage.value)) || []
  if (!refs.length) {
    $q.notify({ message: store.t('No passage in that reference'), type: 'warning' })
    return
  }
  props.tab.b = refs[0].b
  props.tab.c = refs[0].c
  props.tab.v = refs[0].v
  store.followFromTool(props.tab.b, props.tab.c, props.tab.v)
}

async function load(scroll = false) {
  passage.value = `${store.bookName(props.tab.b, true)} ${props.tab.c}:${props.tab.v}`
  words.value = (await callGo<MorphWord[]>('GetMorphology', props.tab.b, props.tab.c, props.tab.v, readerBible.value)) || []
  for (const key of Object.keys(selected)) delete selected[Number(key)]
  if (scroll) scrollStudyTop()
}

function morphologyText() {
  return words.value.map((w) => [w.word, w.lexeme, w.morphology || w.morphology_code || '', w.interlinear || w.gloss].filter(Boolean).join(' — ')).join('\n')
}

async function copyMorphology() {
  const text = morphologyText()
  if (!text) return
  await navigator.clipboard.writeText(text)
  $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
}

async function exportExcel() {
  const headers = ['WordID', 'ClauseID', 'Book', 'Chapter', 'Verse', 'Word', 'LexicalEntry', 'MorphologyCode', 'Morphology', 'Lexeme', 'Transliteration', 'Pronunciation', 'Interlinear', 'Translation', 'Gloss']
  const rows = words.value.map((w) => [
    String(w.word_id), String(w.clause_id ?? ''), String(w.b), String(props.tab.c), String(props.tab.v),
    w.word, (w.lexical_entry || '').replace(/,+$/, ''), w.morphology_code || '', (w.morphology || '').replace(/,+$/, ''),
    w.lexeme, w.transliteration, w.pronunciation || '', w.interlinear, w.translation || '', w.gloss,
  ])
  const saved = await callGo<string>('ExportXLSX', `Morphology_${store.bookName(props.tab.b)}_${props.tab.c}_${props.tab.v}`, headers, rows, 'Morphology')
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

watch(() => [props.tab.b, props.tab.c, props.tab.v, readerBible.value], () => load(true))
onMounted(load)
</script>
