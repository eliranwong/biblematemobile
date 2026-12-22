<template>
  <q-dialog v-model="open">
    <q-card style="width: min(94vw, 420px); max-width: 94vw">
      <q-card-section class="row items-center q-pb-xs">
        <div class="text-subtitle1 text-weight-bold">{{ sourceBible }} {{ store.bookName(b, true) }} {{ c }}:{{ v }}</div>
        <q-space />
        <q-btn icon="close" flat round dense v-close-popup>
          <q-tooltip>{{ store.t('Close') }}</q-tooltip>
        </q-btn>
      </q-card-section>

      <q-list dense separator>
        <q-item clickable v-close-popup @click="copyVerse">
          <q-item-section avatar><q-icon name="content_copy" /></q-item-section>
          <q-item-section>{{ store.t('Copy') }}</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="bookmark">
          <q-item-section avatar><q-icon :name="bookmarked ? 'bookmark_remove' : 'bookmark_add'" /></q-item-section>
          <q-item-section>{{ bookmarked ? store.t('Remove bookmark') : store.t('Bookmark Verse') }}</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="openTool('Audio')">
          <q-item-section avatar><q-icon name="headphones" /></q-item-section>
          <q-item-section>{{ store.t('Bible Audio') }}</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="openTool('Xrefs')">
          <q-item-section avatar><q-icon name="link" /></q-item-section>
          <q-item-section>{{ store.t('Cross-references') }}</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="openTool('Treasury')">
          <q-item-section avatar><q-icon name="library_books" /></q-item-section>
          <q-item-section>{{ store.t('Treasury') }}</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="openTool('Commentary')">
          <q-item-section avatar><q-icon name="comment" /></q-item-section>
          <q-item-section>{{ store.t('Commentary') }}</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="openJourney">
          <q-item-section avatar><q-icon name="route" /></q-item-section>
          <q-item-section>{{ store.t('Journey') }}</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="openTool('Morphology')">
          <q-item-section avatar><q-icon name="translate" /></q-item-section>
          <q-item-section>{{ store.t('Morphology') }}</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="compareVerse">
          <q-item-section avatar><q-icon name="compare" /></q-item-section>
          <q-item-section>{{ store.t('Verse Comparison') }}</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="deepDive">
          <q-item-section avatar><q-icon name="dashboard" /></q-item-section>
          <q-item-section>{{ store.t('Verse Deep Dive') }}</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="passageOverview">
          <q-item-section avatar><q-icon name="view_quilt" /></q-item-section>
          <q-item-section>{{ store.t('Passage Overview') }}</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="openTool('Indexes')">
          <q-item-section avatar><q-icon name="format_list_numbered" /></q-item-section>
          <q-item-section>{{ store.t('Verse Indexes') }}</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="openTool('Notes')">
          <q-item-section avatar><q-icon name="edit_note" /></q-item-section>
          <q-item-section>{{ store.t('Verse Note') }}</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="addToNotepad">
          <q-item-section avatar><q-icon name="note_add" /></q-item-section>
          <q-item-section>{{ store.t('Add to Notepad') }}</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="quoteInAgents">
          <q-item-section avatar><q-icon name="smart_toy" color="secondary" /></q-item-section>
          <q-item-section>{{ store.t('Quote in Agents') }}</q-item-section>
        </q-item>
      </q-list>

      <q-separator />
      <q-card-section class="row items-center justify-around q-py-sm">
        <q-btn
          v-for="(item, colorKey) in store.highlightPalette"
          :key="colorKey"
          round
          size="sm"
          :style="{ backgroundColor: item.swatch }"
          :title="store.highlightCategoryLabel(String(colorKey))"
          @click="highlight(String(colorKey))"
        >
          <q-tooltip>{{ store.highlightCategoryLabel(String(colorKey)) }}</q-tooltip>
        </q-btn>
        <q-btn flat dense round icon="format_color_reset" size="sm" @click="highlight('')">
          <q-tooltip>{{ store.t('Clear Highlight') }}</q-tooltip>
        </q-btn>
      </q-card-section>
    </q-card>
  </q-dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { selectedText } from '../../composables/useBibleEvents'
import { useAppStore } from '../../stores/appStore'
import { verseComparisonBibles } from '../../utils/bibleOptions'

const store = useAppStore()
const $q = useQuasar()
const open = ref(false)
const b = ref(1)
const c = ref(1)
const v = ref(1)
const sourceBible = ref('NET')
const sourceRoot = ref<HTMLElement | null>(null)

const emit = defineEmits<{ (e: 'highlighted'): void }>()

function show(book: number, chap: number, verse: number, bible?: string, root?: HTMLElement | null) {
  b.value = book
  c.value = chap
  v.value = verse
  sourceBible.value = bible || store.currentBible
  sourceRoot.value = root || null
  open.value = true
}

function passageOpts(extra: Record<string, unknown> = {}) {
  return { b: b.value, c: c.value, v: v.value, bible: sourceBible.value, ...extra }
}

function openTool(tool: string) {
  const opts = passageOpts()
  if ((tool === 'Commentary' || tool === 'Notes') && opts.v === 0) opts.v = 1
  store.openInArea2(tool, opts, true)
}

function reference() {
  return `${store.bookName(b.value, true)} ${c.value}:${v.value}`
}

function versePlain() {
  const id = `v${b.value}.${c.value}.${v.value}`
  const vid = sourceRoot.value?.querySelector(`[id="${id}"]`) || document.getElementById(id)
  const verse = vid?.closest('verse')
  const text = (verse?.textContent || '').replace(/^\s*\d+\s*/, '').replace(/\s+/g, ' ').trim()
  return text ? `[${reference()}] ${text}` : `[${reference()}]`
}

async function copyVerse() {
  const text = versePlain()
  try {
    await navigator.clipboard.writeText(text)
    $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
  } catch {
    $q.notify({ message: text, timeout: 4000 })
  }
}

const bookmarked = computed(() => store.isBookmarked(b.value, c.value, v.value, sourceBible.value))

function bookmark() {
  const added = store.addBookmark(b.value, c.value, v.value, sourceBible.value)
  $q.notify({ message: store.t(added ? 'Bookmarked' : 'Bookmark removed'), type: added ? 'positive' : 'info', timeout: 1200 })
}

async function addToNotepad() {
  const block = versePlain()
  const current = (await callGo<string>('GetNotepad')) || ''
  const sep = current && !current.endsWith('\n') ? '\n\n' : current ? '\n' : ''
  await callGo('SaveNotepad', `${current}${sep}${block}\n`)
  store.openInArea2('Notepad', { query: block, label: store.t('Notepad') }, true)
}

function comparisonBibles() {
  return verseComparisonBibles({
    bibles: store.resources.bibles || [],
    mode: store.settings.verse_comparison_mode,
    custom: store.settings.verse_comparison_bibles || [],
    active: sourceBible.value,
    primary: store.settings.primary_bible,
  })
}

function compareVerse() {
  const bibles = comparisonBibles()
  const ref = reference()
  store.openInArea2('Verses', passageOpts({
    bible: bibles[0] || sourceBible.value,
    query: bibles.length ? `${bibles.join(',')}:::${ref}` : ref,
    label: `${store.t('Verse Comparison')} ${ref}`,
  }), true)
}

function quoteInAgents() {
  const quotes = [{ label: reference(), text: versePlain() }]
  const highlight = selectedText()
  if (highlight && !versePlain().includes(highlight)) {
    quotes.push({ label: `${store.t('Quote highlight')} · ${reference()}`, text: highlight })
  }
  store.focusAgents({ quotes })
}

function openJourney() {
  store.openInArea2('Journey', passageOpts({ query: reference(), label: store.t('Journey') }), true)
}

function deepDive() {
  store.openInArea2('MultiTool', passageOpts({ query: 'Verse Deep Dive', label: store.t('Verse Deep Dive') }), true)
}

function passageOverview() {
  store.openInArea2('MultiTool', passageOpts({ query: 'Passage Overview', label: store.t('Passage Overview') }), true)
}

function highlight(color: string) {
  store.setVerseHighlight(b.value, c.value, v.value, color)
  open.value = false
  emit('highlighted')
}

defineExpose({ show })
</script>
