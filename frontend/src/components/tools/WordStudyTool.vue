<template>
  <div class="column full-height no-wrap">
    <div class="row items-center no-wrap q-gutter-xs q-pa-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-input
        v-model="inputQuery"
        dense
        outlined
        class="col"
        :placeholder="store.t('Enter Strong’s ID (H2617, G26) or Hebrew/Greek word...')"
        @keydown.enter.prevent="loadStudy(inputQuery)"
      />
      <q-btn color="primary" dense icon="search" :loading="loading" @click="loadStudy(inputQuery)">
        <q-tooltip>{{ store.t('Word Study') }}</q-tooltip>
      </q-btn>
      <q-btn v-if="report && report.totalCount + report.lxxCount > 0" flat dense round icon="download" size="sm">
        <q-tooltip>{{ store.t('Download') }}</q-tooltip>
        <q-menu>
          <q-list dense>
            <q-item clickable v-close-popup @click="exportReport('txt')"><q-item-section>TXT</q-item-section></q-item>
            <q-item clickable v-close-popup @click="exportReport('docx')"><q-item-section>DOCX</q-item-section></q-item>
          </q-list>
        </q-menu>
      </q-btn>
    </div>

    <q-scroll-area class="col q-pa-md">
      <div v-if="loading" class="text-center q-pa-lg text-grey">{{ store.t('Loading...') }}</div>
      <div v-else-if="!report || (!report.totalCount && !report.lxxCount)" class="text-center q-pa-lg text-grey">
        {{ store.t('Enter a Hebrew/Greek word or Strong’s number (e.g. H2617, G26) to generate an original-language Word Study.') }}
      </div>
      <div v-else class="column q-gutter-md">
        <!-- Header Card -->
        <q-card flat bordered class="q-pa-md">
          <div class="row items-baseline q-gutter-sm">
            <heb v-if="report.language === 'hebrew'">{{ report.lexeme }}</heb>
            <grk v-else>{{ report.lexeme }}</grk>
            <q-btn v-if="report.lexeme" flat dense round size="sm" icon="volume_up" @click="speakText(report.lexeme)">
              <q-tooltip>{{ store.t('Pronounce') }}</q-tooltip>
            </q-btn>
            <span v-if="report.transliteration" class="text-subtitle2 text-grey-6">{{ report.transliteration }}</span>
            <span v-if="report.pronunciation" class="text-caption text-grey-6">/{{ report.pronunciation }}/</span>
            <q-space />
            <q-btn outline dense no-caps color="primary" icon="search" :label="store.t('All Occurrences')" @click="searchAllOccurrences" />
          </div>
          <div v-if="report.gloss || report.chineseGloss" class="text-body1 q-mt-xs">
            {{ report.gloss }}<span v-if="report.chineseGloss" class="q-ml-sm text-grey-6">{{ report.chineseGloss }}</span>
          </div>
          <div class="row items-center q-gutter-xs q-mt-sm">
            <q-chip v-if="report.otCount" dense color="primary" text-color="white">MT: {{ report.otCount }}×</q-chip>
            <q-chip v-if="report.ntCount" dense color="primary" text-color="white">NT: {{ report.ntCount }}×</q-chip>
            <q-chip v-if="report.lxxCount" dense color="secondary" text-color="dark">LXX: {{ report.lxxCount }}×</q-chip>
            <q-chip
              v-for="lid in (report.lexicalIds || [])"
              :key="lid"
              clickable
              dense
              outline
              color="primary"
              @click="openLexicon(lid)"
            >
              {{ lid }}
            </q-chip>
          </div>
        </q-card>

        <!-- Translation Breakdown -->
        <q-card v-if="report.translations?.length" flat bordered class="q-pa-md">
          <div class="text-subtitle2 text-weight-bold q-mb-sm">{{ store.t('Translation Breakdown') }}</div>
          <div v-for="t in report.translations" :key="t.label" class="row items-center no-wrap q-mb-xs q-gutter-xs">
            <div class="ellipsis" style="width: 150px">{{ t.label }}</div>
            <q-linear-progress :value="t.percent / 100" color="primary" rounded size="10px" class="col" />
            <div class="text-caption text-right" style="width: 78px">{{ t.count }} ({{ t.percent.toFixed(0) }}%)</div>
          </div>
        </q-card>

        <!-- MT <-> LXX Equivalents -->
        <q-card v-if="report.equivalents?.length" flat bordered class="q-pa-md">
          <div class="text-subtitle2 text-weight-bold q-mb-sm">
            {{ store.t(report.language === 'hebrew' ? 'LXX Greek Equivalents' : 'MT Hebrew Equivalents') }}
          </div>
          <div class="row q-gutter-xs">
            <q-chip
              v-for="(eq, ei) in report.equivalents"
              :key="ei"
              clickable
              outline
              color="primary"
              @click="eq.lexicalEntry ? loadStudy(eq.lexicalEntry) : loadStudy(eq.lexeme || eq.word)"
            >
              <heb v-if="eq.language === 'hebrew'" style="font-size: 1.15rem; margin-right: 6px">{{ eq.lexeme || eq.word }}</heb>
              <grk v-else style="font-size: 1.15rem; margin-right: 6px">{{ eq.lexeme || eq.word }}</grk>
              <span>{{ eq.gloss ? `${eq.gloss} ` : '' }}({{ eq.count }}×)</span>
            </q-chip>
          </div>
        </q-card>

        <!-- Book Distribution -->
        <q-card v-if="report.books?.length" flat bordered class="q-pa-md">
          <div class="text-subtitle2 text-weight-bold q-mb-sm">{{ store.t('Book Distribution') }}</div>
          <div
            v-for="bk in report.books"
            :key="bk.book"
            class="row items-center no-wrap q-mb-xs q-gutter-xs cursor-pointer"
            @click="searchInBook(bk.book)"
          >
            <div class="ellipsis text-primary" style="width: 110px">{{ store.bookName(bk.book) }}</div>
            <q-linear-progress :value="maxBookCount ? bk.count / maxBookCount : 0" color="secondary" rounded size="10px" class="col" />
            <div class="text-caption text-right" style="width: 44px">{{ bk.count }}×</div>
          </div>
        </q-card>

        <!-- Morphology Forms -->
        <q-card v-if="report.morphologies?.length" flat bordered class="q-pa-md">
          <div class="text-subtitle2 text-weight-bold q-mb-sm">{{ store.t('Morphological Forms') }}</div>
          <div v-for="m in report.morphologies" :key="m.label" class="row items-center no-wrap q-mb-xs q-gutter-xs">
            <div class="ellipsis text-caption" style="width: 55%">{{ m.label }}</div>
            <q-linear-progress :value="m.percent / 100" color="primary" rounded size="8px" class="col" />
            <div class="text-caption text-right" style="width: 72px">{{ m.count }} ({{ m.percent.toFixed(0) }}%)</div>
          </div>
        </q-card>
      </div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'
import { speakText } from '../../utils/tts'

interface WordStudyCount { label: string; count: number; percent: number }
interface WordStudyEquivalent { language: 'hebrew' | 'greek'; word: string; lexeme?: string; gloss?: string; lexicalEntry?: string; count: number }
interface WordStudyBookCount { book: number; count: number }
interface WordStudyReport {
  query: string
  language: 'hebrew' | 'greek' | ''
  lexeme: string
  transliteration?: string
  pronunciation?: string
  gloss?: string
  chineseGloss?: string
  lexicalIds?: string[]
  primaryId?: string
  totalCount: number
  otCount: number
  ntCount: number
  lxxCount: number
  translations: WordStudyCount[]
  morphologies: WordStudyCount[]
  books: WordStudyBookCount[]
  equivalents?: WordStudyEquivalent[]
  missing?: boolean
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()

const inputQuery = ref(props.tab.query || '')
const loading = ref(false)
const report = ref<WordStudyReport | null>(null)

const maxBookCount = computed(() => {
  const books = report.value?.books || []
  return books.reduce((m, b) => Math.max(m, b.count), 0)
})

async function loadStudy(raw: string) {
  const q = raw.trim()
  if (!q) return
  inputQuery.value = q
  loading.value = true
  try {
    report.value = await callGo<WordStudyReport>('GetWordStudy', q)
  } catch {
    report.value = null
  } finally {
    loading.value = false
  }
}

function openLexicon(id: string) {
  store.openInArea2('Lexicons', { query: id, label: `${store.t('Lexicon')}: ${id}` }, true)
}

function searchAllOccurrences() {
  const id = report.value?.primaryId || inputQuery.value.trim()
  if (!id) return
  store.openInArea2('Verses', { query: `${id}|%`, label: `${store.t('Search')}: ${id}` }, true)
}

function searchInBook(bookNo: number) {
  const id = report.value?.primaryId || inputQuery.value.trim()
  if (!id) return
  const bookName = store.bookName(bookNo, true)
  store.openInArea2('Verses', { query: `${bookName}:::${id}|%`, label: `${id} (${bookName})` }, true)
}

async function exportReport(fmt: 'txt' | 'docx') {
  const r = report.value
  if (!r) return
  const lines: string[] = [
    `Word Study: ${r.lexeme} (${r.primaryId || r.query})`,
    [r.transliteration, r.pronunciation ? `/${r.pronunciation}/` : ''].filter(Boolean).join(' '),
    `Gloss: ${r.gloss || ''}${r.chineseGloss ? ` / ${r.chineseGloss}` : ''}`,
    `Occurrences: MT=${r.otCount}, NT=${r.ntCount}, LXX=${r.lxxCount}`,
    '',
    'Translation Breakdown:',
    ...(r.translations || []).map((t) => `  - ${t.label}: ${t.count} (${t.percent.toFixed(1)}%)`),
    '',
    r.language === 'hebrew' ? 'LXX Greek Equivalents:' : 'MT Hebrew Equivalents:',
    ...(r.equivalents || []).map((e) => `  - ${e.lexeme || e.word} (${e.gloss || ''}): ${e.count}x`),
    '',
    'Book Distribution:',
    ...(r.books || []).map((b) => `  - ${store.bookName(b.book)}: ${b.count}x`),
  ]
  const name = `WordStudy_${r.primaryId || r.query}`
  const saved = await callGo<string>(fmt === 'docx' ? 'ExportDOCX' : 'ExportTXT', name, lines.join('\n'))
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

watch(() => props.tab.query, (q) => {
  if (q && q !== inputQuery.value) void loadStudy(q)
})

onMounted(() => {
  if (props.tab.query) void loadStudy(props.tab.query)
})
</script>
