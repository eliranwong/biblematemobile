<template>
  <q-dialog v-model="store.bibleSelectDialogOpen">
    <q-card style="width: min(95vw, 620px); max-width: 95vw">
      <q-card-section class="row items-center q-pb-none">
        <div class="text-h6">{{ store.t('Bible') }}</div>
        <q-space />
        <q-btn-toggle
          v-model="store.bibleSelectTargetArea"
          dense
          no-caps
          toggle-color="primary"
          :options="[
            { label: store.t('Bible Area'), value: 1 },
            { label: store.t('Tool Area'), value: 2 },
          ]"
          class="q-mr-sm"
        />
        <q-btn icon="close" flat round dense v-close-popup>
          <q-tooltip>{{ store.t('Close') }}</q-tooltip>
        </q-btn>
      </q-card-section>

      <q-card-section class="q-gutter-sm">
        <q-select
          v-model="selectedBible"
          :options="bibleOptions"
          option-value="value"
          option-label="label"
          :label="store.t('Bible Version')"
          outlined
          dense
          use-input
          input-debounce="0"
          emit-value
          map-options
          :display-value="selectedBible"
          @filter="filterBibles"
        >
          <template #option="scope">
            <q-item v-if="scope.opt.header" dense class="text-caption text-weight-bold text-primary">
              <q-item-section>{{ store.t(scope.opt.label) }}</q-item-section>
            </q-item>
            <q-item v-else v-bind="scope.itemProps">
              <q-item-section>{{ scope.opt.label }}</q-item-section>
            </q-item>
          </template>
        </q-select>
        <div class="row q-col-gutter-sm">
          <div class="col-12 col-sm-6">
            <div class="text-caption q-mb-xs">{{ store.t('Old Testament') }} / {{ store.t('New Testament') }}</div>
            <q-input v-model="bookQuery" dense outlined clearable class="q-mb-xs" :placeholder="store.t('Book')" />
            <q-scroll-area style="height: 175px" class="bordered rounded-borders">
              <q-list dense>
                <q-item
                  v-for="i in shownBooks"
                  :key="i"
                  clickable
                  :active="selectedBook === i"
                  active-class="bg-primary text-white"
                  @click="selectBook(i)"
                >
                  <q-item-section>{{ i }}. {{ store.bookName(i, true) }}</q-item-section>
                </q-item>
              </q-list>
            </q-scroll-area>
          </div>
          <div class="col-6 col-sm-3">
            <div class="text-caption q-mb-xs">{{ store.t('Chapter') }}</div>
            <q-scroll-area style="height: 210px" class="bordered rounded-borders">
              <div class="row q-pa-xs q-gutter-xs">
                <q-btn
                  v-for="ch in chapterIds"
                  :key="ch"
                  :label="String(ch)"
                  size="sm"
                  :color="selectedChapter === ch ? 'primary' : 'grey-7'"
                  :flat="selectedChapter !== ch"
                  @click="selectChapter(ch)"
                />
              </div>
            </q-scroll-area>
          </div>
          <div class="col-6 col-sm-3">
            <div class="text-caption q-mb-xs">{{ store.t('Verse') }}</div>
            <q-scroll-area style="height: 210px" class="bordered rounded-borders">
              <div class="row q-pa-xs q-gutter-xs">
                <q-btn
                  v-for="vs in verseIds"
                  :key="vs"
                  :label="String(vs)"
                  size="sm"
                  :color="selectedVerse === vs ? 'secondary' : 'grey-7'"
                  :flat="selectedVerse !== vs"
                  @click="confirm(vs)"
                />
              </div>
            </q-scroll-area>
          </div>
        </div>
      </q-card-section>

      <q-card-actions align="right">
        <q-btn flat :label="store.t('Cancel')" v-close-popup />
        <q-btn color="primary" :label="store.t('Open')" @click="confirm(selectedVerse)" />
      </q-card-actions>
    </q-card>
  </q-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { callGo } from '../../bridge/wails'
import { useAppStore } from '../../stores/appStore'
import { bookMatches, groupedBibleOptions, readerTitle } from '../../utils/bibleOptions'

const store = useAppStore()
const selectedBible = ref(store.currentBible)
const bibleOptions = ref(groupedBibleOptions(store.resources.bibles, store.resources.bible_names))

function filterBibles(val: string, update: (fn: () => void) => void) {
  update(() => {
    bibleOptions.value = groupedBibleOptions(store.resources.bibles, store.resources.bible_names, val)
  })
}
const selectedBook = ref(store.currentBCV.b)
const selectedChapter = ref(store.currentBCV.c)
const selectedVerse = ref(store.currentBCV.v)

const fallbackBooks = Array.from({ length: 66 }, (_, i) => i + 1)
const bookIds = ref<number[]>(fallbackBooks)
const bookQuery = ref('')
const shownBooks = computed(() => bookIds.value.filter((id) => bookMatches(store.booksData.abbrev, id, bookQuery.value)))
const chapterIds = ref<number[]>([1])
const verseIds = ref<number[]>([1])
let outlineToken = 0

function staticChapters(book: number) {
  const count = Number(store.booksData.chapters[String(book)] || 0)
  return count > 0 ? Array.from({ length: count }, (_, i) => i + 1) : [1]
}

function staticVerses(book: number, chapter: number) {
  const count = Number(store.booksData.verses?.[String(book)]?.[String(chapter)] || 0)
  return count > 0 ? Array.from({ length: count }, (_, i) => i + 1) : [1]
}

async function refreshOutline() {
  const token = ++outlineToken
  const bible = selectedBible.value
  const books = (await callGo<number[]>('GetBibleBookList', bible)) || []
  if (token !== outlineToken) return
  bookIds.value = books.length ? books : fallbackBooks
  if (!bookIds.value.includes(selectedBook.value)) {
    selectedBook.value = bookIds.value[0]
    selectedChapter.value = 1
    selectedVerse.value = 1
  }
  const chapters = (await callGo<number[]>('GetBibleChapterList', bible, selectedBook.value)) || []
  if (token !== outlineToken) return
  chapterIds.value = chapters.length ? chapters : staticChapters(selectedBook.value)
  if (!chapterIds.value.includes(selectedChapter.value)) {
    selectedChapter.value = chapterIds.value[0]
    selectedVerse.value = 1
  }
  const verses = (await callGo<number[]>('GetBibleVerseList', bible, selectedBook.value, selectedChapter.value)) || []
  if (token !== outlineToken) return
  verseIds.value = verses.length ? verses : staticVerses(selectedBook.value, selectedChapter.value)
  if (!verseIds.value.includes(selectedVerse.value)) selectedVerse.value = verseIds.value[0] || 1
}

watch(
  () => store.bibleSelectDialogOpen,
  (open) => {
    if (!open) return
    selectedBible.value = store.currentBible
    selectedBook.value = store.currentBCV.b
    selectedChapter.value = store.currentBCV.c
    selectedVerse.value = store.currentBCV.v
    void refreshOutline()
  }
)

watch(selectedBible, () => {
  if (store.bibleSelectDialogOpen) void refreshOutline()
})

function selectBook(b: number) {
  selectedBook.value = b
  selectedChapter.value = 1
  selectedVerse.value = 1
  void refreshOutline()
}

function selectChapter(c: number) {
  selectedChapter.value = c
  selectedVerse.value = 1
  void refreshOutline()
}

function confirm(v: number) {
  selectedVerse.value = v
  if (store.bibleSelectTargetArea === 1) {
    store.openInArea1(selectedBible.value, selectedBook.value, selectedChapter.value, selectedVerse.value)
  } else {
    store.openInArea2(readerTitle(selectedBible.value), {
      bible: selectedBible.value,
      b: selectedBook.value,
      c: selectedChapter.value,
      v: selectedVerse.value,
      label: `${selectedBible.value} ${store.bookName(selectedBook.value)} ${selectedChapter.value}`,
    })
  }
  store.bibleSelectDialogOpen = false
}
</script>
