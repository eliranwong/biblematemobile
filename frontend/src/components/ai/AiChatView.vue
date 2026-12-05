<template>
  <div class="column full-height no-wrap bm-agents" @click="onAgentLink" @keydown="onEditorKeydown">
    <div class="q-pa-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <div class="row items-center no-wrap q-gutter-xs" style="overflow-x: auto">
        <q-select
          v-model="backend"
          :options="backendOptions"
          emit-value
          map-options
          dense
          outlined
          class="bm-one-line"
          style="min-width: 108px; max-width: 148px; flex: 0 1 132px"
          :disable="streaming"
        />
        <q-space />
        <q-btn flat dense round icon="tune" size="sm" @click="showOptions = !showOptions">
          <q-tooltip>{{ store.t('Persona and skill') }}</q-tooltip>
        </q-btn>
        <q-btn flat dense round icon="folder" size="sm" @click.stop="toggleFiles">
          <q-tooltip>{{ store.t('Saved studies') }}</q-tooltip>
        </q-btn>
        <q-btn flat dense round icon="history" size="sm">
          <q-tooltip>{{ store.t('History') }}</q-tooltip>
          <q-menu auto-close>
            <q-list dense style="min-width: 260px; max-width: 340px">
              <q-item-label header class="text-caption text-weight-bold">{{ store.t('History') }}</q-item-label>
              <q-item v-if="historyList.length === 0">
                <q-item-section class="text-caption text-grey">{{ store.t('No files yet') }}</q-item-section>
              </q-item>
              <q-item
                v-for="item in historyList"
                :key="item.id"
                clickable
                :active="item.id === activeConvoId"
                @click="loadHistoryItem(item)"
              >
                <q-item-section>
                  <q-item-label class="ellipsis">{{ item.title }}</q-item-label>
                  <q-item-label caption>{{ item.backend }} · {{ formatHistoryTime(item.updatedAt) }}</q-item-label>
                </q-item-section>
                <q-item-section side>
                  <q-btn
                    flat
                    dense
                    round
                    size="xs"
                    icon="close"
                    :aria-label="store.t('Delete')"
                    @click.stop="deleteHistoryItem(item.id)"
                  />
                </q-item-section>
              </q-item>
            </q-list>
          </q-menu>
        </q-btn>
        <q-btn flat dense round icon="add_comment" size="sm" @click="newConversation">
          <q-tooltip>{{ store.t('New conversation') }}</q-tooltip>
        </q-btn>
        <q-btn flat dense round icon="delete_sweep" size="sm" @click="clearChat">
          <q-tooltip>{{ store.t('Clear') }}</q-tooltip>
        </q-btn>
        <q-btn flat dense round icon="download" size="sm" @click="exportChat">
          <q-tooltip>{{ store.t('Export DOCX') }}</q-tooltip>
        </q-btn>
        <q-btn flat dense round icon="share" size="sm" @click="shareChat">
          <q-tooltip>{{ store.t('Share') }}</q-tooltip>
        </q-btn>
      </div>
      <div v-if="showOptions" class="row items-center no-wrap q-gutter-xs q-mt-xs">
        <q-select
          v-model="persona"
          :options="filteredPersonas"
          emit-value
          map-options
          use-input
          input-debounce="0"
          dense
          outlined
          :label="store.t('Persona')"
          class="col bm-one-line"
          style="min-width: 110px"
          :disable="streaming"
          @filter="filterPersonas"
        />
        <q-select
          v-model="skill"
          :options="filteredSkills"
          emit-value
          map-options
          use-input
          input-debounce="0"
          dense
          outlined
          :label="store.t('Skill')"
          class="col bm-one-line"
          style="min-width: 110px"
          :disable="streaming"
          @filter="filterSkills"
        />
      </div>
    </div>

    <div v-if="filesOpen" ref="fileTreeRef" class="bm-file-tree column no-wrap" @click.stop>
      <div class="row items-center q-px-sm q-py-xs">
        <div class="text-caption text-weight-bold col">{{ store.t('Saved studies') }}</div>
        <q-btn flat dense round icon="cloud" size="sm" :title="driveMessage" @click="driveAction">
          <q-tooltip>{{ driveMessage }}</q-tooltip>
        </q-btn>
        <q-btn flat dense round icon="note_add" size="sm" @click="createNoteFile">
          <q-tooltip>{{ store.t('Add Note') }}</q-tooltip>
        </q-btn>
        <q-btn flat dense round icon="refresh" size="sm" @click="loadFiles">
          <q-tooltip>{{ store.t('Refresh') }}</q-tooltip>
        </q-btn>
        <q-btn flat dense round icon="close" size="sm" @click="filesOpen = false">
          <q-tooltip>{{ store.t('Close') }}</q-tooltip>
        </q-btn>
      </div>
      <div v-if="selectedFileNode && !selectedFileNode.dir" class="row items-center q-px-sm q-pb-xs q-gutter-xs" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
        <div class="col text-caption ellipsis text-grey">{{ selectedFileNode.label }}</div>
        <q-btn
          v-if="canManageFile(selectedFileNode.id)"
          flat
          dense
          round
          size="xs"
          icon="drive_file_rename_outline"
          @click="renameWorkspaceFile(selectedFileNode.id)"
        >
          <q-tooltip>{{ store.t('Rename') }}</q-tooltip>
        </q-btn>
        <q-btn
          flat
          dense
          round
          size="xs"
          icon="folder_open"
          @click="revealWorkspaceFile(selectedFileNode.id)"
        >
          <q-tooltip>{{ store.t('Reveal in File Manager') }}</q-tooltip>
        </q-btn>
        <q-btn
          v-if="canManageFile(selectedFileNode.id)"
          flat
          dense
          round
          size="xs"
          color="negative"
          icon="delete"
          @click="deleteWorkspaceFile(selectedFileNode.id)"
        >
          <q-tooltip>{{ store.t('Delete') }}</q-tooltip>
        </q-btn>
      </div>
      <q-scroll-area class="col">
        <q-tree
          :nodes="fileNodes"
          node-key="id"
          dense
          no-connectors
          :selected="selectedFileId"
          @update:selected="onSelectFile"
        >
          <template #default-header="prop">
            <div class="row items-center full-width no-wrap">
              <span class="ellipsis">{{ prop.node.label }}</span>
              <q-menu v-if="!prop.node.dir" context-menu auto-close>
                <q-list dense style="min-width: 190px">
                  <q-item v-if="canManageFile(prop.node.id)" clickable @click="renameWorkspaceFile(prop.node.id)">
                    <q-item-section avatar><q-icon name="drive_file_rename_outline" size="xs" /></q-item-section>
                    <q-item-section>{{ store.t('Rename') }}</q-item-section>
                  </q-item>
                  <q-item clickable @click="revealWorkspaceFile(prop.node.id)">
                    <q-item-section avatar><q-icon name="folder_open" size="xs" /></q-item-section>
                    <q-item-section>{{ store.t('Reveal in File Manager') }}</q-item-section>
                  </q-item>
                  <q-separator v-if="canManageFile(prop.node.id)" />
                  <q-item v-if="canManageFile(prop.node.id)" clickable class="text-negative" @click="deleteWorkspaceFile(prop.node.id)">
                    <q-item-section avatar><q-icon name="delete" size="xs" /></q-item-section>
                    <q-item-section>{{ store.t('Delete') }}</q-item-section>
                  </q-item>
                </q-list>
              </q-menu>
            </div>
          </template>
        </q-tree>
        <div v-if="!fileNodes.length" class="text-caption text-grey q-pa-sm">{{ store.t('No files yet') }}</div>
      </q-scroll-area>
    </div>

    <div v-if="doc" class="col column no-wrap q-pa-sm">
      <div class="row items-center q-gutter-xs q-mb-xs">
        <q-btn flat dense no-caps icon="arrow_back" :label="store.t('Back')" @click="closeDoc" />
        <div class="col text-subtitle2 ellipsis">{{ doc.name }}</div>
        <q-btn
          v-if="doc.kind === 'md'"
          flat
          dense
          no-caps
          icon="download"
          :label="store.t('Export DOCX')"
          @click="exportDocxFile"
        />
        <q-btn
          v-if="doc.kind === 'md' && doc.editable"
          flat
          dense
          no-caps
          :icon="editing ? 'visibility' : 'edit'"
          :label="store.t(editing ? 'Read' : 'Edit')"
          @click="editing = !editing"
        />
        <q-btn v-if="editing" flat dense no-caps icon="save" :label="store.t('Save')" @click="saveDoc" />
        <q-btn v-if="doc.kind === 'docx'" flat dense no-caps icon="download" :label="store.t('Export')" @click="exportDoc" />
      </div>
      <q-scroll-area v-if="doc.kind === 'md' && !editing" class="col">
        <div class="bm-agent-body q-pr-sm" v-html="renderMarkdown(doc.text)" />
      </q-scroll-area>
      <textarea v-else-if="doc.kind === 'md'" v-model="doc.text" class="col bm-file-edit" />
      <q-scroll-area v-else-if="doc.kind === 'image'" class="col">
        <img :src="doc.image" :alt="doc.name" style="max-width: 100%; height: auto" />
      </q-scroll-area>
      <div v-else class="text-grey q-pa-md">{{ store.t('Use Export to save this Word file.') }}</div>
    </div>

    <q-scroll-area v-else ref="scrollArea" class="col q-pa-md">
      <div v-if="messages.length === 0" class="text-center text-grey q-pa-lg">
        <q-icon name="smart_toy" size="48px" color="secondary" />
        <div class="text-h6 q-mt-sm">{{ store.t('BibleMate Agents') }}</div>
        <div class="text-caption q-mt-sm" style="max-width: 460px; margin: 0 auto">
          {{ store.t('Highlight text in the Bible, then choose Quote highlight. The buttons under the conversation look up the open verse in the local Bibles. A question that is not a lookup goes to the CLI you picked above.') }}
        </div>
        <div v-if="missing.length" class="text-caption q-mt-sm">
          {{ store.t('Not installed') }}: {{ missing.join(', ') }}
        </div>
      </div>

      <div v-for="(m, idx) in messages" :key="idx" class="q-mb-md">
        <q-chat-message
          :name="m.role === 'user' ? store.t('You') : agentName"
          :sent="m.role === 'user'"
          :bg-color="m.role === 'user' ? 'primary' : (store.settings.dark_mode ? 'grey-9' : 'grey-3')"
          :text-color="m.role === 'user' ? 'white' : (store.settings.dark_mode ? 'white' : 'black')"
        >
          <div v-if="m.role === 'user'">
            <div style="white-space: pre-wrap">{{ m.content }}</div>
            <div v-if="m.content" class="row justify-end q-gutter-xs q-mt-xs">
              <q-btn
                flat
                dense
                round
                size="sm"
                class="bm-agent-copy"
                icon="edit"
                :disable="streaming"
                :aria-label="store.t('Edit')"
                @click="loadPrompt(m.content)"
              >
                <q-tooltip>{{ store.t('Edit') }}</q-tooltip>
              </q-btn>
              <q-btn
                flat
                dense
                round
                size="sm"
                class="bm-agent-copy"
                :icon="copiedIdx === idx ? 'check' : 'content_copy'"
                :aria-label="store.t('Copy')"
                @click="copyResponse(m.content, idx)"
              >
                <q-tooltip>{{ store.t('Copy') }}</q-tooltip>
              </q-btn>
            </div>
          </div>
          <div v-else>
            <div v-if="streaming && idx === messages.length - 1" class="row items-center q-mb-xs text-caption text-secondary text-weight-bold">
              <q-spinner-dots size="16px" class="q-mr-xs" />
              {{ store.t('Live execution') }}
            </div>
            <q-expansion-item
              v-if="m.thinking"
              dense
              icon="psychology"
              :label="store.t('Agent Thinking Monologue')"
              :model-value="panelShown(idx, 'think')"
              header-class="text-caption text-secondary"
              class="bm-agent-panel q-mb-xs"
              @update:model-value="setPanel(idx, 'think', $event)"
            >
              <div class="q-pa-sm bm-agent-log" v-html="renderMarkdown(m.thinking)" />
            </q-expansion-item>
            <q-expansion-item
              v-if="m.toolStatus || m.toolOutput"
              dense
              icon="construction"
              :label="store.t('Currently Executed Tool/Skill')"
              :model-value="panelShown(idx, 'tool')"
              header-class="text-caption text-secondary"
              class="bm-agent-panel q-mb-xs"
              @update:model-value="setPanel(idx, 'tool', $event)"
            >
              <div v-if="m.toolStatus" class="q-pa-sm text-caption">{{ m.toolStatus }}</div>
              <pre v-if="m.toolOutput" class="bm-agent-log q-ma-sm">{{ m.toolOutput }}</pre>
            </q-expansion-item>
            <q-expansion-item
              v-if="m.logs"
              dense
              icon="terminal"
              :label="store.t('System Logs (Stdout/Logger)')"
              :model-value="panelShown(idx, 'logs')"
              header-class="text-caption text-secondary"
              class="bm-agent-panel q-mb-sm"
              @update:model-value="setPanel(idx, 'logs', $event)"
            >
              <pre class="bm-agent-log q-ma-sm">{{ m.logs }}</pre>
            </q-expansion-item>
            <div class="bm-agent-body" v-html="renderMarkdown(m.content)" />
            <div
              v-if="m.content && !(streaming && idx === messages.length - 1)"
              class="row justify-end q-gutter-xs q-mt-xs"
            >
              <q-btn
                v-if="canRetry(m, idx)"
                flat
                dense
                round
                size="sm"
                class="bm-agent-copy"
                icon="refresh"
                :aria-label="store.t('Retry')"
                @click="retryResponse(idx)"
              >
                <q-tooltip>{{ store.t('Retry') }}</q-tooltip>
              </q-btn>
              <q-btn
                flat
                dense
                round
                size="sm"
                class="bm-agent-copy"
                icon="bookmark_add"
                :aria-label="store.t('Save')"
              >
                <q-tooltip>{{ store.t('Save') }}</q-tooltip>
                <q-menu auto-close>
                  <q-list dense style="min-width: 190px">
                    <q-item clickable @click="appendToNotepad(m.content)">
                      <q-item-section avatar><q-icon name="note_add" size="xs" /></q-item-section>
                      <q-item-section>{{ store.t('Notepad') }}</q-item-section>
                    </q-item>
                    <q-item clickable @click="saveAsVerseNote(m.content)">
                      <q-item-section avatar><q-icon name="sticky_note_2" size="xs" /></q-item-section>
                      <q-item-section>{{ store.t('Verse Note') }}</q-item-section>
                    </q-item>
                    <q-item clickable @click="saveToStudies(m.content)">
                      <q-item-section avatar><q-icon name="create_new_folder" size="xs" /></q-item-section>
                      <q-item-section>{{ store.t('Saved studies') }}</q-item-section>
                    </q-item>
                    <q-separator />
                    <q-item clickable @click="exportSingleResponse(m.content)">
                      <q-item-section avatar><q-icon name="download" size="xs" /></q-item-section>
                      <q-item-section>{{ store.t('Export DOCX') }}</q-item-section>
                    </q-item>
                  </q-list>
                </q-menu>
              </q-btn>
              <q-btn
                flat
                dense
                round
                size="sm"
                class="bm-agent-copy"
                :icon="copiedIdx === idx ? 'check' : 'content_copy'"
                :color="copiedIdx === idx ? 'positive' : undefined"
                :aria-label="store.t('Copy')"
                @click="copyResponse(m.content, idx)"
              >
                <q-tooltip>{{ store.t('Copy') }}</q-tooltip>
              </q-btn>
            </div>
          </div>
        </q-chat-message>
      </div>
    </q-scroll-area>

    <div v-if="!doc" class="bm-minimal-hide">
    <div v-if="quotes.length" class="row q-gutter-xs q-px-sm q-pt-xs">
      <q-chip
        v-for="(q, i) in quotes"
        :key="i"
        removable
        dense
        color="secondary"
        text-color="white"
        @remove="quotes.splice(i, 1)"
      >
        {{ q.label }}
      </q-chip>
    </div>
    <div class="row items-center q-gutter-xs q-px-sm q-pt-xs" style="flex-wrap: wrap">
      <q-btn
        v-for="item in lookups"
        :key="item.label"
        flat
        dense
        no-caps
        size="sm"
        color="secondary"
        :label="item.label"
        :disable="streaming"
        @click="tapLookup(item)"
      />
    </div>
    <div class="row items-center q-gutter-xs q-px-sm q-pt-xs" style="flex-wrap: wrap">
      <q-btn flat dense no-caps icon="format_quote" :label="store.t('Quote highlight')" :disable="streaming" @mousedown.prevent @click="quoteHighlight" />
      <q-btn flat dense no-caps icon="menu_book" :label="store.t('Quote this verse')" :disable="streaming" @click="quoteVerse" />
      <span>
        <q-toggle
          v-model="store.settings.auto_scroll"
          dense
          :label="store.t('Auto-scroll')"
          @update:model-value="store.saveSettings()"
        />
        <q-tooltip>{{ store.t('Scroll to the end automatically') }}</q-tooltip>
      </span>
      <q-btn flat dense no-caps icon="auto_awesome" :label="store.t('Suggestion')" :disable="streaming">
        <q-menu auto-close>
          <q-list dense style="min-width: 220px">
            <q-item
              v-for="preset in studyPresets"
              :key="preset.label"
              clickable
              @click="applyPreset(preset.prompt)"
            >
              <q-item-section avatar><q-icon :name="preset.icon" size="xs" /></q-item-section>
              <q-item-section>{{ preset.label }}</q-item-section>
            </q-item>
          </q-list>
        </q-menu>
      </q-btn>
    </div>
    <div v-if="slashVisible" class="q-px-sm q-pt-xs">
      <q-list ref="slashListEl" dense bordered class="bm-slash rounded-borders">
        <q-item
          v-for="(cmd, i) in slashMatches"
          :key="cmd"
          clickable
          :active="i === slashIndex"
          active-class="bg-primary text-white"
          @mousedown.prevent
          @click="applySlash(cmd)"
        >
          <q-item-section class="text-mono">{{ cmd }}</q-item-section>
        </q-item>
      </q-list>
    </div>
    <div class="row items-end q-gutter-xs q-pa-sm" style="border-top: 1px solid rgba(128,128,128,0.2)">
      <q-input
        v-model="input"
        type="textarea"
        autogrow
        outlined
        dense
        class="col"
        :placeholder="store.t('Ask, or /bible NET John 3:16…  Ctrl+S or ⌘/Ctrl+Enter to send')"
        :disable="streaming"
        @keydown="onSlashKey"
        @keydown.ctrl.enter.prevent="send"
        @keydown.meta.enter.prevent="send"
        @keydown.ctrl.s.prevent="send"
        @keydown.meta.s.prevent="send"
        @keydown.escape="slashDismissed = true"
      />
      <q-btn v-if="!streaming" color="primary" icon="send" round :disable="sendDisabled" @click="send">
        <q-tooltip>{{ store.t('Send') }}</q-tooltip>
      </q-btn>
      <q-btn v-else color="negative" icon="stop" round @click="stop">
        <q-tooltip>{{ store.t('Stop') }}</q-tooltip>
      </q-btn>
    </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { marked } from 'marked'
import { callGo, onGoEvent } from '../../bridge/wails'
import { selectedText } from '../../composables/useBibleEvents'
import { TabItem, useAppStore } from '../../stores/appStore'
import { shareActiveArea } from '../../utils/print'

function shareChat() {
  void shareActiveArea('tool', {
    bible: '',
    tool: store.tabCaption(props.tab),
  })
}

interface ChatMsg {
  role: string
  content: string
  thinking?: string
  toolStatus?: string
  toolOutput?: string
  logs?: string
  failed?: boolean
}

interface BackendRow {
  id: string
  label: string
  available: boolean
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()

const backends = ref<BackendRow[]>([])
const backend = ref(store.settings.workspace_backend || 'agy')
const persona = ref(localStorage.getItem('bm-agent-persona') || 'Auto')
const skill = ref(localStorage.getItem('bm-agent-skill') || 'Auto')
const personas = ref<string[]>(['Auto'])
const skills = ref<string[]>(['Auto'])
const workspaceCommands = ref<string[]>([])
const input = ref('')
const slashDismissed = ref(false)
const slashIndex = ref(0)
const slashBuiltins = [
  '/bible', '/commentary', '/xrefs', '/lexicon', '/morphology', '/interlinear', '/original',
  '/search', '/summary', '/chapter-summary', '/analysis', '/book-analysis', '/testimony',
]
const slashMatches = computed(() => {
  const value = input.value
  if (!value.startsWith('/') || value.includes(' ') || value.includes('\n')) return []
  const commands = [
    ...slashBuiltins,
    ...skills.value.filter((name) => name !== 'Auto').map((name) => '/' + name),
    ...workspaceCommands.value.map((name) => '/' + name),
  ]
  const seen = new Set<string>()
  return commands.filter((cmd) => {
    const key = cmd.toLowerCase()
    if (seen.has(key) || !key.startsWith(value.toLowerCase())) return false
    seen.add(key)
    return true
  })
})
const quotes = ref<{ label: string; text: string }[]>([])
const messages = ref<ChatMsg[]>([])
const streaming = ref(false)
const showOptions = ref(localStorage.getItem('bm-agent-options') === '1')
const panelOpen = ref<Record<string, boolean>>({})
const filesOpen = ref(false)
const fileNodes = ref<WorkspaceNode[]>([])
const selectedFileId = ref('')
const doc = ref<WorkspaceDoc | null>(null)
const editing = ref(false)
interface SavedConvo {
  id: string
  title: string
  backend: string
  updatedAt: number
  messages: ChatMsg[]
}

const HISTORY_KEY = 'bm-agent-history'
const MAX_HISTORY = 20

function readHistory(): SavedConvo[] {
  try {
    const raw = localStorage.getItem(HISTORY_KEY)
    const parsed = raw ? JSON.parse(raw) : []
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

const historyList = ref<SavedConvo[]>(readHistory())
const activeConvoId = ref('')
const copiedIdx = ref<number | null>(null)
let copiedTimer: ReturnType<typeof setTimeout> | null = null

interface WorkspaceNode {
  id: string
  label: string
  dir?: boolean
  children?: WorkspaceNode[]
}

interface WorkspaceDoc {
  kind: string
  name: string
  text: string
  image: string
  path: string
  editable: boolean
}
const scrollArea = ref<any>(null)
let currentStreamId = ''
let offWorkspace: (() => void) | null = null
let offNotesSync: (() => void) | null = null
let offNotesUpdated: (() => void) | null = null
const driveConnected = ref(false)
const driveMessage = ref(store.t('Google Drive'))
const fileTreeRef = ref<HTMLElement | null>(null)
let pendingSyncNotify = false
let pendingSyncTimer = 0

function markPendingSyncNotify() {
  pendingSyncNotify = true
  if (pendingSyncTimer) window.clearTimeout(pendingSyncTimer)
  pendingSyncTimer = window.setTimeout(() => {
    pendingSyncNotify = false
  }, 10000)
}

function onOutsideFileClick(ev: MouseEvent) {
  if (!filesOpen.value) return
  const target = ev.target as HTMLElement | null
  if (!target) return
  if (fileTreeRef.value?.contains(target)) return
  if (target.closest('.q-menu, .q-dialog')) return
  filesOpen.value = false
}

async function refreshDrive() {
  const st = await callGo<{ connected: boolean; message: string; last_sync?: string }>('NotesSyncStatus')
  driveConnected.value = !!st?.connected
  if (st?.last_sync) {
    const when = new Date(st.last_sync)
    if (!Number.isNaN(when.getTime())) {
      driveMessage.value = `${store.t('Last sync')} ${when.toLocaleString()}`
      return
    }
  }
  const msg = st?.message || ''
  driveMessage.value = msg ? store.t(msg) : store.t('Google Drive')
}

async function driveAction() {
  if (driveConnected.value) {
    const report = await callGo<{ error?: string }>('SyncNotesNow')
    if (report?.error) $q.notify({ message: store.t(report.error), type: 'warning' })
    else $q.notify({ message: store.t('Notes synced'), type: 'positive', timeout: 1200 })
  } else {
    $q.notify({ message: store.t('Opening Google sign-in'), type: 'info', timeout: 1500 })
    const st = await callGo<{ message: string; connected: boolean; last_sync?: string }>('ConnectGoogleDrive')
    driveConnected.value = !!st?.connected
    await refreshDrive()
    $q.notify({ message: driveMessage.value, type: st?.connected ? 'positive' : 'warning' })
  }
  if (filesOpen.value) await loadFiles()
}

async function refreshFromNotesEvent(report?: { error?: string }) {
  if (filesOpen.value) await loadFiles()
  if (doc.value?.path && doc.value.path.startsWith('notes/') && !editing.value) {
    await onSelectFile(doc.value.path)
  }
  await refreshDrive()
  if (pendingSyncNotify && report && typeof report === 'object' && !report.error) {
    pendingSyncNotify = false
    if (pendingSyncTimer) window.clearTimeout(pendingSyncTimer)
    $q.notify({ message: store.t('Saved and synced!'), type: 'positive', timeout: 1500 })
  }
}
let appliedInbox = 0

const backendOptions = computed(() =>
  backends.value.map((b) => ({
    label: b.available ? b.label : `${b.label} (${store.t('Not installed')})`,
    value: b.id,
    disable: !b.available,
  })),
)
function catalogOption(name: string) {
  return { label: name === 'Auto' ? store.t('Auto') : name, value: name }
}
const personaOptions = computed(() => personas.value.map(catalogOption))
const skillOptions = computed(() => skills.value.map(catalogOption))
const filteredPersonas = ref<{ label: string; value: string }[]>([])
const filteredSkills = ref<{ label: string; value: string }[]>([])
function filterCatalog(all: { label: string; value: string }[], val: string) {
  const q = val.trim().toLowerCase()
  return q ? all.filter((opt) => opt.label.toLowerCase().includes(q) || opt.value.toLowerCase().includes(q)) : all
}
function filterPersonas(val: string, update: (fn: () => void) => void) {
  update(() => { filteredPersonas.value = filterCatalog(personaOptions.value, val) })
}
function filterSkills(val: string, update: (fn: () => void) => void) {
  update(() => { filteredSkills.value = filterCatalog(skillOptions.value, val) })
}
watch(personaOptions, (opts) => { filteredPersonas.value = opts }, { immediate: true })
watch(skillOptions, (opts) => { filteredSkills.value = opts }, { immediate: true })
const slashListEl = ref<{ $el?: HTMLElement } | null>(null)
function scrollSlashItem() {
  nextTick(() => {
    slashListEl.value?.$el?.querySelector('.q-item--active')?.scrollIntoView({ block: 'nearest' })
  })
}
watch(slashIndex, scrollSlashItem)
const backendReady = computed(() => backends.value.some((b) => b.id === backend.value && b.available))
const agentName = computed(() => backends.value.find((b) => b.id === backend.value)?.label || 'Agents')
const missing = computed(() => backends.value.filter((b) => !b.available).map((b) => b.label))

const sendDisabled = computed(() => {
  const typed = input.value.trim()
  if (typed.startsWith('/')) return false
  return !backendReady.value
})

const studyPresets = computed(() => [
  {
    icon: 'analytics',
    label: store.t('Full Analysis'),
    prompt: 'Provide a clear exegesis of this passage: historical context, structure, key themes, and theological significance.',
  },
  {
    icon: 'format_list_bulleted',
    label: store.t('Structural Outline'),
    prompt: 'Create a sermon or teaching outline for this passage with a main idea, 3-4 clear points with supporting verses, and practical application.',
  },
  {
    icon: 'translate',
    label: store.t('Word Study'),
    prompt: 'Identify the key Hebrew or Greek terms in this passage, explain their lexical nuances, and show how they are used elsewhere in Scripture.',
  },
  {
    icon: 'hub',
    label: store.t('Cross-references'),
    prompt: 'Synthesize the major Old and New Testament cross-references related to this passage and explain how they illuminate its meaning.',
  },
  {
    icon: 'favorite',
    label: store.t('Practical Living'),
    prompt: 'Share a concise devotional reflection on this passage with key takeaways, reflection questions, and a brief prayer focus.',
  },
])

function applyPreset(prompt: string) {
  if (streaming.value) return
  if (quotes.value.length === 0) {
    void quoteVerse()
  }
  input.value = prompt
  slashDismissed.value = true
}

const lookups = computed(() => {
  const bible = store.currentBible || 'NET'
  const bcv = store.currentBCV
  const book = store.bookName(bcv.b, true)
  const ref = `${book} ${bcv.c}:${bcv.v}`
  const fav = String(store.settings.favorite_commentary || '').trim()
  const commentary = fav && !fav.includes(' ') ? `${fav} ${ref}` : ref
  return [
    { label: store.t('Bible'), command: `/bible ${bible} ${ref}`, send: true },
    { label: store.t('Commentary'), command: `/commentary ${commentary}`, send: true },
    { label: store.t('Cross-references'), command: `/xrefs ${bible} ${ref}`, send: true },
    { label: store.t('Morphology'), command: `/morphology ${ref}`, send: true },
    { label: store.t('Interlinear'), command: `/interlinear ${ref}`, send: true },
    { label: store.t('Hebrew/Greek'), command: `/original ${ref}`, send: true },
    { label: store.t('Summary'), command: `/summary ${book} ${bcv.c}`, send: true },
    { label: store.t('Book Analysis'), command: `/analysis ${book}`, send: true },
    { label: store.t('Lexicons'), command: '/lexicon ', send: false },
    { label: store.t('Search'), command: `/search ${bible} `, send: false },
    { label: store.t('Testimony'), command: '/testimony', send: true },
  ]
})

function renderMarkdown(md: string): string {
  return marked.parse(md || '') as string
}

function plainHTML(html: string) {
  const el = document.createElement('div')
  el.innerHTML = html || ''
  return (el.textContent || '').replace(/\s+/g, ' ').trim()
}

function scrollDown() {
  if (store.settings.auto_scroll === false) return
  nextTick(() => scrollArea.value?.setScrollPercentage?.('vertical', 1, 150))
}

function addQuote(label: string, text: string) {
  const body = text.trim()
  if (!body) return
  if (quotes.value.some((q) => q.text === body)) return
  quotes.value.push({ label, text: body })
}

function quoteHighlight() {
  const text = selectedText()
  if (!text) {
    $q.notify({ message: store.t('Highlight some text first, then quote it here.'), type: 'warning' })
    return
  }
  const bcv = store.currentBCV
  const ref = `${store.bookName(bcv.b, true)} ${bcv.c}:${bcv.v}`
  addQuote(`${store.t('Quote highlight')} · ${ref}`, text)
}

async function fetchActiveVerseQuote(): Promise<{ label: string; text: string }> {
  const bcv = store.currentBCV
  const bible = store.currentBible
  const ref = `${bible} ${store.bookName(bcv.b, true)} ${bcv.c}:${bcv.v}`
  let text = ''
  try {
    const rows = await callGo<{ v: number; text: string }[]>('GetBibleChapterVerses', bible, bcv.b, bcv.c)
    text = plainHTML((rows || []).find((r) => r.v === bcv.v)?.text || '')
  } catch {
    text = ''
  }
  return { label: ref, text: text || ref }
}

async function quoteVerse() {
  const q = await fetchActiveVerseQuote()
  addQuote(q.label, q.text)
}

function composedPrompt(user: string) {
  const quoted = quotes.value
    .map((q) => `> ${q.label}\n> ${q.text.replace(/\n/g, '\n> ')}`)
    .join('\n\n')
  return [quoted, user].filter(Boolean).join('\n\n')
}

function tapLookup(item: { command: string; send: boolean }) {
  input.value = item.command
  if (item.send) void send()
}

async function send() {
  const user = input.value.trim()
  const localLookup = user.startsWith('/')
  if ((!user && quotes.value.length === 0) || streaming.value) return
  if (!localLookup && !backendReady.value) return
  input.value = ''
  messages.value.push({ role: 'user', content: user || composedPrompt('') })
  messages.value.push({ role: 'assistant', content: '', thinking: '', toolStatus: '' })
  const assistantIdx = messages.value.length - 1
  streaming.value = true
  currentStreamId = `s_${Date.now()}`
  const streamID = currentStreamId
  scrollDown()
  try {
    if (user.startsWith('/')) {
      const lookup = await callGo<{ direct: boolean; text: string }>('RunAgentLookup', user)
      if (currentStreamId !== streamID) return
      if (lookup?.direct) {
        messages.value[assistantIdx].content = lookup.text || store.t('(no output)')
        streaming.value = false
        scrollDown()
        return
      }
    }
    const text = composedPrompt(user)
    quotes.value = []
    messages.value[assistantIdx - 1].content = text
    await callGo('StreamWorkspacePrompt', streamID, backend.value, text, persona.value || 'Auto', skill.value || 'Auto')
  } catch (err: any) {
    if (currentStreamId === streamID && !messages.value[assistantIdx].content) {
      messages.value[assistantIdx].content = `${store.t('Error')}: ${err?.message || err}`
      messages.value[assistantIdx].failed = true
    }
  } finally {
    if (currentStreamId === streamID) {
      messages.value[assistantIdx].toolStatus = ''
      streaming.value = false
    }
  }
}

async function stop() {
  currentStreamId = ''
  await callGo('CancelAIChat')
  streaming.value = false
  const last = messages.value[messages.value.length - 1]
  if (last && last.role === 'assistant' && !last.content) {
    last.content = store.t('Stopped.')
    last.failed = true
  }
}

function clearChat() {
  messages.value = []
  copiedIdx.value = null
  activeConvoId.value = ''
}

async function newConversation() {
  messages.value = []
  copiedIdx.value = null
  activeConvoId.value = ''
  quotes.value = []
  input.value = ''
  await callGo('ClearAgentSession', backend.value)
}

function saveCurrentHistory() {
  if (messages.value.length === 0) return
  const firstUser = messages.value.find((m) => m.role === 'user' && m.content.trim())
  const title = (firstUser?.content || store.t('BibleMate Agents')).replace(/\s+/g, ' ').trim().slice(0, 56)
  const id = activeConvoId.value || `c_${Date.now()}`
  activeConvoId.value = id
  const snapshot: SavedConvo = {
    id,
    title,
    backend: backend.value,
    updatedAt: Date.now(),
    messages: messages.value.map((m) => ({
      role: m.role,
      content: m.content,
      thinking: m.thinking,
      toolOutput: m.toolOutput,
      logs: m.logs,
      failed: m.failed,
    })),
  }
  const rest = historyList.value.filter((item) => item.id !== id)
  historyList.value = [snapshot, ...rest].slice(0, MAX_HISTORY)
  try {
    localStorage.setItem(HISTORY_KEY, JSON.stringify(historyList.value))
  } catch {
    // Ignore storage quota errors cleanly.
  }
}

async function loadHistoryItem(item: SavedConvo) {
  if (streaming.value) return
  doc.value = null
  editing.value = false
  activeConvoId.value = item.id
  copiedIdx.value = null
  messages.value = item.messages.map((m) => ({ ...m }))
  if (item.backend && backends.value.some((b) => b.id === item.backend && b.available)) {
    backend.value = item.backend
  }
  await callGo('ClearAgentSession', backend.value)
  scrollDown()
}

function deleteHistoryItem(id: string) {
  historyList.value = historyList.value.filter((item) => item.id !== id)
  if (activeConvoId.value === id) activeConvoId.value = ''
  try {
    localStorage.setItem(HISTORY_KEY, JSON.stringify(historyList.value))
  } catch {
    // Ignore storage quota errors cleanly.
  }
}

function formatHistoryTime(ts: number): string {
  try {
    return new Date(ts).toLocaleDateString(undefined, { month: 'short', day: 'numeric' })
  } catch {
    return ''
  }
}

async function copyResponse(text: string, idx: number) {
  if (!text) return
  try {
    await navigator.clipboard.writeText(text)
    copiedIdx.value = idx
    if (copiedTimer) clearTimeout(copiedTimer)
    copiedTimer = setTimeout(() => {
      if (copiedIdx.value === idx) copiedIdx.value = null
    }, 1500)
    $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
  } catch (err) {
    $q.notify({ message: String(err), type: 'warning' })
  }
}

async function exportSingleResponse(text: string) {
  if (!text) return
  try {
    const saved = await callGo<string>('ExportDOCX', 'BibleMate_Agent_Response', text)
    if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
  } catch (err) {
    $q.notify({ message: String(err), type: 'warning' })
  }
}

async function exportDocxFile() {
  const current = doc.value
  if (!current || current.kind !== 'md') return
  const baseName = (current.name || 'BibleMate_Study').replace(/\.md$/i, '')
  try {
    const saved = await callGo<string>('ExportDOCX', baseName, current.text || '')
    if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
  } catch (err) {
    $q.notify({ message: String(err), type: 'warning' })
  }
}

async function appendToNotepad(text: string) {
  const body = text.trim()
  if (!body) return
  try {
    const current = (await callGo<string>('GetNotepad')) || ''
    const sep = current.trim() ? '\n\n---\n\n' : ''
    await callGo('SaveNotepad', `${current}${sep}${body}\n`)
    $q.notify({ message: `${store.t('Saved to')} ${store.t('Notepad')}`, type: 'positive', timeout: 1400 })
  } catch (err) {
    $q.notify({ message: String(err), type: 'warning' })
  }
}

async function saveAsVerseNote(text: string) {
  const body = text.trim()
  if (!body) return
  const bcv = store.currentBCV
  const ref = `${store.bookName(bcv.b, true)} ${bcv.c}:${bcv.v}`
  try {
    const current = (await callGo<string>('GetNote', bcv.b, bcv.c, bcv.v)) || ''
    const sep = current.trim() ? '\n\n---\n\n' : ''
    await callGo('SaveNote', bcv.b, bcv.c, bcv.v, `${current}${sep}${body}`)
    $q.notify({ message: `${store.t('Saved to')} ${ref}`, type: 'positive', timeout: 1400 })
  } catch (err) {
    $q.notify({ message: String(err), type: 'warning' })
  }
}

function saveToStudies(text: string) {
  const body = text.trim()
  if (!body) return
  const bcv = store.currentBCV
  const stamp = new Date().toISOString().slice(0, 10)
  const slug = `${store.bookName(bcv.b, true)}_${bcv.c}_${bcv.v}_${stamp}`.replace(/[^a-zA-Z0-9_-]+/g, '_')
  $q.dialog({
    title: store.t('Saved studies'),
    message: store.t('Please enter a name for your file:'),
    prompt: {
      model: `notes/topics/${slug}.md`,
      type: 'text',
    },
    cancel: true,
    persistent: false,
  }).onOk(async (name: string) => {
    const clean = (name || '').trim().replace(/^\/+/, '')
    if (!clean) return
    const withExt = clean.toLowerCase().endsWith('.md') ? clean : `${clean}.md`
    const allowedRoots = ['biblemate/', 'bibles/', 'export/', 'images/', 'notes/']
    const rel = allowedRoots.some((r) => withExt.toLowerCase().startsWith(r)) ? withExt : `notes/topics/${withExt}`
    try {
      await callGo('SaveWorkspaceFile', rel, `${body}\n`)
      if (filesOpen.value) await loadFiles()
      $q.notify({ message: `${store.t('Saved to')} ${rel}`, type: 'positive', timeout: 1400 })
    } catch (err) {
      $q.notify({ message: String(err), type: 'warning' })
    }
  })
}

function loadPrompt(text: string) {
  if (!text || streaming.value) return
  input.value = text
  slashDismissed.value = true
}

function canRetry(m: ChatMsg, idx: number): boolean {
  if (streaming.value || idx !== messages.value.length - 1 || idx < 1) return false
  if (messages.value[idx - 1]?.role !== 'user') return false
  return idx === 1 || !!m.failed
}

async function retryResponse(idx: number) {
  const m = messages.value[idx]
  if (!m || !canRetry(m, idx)) return
  const prompt = messages.value[idx - 1].content
  messages.value.splice(idx - 1, 2)
  copiedIdx.value = null
  if (idx === 1) {
    await callGo('ClearAgentSession', backend.value)
  }
  input.value = prompt
  await send()
}

async function exportChat() {
  const txt = messages.value.map((m) => `[${m.role.toUpperCase()}]\n${m.content}`).join('\n\n---\n\n')
  const saved = await callGo<string>('ExportDOCX', 'BibleMate_Agents', txt)
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

async function loadCatalog() {
  const catalog = await callGo<{ personas?: { name: string }[]; skills?: string[]; commands?: string[] }>('GetAgentCatalog', backend.value)
  personas.value = (catalog?.personas || []).map((p) => p.name)
  skills.value = catalog?.skills?.length ? catalog.skills : ['Auto']
  workspaceCommands.value = catalog?.commands || []
  if (!personas.value.length) personas.value = ['Auto']
  if (!personas.value.includes(persona.value)) persona.value = 'Auto'
  if (!skills.value.includes(skill.value)) skill.value = 'Auto'
}

function takeInbox() {
  const box = store.agentInbox
  if (!box || box.n === appliedInbox) return
  appliedInbox = box.n
  for (const q of box.quotes || []) addQuote(q.label, q.text)
  if (box.prompt) input.value = box.prompt
  store.agentInbox = null
}

onMounted(async () => {
  backends.value = (await callGo<BackendRow[]>('GetAgentBackends')) || []
  if (!backends.value.some((b) => b.id === backend.value && b.available)) {
    const first = backends.value.find((b) => b.available) || backends.value[0]
    if (first) backend.value = first.id
  }
  await loadCatalog()
  const mine = store.area2Tabs.find((t) => t.id === props.tab.id)
  if (mine?.query) {
    input.value = mine.query
    mine.query = ''
  }
  takeInbox()
  offWorkspace = onGoEvent('workspace:event', (data: any) => {
    if (data?.id !== currentStreamId || messages.value.length === 0) return
    const last = messages.value[messages.value.length - 1]
    switch (data.kind) {
      case 'thinking':
        last.thinking = (last.thinking || '') + (data.content || '')
        break
      case 'replace_thinking':
        last.thinking = data.content || ''
        break
      case 'tool':
        last.toolStatus = data.content || ''
        break
      case 'tool_output':
        last.toolOutput = data.content || ''
        break
      case 'log':
        last.logs = (last.logs || '') + (data.content || '')
        break
      case 'error':
        last.logs = (last.logs || '') + (data.content || '') + '\n'
        break
      case 'text':
        last.content += data.content || ''
        break
      case 'replace_text':
        last.content = data.content || ''
        break
      case 'done':
        last.toolStatus = ''
        if (data.content && !last.content) {
          last.content = `${store.t('Error')}: ${data.content}`
          last.failed = true
        }
        streaming.value = false
        if (filesOpen.value) void loadFiles()
        break
    }
    scrollDown()
  })
  void refreshDrive()
  window.addEventListener('click', onOutsideFileClick)
  offNotesSync = onGoEvent('notes-sync', (report: { error?: string }) => {
    void refreshFromNotesEvent(report)
  })
  offNotesUpdated = onGoEvent('notes-updated', () => {
    void refreshFromNotesEvent()
  })
})

watch(
  () => store.settingsDialogOpen,
  async (open) => {
    if (!open) {
      backends.value = (await callGo<BackendRow[]>('GetAgentBackends')) || []
      if (!backends.value.some((b) => b.id === backend.value && b.available)) {
        const first = backends.value.find((b) => b.available) || backends.value[0]
        if (first) backend.value = first.id
      }
      await loadCatalog()
    }
  },
)

onUnmounted(() => {
  window.removeEventListener('click', onOutsideFileClick)
  offWorkspace?.()
  offNotesSync?.()
  offNotesUpdated?.()
  if (copiedTimer) clearTimeout(copiedTimer)
  if (pendingSyncTimer) window.clearTimeout(pendingSyncTimer)
})

watch(backend, async (id) => {
  store.settings.workspace_backend = id
  store.saveSettings()
  await loadCatalog()
})
watch(persona, (v) => localStorage.setItem('bm-agent-persona', v))
watch(skill, (v) => localStorage.setItem('bm-agent-skill', v))
watch(showOptions, (v) => localStorage.setItem('bm-agent-options', v ? '1' : '0'))
watch(streaming, (on, was) => {
  if (was && !on) {
    const idx = messages.value.length - 1
    const next = { ...panelOpen.value }
    for (const kind of ['think', 'tool', 'logs']) next[panelKey(idx, kind)] = false
    panelOpen.value = next
    saveCurrentHistory()
  }
})

function panelKey(idx: number, kind: string) {
  return `${idx}:${kind}`
}

function panelShown(idx: number, kind: string) {
  const key = panelKey(idx, kind)
  if (key in panelOpen.value) return panelOpen.value[key]
  return streaming.value && idx === messages.value.length - 1
}

function setPanel(idx: number, kind: string, open: boolean) {
  panelOpen.value = { ...panelOpen.value, [panelKey(idx, kind)]: open }
}

function toggleFiles() {
  filesOpen.value = !filesOpen.value
  if (filesOpen.value) void loadFiles()
}

async function loadFiles() {
  fileNodes.value = (await callGo<WorkspaceNode[]>('ListWorkspaceFiles')) || []
}

function findNode(nodes: WorkspaceNode[], id: string): WorkspaceNode | null {
  for (const node of nodes) {
    if (node.id === id) return node
    if (node.children) {
      const hit = findNode(node.children, id)
      if (hit) return hit
    }
  }
  return null
}

const selectedFileNode = computed(() =>
  selectedFileId.value ? findNode(fileNodes.value, selectedFileId.value) : null
)

function canEditFile(id: string) {
  const lower = id.toLowerCase()
  if (!lower.endsWith('.md')) return false
  if (lower === 'readme.md' || lower.endsWith('/readme.md')) return false
  if (lower === 'docs' || lower.startsWith('docs/')) return false
  if (lower === 'images/timelines' || lower.startsWith('images/timelines/')) return false
  return true
}

function canManageFile(id: string) {
  const lower = id.toLowerCase()
  if (lower === 'readme.md' || lower.endsWith('/readme.md')) return false
  if (lower === 'docs' || lower.startsWith('docs/')) return false
  if (lower === 'images/timelines' || lower.startsWith('images/timelines/')) return false
  return ['biblemate/', 'bibles/', 'export/', 'images/', 'notes/'].some((r) => lower.startsWith(r) && lower.length > r.length)
}

function createNoteFile() {
  const bcv = store.currentBCV
  const stamp = new Date().toISOString().slice(0, 10)
  const slug = `${store.bookName(bcv.b, true)}_${bcv.c}_${bcv.v}_${stamp}`.replace(/[^a-zA-Z0-9_-]+/g, '_')
  $q.dialog({
    title: store.t('Add Note'),
    message: store.t('Please enter a name for your file:'),
    prompt: {
      model: `notes/topics/${slug}.md`,
      type: 'text',
    },
    cancel: true,
    persistent: false,
  }).onOk(async (name: string) => {
    const clean = (name || '').trim().replace(/^\/+/, '')
    if (!clean) return
    const withExt = clean.toLowerCase().endsWith('.md') ? clean : `${clean}.md`
    const allowedRoots = ['biblemate/', 'bibles/', 'export/', 'images/', 'notes/']
    const rel = allowedRoots.some((r) => withExt.toLowerCase().startsWith(r)) ? withExt : `notes/topics/${withExt}`
    const title = withExt.split('/').pop()?.replace(/\.md$/i, '') || 'Note'
    try {
      await callGo('SaveWorkspaceFile', rel, `# ${title}\n\n`)
      await loadFiles()
      await onSelectFile(rel)
      if (doc.value?.editable) editing.value = true
    } catch (err) {
      $q.notify({ message: String(err), type: 'warning' })
    }
  })
}

function renameWorkspaceFile(id: string) {
  if (!id || !canManageFile(id)) return
  const currentName = id.split('/').pop() || id
  $q.dialog({
    title: store.t('Rename'),
    message: store.t('Please enter a name for your file:'),
    prompt: {
      model: currentName,
      type: 'text',
    },
    cancel: true,
    persistent: false,
  }).onOk(async (name: string) => {
    const clean = (name || '').trim().replace(/^\/+/, '')
    if (!clean || clean === currentName) return
    try {
      const nextRel = await callGo<string>('RenameWorkspaceFile', id, clean)
      await loadFiles()
      if (selectedFileId.value === id) selectedFileId.value = nextRel
      if (doc.value?.path === id) {
        await onSelectFile(nextRel)
      }
      $q.notify({ message: store.t('Saved!'), type: 'positive', timeout: 1200 })
    } catch (err) {
      $q.notify({ message: String(err), type: 'warning' })
    }
  })
}

function deleteWorkspaceFile(id: string) {
  if (!id || !canManageFile(id)) return
  const label = id.split('/').pop() || id
  $q.dialog({
    title: store.t('Delete'),
    message: `${store.t('Delete')} "${label}"?`,
    cancel: { label: store.t('Cancel'), flat: true },
    ok: { label: store.t('Delete'), color: 'negative' },
  }).onOk(async () => {
    try {
      await callGo('DeleteWorkspaceFile', id)
      if (selectedFileId.value === id) selectedFileId.value = ''
      if (doc.value?.path === id) closeDoc()
      await loadFiles()
      $q.notify({ message: store.t('Deleted'), type: 'positive', timeout: 1200 })
    } catch (err) {
      $q.notify({ message: String(err), type: 'warning' })
    }
  })
}

async function revealWorkspaceFile(id: string) {
  if (!id) return
  try {
    await callGo('RevealWorkspaceFile', id)
  } catch (err) {
    $q.notify({ message: String(err), type: 'warning' })
  }
}

async function onSelectFile(id: string) {
  if (!id) return
  const node = findNode(fileNodes.value, id)
  if (!node || node.dir) return
  selectedFileId.value = id
  try {
    const got = await callGo<{ kind: string; name: string; text: string; image: string; path?: string }>('ReadWorkspaceFile', id)
    if (!got) return
    const path = got.path || id
    doc.value = { ...got, path, editable: canEditFile(path) }
    editing.value = false
  } catch (err) {
    $q.notify({ message: String(err), type: 'warning' })
  }
}

function onAgentLink(ev: MouseEvent) {
  const link = (ev.target as Element | null)?.closest?.('a[href]') as HTMLAnchorElement | null
  if (!link?.closest('.bm-agent-body, .bm-agent-log')) return
  const href = (link.getAttribute('href') || '').trim()
  const label = (link.textContent || '').replace(/\s+/g, ' ').trim()
  if ((!href || href.startsWith('#') || /^javascript:/i.test(href)) && !label) return
  ev.preventDefault()
  ev.stopPropagation()
  void openAgentLink(href, label)
}

async function openAgentLink(href: string, label: string) {
  try {
    const got = await callGo<{
      kind: string
      book?: number
      chapter?: number
      verse?: number
      url?: string
      file_kind?: string
      name?: string
      text?: string
      image?: string
      path?: string
    }>('ResolveAgentLink', href, label)
    if (got?.kind === 'bible' && got.book && got.chapter) {
      store.openInArea1(store.windowBible(), got.book, got.chapter, got.verse || 1)
      return
    }
    if (got?.kind === 'url' && got.url) {
      void callGo('OpenExternalURL', got.url)
      return
    }
    if (got?.kind === 'file' && got.file_kind) {
      const path = got.path || ''
      doc.value = {
        kind: got.file_kind,
        name: got.name || '',
        text: got.text || '',
        image: got.image || '',
        path,
        editable: !!path && canEditFile(path),
      }
      editing.value = false
      selectedFileId.value = path
      return
    }
  } catch (err) {
    $q.notify({ message: String(err), type: 'warning' })
  }
}

function closeDoc() {
  doc.value = null
  editing.value = false
  selectedFileId.value = ''
}

function onEditorKeydown(e: KeyboardEvent) {
  if ((e.metaKey || e.ctrlKey) && !e.altKey && !e.shiftKey && e.key.toLowerCase() === 's') {
    if (doc.value?.editable && editing.value) {
      e.preventDefault()
      void saveDoc()
    }
  }
}

async function saveDoc() {
  const current = doc.value
  if (!current) return
  try {
    await callGo('SaveWorkspaceFile', current.path, current.text)
    if (current.path.startsWith('notes/')) markPendingSyncNotify()
    $q.notify({ message: store.t('Saved!'), type: 'positive', timeout: 1200 })
  } catch (err) {
    $q.notify({ message: String(err), type: 'warning' })
  }
}

async function exportDoc() {
  const current = doc.value
  if (!current) return
  try {
    const saved = await callGo<string>('ExportWorkspaceFile', current.path)
    if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
  } catch (err) {
    $q.notify({ message: String(err), type: 'warning' })
  }
}
const slashVisible = computed(() => !slashDismissed.value && slashMatches.value.length > 0)
watch(input, () => {
  slashDismissed.value = false
})
watch(slashMatches, () => {
  slashIndex.value = 0
})

function onSlashKey(e: KeyboardEvent) {
  if (!slashVisible.value) return
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    slashIndex.value = (slashIndex.value + 1) % slashMatches.value.length
    return
  }
  if (e.key === 'ArrowUp') {
    e.preventDefault()
    slashIndex.value = (slashIndex.value - 1 + slashMatches.value.length) % slashMatches.value.length
    return
  }
  if (e.key === 'Tab' || (e.key === 'Enter' && !e.ctrlKey && !e.metaKey)) {
    e.preventDefault()
    applySlash(slashMatches.value[slashIndex.value] || slashMatches.value[0])
  }
}

function applySlash(cmd: string) {
  input.value = cmd + ' '
  slashDismissed.value = true
}

watch(() => store.agentInbox, () => takeInbox())
</script>

<style scoped>
.bm-agents {
  position: relative;
}
.bm-file-tree {
  position: absolute;
  z-index: 4;
  top: 42px;
  bottom: 0;
  left: 0;
  width: 280px;
  background: #fff;
  border-right: 1px solid rgba(128, 128, 128, 0.35);
}
.bm-file-edit {
  width: 100%;
  min-height: 0;
  resize: none;
  border: 1px solid rgba(128, 128, 128, 0.35);
  border-radius: 8px;
  padding: 10px;
  font: inherit;
  font-size: 1.05rem;
  line-height: 1.55;
  background: transparent;
  color: inherit;
}
.bm-agent-body :deep(a),
.bm-agent-log :deep(a) {
  color: #9d174d;
  text-decoration: underline;
}
.bm-agents :deep(.q-message-name) {
  font-size: 0.75rem;
  font-weight: 600;
}
.bm-agent-body {
  font-size: 1.12rem;
  line-height: 1.6;
}
.bm-agent-copy {
  opacity: 0.6;
  transition: opacity 0.15s ease;
}
.bm-agent-copy:hover,
.bm-agent-copy:focus-visible {
  opacity: 1;
}
.bm-agent-panel {
  border: 1px solid rgba(128, 128, 128, 0.35);
  border-radius: 8px;
}
.bm-slash {
  max-height: 220px;
  overflow: auto;
}
.bm-agent-body :deep(h1) { font-size: 1.2rem; margin: 0.4em 0 0.2em; }
.bm-agent-body :deep(h2) { font-size: 1.08rem; margin: 0.4em 0 0.2em; }
.bm-agent-body :deep(h3),
.bm-agent-body :deep(h4) { font-size: 1rem; margin: 0.35em 0 0.15em; }
.bm-agent-body :deep(p) { margin: 0.35em 0; }
.bm-agent-body :deep(ul),
.bm-agent-body :deep(ol) {
  margin: 0.35em 0;
  padding-left: 1.4em;
}
.bm-agent-body :deep(blockquote) {
  margin: 0.5em 0;
  padding: 0.35em 0.75em;
  border-left: 3px solid var(--q-secondary, #26a69a);
  background: rgba(128, 128, 128, 0.08);
  border-radius: 0 6px 6px 0;
}
.bm-agent-body :deep(table) {
  width: 100%;
  border-collapse: collapse;
  margin: 0.5em 0;
  font-size: 0.92em;
  display: block;
  overflow-x: auto;
}
.bm-agent-body :deep(th),
.bm-agent-body :deep(td) {
  border: 1px solid rgba(128, 128, 128, 0.3);
  padding: 6px 10px;
  text-align: left;
  vertical-align: top;
}
.bm-agent-body :deep(th) {
  background: rgba(128, 128, 128, 0.14);
  font-weight: 600;
}
.bm-agent-body :deep(tr:nth-child(even) td) {
  background: rgba(128, 128, 128, 0.06);
}
.bm-agent-body :deep(code) {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 0.88em;
  padding: 1px 5px;
  border-radius: 4px;
  background: rgba(128, 128, 128, 0.14);
}
.bm-agent-body :deep(pre) {
  margin: 0.5em 0;
  padding: 10px 12px;
  border-radius: 8px;
  background: rgba(128, 128, 128, 0.12);
  border: 1px solid rgba(128, 128, 128, 0.25);
  overflow-x: auto;
  font-size: 0.85em;
  line-height: 1.45;
}
.bm-agent-body :deep(pre code) {
  padding: 0;
  background: transparent;
}
.bm-agent-body :deep(hr) {
  border: 0;
  border-top: 1px solid rgba(128, 128, 128, 0.3);
  margin: 0.7em 0;
}
.bm-agent-log {
  margin: 4px 0 0;
  max-height: 160px;
  overflow: auto;
  white-space: pre-wrap;
  font-size: 0.75rem;
  line-height: 1.4;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
}
</style>
