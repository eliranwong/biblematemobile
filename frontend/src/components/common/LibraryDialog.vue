<template>
  <q-dialog v-model="store.libraryDialogOpen">
    <q-card style="width: 520px; max-width: 92vw">
      <q-card-section class="row items-center q-pb-none">
        <div class="text-h6">{{ store.t('Bookmarks & History') }}</div>
        <q-space />
        <q-btn flat round dense icon="close" v-close-popup>
          <q-tooltip>{{ store.t('Close') }}</q-tooltip>
        </q-btn>
      </q-card-section>
      <q-tabs v-model="tab" dense align="left" active-color="primary">
        <q-tab name="bookmarks" :label="store.t('Bookmarks')" no-caps />
        <q-tab name="highlights" :label="store.t('Highlights')" no-caps />
        <q-tab name="history" :label="store.t('History')" no-caps />
      </q-tabs>
      <q-separator />
      <q-tab-panels v-model="tab" animated>
        <q-tab-panel name="bookmarks" class="q-pa-sm">
          <q-list v-if="bookmarks.length" dense separator>
            <q-item v-for="(bm, idx) in bookmarks" :key="idx" clickable @click="openBookmark(bm)">
              <q-item-section avatar><q-icon name="bookmark" color="primary" /></q-item-section>
              <q-item-section>{{ store.bookmarkLabel(bm) }}</q-item-section>
              <q-item-section side>
                <q-btn flat dense round icon="delete" color="negative" @click.stop="store.removeBookmark(idx)">
                  <q-tooltip>{{ store.t('Remove') }}</q-tooltip>
                </q-btn>
              </q-item-section>
            </q-item>
          </q-list>
          <div v-else class="text-grey q-pa-md">{{ store.t('No bookmarks yet.') }}</div>
          <q-btn v-if="bookmarks.length" flat dense no-caps color="negative" :label="store.t('Clear All')" class="q-mt-sm" @click="store.clearBookmarks()" />
        </q-tab-panel>
        <q-tab-panel name="highlights" class="q-pa-sm">
          <div class="row q-gutter-xs q-mb-sm">
            <q-btn dense no-caps outline :color="colorFilter ? 'grey' : 'primary'" :label="store.t('All')" @click="colorFilter = ''" />
            <q-btn
              v-for="(item, key) in store.highlightPalette"
              :key="key"
              dense
              no-caps
              outline
              :label="store.t(item.label)"
              :style="{ borderColor: item.swatch, color: colorFilter === key ? item.swatch : undefined }"
              @click="colorFilter = String(key)"
            />
          </div>
          <q-list v-if="highlights.length" dense separator>
            <q-item v-for="hl in highlights" :key="hl.key" clickable @click="openHighlight(hl)">
              <q-item-section avatar>
                <span class="bm-swatch" :style="{ background: swatch(hl.color) }" />
              </q-item-section>
              <q-item-section>{{ hl.label }} · {{ colorLabel(hl.color) }}</q-item-section>
              <q-item-section side>
                <q-btn flat dense round icon="delete" color="negative" @click.stop="store.setVerseHighlight(hl.b, hl.c, hl.v, '')">
                  <q-tooltip>{{ store.t('Remove') }}</q-tooltip>
                </q-btn>
              </q-item-section>
            </q-item>
          </q-list>
          <div v-else class="text-grey q-pa-md">{{ store.t('No highlights yet.') }}</div>
        </q-tab-panel>
        <q-tab-panel name="history" class="q-pa-sm">
          <q-list v-if="history.length" dense separator>
            <q-item v-for="(item, idx) in history" :key="idx" clickable @click="openHistory(item)">
              <q-item-section avatar><q-icon name="history" /></q-item-section>
              <q-item-section>{{ historyLabel(item) }}</q-item-section>
            </q-item>
          </q-list>
          <div v-else class="text-grey q-pa-md">{{ store.t('No reading history yet.') }}</div>
          <q-btn v-if="history.length" flat dense no-caps color="negative" :label="store.t('Clear All')" class="q-mt-sm" @click="store.clearHistory()" />
        </q-tab-panel>
      </q-tab-panels>
    </q-card>
  </q-dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useAppStore } from '../../stores/appStore'
import { bibleCode } from '../../utils/bibleOptions'

const store = useAppStore()
const tab = ref('bookmarks')
const colorFilter = ref('')

const bookmarks = computed(() => (store.settings.bookmarks || []) as any[])
const history = computed(() => (store.settings.reading_history || []) as any[])
const highlights = computed(() => {
  const raw = (store.settings.verse_highlights || {}) as Record<string, string>
  const rows = Object.entries(raw)
    .map(([key, color]) => {
      const [b, c, v] = key.split('.').map(Number)
      if (!(b > 0) || !(c >= 0) || !(v >= 0)) return null
      return { key, b, c, v, color, label: `${store.bookName(b)} ${c}:${v}` }
    })
    .filter((row): row is { key: string; b: number; c: number; v: number; color: string; label: string } => !!row)
    .filter((row) => !colorFilter.value || row.color === colorFilter.value)
  rows.sort((a, b) => a.b - b.b || a.c - b.c || a.v - b.v)
  return rows
})

function swatch(color: string) {
  return store.highlightPalette[color]?.swatch || '#eab308'
}

function colorLabel(color: string) {
  return store.t(store.highlightPalette[color]?.label || color)
}

function openBookmark(bm: any) {
  store.openInArea1(bibleCode(bm.bible) || store.currentBible, bm.b, bm.c === 0 ? 0 : (bm.c || 1), bm.v === 0 ? 0 : (bm.v || 1))
  store.libraryDialogOpen = false
}

function openHighlight(hl: { b: number; c: number; v: number }) {
  store.openInArea1(store.currentBible, hl.b, hl.c, hl.v)
  store.libraryDialogOpen = false
}

function historyLabel(item: any) {
  const code = bibleCode(item.bible)
  if (!(item?.b > 0) || !(item?.c >= 0)) return item?.label || code
  const ref = item.v === 0 || item.v > 0 ? `${store.bookName(item.b)} ${item.c}:${item.v}` : `${store.bookName(item.b)} ${item.c}`
  return code ? `${code} ${ref}` : ref
}

function openHistory(item: any) {
  store.openInArea1(bibleCode(item.bible) || store.currentBible, item.b, item.c === 0 ? 0 : (item.c || 1), item.v === 0 ? 0 : (item.v || 1))
  store.libraryDialogOpen = false
}
</script>

<style scoped>
.bm-swatch {
  display: inline-block;
  width: 12px;
  height: 12px;
  border-radius: 50%;
}
</style>
