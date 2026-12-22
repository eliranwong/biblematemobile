<template>
  <div
    v-if="visible"
    class="bm-sel-bar bm-lookup-fab row items-center no-wrap q-gutter-xs"
    @pointerdown.stop
    @click.stop
  >
    <q-btn flat dense round size="md" icon="share" @click="doShare">
      <q-tooltip>{{ store.t('Share') }}</q-tooltip>
    </q-btn>
    <q-btn flat dense round size="md" icon="content_copy" @click="doCopy">
      <q-tooltip>{{ store.t('Copy') }}</q-tooltip>
    </q-btn>
    <q-btn flat dense round size="md" icon="abc" @click="doLookup">
      <q-tooltip>{{ store.t('Lookup') }}</q-tooltip>
    </q-btn>
    <q-btn flat dense round size="md" icon="menu_book" @click="doSearch">
      <q-tooltip>{{ store.t('Search Bible') }}</q-tooltip>
    </q-btn>
    <q-btn flat dense round size="md" icon="construction">
      <q-tooltip>{{ store.t('Search Tools') }}</q-tooltip>
      <q-menu class="bm-sel-tools-menu">
        <q-list dense style="min-width: 170px">
          <q-item
            v-for="id in popupSearchTools"
            :key="id"
            clickable
            v-close-popup
            @click="searchInTool(id)"
          >
            <q-item-section>{{ store.t(toolLabel[id] || id) }}</q-item-section>
          </q-item>
        </q-list>
      </q-menu>
    </q-btn>
    <q-btn flat dense round size="md" icon="edit_note" @click="doNote">
      <q-tooltip>{{ store.t('Verse Note') }}</q-tooltip>
    </q-btn>
    <q-btn flat dense round size="md" icon="smart_toy" color="secondary" @click="doQuoteAgents">
      <q-tooltip>{{ store.t('Quote in Agents') }}</q-tooltip>
    </q-btn>
    <q-btn flat dense round size="sm" icon="close" @click="dismissed = true">
      <q-tooltip>{{ store.t('Close') }}</q-tooltip>
    </q-btn>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { Capacitor } from '@capacitor/core'
import { Share } from '@capacitor/share'
import { callGo } from '../../bridge/wails'
import { hasWordSelection, selectionForSearchWithArea } from '../../composables/useBibleEvents'
import { englishLookupState, triggerEnglishLookup } from '../../composables/useEnglishLookup'
import { useAppStore } from '../../stores/appStore'
import { noteTabPayload, searchToolIds, toolLabel } from '../../utils/toolMenu'

const store = useAppStore()
const $q = useQuasar()
const dismissed = ref(false)
const popupSearchTools = searchToolIds.filter((id) => id !== 'Verses')

watch(hasWordSelection, (has) => {
  if (has) dismissed.value = false
})

function isEditableSelection(): boolean {
  if (typeof document === 'undefined') return false
  const el = document.activeElement as HTMLElement | null
  if (!el) return false
  const tag = el.tagName
  if (tag === 'INPUT' || tag === 'TEXTAREA') return true
  if (el.isContentEditable) return true
  return false
}

const visible = computed(() => {
  if (store.settings.selection_action_bar === false) return false
  if (isEditableSelection()) return false
  return hasWordSelection.value && !dismissed.value && !englishLookupState.value.visible
})

function doLookup() {
  dismissed.value = true
  triggerEnglishLookup()
}

function doSearch() {
  const picked = selectionForSearchWithArea()
  if (!picked.text) return
  dismissed.value = true
  const bible = picked.area === 'tool' && store.activeTab2?.bible
    ? store.activeTab2.bible
    : store.currentBible || store.settings.primary_bible || 'NET'
  store.openInArea2('Verses', { bible, query: `${bible}:::${picked.text}`, label: `${store.t('Search')}: ${picked.text.slice(0, 24)}` }, true)
}

function searchInTool(id: string) {
  const picked = selectionForSearchWithArea()
  if (!picked.text) return
  dismissed.value = true
  store.openInArea2(id, {
    query: picked.text,
    label: `${store.t(toolLabel[id] || id)}: ${picked.text.slice(0, 24)}`,
  }, true)
}

async function doCopy() {
  const picked = selectionForSearchWithArea()
  if (!picked.text) return
  try {
    await navigator.clipboard.writeText(picked.text)
    $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
  } catch {}
  dismissed.value = true
}

async function doShare() {
  const picked = selectionForSearchWithArea()
  const words = picked.text.trim()
  if (!words) return
  dismissed.value = true
  const here = picked.bcv || store.currentBCV
  const refLabel = here.b && here.c ? `${store.bookName(here.b, true)} ${here.c}:${here.v}` : ''
  try {
    if (Capacitor.isNativePlatform()) {
      await Share.share({
        title: refLabel || 'BibleMate',
        text: words,
      })
      return
    }
    if (typeof navigator !== 'undefined' && typeof navigator.share === 'function') {
      await navigator.share({
        title: refLabel || 'BibleMate',
        text: words,
      })
      return
    }
    await navigator.clipboard.writeText(words)
    $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
  } catch {}
}

async function doNote() {
  const picked = selectionForSearchWithArea()
  const words = picked.text.trim()
  dismissed.value = true
  const here = picked.bcv || store.currentBCV
  if (words) {
    try {
      const existing = (await callGo<string>('GetNote', here.b, here.c, here.v)) || ''
      const base = existing.trimEnd()
      const next = base ? `${base}\n${words}` : words
      await callGo('SaveNote', here.b, here.c, here.v, next)
      store.noteRevision++
    } catch {}
  }
  store.focusNotes(noteTabPayload('VerseNote', here, store.bookName(here.b), store.t(toolLabel.VerseNote)))
}

function doQuoteAgents() {
  const picked = selectionForSearchWithArea()
  const words = picked.text.trim()
  if (!words) return
  dismissed.value = true
  const here = picked.bcv || store.currentBCV
  const label = `${store.bookName(here.b, true)} ${here.c}:${here.v}`
  store.focusAgents({ quotes: [{ label, text: words }] })
}
</script>

<style scoped>
.bm-sel-bar {
  position: fixed;
  left: 50%;
  bottom: 24px;
  transform: translateX(-50%);
  z-index: 6500;
  padding: 4px 10px;
  border-radius: 999px;
  max-width: calc(100vw - 16px);
  background: var(--q-dark-page, #1e1e1e);
  color: #f5f5f5;
  border: 1px solid rgba(184, 177, 88, 0.65);
  box-shadow: 0 6px 22px rgba(0, 0, 0, 0.42);
}
@media (max-width: 900px) {
  .bm-sel-bar {
    bottom: 64px;
  }
}
body.body--light .bm-sel-bar {
  background: #ffffff;
  color: #1f2937;
}
</style>
