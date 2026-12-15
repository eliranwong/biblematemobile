<template>
  <div class="row items-center no-wrap bm-passage-bar bg-transparent">
    <q-btn flat dense round icon="chevron_left" size="sm" @click="prevChapter">
      <q-tooltip>{{ store.t('Previous Chapter') }}</q-tooltip>
    </q-btn>
    <q-btn
      flat
      dense
      no-caps
      size="sm"
      :icon="area === 2 ? 'vertical_split' : 'menu_book'"
      :label="passageLabel"
      class="bm-passage-btn"
      @click="openBibleSelection"
    >
      <q-tooltip>{{ store.t(area === 2 ? 'Parallel Bible' : 'Bible') }}</q-tooltip>
    </q-btn>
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

const props = defineProps<{
  area?: 1 | 2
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
const localBook = ref(props.b)
const localChapter = ref(props.c)
const localVerse = ref(props.v)

const passageLabel = computed(() => {
  const shortBook = store.bookName(props.b) || store.bookName(props.b, true) || `Book ${props.b}`
  return `${props.bible} · ${shortBook} ${props.c}:${props.v || 1}`
})

function openBibleSelection() {
  store.bibleSelectTargetArea = props.area || 1
  store.bibleSelectDialogOpen = true
}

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

function staticChapters(book: number) {
  const count = Number(store.booksData.chapters[String(book)] || 1)
  return Array.from({ length: count }, (_, i) => i + 1)
}

function staticVerses(book: number, chapter: number) {
  const count = Number(store.booksData.verses?.[String(book)]?.[String(chapter)] || 1)
  return Array.from({ length: count }, (_, i) => i + 1)
}

const chapterList = computed(() => (chapterIds.value.length ? chapterIds.value : staticChapters(localBook.value)))

let outlineToken = 0

async function refreshOutline(emitOnChange = true) {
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
  if (changed && emitOnChange) emitChange()
}

function emitChange() {
  emit('change', {
    bible: localBible.value,
    b: localBook.value,
    c: localChapter.value,
    v: localVerse.value,
  })
}

function prevChapter() {
  const chapters = chapterList.value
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
  void refreshOutline(false).then(() => {
    const last = chapterIds.value[chapterIds.value.length - 1]
    if (!last || (localChapter.value === last && localVerse.value === 1)) {
      emitChange()
      return
    }
    localChapter.value = last
    localVerse.value = 1
    void refreshOutline(false).then(() => emitChange())
  })
}

function nextChapter() {
  const chapters = chapterList.value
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
.bm-passage-btn {
  min-width: 0;
}
.bm-passage-btn :deep(.q-btn__content) {
  flex-wrap: nowrap;
  white-space: nowrap;
}
.bm-passage-actions {
  gap: 4px;
  margin-left: auto;
}
</style>
