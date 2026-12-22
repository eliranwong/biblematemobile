<template>
  <div class="column full-height no-wrap">
    <div class="row no-wrap items-center q-gutter-xs q-pa-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.2); overflow-x: auto">
      <q-badge color="primary" class="no-wrap">{{ store.bookName(tab.b) }} {{ tab.c }}:{{ tab.v }}</q-badge>
      <q-btn-dropdown flat dense no-caps icon="bookmarks" :title="store.t('Presets')">
        <template #label>
          <q-tooltip>{{ store.t('Presets') }}</q-tooltip>
        </template>
        <q-list dense style="min-width: 220px">
          <q-item-label header>{{ store.t('Built-in Presets') }}</q-item-label>
          <q-item v-for="(preset, name) in presets" :key="name" clickable v-close-popup @click="applyPreset(preset)">
            <q-item-section>{{ presetLabel(String(name)) }}</q-item-section>
          </q-item>
          <template v-if="customNames.length">
            <q-separator />
            <q-item-label header>{{ store.t('Custom Presets') }}</q-item-label>
            <q-item v-for="name in customNames" :key="name" clickable v-close-popup @click="applyPreset(custom[name])">
              <q-item-section>{{ name }}</q-item-section>
              <q-item-section side>
                <q-btn flat dense round size="sm" icon="delete" color="negative" @click.stop="removePreset(name)" />
              </q-item-section>
            </q-item>
          </template>
        </q-list>
      </q-btn-dropdown>
      <q-btn flat dense round icon="save" :title="store.t('Save Current as Preset')" @click="savePreset">
        <q-tooltip>{{ store.t('Save Current as Preset') }}</q-tooltip>
      </q-btn>
      <q-btn-dropdown flat dense no-caps icon="add" :title="store.t('Add Tool')">
        <template #label>
          <q-tooltip>{{ store.t('Add Tool') }}</q-tooltip>
        </template>
        <q-list dense style="min-width: 220px">
          <q-item v-for="tool in toolChoices" :key="tool.value" clickable v-close-popup @click="addPane(tool.value)">
            <q-item-section>{{ tool.label }}</q-item-section>
          </q-item>
        </q-list>
      </q-btn-dropdown>
      <q-btn flat dense round icon="sync" color="primary" :title="store.t('Sync All with Bible')" @click="syncFromBible">
        <q-tooltip>{{ store.t('Sync All with Bible') }}</q-tooltip>
      </q-btn>
      <q-select v-model="cols" :options="[1, 2, 3, 4, 5]" dense outlined :title="store.t('Columns')" style="width: 62px" @update:model-value="persist">
        <q-tooltip>{{ store.t('Columns') }}</q-tooltip>
      </q-select>
      <q-select
        v-model="scale"
        :options="heightOptions"
        emit-value
        map-options
        dense
        outlined
        :title="store.t('Pane Height')"
        style="width: 68px"
        @update:model-value="persist"
      >
        <q-tooltip>{{ store.t('Pane Height') }}</q-tooltip>
      </q-select>
    </div>
    <q-scroll-area class="col q-pa-sm">
      <div v-if="!panes.length" class="text-grey text-center q-pa-lg">{{ store.t('Choose a tool to open a pane.') }}</div>
      <div v-else class="row q-col-gutter-sm">
        <div v-for="(pane, idx) in panes" :key="pane.id" :class="pane.maximized ? 'col-12' : ''" :style="pane.maximized ? undefined : paneStyle">
          <q-card flat bordered class="column overflow-hidden full-width" :class="{ 'bm-multi-panel': !pane.collapsed }" :style="{ '--bm-multi-scale': String(scale), minWidth: 0 }">
            <div class="row items-center no-wrap q-px-xs bm-minimal-hide bm-multi-header" style="border-bottom: 1px solid rgba(128,128,128,0.2); overflow-x: auto; min-width: 0">
              <q-select
                :model-value="pane.tool"
                :options="toolChoices"
                emit-value
                map-options
                dense
                borderless
                options-dense
                class="col"
                style="min-width: 72px"
                @update:model-value="setTool(idx, String($event || ''))"
              />
              <div class="text-caption text-grey q-mr-xs no-wrap">{{ store.bookName(pane.view.b) }} {{ pane.view.c }}:{{ pane.view.v }}</div>
              <q-btn flat dense round size="sm" icon="sync" :color="pane.sync ? 'primary' : 'grey'" @click="toggleSync(idx)">
                <q-tooltip>{{ store.t(pane.sync ? 'Sync with Bible (On)' : 'Sync with Bible (Off)') }}</q-tooltip>
              </q-btn>
              <q-btn flat dense round size="sm" icon="refresh" @click="refreshPane(idx)">
                <q-tooltip>{{ store.t('Refresh from Bible') }}</q-tooltip>
              </q-btn>
              <q-btn v-if="idx > 0" flat dense round size="sm" icon="chevron_left" @click="movePane(idx, -1)">
                <q-tooltip>{{ store.t('Move Earlier') }}</q-tooltip>
              </q-btn>
              <q-btn v-if="idx < panes.length - 1" flat dense round size="sm" icon="chevron_right" @click="movePane(idx, 1)">
                <q-tooltip>{{ store.t('Move Later') }}</q-tooltip>
              </q-btn>
              <q-btn flat dense round size="sm" :icon="pane.maximized ? 'fullscreen_exit' : 'fullscreen'" @click="toggleMax(idx)">
                <q-tooltip>{{ store.t(pane.maximized ? 'Restore' : 'Maximize') }}</q-tooltip>
              </q-btn>
              <q-btn flat dense round size="sm" :icon="pane.collapsed ? 'expand_more' : 'expand_less'" @click="toggleCollapse(idx)">
                <q-tooltip>{{ store.t(pane.collapsed ? 'Expand' : 'Collapse') }}</q-tooltip>
              </q-btn>
              <q-btn flat dense round size="sm" icon="close" @click="closePane(idx)">
                <q-tooltip>{{ store.t('Close Pane') }}</q-tooltip>
              </q-btn>
            </div>
            <div v-show="!pane.collapsed" class="col overflow-hidden" style="min-width: 0; width: 100%">
              <CommentaryTool v-if="pane.tool === 'Commentary'" :tab="pane.view" />
              <MorphologyTool v-else-if="pane.tool === 'Morphology'" :tab="pane.view" />
              <CrossReferencesTool v-else-if="pane.tool === 'Xrefs' || pane.tool === 'Treasury'" :tab="pane.view" />
              <CompareChapterTool v-else-if="pane.tool === 'CompareChapter'" :tab="pane.view" />
              <ScopeIndexTool v-else-if="pane.tool === 'BookIndex' || pane.tool === 'ChapterIndex'" :tab="pane.view" />
              <NotesTool v-else-if="pane.tool === 'Notes' || pane.tool === 'Notepad' || isNoteToolId(pane.tool)" :tab="pane.view" />
              <StudyHubTool v-else-if="pane.tool === 'StudyHub'" :tab="pane.view" />
              <WordStudyTool v-else-if="pane.tool === 'WordStudy'" :tab="pane.view" />
              <VerseSearchView v-else-if="pane.tool === 'Verses' || pane.tool === 'VerseComparison'" :tab="pane.view" />
              <ReadingPlanTool v-else-if="pane.tool === 'ReadingPlan'" :tab="pane.view" />
              <MapTool v-else-if="pane.tool === 'Maps'" :tab="pane.view" />
              <JourneyTool v-else-if="pane.tool === 'Journey'" :tab="pane.view" />
              <FamilyTool v-else-if="pane.tool === 'Relationships'" :tab="pane.view" />
              <CollectionTool v-else-if="pane.tool === 'Promises' || pane.tool === 'Parallels'" :tab="pane.view" />
              <NamesTool v-else-if="pane.tool === 'Names'" :tab="pane.view" />
              <AiChatView v-else-if="pane.tool === 'Agents'" :tab="pane.view" />
              <ReferenceToolsView v-else-if="referenceTools.has(pane.tool)" :tab="pane.view" />
              <ReferenceSearchView v-else-if="searchTools.has(pane.tool)" :tab="pane.view" />
            </div>
          </q-card>
        </div>
      </div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { TabItem, useAppStore } from '../../stores/appStore'
import { isNoteToolId, noteTabPayload, toolLabel, paneToolOptions } from '../../utils/toolMenu'
import { verseComparisonBibles } from '../../utils/bibleOptions'
import CommentaryTool from './CommentaryTool.vue'
import CrossReferencesTool from './CrossReferencesTool.vue'
import VerseSearchView from '../search/VerseSearchView.vue'
import { defineAsyncComponent } from 'vue'
const MorphologyTool = defineAsyncComponent(() => import('./MorphologyTool.vue'))
const CompareChapterTool = defineAsyncComponent(() => import('./CompareChapterTool.vue'))
const ScopeIndexTool = defineAsyncComponent(() => import('./ScopeIndexTool.vue'))
const ReferenceToolsView = defineAsyncComponent(() => import('./ReferenceToolsView.vue'))
const ReferenceSearchView = defineAsyncComponent(() => import('../search/ReferenceSearchView.vue'))
const NotesTool = defineAsyncComponent(() => import('./NotesTool.vue'))
const StudyHubTool = defineAsyncComponent(() => import('./StudyHubTool.vue'))
const WordStudyTool = defineAsyncComponent(() => import('./WordStudyTool.vue'))
const ReadingPlanTool = defineAsyncComponent(() => import('./ReadingPlanTool.vue'))
const MapTool = defineAsyncComponent(() => import('./MapTool.vue'))
const JourneyTool = defineAsyncComponent(() => import('./JourneyTool.vue'))
const FamilyTool = defineAsyncComponent(() => import('./FamilyTool.vue'))
const CollectionTool = defineAsyncComponent(() => import('./CollectionTool.vue'))
const NamesTool = defineAsyncComponent(() => import('./NamesTool.vue'))
const AiChatView = defineAsyncComponent(() => import('../ai/AiChatView.vue'))

interface Pane {
  id: string
  tool: string
  collapsed: boolean
  maximized: boolean
  sync: boolean
  view: TabItem
}

interface Layout {
  cols: number
  panels: Array<string | Pane>
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()

const toolChoices = computed(() => paneToolOptions.map((id) => ({ label: store.t(toolLabel[id] || id), value: id })))
function presetLabel(name: string) {
  return store.t(name)
}
const referenceTools = new Set(['Chronology', 'Timelines', 'Books', 'Indexes', 'Summary', 'Analysis', 'Audio', 'Podcast', 'Study'])
const searchTools = new Set(['Lexicons', 'Dictionaries', 'Encyclopedias', 'Topics', 'Characters', 'Locations'])
const followsBible = new Set([
  'Commentary', 'Morphology', 'Xrefs', 'Treasury', 'Summary', 'Indexes', 'Notes', 'BookNote', 'ChapterNote', 'VerseNote', 'Notepad',
  'Podcast', 'Audio', 'Analysis', 'Timelines', 'BookIndex', 'ChapterIndex', 'CompareChapter',
  'VerseComparison',
])
let paneSeq = 0

function nextId() {
  paneSeq += 1
  return `p${paneSeq}`
}

function comparisonQuery(b: number, c: number, v: number) {
  const versions = verseComparisonBibles({
    bibles: store.resources.bibles || [],
    mode: store.settings.verse_comparison_mode,
    custom: store.settings.verse_comparison_bibles || [],
    active: store.currentBible,
    primary: store.settings.primary_bible,
  })
  const ref = `${store.bookName(b, true)} ${c}:${v}`
  return versions.length ? `${versions.join(',')}:::${ref}` : ref
}

function createPane(tool: string, src?: Partial<Pane> & { b?: number; c?: number; v?: number; query?: string }): Pane {
  const sync = typeof src?.sync === 'boolean' ? src.sync : followsBible.has(tool)
  const rawB = sync ? props.tab.b : Number(src?.b) || props.tab.b
  const rawC = sync ? props.tab.c : Number(src?.c) || props.tab.c
  const rawV = sync ? props.tab.v : Number(src?.v) || props.tab.v
  const id = src?.id || nextId()
  const comparison = tool === 'VerseComparison'
  const notePayload = isNoteToolId(tool)
    ? noteTabPayload(tool, { b: rawB, c: rawC, v: rawV }, store.bookName(rawB), store.t(toolLabel[tool]))
    : null
  const b = notePayload ? notePayload.b : rawB
  const c = notePayload ? notePayload.c : rawC
  const v = notePayload ? notePayload.v : rawV
  return {
    id,
    tool,
    collapsed: !!src?.collapsed,
    maximized: !!src?.maximized,
    sync,
    view: {
      id: `${props.tab.id}__${id}`,
      label: comparison ? store.t('Verse Comparison') : notePayload ? notePayload.label : tool,
      title: comparison ? 'Verses' : notePayload ? 'Notes' : tool,
      bible: props.tab.bible,
      b,
      c,
      v,
      query: comparison ? (sync || !src?.query ? comparisonQuery(b, c, v) : src.query) : src?.query,
    },
  }
}
const presets: Record<string, Layout> = {
  'Book Study': { cols: 2, panels: ['Analysis', 'BookIndex'] },
  'Chapter Study': { cols: 2, panels: ['Commentary', 'Treasury', 'Summary', 'ChapterIndex'] },
  'Verse Deep Dive': { cols: 3, panels: ['Xrefs', 'Morphology', 'Indexes'] },
  'Passage Overview': { cols: 2, panels: ['Xrefs', 'Indexes', 'Commentary', 'VerseNote'] },
  'Word & Topic Study': { cols: 3, panels: ['Lexicons', 'Dictionaries', 'Verses'] },
  'Study & Notes': { cols: 2, panels: ['Commentary', 'Notepad'] },
  'Word Study': { cols: 2, panels: ['Morphology', 'VerseNote'] },
  'Topic Study': { cols: 2, panels: ['Topics', 'Notepad'] },
}

function toPanes(raw: unknown): Pane[] {
  if (!Array.isArray(raw)) return []
  const out: Pane[] = []
  for (const item of raw) {
    const rawTool = typeof item === 'string' ? item : String((item as Pane)?.tool || '')
    const tool = rawTool === 'Notes' ? 'VerseNote' : rawTool
    if (!paneToolOptions.includes(tool)) continue
    const src = typeof item === 'string' ? undefined : (item as Pane & { b?: number; c?: number; v?: number })
    out.push(createPane(tool, src))
  }
  return out
}

function validLayout(raw: any): Layout | null {
  if (!raw || !Array.isArray(raw.panels)) return null
  const panels = toPanes(raw.panels)
  const cols = [1, 2, 3, 4, 5].includes(raw.cols) ? raw.cols : 2
  return panels.length ? { cols, panels } : null
}

const saved = validLayout(props.tab.workspace) || (props.tab.query && presets[props.tab.query]) || validLayout(store.settings.multitool_last) || presets['Chapter Study']
const panes = ref<Pane[]>(toPanes(saved.panels))
const cols = ref(saved.cols)
const scale = ref(Number(store.settings.multitool_height_scale) || 1)
const heightOptions = [
  { label: '0.5x', value: 0.5 },
  { label: '1x', value: 1 },
  { label: '1.5x', value: 1.5 },
  { label: '2x', value: 2 },
  { label: '2.5x', value: 2.5 },
]
const paneStyle = computed(() => {
  const effectiveCols = $q.screen.width < 768 ? 1 : (cols.value || 1)
  const width = `${100 / effectiveCols}%`
  return { width, maxWidth: width, flex: `0 0 ${width}` }
})
const custom = computed(() => (store.settings.multitool_custom_presets || {}) as Record<string, Layout>)
const customNames = computed(() => Object.keys(custom.value))
function copyPassage(pane: Pane) {
  pane.view.bible = props.tab.bible
  pane.view.b = props.tab.b
  pane.view.c = pane.tool === 'BookNote' ? 0 : props.tab.c
  pane.view.v = pane.tool === 'BookNote' || pane.tool === 'ChapterNote' ? 0 : (pane.tool === 'VerseNote' ? (props.tab.v || 1) : props.tab.v)
  if (pane.tool === 'VerseComparison') {
    pane.view.query = comparisonQuery(props.tab.b, props.tab.c, props.tab.v)
  }
}

function syncFromBible() {
  for (const pane of panes.value) {
    if (pane.sync) copyPassage(pane)
  }
}

function addPane(tool: string) {
  if (!paneToolOptions.includes(tool)) return
  panes.value = [...panes.value, createPane(tool)]
}

function setTool(idx: number, tool: string) {
  const pane = panes.value[idx]
  if (!pane || pane.tool === tool || !paneToolOptions.includes(tool)) return
  const next = createPane(tool, { id: pane.id, collapsed: pane.collapsed, maximized: pane.maximized, b: pane.view.b, c: pane.view.c, v: pane.view.v })
  panes.value.splice(idx, 1, next)
}

function toggleSync(idx: number) {
  const pane = panes.value[idx]
  if (!pane) return
  pane.sync = !pane.sync
  if (pane.sync) copyPassage(pane)
}

function refreshPane(idx: number) {
  const pane = panes.value[idx]
  if (pane) copyPassage(pane)
}

function persist() {
  store.settings.multitool_cols = cols.value
  store.settings.multitool_height_scale = scale.value
  const panels = panes.value.map((pane) => ({
    id: pane.id,
    tool: pane.tool,
    collapsed: pane.collapsed,
    maximized: pane.maximized,
    sync: pane.sync,
    b: pane.view.b,
    c: pane.view.c,
    v: pane.view.v,
  }))
  props.tab.workspace = { cols: cols.value, panels }
  store.settings.multitool_last = { cols: cols.value, panels, height_scale: scale.value }
  store.saveSettings()
}

function applyPreset(layout: Layout) {
  const next = validLayout(layout)
  if (!next) return
  panes.value = toPanes(next.panels)
  cols.value = next.cols
  persist()
}

function movePane(idx: number, delta: number) {
  const next = idx + delta
  if (next < 0 || next >= panes.value.length) return
  const copy = [...panes.value]
  const [pane] = copy.splice(idx, 1)
  copy.splice(next, 0, pane)
  panes.value = copy
  persist()
}

function toggleMax(idx: number) {
  panes.value[idx].maximized = !panes.value[idx].maximized
  persist()
}

function toggleCollapse(idx: number) {
  panes.value[idx].collapsed = !panes.value[idx].collapsed
  persist()
}

function closePane(idx: number) {
  panes.value = panes.value.filter((_, i) => i !== idx)
  persist()
}

function savePreset() {
  $q.dialog({
    title: store.t('Save Custom Preset'),
    message: store.t('Preset Name'),
    prompt: { model: '', type: 'text' },
    cancel: { label: store.t('Cancel'), flat: true },
    ok: { label: store.t('Save'), color: 'primary' },
  }).onOk((name: string) => {
    const n = String(name || '').trim()
    if (!n) {
      $q.notify({ message: store.t('Please enter a preset name.'), type: 'warning' })
      return
    }
    store.settings.multitool_custom_presets = {
      ...(store.settings.multitool_custom_presets || {}),
      [n]: { cols: cols.value, panels: panes.value.map((pane) => pane.tool) },
    }
    persist()
  })
}

watch(
  () => props.tab.query,
  (q, prev) => {
    const preset = q ? presets[q] : undefined
    if (preset && q !== prev) applyPreset(preset)
  }
)

watch(
  () => [props.tab.b, props.tab.c, props.tab.v, props.tab.bible] as const,
  () => syncFromBible()
)

let persistTimer = 0
watch(
  panes,
  () => {
    window.clearTimeout(persistTimer)
    persistTimer = window.setTimeout(persist, 400)
  },
  { deep: true }
)

function removePreset(name: string) {
  const next = { ...(store.settings.multitool_custom_presets || {}) }
  delete next[name]
  store.settings.multitool_custom_presets = next
  persist()
}

</script>

<style scoped>
.bm-multi-panel {
  height: calc((100vh - 160px) * var(--bm-multi-scale, 1));
  min-height: calc(220px * var(--bm-multi-scale, 1));
}
.bm-multi-header > :not(.col) {
  flex-shrink: 0;
}
.bm-multi-panel :deep(.column > .row.no-wrap) {
  overflow-x: auto;
}
</style>
