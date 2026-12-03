<template>
  <q-dialog v-model="store.bibleSelectDialogOpen">
    <q-card
      class="column no-wrap"
      style="width: min(96vw, 1200px) !important; max-width: 96vw !important; height: 90vh !important; max-height: 90vh !important"
    >
      <q-card-section class="row items-center q-pb-none">
        <q-btn
          v-if="stepMode && step !== 'book'"
          icon="arrow_back"
          flat
          round
          dense
          class="q-mr-xs"
          @click="goBack"
        >
          <q-tooltip>{{ store.t('Back') }}</q-tooltip>
        </q-btn>
        <div class="text-h6 ellipsis">{{ dialogTitle }}</div>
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

      <q-card-section class="col column no-wrap q-gutter-sm" style="min-height: 0">
        <q-select
          v-if="!stepMode || step === 'book'"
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

        <!-- Step-by-step mobile-friendly 3-fold menu -->
        <template v-if="stepMode">
          <div class="row items-center q-gutter-xs text-caption">
            <q-chip
              dense
              clickable
              :color="step === 'book' ? 'primary' : undefined"
              :text-color="step === 'book' ? 'white' : undefined"
              :outline="step !== 'book'"
              @click="step = 'book'"
            >
              {{ store.t('Book') }}: {{ store.bookName(selectedBook) }}
            </q-chip>
            <q-icon name="chevron_right" size="xs" color="grey" />
            <q-chip
              dense
              clickable
              :color="step === 'chapter' ? 'primary' : undefined"
              :text-color="step === 'chapter' ? 'white' : undefined"
              :outline="step !== 'chapter'"
              @click="step = 'chapter'"
            >
              {{ store.t('Chapter') }} {{ selectedChapter }}
            </q-chip>
            <q-icon name="chevron_right" size="xs" color="grey" />
            <q-chip
              dense
              clickable
              :color="step === 'verse' ? 'secondary' : undefined"
              :text-color="step === 'verse' ? 'dark' : undefined"
              :outline="step !== 'verse'"
              @click="step = 'verse'"
            >
              {{ store.t('Verse') }} {{ selectedVerse }}
            </q-chip>
          </div>

          <template v-if="step === 'book'">
            <q-input v-model="bookQuery" dense outlined clearable :placeholder="store.t('Book')" />
            <q-scroll-area class="col bordered rounded-borders" style="min-height: 0">
              <div class="q-pa-xs">
                <template v-if="otBooks.length">
                  <div class="text-caption text-secondary q-mb-xs">{{ store.t('Old Testament') }}</div>
                  <div class="bm-step-grid bm-book-grid q-mb-sm">
                    <q-btn
                      v-for="b in otBooks"
                      :key="b"
                      :label="store.bookName(b)"
                      size="sm"
                      no-caps
                      :color="selectedBook === b ? 'primary' : undefined"
                      :outline="selectedBook !== b"
                      class="bm-grid-btn"
                      @click="pickStepBook(b)"
                    >
                      <q-tooltip>{{ store.bookName(b, true) }}</q-tooltip>
                    </q-btn>
                  </div>
                </template>
                <template v-if="ntBooks.length">
                  <div class="text-caption text-secondary q-mb-xs">{{ store.t('New Testament') }}</div>
                  <div class="bm-step-grid bm-book-grid q-mb-sm">
                    <q-btn
                      v-for="b in ntBooks"
                      :key="b"
                      :label="store.bookName(b)"
                      size="sm"
                      no-caps
                      :color="selectedBook === b ? 'primary' : undefined"
                      :outline="selectedBook !== b"
                      class="bm-grid-btn"
                      @click="pickStepBook(b)"
                    >
                      <q-tooltip>{{ store.bookName(b, true) }}</q-tooltip>
                    </q-btn>
                  </div>
                </template>
                <template v-if="otherBooks.length">
                  <div class="bm-step-grid bm-book-grid">
                    <q-btn
                      v-for="b in otherBooks"
                      :key="b"
                      :label="store.bookName(b)"
                      size="sm"
                      no-caps
                      :color="selectedBook === b ? 'primary' : undefined"
                      :outline="selectedBook !== b"
                      class="bm-grid-btn"
                      @click="pickStepBook(b)"
                    >
                      <q-tooltip>{{ store.bookName(b, true) }}</q-tooltip>
                    </q-btn>
                  </div>
                </template>
              </div>
            </q-scroll-area>
          </template>

          <template v-else-if="step === 'chapter'">
            <q-scroll-area class="col bordered rounded-borders" style="min-height: 0">
              <div class="bm-step-grid bm-num-grid q-pa-xs">
                <q-btn
                  v-for="ch in chapterIds"
                  :key="ch"
                  :label="String(ch)"
                  size="sm"
                  :color="selectedChapter === ch ? 'primary' : undefined"
                  :outline="selectedChapter !== ch"
                  class="bm-grid-btn"
                  @click="pickStepChapter(ch)"
                />
              </div>
            </q-scroll-area>
          </template>

          <template v-else>
            <q-scroll-area class="col bordered rounded-borders" style="min-height: 0">
              <div class="bm-step-grid bm-num-grid q-pa-xs">
                <q-btn
                  v-for="vs in verseIds"
                  :key="vs"
                  :label="String(vs)"
                  size="sm"
                  :color="selectedVerse === vs ? 'secondary' : undefined"
                  :text-color="selectedVerse === vs ? 'dark' : undefined"
                  :outline="selectedVerse !== vs"
                  class="bm-grid-btn"
                  @click="confirm(vs)"
                />
              </div>
            </q-scroll-area>
          </template>
        </template>

        <!-- Classic 3-column menu -->
        <div v-else class="col row q-col-gutter-sm" style="min-height: 0; align-content: stretch">
          <div class="col-12 col-sm-6 column no-wrap" style="min-height: 0">
            <q-input v-model="bookQuery" dense outlined clearable class="q-mb-xs" :placeholder="store.t('Book')" />
            <div class="col row q-col-gutter-xs" style="min-height: 0">
              <div class="col-6 column no-wrap" style="min-height: 0">
                <div class="text-caption q-mb-xs">{{ store.t('Old Testament') }}</div>
                <q-scroll-area class="col bordered rounded-borders" style="min-height: 0">
                  <q-list dense>
                    <q-item
                      v-for="i in otBooks"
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
              <div class="col-6 column no-wrap" style="min-height: 0">
                <div class="text-caption q-mb-xs">{{ store.t('New Testament') }}</div>
                <q-scroll-area class="col bordered rounded-borders" style="min-height: 0">
                  <q-list dense>
                    <q-item
                      v-for="i in ntBooks"
                      :key="i"
                      clickable
                      :active="selectedBook === i"
                      active-class="bg-primary text-white"
                      @click="selectBook(i)"
                    >
                      <q-item-section>{{ i }}. {{ store.bookName(i, true) }}</q-item-section>
                    </q-item>
                    <q-item
                      v-for="i in otherBooks"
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
            </div>
          </div>
          <div class="col-6 col-sm-3 column no-wrap" style="min-height: 0">
            <div class="text-caption q-mb-xs">{{ store.t('Chapter') }}</div>
            <q-scroll-area class="col bordered rounded-borders" style="min-height: 0">
              <div class="row q-pa-xs q-gutter-xs">
                <q-btn
                  v-for="ch in chapterIds"
                  :key="ch"
                  :label="String(ch)"
                  size="sm"
                  :color="selectedChapter === ch ? 'primary' : undefined"
                  :flat="selectedChapter !== ch"
                  @click="selectChapter(ch)"
                />
              </div>
            </q-scroll-area>
          </div>
          <div class="col-6 col-sm-3 column no-wrap" style="min-height: 0">
            <div class="text-caption q-mb-xs">{{ store.t('Verse') }}</div>
            <q-scroll-area class="col bordered rounded-borders" style="min-height: 0">
              <div class="row q-pa-xs q-gutter-xs">
                <q-btn
                  v-for="vs in verseIds"
                  :key="vs"
                  :label="String(vs)"
                  size="sm"
                  :color="selectedVerse === vs ? 'secondary' : undefined"
                  :text-color="selectedVerse === vs ? 'dark' : undefined"
                  :flat="selectedVerse !== vs"
                  @click="confirm(vs)"
                />
              </div>
            </q-scroll-area>
          </div>
        </div>
      </q-card-section>

      <q-card-actions align="right">
        <q-btn v-if="stepMode && step !== 'book'" outline no-caps icon="arrow_back" :label="store.t('Back')" @click="goBack" />
        <q-space v-if="stepMode && step !== 'book'" />
        <q-btn flat :label="store.t('Cancel')" v-close-popup />
        <q-btn color="primary" :label="store.t('Open')" @click="confirm(stepMode && step === 'chapter' ? 1 : selectedVerse)" />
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
const stepMode = computed(() => !!store.settings.simple_bible_menu)
const step = ref<'book' | 'chapter' | 'verse'>('book')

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
const otBooks = computed(() => shownBooks.value.filter((b) => b >= 1 && b <= 39))
const ntBooks = computed(() => shownBooks.value.filter((b) => b >= 40 && b <= 66))
const otherBooks = computed(() => shownBooks.value.filter((b) => b < 1 || b > 66))

const chapterIds = ref<number[]>([1])
const verseIds = ref<number[]>([1])
let outlineToken = 0

const dialogTitle = computed(() => {
  if (!stepMode.value) return store.t('Bible')
  if (step.value === 'book') return `${selectedBible.value} · ${store.t('Book')}`
  if (step.value === 'chapter') return `${store.bookName(selectedBook.value)} · ${store.t('Chapter')}`
  return `${store.bookName(selectedBook.value)} ${selectedChapter.value} · ${store.t('Verse')}`
})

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
    step.value = 'book'
    bookQuery.value = ''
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

function pickStepBook(b: number) {
  const sameBook = selectedBook.value === b
  selectedBook.value = b
  if (!sameBook) {
    selectedChapter.value = 1
    selectedVerse.value = 1
  }
  step.value = 'chapter'
  void refreshOutline()
}

function pickStepChapter(c: number) {
  const sameChapter = selectedChapter.value === c
  selectedChapter.value = c
  if (!sameChapter) selectedVerse.value = 1
  step.value = 'verse'
  void refreshOutline()
}

function goBack() {
  if (step.value === 'verse') step.value = 'chapter'
  else if (step.value === 'chapter') step.value = 'book'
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

<style scoped>
.bm-step-grid {
  display: grid;
  gap: 4px;
}
.bm-book-grid {
  grid-template-columns: repeat(auto-fill, minmax(58px, 1fr));
}
.bm-num-grid {
  grid-template-columns: repeat(auto-fill, minmax(46px, 1fr));
}
.bm-grid-btn {
  min-height: 32px;
  padding: 2px 4px;
  font-weight: 600;
}
</style>
