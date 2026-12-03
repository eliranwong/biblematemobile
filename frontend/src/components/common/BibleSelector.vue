<template>
  <div class="row items-center bm-passage-bar bg-transparent">
    <q-btn flat dense round icon="chevron_left" size="sm" @click="prevChapter">
      <q-tooltip>{{ store.t('Previous Chapter') }}</q-tooltip>
    </q-btn>
    <q-select
      v-model="localBible"
      :options="filteredBibles"
      option-value="value"
      option-label="value"
      dense
      outlined
      options-dense
      use-input
      input-debounce="0"
      emit-value
      map-options
      style="min-width: 64px"
      @filter="filterBibles"
      @update:model-value="onBibleChange"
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
    <q-select
      v-model="localBook"
      :options="filteredBooks"
      option-value="value"
      option-label="label"
      emit-value
      map-options
      use-input
      input-debounce="0"
      dense
      outlined
      options-dense
      style="min-width: 72px"
      @filter="filterBooks"
      @update:model-value="onBookChange"
    >
      <template #option="scope">
        <q-item v-bind="scope.itemProps">
          <q-item-section>{{ bookMenuLabel(scope.opt.value) }}</q-item-section>
        </q-item>
      </template>
    </q-select>
    <q-select
      v-model="localChapter"
      :options="filteredChapters"
      option-value="value"
      option-label="label"
      emit-value
      map-options
      use-input
      input-debounce="0"
      dense
      outlined
      options-dense
      style="min-width: 56px"
      @filter="filterChapters"
      @update:model-value="onChapterChange"
    />
    <q-select
      v-model="localVerse"
      :options="filteredVerses"
      option-value="value"
      option-label="label"
      emit-value
      map-options
      use-input
      input-debounce="0"
      dense
      outlined
      options-dense
      style="min-width: 56px"
      @filter="filterVerses"
      @update:model-value="onVerseChange"
    />
    <q-btn flat dense round icon="chevron_right" size="sm" @click="nextChapter">
      <q-tooltip>{{ store.t('Next Chapter') }}</q-tooltip>
    </q-btn>
    <div v-if="$slots.actions" class="row items-center no-wrap bm-passage-actions">
      <slot name="actions" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { callGo } from '../../bridge/wails'
import { useAppStore } from '../../stores/appStore'
import { bookMatches, groupedBibleOptions } from '../../utils/bibleOptions'

const props = defineProps<{
  bible: string
  b: number
  c: number
  v: number
}>()

const emit = defineEmits<{
  (e: 'change', payload: { bible: string; b: number; c: number; v: number }): void
  (e: 'verse', v: number): void
}>()

const store = useAppStore()
const localBible = ref(props.bible)
const filteredBibles = ref(groupedBibleOptions(store.resources.bibles, store.resources.bible_names))

function filterBibles(val: string, update: (fn: () => void) => void) {
  update(() => {
    filteredBibles.value = groupedBibleOptions(store.resources.bibles, store.resources.bible_names, val)
  })
}

watch(
  () => [store.resources.bibles, store.resources.bible_names],
  () => {
    filteredBibles.value = groupedBibleOptions(store.resources.bibles, store.resources.bible_names)
  }
)
const localBook = ref(props.b)
const localChapter = ref(props.c)
const localVerse = ref(props.v)

watch(
  () => [props.bible, props.b, props.c, props.v],
  ([nb, book, chap, verse]) => {
    localBible.value = String(nb)
    localBook.value = Number(book)
    localChapter.value = Number(chap)
    localVerse.value = Number(verse)
  }
)

const fallbackBooks = Array.from({ length: 66 }, (_, i) => i + 1)
const bookIds = ref<number[]>(fallbackBooks)
const chapterIds = ref<number[]>([1])
const verseIds = ref<number[]>([1])
const filteredBooks = ref<{ value: number; label: string }[]>([])

function bookLabel(id: number) {
  const name = store.bookName(id) || store.bookName(id, true)
  return name || `Book ${id}`
}

function bookMenuLabel(id: number) {
  const short = bookLabel(id)
  const full = store.bookName(id, true)
  return full && full !== short ? `${short} — ${full}` : short
}

const bookOptions = computed(() => bookIds.value.map((id) => ({ value: id, label: bookLabel(id) })))

function filterBooks(val: string, update: (fn: () => void) => void) {
  update(() => {
    filteredBooks.value = bookOptions.value.filter((opt) => bookMatches(store.booksData.abbrev, opt.value, val))
  })
}

watch(bookOptions, (opts) => {
  filteredBooks.value = opts
})

function staticChapters(book: number) {
  const count = Number(store.booksData.chapters[String(book)] || 1)
  return Array.from({ length: count }, (_, i) => i + 1)
}

function staticVerses(book: number, chapter: number) {
  const count = Number(store.booksData.verses?.[String(book)]?.[String(chapter)] || 1)
  return Array.from({ length: count }, (_, i) => i + 1)
}

function numberOptions(ids: number[]) {
  return ids.map((n) => ({ value: n, label: String(n) }))
}
const chapterOptions = computed(() => numberOptions(chapterIds.value.length ? chapterIds.value : staticChapters(localBook.value)))
const verseOptions = computed(() => numberOptions(verseIds.value.length ? verseIds.value : staticVerses(localBook.value, localChapter.value)))
const filteredChapters = ref<{ value: number; label: string }[]>([])
const filteredVerses = ref<{ value: number; label: string }[]>([])
function filterNumberOptions(all: { value: number; label: string }[], val: string) {
  const q = val.trim()
  return q ? all.filter((opt) => opt.label.startsWith(q)) : all
}
function filterChapters(val: string, update: (fn: () => void) => void) {
  update(() => {
    filteredChapters.value = filterNumberOptions(chapterOptions.value, val)
  })
}
function filterVerses(val: string, update: (fn: () => void) => void) {
  update(() => {
    filteredVerses.value = filterNumberOptions(verseOptions.value, val)
  })
}
watch(chapterOptions, (opts) => {
  filteredChapters.value = opts
}, { immediate: true })
watch(verseOptions, (opts) => {
  filteredVerses.value = opts
}, { immediate: true })

let outlineToken = 0

async function refreshOutline() {
  const token = ++outlineToken
  const bible = localBible.value
  const books = (await callGo<number[]>('GetBibleBookList', bible)) || []
  if (token !== outlineToken) return
  bookIds.value = books.length ? books : fallbackBooks
  let changed = false
  if (!bookIds.value.includes(localBook.value)) {
    localBook.value = bookIds.value[0]
    localChapter.value = 1
    localVerse.value = 1
    changed = true
  }
  const chapters = (await callGo<number[]>('GetBibleChapterList', bible, localBook.value)) || []
  if (token !== outlineToken) return
  chapterIds.value = chapters.length ? chapters : staticChapters(localBook.value)
  if (!chapterIds.value.includes(localChapter.value)) {
    localChapter.value = chapterIds.value[0]
    localVerse.value = 1
    changed = true
  }
  const verses = (await callGo<number[]>('GetBibleVerseList', bible, localBook.value, localChapter.value)) || []
  if (token !== outlineToken) return
  verseIds.value = verses.length ? verses : staticVerses(localBook.value, localChapter.value)
  if (!verseIds.value.includes(localVerse.value)) {
    localVerse.value = verseIds.value[0] || 1
    changed = true
  }
  if (changed) emitChange()
}

async function onBibleChange() {
  await refreshOutline()
  emitChange()
}

function emitChange() {
  emit('change', {
    bible: localBible.value,
    b: localBook.value,
    c: localChapter.value,
    v: localVerse.value,
  })
}

function onBookChange() {
  localChapter.value = 1
  localVerse.value = 1
  emitChange()
  void refreshOutline()
}

function onChapterChange() {
  localVerse.value = 1
  emitChange()
  void refreshOutline()
}

function onVerseChange() {
  emit('verse', localVerse.value)
}

function prevChapter() {
  const chapters = chapterOptions.value.map((opt) => opt.value)
  const idx = chapters.indexOf(localChapter.value)
  if (idx > 0) {
    localChapter.value = chapters[idx - 1]
    localVerse.value = 1
    emitChange()
    return
  }
  const books = bookIds.value.length ? bookIds.value : fallbackBooks
  const bi = books.indexOf(localBook.value)
  localBook.value = bi > 0 ? books[bi - 1] : books[books.length - 1]
  void refreshOutline().then(() => {
    const last = chapterIds.value[chapterIds.value.length - 1]
    if (last && localChapter.value !== last) {
      localChapter.value = last
      localVerse.value = 1
    }
    emitChange()
  })
}

function nextChapter() {
  const chapters = chapterOptions.value.map((opt) => opt.value)
  const idx = chapters.indexOf(localChapter.value)
  if (idx >= 0 && idx < chapters.length - 1) {
    localChapter.value = chapters[idx + 1]
    localVerse.value = 1
    emitChange()
    return
  }
  const books = bookIds.value.length ? bookIds.value : fallbackBooks
  const bi = books.indexOf(localBook.value)
  localBook.value = bi >= 0 && bi < books.length - 1 ? books[bi + 1] : books[0]
  localChapter.value = 1
  localVerse.value = 1
  emitChange()
  void refreshOutline()
}

watch(
  () => props.bible,
  () => {
    void refreshOutline()
  }
)

onMounted(() => {
  filteredBooks.value = bookOptions.value
  void refreshOutline()
})

defineExpose({ prevChapter, nextChapter })
</script>

<style scoped>
.bm-passage-bar {
  gap: 4px;
  padding: 2px 4px;
  border-bottom: 1px solid rgba(128, 128, 128, 0.2);
}
.bm-passage-actions {
  gap: 4px;
  margin-left: auto;
}
.bm-passage-bar :deep(.q-field__bottom) {
  display: none;
}
.bm-passage-bar :deep(.q-field--auto-height .q-field__control),
.bm-passage-bar :deep(.q-field--auto-height .q-field__native),
.bm-passage-bar :deep(.q-field--dense .q-field__control),
.bm-passage-bar :deep(.q-field--dense .q-field__marginal) {
  min-height: 32px;
  height: 32px;
}
.bm-passage-bar :deep(.q-field__native) {
  flex-wrap: nowrap;
  align-items: center;
  padding-top: 0;
  padding-bottom: 0;
}
.bm-passage-bar :deep(.q-field__input) {
  flex: 1 1 0px;
  min-width: 1px !important;
  width: 0;
  align-self: center;
}
.bm-passage-bar :deep(.q-select__selected-value) {
  align-self: center;
  line-height: 18px;
}
</style>
