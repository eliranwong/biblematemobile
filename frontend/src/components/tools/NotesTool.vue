<template>
  <div class="column full-height no-wrap q-pa-sm bm-notes" @keydown="onEditorKeydown">
    <div class="row items-center q-gutter-xs bm-minimal-hide">
      <q-btn
        flat
        dense
        round
        icon="list"
        :title="isNotepad ? `${store.t('Topics')} (${topicNotes.length})` : `${store.t('Notes')} (${notes.length})`"
        @click="showIndex = !showIndex"
      >
        <q-tooltip>{{ isNotepad ? `${store.t('Topics')} (${topicNotes.length})` : `${store.t('Notes')} (${notes.length})` }}</q-tooltip>
      </q-btn>
      <q-btn v-if="isNotepad" flat dense round icon="note_add" @click="createTopic">
        <q-tooltip>{{ store.t('Add Note') }}</q-tooltip>
      </q-btn>
      <q-input
        v-if="!isNotepad"
        v-model="passage"
        dense
        outlined
        class="col"
        style="min-width: 96px"
        :placeholder="store.t('Enter bible verse reference(s) here...')"
        enterkeyhint="go"
        @keydown.enter.prevent="jump"
      />
      <q-badge v-else-if="selectedTopic !== 'notepad'" color="primary">{{ selectedTopic }}</q-badge>
      <div class="text-subtitle2 ellipsis">{{ isNotepad ? `~/biblemate/notes/${currentTopicRelPath}` : noteKind }}</div>
      <q-space />
      <q-btn flat dense round :icon="reading ? 'edit' : 'visibility'" @click="reading = !reading">
        <q-tooltip>{{ store.t(reading ? 'Edit' : 'Read') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="cloud" :title="driveMessage" @click="driveAction">
        <q-tooltip>{{ driveMessage }}</q-tooltip>
      </q-btn>
      <q-btn color="primary" dense round icon="save" :title="store.t('Save')" @click="save">
        <q-tooltip>{{ store.t('Save') }}</q-tooltip>
      </q-btn>
      <q-btn v-if="!isNotepad || selectedTopic !== 'notepad'" flat dense icon="delete" @click="remove">
        <q-tooltip>{{ store.t('Delete this note') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense icon="download">
        <q-tooltip>{{ store.t('Save as') }}</q-tooltip>
        <q-menu>
          <q-list dense>
            <q-item clickable v-close-popup @click="downloadMarkdown">
              <q-item-section>{{ store.t('Save as') }}</q-item-section>
            </q-item>
            <q-item clickable v-close-popup @click="exportDocx">
              <q-item-section>DOCX</q-item-section>
            </q-item>
            <q-item clickable v-close-popup @click="pickImport">
              <q-item-section>{{ store.t('Import') }}</q-item-section>
            </q-item>
            <q-item clickable v-close-popup @click="exportAll">
              <q-item-section>{{ store.t('Zip All') }}</q-item-section>
            </q-item>
            <q-item clickable v-close-popup @click="importArchive">
              <q-item-section>{{ store.t('Import notes archive') }}</q-item-section>
            </q-item>
            <q-item clickable v-close-popup @click="rebuildIndex">
              <q-item-section>{{ store.t('Rebuild Index') }}</q-item-section>
            </q-item>
            <q-item v-if="isNotepad && selectedTopic === 'notepad'" clickable v-close-popup @click="clearNotepad">
              <q-item-section>{{ store.t('Clear notepad') }}</q-item-section>
            </q-item>
            <q-separator />
            <q-item clickable v-close-popup @click="shareNote">
              <q-item-section>{{ store.t('Share') }}</q-item-section>
            </q-item>
          </q-list>
        </q-menu>
      </q-btn>
      <input ref="fileInput" type="file" accept=".md,.txt,text/markdown,text/plain" style="display: none" @change="onImport" />
    </div>

    <div class="col column no-wrap relative-position bm-note-pane">
      <textarea
        v-if="!reading"
        v-model="content"
        class="bm-note-editor"
        :placeholder="store.t('Start typing your notes here...')"
      />
      <q-scroll-area v-else class="col bordered rounded-borders q-pa-md bm-note-read">
        <div class="bm-study-html" v-html="rendered" />
      </q-scroll-area>
      <div v-if="showIndex" class="bm-note-index column">
        <q-input v-model="filter" dense outlined :placeholder="store.t('Find a note')" class="q-mb-xs" />
        <q-scroll-area class="col">
          <q-list v-if="isNotepad" dense>
            <q-item
              v-for="topic in filteredTopics"
              :key="topic.name"
              clickable
              :active="topic.name === selectedTopic"
              active-class="bg-primary text-white"
              @click="openTopic(topic.name)"
            >
              <q-item-section>
                <q-item-label>{{ topic.name === 'notepad' ? store.t('Notepad') : topic.title }}</q-item-label>
                <q-item-label v-if="topic.snippet" caption class="ellipsis">{{ topic.snippet }}</q-item-label>
              </q-item-section>
            </q-item>
            <q-item v-if="!filteredTopics.length">
              <q-item-section class="text-grey">{{ store.t('No saved notes yet.') }}</q-item-section>
            </q-item>
          </q-list>
          <q-list v-else dense>
            <q-item
              v-for="note in filteredNotes"
              :key="note.key"
              clickable
              :active="note.b === tab.b && note.c === tab.c && note.v === tab.v"
              active-class="bg-primary text-white"
              @click="openNote(note)"
            >
              <q-item-section>
                <q-item-label>{{ note.label }}</q-item-label>
                <q-item-label v-if="note.snippet" caption class="ellipsis">{{ note.snippet }}</q-item-label>
              </q-item-section>
            </q-item>
            <q-item v-if="!filteredNotes.length">
              <q-item-section class="text-grey">{{ store.t('No saved notes yet.') }}</q-item-section>
            </q-item>
          </q-list>
        </q-scroll-area>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { marked } from 'marked'
import { callGo, onGoEvent } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'
import { shareTextContent } from '../../utils/print'

function shareNote() {
  const title = isNotepad.value && selectedTopic.value ? selectedTopic.value : store.tabCaption(props.tab)
  void shareTextContent(title, content.value || '')
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()
const isNotepad = computed(() => props.tab.title === 'Notepad')
const noteKind = computed(() => {
  if ((props.tab.c || 0) <= 0 && (props.tab.v || 0) <= 0) return store.t('Book')
  if ((props.tab.v || 0) <= 0) return store.t('Chapter')
  return store.t('Verse')
})
const noteLabel = computed(() => {
  const c = props.tab.c === 0 ? 0 : (props.tab.c || 0)
  const v = props.tab.v === 0 ? 0 : (props.tab.v || 0)
  if (c <= 0 && v <= 0) return store.bookName(props.tab.b, true)
  if (v <= 0) return `${store.bookName(props.tab.b)} ${c}`
  return `${store.bookName(props.tab.b)} ${c}:${v}`
})
const content = ref('')
const loaded = ref('')
const driveConnected = ref(false)
const driveMessage = ref(store.t('Google Drive'))
const passage = ref('')
const filter = ref('')
const showIndex = ref(false)
const reading = ref(false)
interface NoteItem {
  key: string
  b: number
  c: number
  v: number
  label: string
  snippet?: string
}
interface TopicNoteItem {
  name: string
  title: string
  rel_path: string
  snippet?: string
}
const notes = ref<NoteItem[]>([])
const topicNotes = ref<TopicNoteItem[]>([])
const selectedTopic = ref('notepad')
const currentTopicRelPath = computed(() =>
  selectedTopic.value === 'notepad' ? 'notepad.md' : `topics/${selectedTopic.value}.md`,
)
const contentHits = ref<Record<string, string>>({})
let filterTimer = 0
function shortNoteQuery(q: string) {
  const chars = [...q]
  if (chars.length === 0) return true
  if (chars.length >= 2) return false
  return chars[0].charCodeAt(0) <= 127
}
watch(filter, (val) => {
  window.clearTimeout(filterTimer)
  const q = val.trim()
  if (shortNoteQuery(q)) {
    contentHits.value = {}
    return
  }
  filterTimer = window.setTimeout(async () => {
    const hits = (await callGo<{ key: string; snippet: string }[]>('SearchNotes', q)) || []
    const map: Record<string, string> = {}
    for (const hit of hits) map[hit.key] = hit.snippet
    contentHits.value = map
  }, 200)
})
const filteredNotes = computed(() => {
  const q = filter.value.trim().toLowerCase()
  if (!q) return notes.value
  const byLabel = notes.value
    .filter((note) => note.label.toLowerCase().includes(q))
    .map((note) => ({ ...note, snippet: contentHits.value[note.key] || '' }))
  const seen = new Set(byLabel.map((note) => note.key))
  const extra: NoteItem[] = []
  for (const [key, snippet] of Object.entries(contentHits.value)) {
    if (seen.has(key)) continue
    if (key === 'notepad') {
      extra.push({ key, b: 0, c: 0, v: 0, label: store.t('Notepad'), snippet })
      continue
    }
    const item = noteItem(key)
    if (item) extra.push({ ...item, snippet })
  }
  return [...byLabel, ...extra]
})

const filteredTopics = computed(() => {
  const q = filter.value.trim().toLowerCase()
  if (!q) return topicNotes.value
  return topicNotes.value.filter((topic) => {
    const key = topic.name === 'notepad' ? 'notepad' : `topic:${topic.name}`
    return (
      topic.title.toLowerCase().includes(q) ||
      (topic.snippet || '').toLowerCase().includes(q) ||
      !!contentHits.value[key]
    )
  })
})

const rendered = ref('')
const fileInput = ref<HTMLInputElement | null>(null)
let renderTimer = 0

function schedulePreview() {
  window.clearTimeout(renderTimer)
  renderTimer = window.setTimeout(() => void renderPreview(), 150)
}

async function renderPreview() {
  const html = marked.parse(content.value || '') as string
  if (!html.trim()) {
    rendered.value = ''
    return
  }
  rendered.value = (await callGo<string>('LinkNoteHTML', html)) || html
}

function noteItem(key: string): NoteItem | null {
  const parts = key.split('_').map((part) => Number(part))
  if (parts.length !== 3 || parts.some((n) => Number.isNaN(n))) return null
  const [b, c, v] = parts
  let label = store.bookName(b, true)
  if (c <= 0 && v <= 0) label = `${label} · ${store.t('Book Note')}`
  else if (v <= 0) label = `${store.bookName(b)} ${c} · ${store.t('Chapter Note')}`
  else label = `${store.bookName(b)} ${c}:${v}`
  return { key, b, c, v, label }
}

async function loadIndex() {
  if (isNotepad.value) {
    topicNotes.value = (await callGo<TopicNoteItem[]>('ListTopicNotes')) || []
    if (selectedTopic.value !== 'notepad' && !topicNotes.value.some((t) => t.name === selectedTopic.value)) {
      selectedTopic.value = 'notepad'
    }
    return
  }
  const keys = (await callGo<string[]>('ListAllNotes')) || []
  notes.value = keys
    .map(noteItem)
    .filter((note): note is NoteItem => !!note)
    .sort((a, b) => a.b - b.b || a.c - b.c || a.v - b.v)
}

function openTopic(name: string) {
  selectedTopic.value = name || 'notepad'
  showIndex.value = false
  void load()
}

function createTopic() {
  $q.dialog({
    title: store.t('Add Note'),
    message: store.t('Please enter a name for your file:'),
    prompt: {
      model: '',
      type: 'text',
    },
    cancel: true,
    persistent: false,
  }).onOk(async (raw: string) => {
    const clean = (raw || '').trim().replace(/\.md$/i, '')
    if (!clean) return
    try {
      await callGo('SaveTopicNote', clean, `# ${clean}\n\n`)
      selectedTopic.value = clean.toLowerCase() === 'notepad' ? 'notepad' : clean
      await loadIndex()
      await load()
      showIndex.value = false
      reading.value = false
    } catch (err) {
      $q.notify({ message: String(err), type: 'warning' })
    }
  })
}

function openNote(note: NoteItem) {
  if (note.key === 'notepad') {
    store.openInArea2('Notepad', { label: store.t('Notepad') }, true)
    return
  }
  props.tab.b = note.b
  props.tab.c = note.c
  props.tab.v = note.v
}

async function load() {
  if (!isNotepad.value) passage.value = noteLabel.value
  if (isNotepad.value) {
    content.value = await callGo<string>('GetTopicNote', selectedTopic.value)
  } else {
    content.value = await callGo<string>('GetNote', props.tab.b, props.tab.c, props.tab.v)
  }
  loaded.value = content.value
}

function driveText(st?: { message?: string; last_sync?: string } | null) {
  if (st?.last_sync) {
    const when = new Date(st.last_sync)
    if (!Number.isNaN(when.getTime())) return `${store.t('Last sync')} ${when.toLocaleString()}`
  }
  const message = st?.message || ''
  return message ? store.t(message) : store.t('Google Drive')
}

async function refreshDrive() {
  const st = await callGo<{ connected: boolean; message: string; last_sync?: string }>('NotesSyncStatus')
  driveConnected.value = !!st?.connected
  driveMessage.value = driveText(st)
}

async function driveAction() {
  if (driveConnected.value) {
    const report = await callGo<{ error?: string; uploaded: number; downloaded: number; conflicts: number }>('SyncNotesNow')
    if (report?.error) $q.notify({ message: store.t(report.error), type: 'warning' })
    else $q.notify({ message: store.t('Notes synced'), type: 'positive', timeout: 1200 })
  } else {
    $q.notify({ message: store.t('Opening Google sign-in'), type: 'info', timeout: 1500 })
    const st = await callGo<{ message: string; connected: boolean; last_sync?: string }>('ConnectGoogleDrive')
    driveConnected.value = !!st?.connected
    driveMessage.value = driveText(st)
    $q.notify({ message: driveMessage.value, type: st?.connected ? 'positive' : 'warning' })
  }
  if (content.value === loaded.value) await load()
  await loadIndex()
}

async function jump() {
  const raw = passage.value.trim()
  const refs = (await callGo<{ b: number; c: number; v: number }[]>('CommentaryPassages', raw)) || []
  if (refs.length) {
    props.tab.b = refs[0].b
    props.tab.c = refs[0].c
    props.tab.v = refs[0].v
    return
  }
  if (raw && !/\d/.test(raw)) {
    const book = (await callGo<{ b: number; c: number; v: number }[]>('CommentaryPassages', `${raw} 1`)) || []
    if (book.length) {
      props.tab.b = book[0].b
      props.tab.c = 0
      props.tab.v = 0
      return
    }
  }
  $q.notify({ message: store.t('No passage in that reference'), type: 'warning' })
}

async function persist() {
  if (isNotepad.value) {
    await callGo('SaveTopicNote', selectedTopic.value, content.value)
    loaded.value = content.value
    await loadIndex()
    return
  }
  await callGo('SaveNote', props.tab.b, props.tab.c, props.tab.v, content.value)
  loaded.value = content.value
  store.noteRevision++
  await loadIndex()
}

let pendingSyncNotify = false
let pendingSyncTimer = 0

function markPendingSyncNotify() {
  pendingSyncNotify = true
  if (pendingSyncTimer) window.clearTimeout(pendingSyncTimer)
  pendingSyncTimer = window.setTimeout(() => {
    pendingSyncNotify = false
  }, 10000)
}

function onEditorKeydown(e: KeyboardEvent) {
  if ((e.metaKey || e.ctrlKey) && !e.altKey && !e.shiftKey && e.key.toLowerCase() === 's') {
    e.preventDefault()
    void save()
  }
}

async function save() {
  await persist()
  markPendingSyncNotify()
  $q.notify({ message: store.t('Saved!'), type: 'positive', timeout: 1200 })
}

function remove() {
  if (isNotepad.value) {
    if (selectedTopic.value === 'notepad') return
    $q.dialog({
      title: store.t('Delete this note'),
      message: `${selectedTopic.value}.md`,
      cancel: { label: store.t('Cancel'), flat: true },
      ok: { label: store.t('Delete'), color: 'negative' },
    }).onOk(async () => {
      await callGo('DeleteTopicNote', selectedTopic.value)
      selectedTopic.value = 'notepad'
      await loadIndex()
      await load()
      $q.notify({ message: store.t('Deleted'), type: 'positive', timeout: 1200 })
    })
    return
  }
  $q.dialog({
    title: store.t('Delete this note'),
    message: noteLabel.value,
    cancel: { label: store.t('Cancel'), flat: true },
    ok: { label: store.t('Delete'), color: 'negative' },
  }).onOk(async () => {
    await callGo('SaveNote', props.tab.b, props.tab.c, props.tab.v, '')
    content.value = ''
    loaded.value = ''
    store.noteRevision++
    await loadIndex()
    $q.notify({ message: store.t('Deleted'), type: 'positive', timeout: 1200 })
  })
}

async function downloadMarkdown() {
  const name = isNotepad.value
    ? currentTopicRelPath.value
    : `Note_${store.bookName(props.tab.b)}_${props.tab.c}_${props.tab.v}.md`
  try {
    const saved = await callGo<string>('ExportMarkdown', name, content.value)
    if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
  } catch (err) {
    $q.notify({ message: String(err), type: 'warning' })
  }
}

async function exportAll() {
  try {
    const saved = await callGo<string>('ExportNotesZip')
    if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
  } catch (err) {
    $q.notify({ message: err instanceof Error ? err.message : store.t('No notes to export'), type: 'warning' })
  }
}

async function rebuildIndex() {
  await loadIndex()
  store.noteRevision++
  $q.notify({ message: store.t('Index rebuilt'), type: 'positive', timeout: 1200 })
}

async function importArchive() {
  try {
    const n = await callGo<number>('ImportNotesArchive')
    if (!n) return
    store.noteRevision++
    await loadIndex()
    await load()
    $q.notify({ message: `${store.t('Imported')} ${n} ${store.t('Notes')}`, type: 'positive' })
  } catch (err) {
    $q.notify({ message: err instanceof Error ? err.message : store.t('Could not import notes'), type: 'warning' })
  }
}

function pickImport() {
  fileInput.value?.click()
}

async function onImport(ev: Event) {
  const input = ev.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  content.value = await file.text()
  await persist()
  $q.notify({ message: `${store.t('Imported')} ${file.name}`, type: 'positive', timeout: 1200 })
}

function clearNotepad() {
  $q.dialog({
    title: store.t('Clear the notepad?'),
    message: store.t('This removes the text saved in the notepad.'),
    cancel: { label: store.t('Cancel'), flat: true },
    ok: { label: store.t('Delete'), color: 'negative' },
  }).onOk(async () => {
    content.value = ''
    await callGo('SaveNotepad', '')
    $q.notify({ message: store.t('Cleared'), type: 'positive', timeout: 1200 })
  })
}

async function exportDocx() {
  const name = isNotepad.value
    ? (selectedTopic.value === 'notepad' ? 'Notepad' : selectedTopic.value)
    : `Note_${store.bookName(props.tab.b)}_${props.tab.c}_${props.tab.v}`
  const saved = await callGo<string>('ExportDOCX', name, content.value)
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

function applyNoteQuery(raw: string) {
  if (isNotepad.value) return
  const q = raw.trim()
  if (!q) return
  filter.value = q
  showIndex.value = true
}

watch(content, schedulePreview)
watch(() => [props.tab.title, props.tab.b, props.tab.c, props.tab.v], load)
watch(() => store.noteRevision, () => {
  if (!isNotepad.value && content.value === loaded.value) void load()
})
watch(() => props.tab.query, (q) => applyNoteQuery(q || ''))
const refreshOnChange = async (report?: { error?: string }) => {
  if (content.value === loaded.value) await load()
  await loadIndex()
  await refreshDrive()
  if (!isNotepad.value) store.noteRevision++
  if (pendingSyncNotify && report && typeof report === 'object' && !report.error) {
    pendingSyncNotify = false
    if (pendingSyncTimer) window.clearTimeout(pendingSyncTimer)
    $q.notify({ message: store.t('Saved and synced!'), type: 'positive', timeout: 1500 })
  }
}
const stopSync = onGoEvent('notes-sync', (report: { error?: string }) => {
  void refreshOnChange(report)
})
const stopUpdated = onGoEvent('notes-updated', () => {
  void refreshOnChange()
})
onMounted(async () => {
  applyNoteQuery(props.tab.query || '')
  await load()
  await loadIndex()
  await refreshDrive()
})
onUnmounted(() => {
  stopSync()
  stopUpdated()
  if (pendingSyncTimer) window.clearTimeout(pendingSyncTimer)
})
</script>

<style scoped>
.bm-notes {
  min-height: 0;
  gap: 8px;
}
.bm-note-pane {
  min-height: 0;
}
.bm-note-read {
  min-height: 0;
}
.bm-note-index {
  position: absolute;
  z-index: 2;
  top: 0;
  bottom: 0;
  left: 0;
  width: min(320px, 80%);
  padding: 8px;
  background: var(--bm-panel, #fff);
  border-right: 1px solid rgba(128, 128, 128, 0.35);
  box-shadow: 4px 0 16px rgba(0, 0, 0, 0.12);
}
.bm-note-editor {
  flex: 1 1 0;
  width: 100%;
  height: auto;
  min-height: 0;
  box-sizing: border-box;
  resize: none;
  overflow: auto;
  border: 1px solid rgba(128, 128, 128, 0.45);
  border-radius: 4px;
  padding: 12px 14px;
  font-family: inherit;
  font-size: 1.15rem;
  line-height: 1.6;
  background: transparent;
  color: inherit;
}
.bm-note-editor:focus {
  outline: 2px solid var(--q-primary);
  outline-offset: -1px;
}
.bm-note-editor::placeholder {
  color: #9ca3af;
}
</style>
