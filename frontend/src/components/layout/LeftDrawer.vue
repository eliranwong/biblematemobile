<template>
  <q-drawer v-model="store.leftDrawerOpen" side="left" bordered :width="260">
    <q-scroll-area class="fit">
      <q-list dense padding>
        <div class="row items-center q-px-md q-pt-sm q-pb-xs">
          <div class="text-caption text-weight-bold text-primary">{{ store.t('Bible') }}</div>
          <q-space />
          <q-btn-toggle
            v-model="bibleTargetArea"
            dense
            size="xs"
            no-caps
            toggle-color="primary"
            :options="[
              { label: store.t('Bible Area'), value: 1 },
              { label: store.t('Tool Area'), value: 2 },
            ]"
          />
        </div>
        <q-item clickable v-for="mode in bibleModes" :key="mode.id" @click="openBibleMode(mode.id)">
          <q-item-section avatar><q-icon :name="mode.icon" size="xs" /></q-item-section>
          <q-item-section>{{ mode.literal ? mode.label : store.t(mode.label) }}</q-item-section>
          <q-tooltip v-if="mode.tip" anchor="center right" self="center left" :offset="[8, 0]">{{ mode.tipLiteral ? mode.tip : store.t(mode.tip) }}</q-tooltip>
        </q-item>

        <q-separator class="q-my-sm" />
        <q-item-label header class="text-weight-bold text-primary">{{ store.t('Study Tools') }}</q-item-label>
        <q-item clickable v-for="tool in studyTools" :key="tool.id" @click="openTool(tool.id)">
          <q-item-section avatar><q-icon :name="tool.icon" size="xs" /></q-item-section>
          <q-item-section>{{ store.t(tool.label) }}</q-item-section>
        </q-item>

        <q-separator class="q-my-sm" />
        <q-item-label header class="text-weight-bold text-primary">{{ store.t('Search Tools') }}</q-item-label>
        <q-item clickable class="bm-tool-launch" v-for="s in searchTools" :key="s.id" @click="openTool(s.id)">
          <q-item-section avatar><q-icon :name="s.icon" size="xs" /></q-item-section>
          <q-item-section>{{ store.t(s.label) }}</q-item-section>
        </q-item>

        <q-separator class="q-my-sm" />
        <q-item-label header class="text-weight-bold text-primary">{{ store.t('BibleMate Agents') }}</q-item-label>
        <q-item clickable @click="store.focusAgents()">
          <q-item-section avatar><q-icon name="smart_toy" size="xs" color="secondary" /></q-item-section>
          <q-item-section>{{ store.t('BibleMate Agents') }}</q-item-section>
        </q-item>

        <q-separator class="q-my-sm" />
        <q-item-label header class="text-weight-bold text-primary">{{ store.t('Bookmarks') }}</q-item-label>
        <q-item
          v-for="(bm, idx) in (store.settings.bookmarks || []).slice(0, 10)"
          :key="idx"
          clickable
          @click="store.openInArea1(bibleCode(bm.bible) || store.currentBible, bm.b, bm.c === 0 ? 0 : (bm.c || 1), bm.v === 0 ? 0 : (bm.v || 1))"
        >
          <q-item-section avatar><q-icon name="bookmark" size="xs" /></q-item-section>
          <q-item-section>{{ store.bookmarkLabel(bm) }}</q-item-section>
        </q-item>

        <q-separator class="q-my-sm" />
        <q-item-label header class="text-weight-bold text-primary">{{ store.t('Share') }}</q-item-label>
        <q-item clickable @click="openShareQR">
          <q-item-section avatar><q-icon name="qr_code_2" size="xs" /></q-item-section>
          <q-item-section>{{ store.t('URL & QR Code') }}</q-item-section>
        </q-item>
        <q-item clickable @click="shareFromDrawer('bible')">
          <q-item-section avatar><q-icon name="share" size="xs" /></q-item-section>
          <q-item-section>{{ store.t('Bible Area Only') }}</q-item-section>
        </q-item>
        <q-item clickable @click="shareFromDrawer('tool')">
          <q-item-section avatar><q-icon name="share" size="xs" /></q-item-section>
          <q-item-section>{{ store.t('Tool Area Only') }}</q-item-section>
        </q-item>
        <q-item clickable @click="shareFromDrawer('both')">
          <q-item-section avatar><q-icon name="share" size="xs" /></q-item-section>
          <q-item-section>{{ store.t('Bible + Tool Areas') }}</q-item-section>
        </q-item>

        <q-separator class="q-my-sm" />
        <q-item-label header class="text-weight-bold text-primary">{{ store.t('Information') }}</q-item-label>
        <q-item clickable @click="openLink(sourceURL)">
          <q-item-section avatar><q-icon name="code" size="xs" /></q-item-section>
          <q-item-section>{{ store.t('Source code') }}</q-item-section>
        </q-item>
        <q-item clickable @click="openLink(docsURL)">
          <q-item-section avatar><q-icon name="menu_book" size="xs" /></q-item-section>
          <q-item-section>{{ store.t('Documentation') }}</q-item-section>
        </q-item>
        <q-item clickable @click="store.shortcutsDialogOpen = true">
          <q-item-section avatar><q-icon name="keyboard" size="xs" /></q-item-section>
          <q-item-section>{{ store.t('Keyboard Shortcuts') }}</q-item-section>
        </q-item>

        <q-separator class="q-my-sm" />
        <div class="q-px-md q-pt-xs q-pb-md text-center text-caption text-grey-6">
          <div class="text-weight-bold text-primary">BibleMate</div>
          <div>&copy; 2026 Eliran Wong</div>
        </div>
      </q-list>
    </q-scroll-area>
  </q-drawer>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { callGo } from '../../bridge/wails'
import { selectionForSearch } from '../../composables/useBibleEvents'
import { type PrintScope, shareActiveArea } from '../../utils/print'
import { useAppStore } from '../../stores/appStore'
import { bibleCode, bibleFullName, renameBible, verseComparisonBibles } from '../../utils/bibleOptions'
import { isNoteToolId, isSearchTool, noteTabPayload, toolLabel } from '../../utils/toolMenu'

const store = useAppStore()
const sourceURL = 'https://github.com/eliranwong/biblematemobile'
const docsURL = computed(() => {
  const lang = store.settings.ui_language
  const folder = lang === 'tc' ? 'traditional_chinese' : lang === 'sc' ? 'simplified_chinese' : 'english'
  return `https://github.com/eliranwong/biblematemobile/tree/main/docs/${folder}`
})

function openLink(url: string) {
  void callGo('OpenExternalURL', url)
}
const bibleTargetArea = computed<1 | 2>({
  get: () => store.bibleSelectTargetArea,
  set: (val) => store.setBibleTargetArea(val),
})

type DrawerBibleMode = { id: string; label: string; icon: string; literal?: boolean; tip?: string; tipLiteral?: boolean }

const ahgbModes = [
  { id: 'AHGB', icon: 'auto_stories' },
  { id: 'AHGB-Int', icon: 'view_agenda' },
  { id: 'AHGB-Par', icon: 'view_column' },
  { id: 'AHGB-Dis', icon: 'account_tree' },
  { id: 'AHGB-Lin', icon: 'translate' },
]
const arlxxModes = [
  { id: 'ARLXX', icon: 'auto_stories' },
  { id: 'ARLXX-Int', icon: 'view_agenda' },
  { id: 'ARLXX-Par', icon: 'view_column' },
]
const arlxxAModes = [
  { id: 'ARLXX-a', icon: 'auto_stories' },
  { id: 'ARLXX-Int-a', icon: 'view_agenda' },
  { id: 'ARLXX-Par-a', icon: 'view_column' },
]

function versionMode(id: string, code: string, icon: string, names: Record<string, string>): DrawerBibleMode {
  return { id, label: code, icon, literal: true, tip: bibleFullName(code, names) || code, tipLiteral: true }
}

function menuGroupOn(key: string) {
  if (key === 'show_ahgb_bibles') return store.settings[key] !== false
  return store.settings[key] === true
}

const bibleModes = computed((): DrawerBibleMode[] => {
  const names = store.resources.bible_names || {}
  const primary = renameBible(bibleCode(store.settings.primary_bible) || 'NET')
  const secondary = renameBible(bibleCode(store.settings.secondary_bible) || 'KJV')
  const modes: DrawerBibleMode[] = [
    versionMode('primary', primary, 'menu_book', names),
    versionMode('secondary', secondary, 'vertical_split', names),
  ]
  if (menuGroupOn('show_ahgb_bibles')) modes.push(...ahgbModes.map((mode) => versionMode(mode.id, mode.id, mode.icon, names)))
  if (menuGroupOn('show_arlxx_bibles')) modes.push(...arlxxModes.map((mode) => versionMode(mode.id, mode.id, mode.icon, names)))
  if (menuGroupOn('show_arlxx_a_bibles')) modes.push(...arlxxAModes.map((mode) => versionMode(mode.id, mode.id, mode.icon, names)))
  modes.push({ id: 'more', label: 'More Bibles', icon: 'view_module' })
  return modes
})

const studyTools = [
  { id: 'BookIndex', label: 'Book Indexes', icon: 'collections_bookmark' },
  { id: 'ChapterIndex', label: 'Chapter Indexes', icon: 'list_alt' },
  { id: 'Indexes', label: 'Verse Indexes', icon: 'format_list_numbered' },
  { id: 'Analysis', label: 'Book Analysis', icon: 'analytics' },
  { id: 'Summary', label: 'Chapter Summary', icon: 'summarize' },
  { id: 'Xrefs', label: 'Cross-references', icon: 'link' },
  { id: 'Treasury', label: 'Treasury', icon: 'menu_book' },
  { id: 'Commentary', label: 'Commentary', icon: 'comment' },
  { id: 'Morphology', label: 'Morphology', icon: 'spellcheck' },
  { id: 'CompareChapter', label: 'Chapter Comparison', icon: 'compare' },
  { id: 'VerseComparison', label: 'Verse Comparison', icon: 'difference' },
  { id: 'Timelines', label: 'Bible Timelines', icon: 'timeline' },
  { id: 'Chronology', label: 'Bible Chronology', icon: 'history' },
  { id: 'Audio', label: 'Bible Audio', icon: 'headphones' },
  { id: 'Podcast', label: 'Bible Podcast', icon: 'podcasts' },
  { id: 'ReadingPlan', label: 'Bible Reading Plan', icon: 'event_available' },
  { id: 'Books', label: 'Books', icon: 'book' },
  { id: 'BookNote', label: 'Book Note', icon: 'edit_note' },
  { id: 'ChapterNote', label: 'Chapter Note', icon: 'edit_note' },
  { id: 'VerseNote', label: 'Verse Note', icon: 'edit_note' },
  { id: 'Notepad', label: 'Notepad', icon: 'note_alt' },
  { id: 'StudyHub', label: 'Study Hub', icon: 'workspaces' },
  { id: 'MultiTool', label: 'Multi-Tool Workspace', icon: 'dashboard' },
]

const searchTools = [
  { id: 'Verses', label: 'Verses', icon: 'search' },
  { id: 'Parallels', label: 'Parallels', icon: 'compare_arrows' },
  { id: 'Promises', label: 'Promises', icon: 'verified' },
  { id: 'Topics', label: 'Topics', icon: 'topic' },
  { id: 'Relationships', label: 'Relationships', icon: 'hub' },
  { id: 'Characters', label: 'Characters', icon: 'person' },
  { id: 'Maps', label: 'Maps', icon: 'map' },
  { id: 'Journey', label: 'Journey', icon: 'route' },
  { id: 'Locations', label: 'Locations', icon: 'place' },
  { id: 'Dictionaries', label: 'Dictionaries', icon: 'import_contacts' },
  { id: 'Encyclopedias', label: 'Encyclopedia', icon: 'school' },
  { id: 'Lexicons', label: 'Lexicons', icon: 'translate' },
]

function openBibleMode(mode: string) {
  if (mode === 'more') {
    store.bibleSelectTargetArea = bibleTargetArea.value
    store.bibleSelectDialogOpen = true
    return
  }
  const bcv = store.currentBCV
  const primary = renameBible(bibleCode(store.settings.primary_bible) || 'NET')
  const secondary = renameBible(bibleCode(store.settings.secondary_bible) || 'KJV')
  const bible = mode === 'primary' || mode === 'Bible' ? primary : mode === 'secondary' ? secondary : mode
  if (bibleTargetArea.value === 2) {
    const title = ['AHGB', 'AHGB-Int', 'AHGB-Par', 'AHGB-Dis', 'AHGB-Lin'].includes(bible) ? bible : 'Bible'
    store.openInArea2(title, {
      bible,
      b: bcv.b,
      c: bcv.c,
      v: bcv.v,
      label: `${bible} ${store.bookName(bcv.b)} ${bcv.c}`,
    }, true)
  } else {
    store.openInArea1(bible, bcv.b, bcv.c, bcv.v, true)
  }
}

function openVerseComparison() {
  const bcv = store.currentBCV
  const versions = verseComparisonBibles({
    bibles: store.resources.bibles || [],
    mode: store.settings.verse_comparison_mode,
    custom: store.settings.verse_comparison_bibles || [],
    active: store.currentBible,
    primary: store.settings.primary_bible,
  })
  const ref = `${store.bookName(bcv.b, true)} ${bcv.c}:${bcv.v}`
  store.openInArea2('Verses', {
    b: bcv.b,
    c: bcv.c,
    v: bcv.v,
    query: versions.length ? `${versions.join(',')}:::${ref}` : ref,
    label: store.t('Verse Comparison'),
  }, false)
}

function openTool(id: string) {
  if (id === 'VerseComparison') {
    openVerseComparison()
    return
  }
  if (isNoteToolId(id)) {
    const bcv = store.currentBCV
    store.focusNotes(noteTabPayload(id, bcv, store.bookName(bcv.b), store.t(toolLabel[id])))
    return
  }
  const query = isSearchTool(id) ? selectionForSearch() : ''
  store.openInArea2(id, query ? { query } : {}, false)
}

function openShareQR() {
  window.dispatchEvent(new CustomEvent('bm-open-share'))
}

function shareFromDrawer(scope: PrintScope) {
  window.setTimeout(() => {
    void shareActiveArea(scope, {
      bible: store.activeTab1 ? store.tabCaption(store.activeTab1) : store.t('Bible'),
      tool: store.activeTab2 ? store.tabCaption(store.activeTab2) : store.t('Tools'),
    })
  }, 50)
}
</script>
