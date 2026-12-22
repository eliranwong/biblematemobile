<template>
  <q-layout view="hHh lpR fFf" class="full-height">
    <q-header v-if="!store.minimalMode" elevated class="bg-primary text-white bm-mobile-header">
      <q-toolbar dense>
        <q-btn flat dense round icon="menu" @click="store.leftDrawerOpen = !store.leftDrawerOpen">
          <q-tooltip>{{ shortcutHint('Left Menu Drawer', 'drawer') }}</q-tooltip>
        </q-btn>
        <q-toolbar-title v-if="!isPhone" class="bm-brand text-subtitle1 text-weight-bold cursor-pointer" :title="store.t('Share')" @click="openShare">
          BibleMate
        </q-toolbar-title>
        <q-btn flat dense round icon="arrow_back" :disable="!store.navBack.length" @click="store.goBack()">
          <q-tooltip>{{ `${store.t('Back')} (Alt+Left)` }}</q-tooltip>
        </q-btn>
        <q-btn v-if="!isPhone" flat dense round icon="arrow_forward" :disable="!store.navForward.length" @click="store.goForward()">
          <q-tooltip>{{ `${store.t('Forward')} (Alt+Right)` }}</q-tooltip>
        </q-btn>
        <QuickSearch ref="quickSearch" />
        <q-btn flat dense round icon="bookmarks" @click="store.libraryDialogOpen = true" class="q-ml-xs">
          <q-tooltip>{{ store.t('Bookmarks & History') }}</q-tooltip>
        </q-btn>

        <q-btn flat dense round icon="menu_book" @click="openBiblePicker()" class="q-mr-xs">
          <q-tooltip>{{ shortcutHint('Bible Menu', 'bibleMenu') }}</q-tooltip>
        </q-btn>
        <template v-if="!isPhone">
          <q-btn flat dense round icon="compare" @click="store.openInArea2('CompareChapter', {}, false)" class="q-mr-xs">
            <q-tooltip>{{ store.t('Chapter Comparison') }}</q-tooltip>
          </q-btn>
          <q-btn flat dense round icon="dashboard" @click="store.openInArea2('MultiTool', {}, false)" class="q-mr-xs">
            <q-tooltip>{{ shortcutHint('Multi-Tool Workspace', 'multiTool') }}</q-tooltip>
          </q-btn>
          <q-btn
            flat
            dense
            round
            :icon="store.settings.notes !== false ? 'edit_note' : 'edit_off'"
            :color="store.settings.notes !== false ? 'secondary' : 'grey-4'"
            @click="toggleNotes"
            class="q-mr-xs"
          >
            <q-tooltip>{{ store.t('Notes') }}</q-tooltip>
          </q-btn>
          <q-btn flat dense round :icon="toolIcon[favoriteTool] || 'link'" class="q-mr-xs" @click.stop="openFavoriteTool()">
            <q-tooltip>{{ favoriteTool === 'Agents' ? shortcutHint('BibleMate Agents', 'agents') : store.t(toolLabel[favoriteTool] || favoriteTool) }}</q-tooltip>
          </q-btn>
          <q-btn
            flat
            dense
            round
            :icon="store.syncScrollEnabled ? 'sync' : 'sync_disabled'"
            :color="store.syncScrollEnabled ? 'secondary' : 'grey-4'"
            @click="toggleSyncScroll"
            class="q-mr-xs"
          >
            <q-tooltip>{{ store.t('Sync') }}</q-tooltip>
          </q-btn>
          <q-btn-group flat dense class="q-mr-xs">
            <q-btn flat dense icon="looks_one" :color="layout === 1 ? 'secondary' : 'white'" :title="shortcutHint('Bible Area Only', 'layoutBible')" @click="store.setLayout(1)" />
            <q-btn flat dense icon="vertical_split" :color="layout === 2 ? 'secondary' : 'white'" :title="shortcutHint('Bible + Tool Areas', 'layoutBoth')" @click="store.setLayout(2)" />
            <q-btn flat dense icon="looks_two" :color="layout === 3 ? 'secondary' : 'white'" :title="shortcutHint('Tool Area Only', 'layoutTool')" @click="store.setLayout(3)" />
          </q-btn-group>
          <q-btn
            flat
            dense
            round
            :icon="store.windowFullscreen ? 'fullscreen_exit' : 'fullscreen'"
            :title="shortcutHint(store.windowFullscreen ? 'Exit fullscreen' : 'Fullscreen', 'fullscreen')"
            class="q-mr-xs"
            @click="store.setWindowFullscreen(!store.windowFullscreen)"
          />
        </template>
        <q-btn flat dense round icon="settings" :title="store.t('Settings')" @click="store.settingsDialogOpen = true" />
      </q-toolbar>
    </q-header>

    <LeftDrawer />

    <q-page-container class="full-height">
      <q-page class="bm-page">
        <div v-if="!store.ready" class="flex flex-center full-height">
          <q-spinner-dots size="48px" color="primary" />
        </div>

        <q-splitter
          v-else
          v-model="splitterModel"
          :horizontal="isPortrait"
          :limits="[15, 85]"
          :disable="layout !== 2"
          :separator-class="layout === 2 ? '' : 'hidden'"
          class="full-height"
          style="height: 100%"
        >
          <template #before>
            <div v-show="layout !== 3" data-bm-area="1" class="column full-height no-wrap">
              <div class="row items-center bm-tabbar bm-minimal-hide">
                <q-tabs v-model="store.activeArea1Tab" dense align="left" class="col text-secondary bm-area-tabs" inline-label outside-arrows mobile-arrows>
                  <q-tab v-for="t in store.area1Tabs" :key="t.id" :name="t.id" :label="store.tabCaption(t)" no-caps>
                    <q-btn v-if="store.area1Tabs.length > 1" flat dense round icon="close" size="xs" class="q-ml-xs" @click.stop="store.closeTab(1, t.id)" />
                  </q-tab>
                </q-tabs>
                <q-btn flat dense round icon="add" size="sm" :title="store.t('Add Bible Tab')">
                  <q-menu>
                    <q-list dense class="scroll" style="min-width: 260px; max-height: 420px">
                      <template v-for="opt in bibleTabOptions" :key="(opt.value || opt.label) + (opt.header ? '-h' : '')">
                        <q-item-label v-if="opt.header" header class="text-weight-bold text-primary">{{ store.t(opt.label) }}</q-item-label>
                        <q-item v-else clickable v-close-popup @click="addArea1Tab(opt.value || '')">
                          <q-item-section>{{ opt.label }}</q-item-section>
                        </q-item>
                      </template>
                    </q-list>
                  </q-menu>
                </q-btn>
                <q-btn flat dense round icon="more_vert" size="sm">
                  <q-tooltip>{{ store.t('Bibles') }}</q-tooltip>
                  <q-menu>
                    <q-list dense style="min-width: 180px">
                      <q-item clickable v-close-popup :disable="store.area1Tabs.length < 2" @click="store.moveTab(1, -1)">
                        <q-item-section>{{ store.t('Move tab left') }}</q-item-section>
                      </q-item>
                      <q-item clickable v-close-popup :disable="store.area1Tabs.length < 2" @click="store.moveTab(1, 1)">
                        <q-item-section>{{ store.t('Move tab right') }}</q-item-section>
                      </q-item>
                      <q-item clickable v-close-popup :disable="store.area1Tabs.length < 2" @click="store.closeOtherTabs(1)">
                        <q-item-section>{{ store.t('Close Others') }}</q-item-section>
                      </q-item>
                      <q-separator class="q-my-xs" />
                      <q-item clickable v-close-popup @click="shareArea('bible')">
                        <q-item-section>{{ store.t('Share Bible Tab') }}</q-item-section>
                      </q-item>
                    </q-list>
                  </q-menu>
                </q-btn>
              </div>
              <q-tab-panels v-model="store.activeArea1Tab" animated keep-alive :keep-alive-max="24" class="col">
                <q-tab-panel v-for="t in store.area1Tabs" :key="t.id" :name="t.id" class="q-pa-none full-height">
                  <div v-if="t.title === 'PickBible'" class="column full-height no-wrap q-pa-md">
                    <div class="text-subtitle1 q-mb-sm">{{ store.t('Please select a Bible from the menu.') }}</div>
                    <q-list dense class="col scroll" style="max-width: 420px">
                      <template v-for="opt in bibleTabOptions" :key="'pick1-' + (opt.value || opt.label) + (opt.header ? '-h' : '')">
                        <q-item-label v-if="opt.header" header class="text-weight-bold text-primary">{{ store.t(opt.label) }}</q-item-label>
                        <q-item v-else clickable @click="store.fillBiblePick(t.id, opt.value || '')">
                          <q-item-section>{{ opt.label }}</q-item-section>
                        </q-item>
                      </template>
                    </q-list>
                  </div>
                  <CompareChapterTool v-else-if="t.title === 'CompareChapter'" :tab="t" />
                  <BibleReaderView v-else :tab="t" :area="1" />
                </q-tab-panel>
              </q-tab-panels>
            </div>
          </template>

          <template #after>
            <div v-show="layout !== 1" data-bm-area="2" class="column full-height no-wrap">
              <div class="row items-center bm-tabbar bm-minimal-hide">
                <q-tabs v-model="store.activeArea2Tab" dense align="left" class="col text-secondary bm-area-tabs" inline-label outside-arrows mobile-arrows>
                  <q-tab v-for="t in store.area2Tabs" :key="t.id" :name="t.id" :label="store.tabCaption(t)" no-caps>
                    <q-btn v-if="store.area2Tabs.length > 1" flat dense round icon="close" size="xs" class="q-ml-xs" @click.stop="store.closeTab(2, t.id)">
                      <q-tooltip>{{ store.t('Close') }}</q-tooltip>
                    </q-btn>
                  </q-tab>
                </q-tabs>
                <q-btn flat dense round icon="add" size="sm">
                  <q-tooltip>{{ store.t('Add Parallel Tab') }}</q-tooltip>
                  <q-menu>
                    <q-list dense class="scroll" style="min-width: 260px; max-height: 420px">
                      <template v-for="opt in bibleTabOptions" :key="'p-' + (opt.value || opt.label) + (opt.header ? '-h' : '')">
                        <q-item-label v-if="opt.header" header class="text-weight-bold text-primary">{{ store.t(opt.label) }}</q-item-label>
                        <q-item v-else clickable v-close-popup @click="addArea2Bible(opt.value || '')">
                          <q-item-section>{{ opt.label }}</q-item-section>
                        </q-item>
                      </template>
                    </q-list>
                  </q-menu>
                </q-btn>
                <q-btn flat dense round icon="add" size="sm" class="bm-tool-launch">
                  <q-tooltip>{{ store.t('Add Tool Tab') }}</q-tooltip>
                  <q-menu>
                    <q-list dense class="scroll" style="min-width: 240px; max-height: 420px">
                      <template v-for="id in studyToolIds" :key="id">
                        <q-separator v-if="id === 'BookNote' || id === 'StudyHub'" class="q-my-xs" />
                        <q-item clickable v-close-popup class="bm-tool-launch" @click="addArea2Tab(id)">
                          <q-item-section>{{ store.t(toolLabel[id] || id) }}</q-item-section>
                        </q-item>
                        <q-separator v-if="id === 'Indexes'" class="q-my-xs" />
                      </template>
                      <q-separator class="q-my-xs" />
                      <q-item clickable v-close-popup class="bm-tool-launch" @click="addArea2Tab('Agents')">
                        <q-item-section>{{ store.t(toolLabel.Agents) }}</q-item-section>
                      </q-item>
                    </q-list>
                  </q-menu>
                </q-btn>
                <q-btn flat dense round icon="search" size="sm" class="bm-tool-launch">
                  <q-tooltip>{{ store.t('Add Search Tab') }}</q-tooltip>
                  <q-menu>
                    <q-list dense class="scroll" style="min-width: 240px; max-height: 420px">
                      <q-item v-for="id in searchToolIds" :key="'s-' + id" clickable v-close-popup class="bm-tool-launch" @click="addArea2Tab(id)">
                        <q-item-section>{{ store.t(toolLabel[id] || id) }}</q-item-section>
                      </q-item>
                    </q-list>
                  </q-menu>
                </q-btn>
                <q-btn flat dense round icon="more_vert" size="sm">
                  <q-tooltip>{{ store.t('Tools') }}</q-tooltip>
                  <q-menu>
                    <q-list dense style="min-width: 180px">
                      <q-item clickable v-close-popup :disable="store.area2Tabs.length < 2" @click="store.moveTab(2, -1)">
                        <q-item-section>{{ store.t('Move tab left') }}</q-item-section>
                      </q-item>
                      <q-item clickable v-close-popup :disable="store.area2Tabs.length < 2" @click="store.moveTab(2, 1)">
                        <q-item-section>{{ store.t('Move tab right') }}</q-item-section>
                      </q-item>
                      <q-item clickable v-close-popup :disable="store.area2Tabs.length < 2" @click="store.closeOtherTabs(2)">
                        <q-item-section>{{ store.t('Close Others') }}</q-item-section>
                      </q-item>
                      <q-separator class="q-my-xs" />
                      <q-item clickable v-close-popup @click="shareArea('tool')">
                        <q-item-section>{{ store.t('Share Tool Tab') }}</q-item-section>
                      </q-item>
                    </q-list>
                  </q-menu>
                </q-btn>
              </div>
              <div class="col relative-position">
              <q-tab-panels v-model="store.activeArea2Tab" keep-alive :keep-alive-max="24" class="absolute-full">
                <q-tab-panel v-for="t in store.area2Tabs" :key="t.id + ':' + t.title" :name="t.id" class="q-pa-none full-height">
                  <div v-if="t.title === 'PickTool'" class="column full-height no-wrap q-pa-md">
                    <div class="text-subtitle1 q-mb-sm">{{ store.t('Please select a tool from the menu.') }}</div>
                    <q-list dense class="col scroll" style="max-width: 420px">
                      <q-item v-for="id in toolOptions" :key="'pick2-' + id" clickable class="bm-tool-launch" @click="chooseTool(t.id, id)">
                        <q-item-section>{{ store.t(toolLabel[id] || id) }}</q-item-section>
                      </q-item>
                    </q-list>
                  </div>
                  <BibleReaderView v-else-if="['Bible', 'AHGB', 'AHGB-Int', 'AHGB-Par', 'AHGB-Dis', 'AHGB-Lin'].includes(t.title)" :tab="t" :area="2" />
                  <CommentaryTool v-else-if="t.title === 'Commentary'" :tab="t" />
                  <MorphologyTool v-else-if="t.title === 'Morphology'" :tab="t" />
                  <CrossReferencesTool v-else-if="t.title === 'Xrefs' || t.title === 'Treasury'" :tab="t" />
                  <CompareChapterTool v-else-if="t.title === 'CompareChapter'" :tab="t" />
                  <MultiTool v-else-if="t.title === 'MultiTool' && !keepMedia" :tab="t" />
                  <NotesTool v-else-if="t.title === 'Notes' || t.title === 'Notepad'" :tab="t" />
                  <StudyHubTool v-else-if="t.title === 'StudyHub'" :tab="t" />
                  <WordStudyTool v-else-if="t.title === 'WordStudy'" :tab="t" />
                  <VerseSearchView v-else-if="t.title === 'Verses'" :tab="t" />
                  <AiChatView v-else-if="['Agents', 'Chat', 'Partner', 'Agent', 'Workspace'].includes(t.title)" :tab="t" />
                  <ReferenceToolsView v-else-if="['Chronology', 'Timelines', 'Books', 'Indexes', 'Summary', 'Analysis', 'Audio', 'Podcast', 'Study'].includes(t.title) && !(keepMedia && (t.title === 'Audio' || t.title === 'Podcast'))" :tab="t" />
                  <ReadingPlanTool v-else-if="t.title === 'ReadingPlan'" :tab="t" />
                  <MapTool v-else-if="t.title === 'Maps'" :tab="t" />
                  <JourneyTool v-else-if="t.title === 'Journey'" :tab="t" />
                  <FamilyTool v-else-if="t.title === 'Relationships'" :tab="t" />
                  <ScopeIndexTool v-else-if="t.title === 'BookIndex' || t.title === 'ChapterIndex'" :tab="t" />
                  <ParousiaView v-else-if="t.title === 'Parousia'" :tab="t" />
                  <CollectionTool v-else-if="t.title === 'Promises' || t.title === 'Parallels'" :tab="t" />
                  <NamesTool v-else-if="t.title === 'Names'" :tab="t" />
                  <ReferenceSearchView v-else-if="!(keepMedia && (t.title === 'Audio' || t.title === 'Podcast' || t.title === 'MultiTool'))" :tab="t" />
                </q-tab-panel>
              </q-tab-panels>
              <template v-if="keepMedia">
                <div
                  v-for="t in keptMediaTabs"
                  :key="'kept-' + t.id + ':' + t.title"
                  class="column no-wrap"
                  :class="store.activeArea2Tab === t.id ? 'absolute-full' : 'bm-media-park'"
                  :style="store.activeArea2Tab === t.id ? 'z-index: 2' : undefined"
                  :aria-hidden="store.activeArea2Tab !== t.id"
                >
                  <MultiTool v-if="t.title === 'MultiTool'" :tab="t" />
                  <ReferenceToolsView v-else :tab="t" />
                </div>
              </template>
              </div>
            </div>
          </template>
        </q-splitter>
        <q-page-sticky v-if="store.settings.bible_select_button === true" position="bottom-right" :offset="bibleFabPos">
          <q-btn fab-mini color="primary" icon="menu_book" style="cursor: grab; touch-action: none" @pointerdown="startFabDrag($event, 'bible')" @click="onBibleFab">
            <q-tooltip>{{ store.t('Bible Menu') }}</q-tooltip>
          </q-btn>
        </q-page-sticky>
        <q-page-sticky v-if="store.settings.layout_swap_button === true" position="bottom-right" :offset="swapFabPos">
          <q-btn fab-mini color="primary" icon="swap_horiz" style="cursor: grab; touch-action: none" @pointerdown="startFabDrag($event, 'swap')" @click="onSwapFab">
            <q-tooltip>{{ store.t('Swap Layout') }}</q-tooltip>
          </q-btn>
        </q-page-sticky>
      </q-page>
    </q-page-container>

    <q-footer v-if="isPhone && !store.minimalMode" elevated class="bg-primary text-white bm-mobile-footer">
      <q-tabs dense no-caps align="justify" active-color="secondary" indicator-color="secondary" :model-value="mobileNavTab">
        <q-tab name="bible" icon="menu_book" :label="store.t('Bible')" @click="store.setLayout(1)">
          <q-tooltip>{{ store.t('Bible Area Only') }}</q-tooltip>
        </q-tab>
        <q-tab name="split" icon="vertical_split" :label="store.t('Split')" @click="store.setLayout(2)">
          <q-tooltip>{{ store.t('Bible + Tool Areas') }}</q-tooltip>
        </q-tab>
        <q-tab name="tools" icon="handyman" :label="store.t('Tools')" @click="store.setLayout(3)">
          <q-tooltip>{{ store.t('Tool Area Only') }}</q-tooltip>
        </q-tab>
        <q-tab
          name="ai"
          :icon="toolIcon[favoriteTool] || 'link'"
          :label="store.t(toolShortLabel[favoriteTool] || toolLabel[favoriteTool] || favoriteTool)"
          @click="openFavoriteTool(true)"
        >
          <q-tooltip>{{ store.t(toolLabel[favoriteTool] || favoriteTool) }}</q-tooltip>
        </q-tab>
        <q-tab name="more" icon="apps" :label="store.t('More')" @click="store.leftDrawerOpen = !store.leftDrawerOpen">
          <q-tooltip>{{ store.t('Left Menu Drawer') }}</q-tooltip>
        </q-tab>
      </q-tabs>
    </q-footer>

    <BibleSelectionDialog />
    <SettingsDialog />
    <ShortcutsDialog />
    <LibraryDialog />
    <q-dialog v-model="shareOptionsOpen">
      <q-card style="min-width: 300px; max-width: 380px">
        <q-card-section class="row items-center q-pb-sm">
          <q-icon name="share" color="primary" size="sm" class="q-mr-sm" />
          <div class="text-h6">{{ store.t('Share') }}</div>
          <q-space />
          <q-btn flat dense round icon="close" v-close-popup>
            <q-tooltip>{{ store.t('Close') }}</q-tooltip>
          </q-btn>
        </q-card-section>
        <q-card-section class="q-pt-none column q-gutter-sm">
          <q-btn outline no-caps color="primary" icon="menu_book" :label="store.t('Bible Area Only')" @click="chooseShare('bible')" />
          <q-btn outline no-caps color="primary" icon="build" :label="store.t('Tool Area Only')" @click="chooseShare('tool')" />
          <q-btn color="primary" no-caps icon="vertical_split" :label="store.t('Bible + Tool Areas')" @click="chooseShare('both')" />
        </q-card-section>
      </q-card>
    </q-dialog>
    <VerseContextMenu ref="verseCtxMenu" @highlighted="() => {}" />
    <TooltipPopup />
    <EnglishLookupPopup />
    <MiniAudioBar />
    <SelectionActionBar />
    <FloatingMinimalButton v-if="store.settings.show_focus_button !== false" />
    <LibrarySetup
      v-if="library.visible"
      :running="library.running"
      :progress="library.progress"
      :report="library.report"
      @retry="runLibrary(true)"
      @dismiss="dismissLibrary"
    />
    <q-dialog v-model="shareOpen">
      <q-card style="min-width: 320px; max-width: 420px">
        <q-card-section class="text-h6 text-secondary text-center">{{ store.t('URL & QR Code') }}</q-card-section>
        <q-card-section class="column items-center q-gutter-sm">
          <a class="text-secondary" :href="shareWeb" style="word-break: break-all; text-align: center">{{ shareWeb }}</a>
          <img v-if="shareQR" :src="shareQR" alt="Passage QR code" width="250" height="250" />
          <div class="text-caption text-grey" style="word-break: break-all; text-align: center">{{ shareLocal }}</div>
        </q-card-section>
        <q-card-actions align="center">
          <q-btn flat no-caps color="primary" :label="store.t('Copy web link')" @click="copyShare(shareWeb)" />
          <q-btn flat no-caps color="secondary" :label="store.t('Copy app link')" @click="copyShare(shareLocal)" />
          <q-btn outline no-caps color="secondary" :label="store.t('Close')" v-close-popup />
        </q-card-actions>
      </q-card>
    </q-dialog>
  </q-layout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { App as CapApp } from '@capacitor/app'
import { Capacitor } from '@capacitor/core'
import { useAppStore } from './stores/appStore'
import { callGo, onGoEvent } from './bridge/wails'
import { selectionForSearch, setupGlobalBibleEvents } from './composables/useBibleEvents'
import { englishLookupState, hideEnglishLookup, triggerEnglishLookup } from './composables/useEnglishLookup'
import { clearTooltipCache, hideTooltip, initTooltipListeners, tooltipState } from './composables/useTooltip'
import { initOriginalHighlightListeners } from './composables/useOriginalHighlight'
import { setupSyncScrollForActiveTabs } from './composables/useSyncScroll'

import LeftDrawer from './components/layout/LeftDrawer.vue'
import BibleSelectionDialog from './components/common/BibleSelectionDialog.vue'
import QuickSearch from './components/common/QuickSearch.vue'
import LibraryDialog from './components/common/LibraryDialog.vue'
import LibrarySetup from './components/common/LibrarySetup.vue'
import SettingsDialog from './components/common/SettingsDialog.vue'
import ShortcutsDialog from './components/common/ShortcutsDialog.vue'
import VerseContextMenu from './components/common/VerseContextMenu.vue'
import TooltipPopup from './components/common/TooltipPopup.vue'
import EnglishLookupPopup from './components/common/EnglishLookupPopup.vue'
import MiniAudioBar from './components/common/MiniAudioBar.vue'
import SelectionActionBar from './components/common/SelectionActionBar.vue'
import FloatingMinimalButton from './components/common/FloatingMinimalButton.vue'
import BibleReaderView from './components/bibles/BibleReaderView.vue'
import CommentaryTool from './components/tools/CommentaryTool.vue'
import CrossReferencesTool from './components/tools/CrossReferencesTool.vue'
import VerseSearchView from './components/search/VerseSearchView.vue'
import { defineAsyncComponent } from 'vue'
const MorphologyTool = defineAsyncComponent(() => import('./components/tools/MorphologyTool.vue'))
const CompareChapterTool = defineAsyncComponent(() => import('./components/tools/CompareChapterTool.vue'))
const MultiTool = defineAsyncComponent(() => import('./components/tools/MultiTool.vue'))
const NotesTool = defineAsyncComponent(() => import('./components/tools/NotesTool.vue'))
const StudyHubTool = defineAsyncComponent(() => import('./components/tools/StudyHubTool.vue'))
const ReferenceToolsView = defineAsyncComponent(() => import('./components/tools/ReferenceToolsView.vue'))
const ReadingPlanTool = defineAsyncComponent(() => import('./components/tools/ReadingPlanTool.vue'))
const ReferenceSearchView = defineAsyncComponent(() => import('./components/search/ReferenceSearchView.vue'))
const MapTool = defineAsyncComponent(() => import('./components/tools/MapTool.vue'))
const JourneyTool = defineAsyncComponent(() => import('./components/tools/JourneyTool.vue'))
const FamilyTool = defineAsyncComponent(() => import('./components/tools/FamilyTool.vue'))
const ScopeIndexTool = defineAsyncComponent(() => import('./components/tools/ScopeIndexTool.vue'))
const ParousiaView = defineAsyncComponent(() => import('./components/teachings/ParousiaView.vue'))
const CollectionTool = defineAsyncComponent(() => import('./components/tools/CollectionTool.vue'))
const NamesTool = defineAsyncComponent(() => import('./components/tools/NamesTool.vue'))
const AiChatView = defineAsyncComponent(() => import('./components/ai/AiChatView.vue'))
const WordStudyTool = defineAsyncComponent(() => import('./components/tools/WordStudyTool.vue'))
import { favoriteToolTabTitle, isNoteToolId, isSearchTool, noteTabPayload, openQuickTool, searchToolIds, studyToolIds, toolIcon, toolLabel, toolOptions, toolShortLabel } from './utils/toolMenu'
import { groupedBibleOptions, verseComparisonBibles } from './utils/bibleOptions'
import { type PrintScope, shareActiveArea } from './utils/print'
import {
  type ShortcutAction,
  isEditableTarget,
  isMacPlatform,
  shortcutKeyFor,
  tooltipWithShortcut,
} from './utils/shortcuts'

const mac = isMacPlatform()
const shareOptionsOpen = ref(false)
function shortcutHint(labelKey: string, action: ShortcutAction) {
  return tooltipWithShortcut(store.t(labelKey), shortcutKeyFor(store.settings, action), mac)
}

function shareArea(scope: PrintScope) {
  void shareActiveArea(scope, {
    bible: store.activeTab1 ? store.tabCaption(store.activeTab1) : store.t('Bible'),
    tool: store.activeTab2 ? store.tabCaption(store.activeTab2) : store.t('Tools'),
  })
}

function chooseShare(scope: PrintScope) {
  shareOptionsOpen.value = false
  window.setTimeout(() => shareArea(scope), 60)
}

const store = useAppStore()
const favoriteTool = computed(() => store.settings.favorite_tool || 'Xrefs')
const keepMedia = computed(() => store.settings.keep_audio_playing === true)
const keptMediaTabs = computed(() => store.area2Tabs.filter((t) => t.title === 'Audio' || t.title === 'Podcast' || t.title === 'MultiTool'))
const $q = useQuasar()
const isPhone = computed(() => $q.screen.width < 768)
const mobileNavTab = computed(() => {
  if (layout.value === 1) return 'bible'
  if (layout.value === 2) return 'split'
  if (store.activeTab2?.title === favoriteToolTabTitle(favoriteTool.value)) return 'ai'
  return 'tools'
})
function openFavoriteTool(fromMobileFooter = false) {
  openQuickTool(store, favoriteTool.value)
  if (fromMobileFooter && layout.value === 1) {
    store.setLayout(3)
  }
}
const verseCtxMenu = ref<InstanceType<typeof VerseContextMenu> | null>(null)
const shareOpen = ref(false)
const shareWeb = ref('')
const shareLocal = ref('')
const shareQR = ref('')
const isPortrait = ref(window.innerWidth < window.innerHeight)

const layout = computed(() => store.settings.layout || 2)
const splitRatio = ref(readSplit())
function readSplit() {
  const n = Number(localStorage.getItem('bm-split'))
  return n >= 15 && n <= 85 ? n : 50
}
const splitterModel = computed({
  get() {
    if (layout.value === 1) return 100
    if (layout.value === 3) return 0
    return splitRatio.value
  },
  set(value: number) {
    if (layout.value !== 2) return
    const next = Math.min(85, Math.max(15, value))
    splitRatio.value = next
    localStorage.setItem('bm-split', String(next))
  },
})

function passageLink() {
  const bible = store.activeTab1
  if (!bible) return ''
  const tool = store.activeTab2
  const names: Record<string, string> = {
    Bible: 'bible',
    AHGB: 'ahgb',
    'AHGB-Int': 'ahgb-int',
    'AHGB-Par': 'ahgb-par',
    'AHGB-Dis': 'ahgb-dis',
    'AHGB-Lin': 'ahgb-lin',
    Commentary: 'commentary',
    Morphology: 'morphology',
    Xrefs: 'xrefs',
    Treasury: 'treasury',
    Verses: 'verses',
    Audio: 'audio',
    Podcast: 'podcast',
    Notes: 'notes',
    Notepad: 'notepad',
    Maps: 'maps',
    Journey: 'journey',
    Chronology: 'chronology',
    Timelines: 'timelines',
    ReadingPlan: 'reading',
    Indexes: 'indexes',
    Summary: 'summary',
    Analysis: 'analysis',
    Promises: 'promises',
    Parallels: 'parallels',
    Characters: 'characters',
    Relationships: 'relationships',
    Locations: 'locations',
    Names: 'names',
    Dictionaries: 'dictionaries',
    Encyclopedias: 'encyclopedias',
    Lexicons: 'lexicons',
    Topics: 'topics',
    CompareChapter: 'comparechapter',
    MultiTool: 'multitool',
    Parousia: 'parousia',
    Agents: 'agents',
    BookIndex: 'bookindexes',
    ChapterIndex: 'chapterindexes',
  }
  const params = new URLSearchParams()
  params.set('bbt', bible.bible || store.currentBible)
  params.set('bb', String(bible.b))
  params.set('bc', String(bible.c))
  params.set('bv', String(bible.v))
  if (tool) {
    params.set('tool', names[tool.title] || tool.title.toLowerCase())
    if (tool.bible) params.set('tbt', tool.bible)
    params.set('tb', String(tool.b))
    params.set('tc', String(tool.c))
    params.set('tv', String(tool.v))
    if (tool.query) params.set('tq', tool.query)
  }
  const layout = Number(store.settings.layout)
  if (layout >= 1 && layout <= 3) params.set('l', String(layout))
  return `biblemate://?${params.toString()}`
}

function webPassageURL() {
  const local = passageLink()
  const query = local.includes('?') ? local.slice(local.indexOf('?') + 1) : ''
  return query ? `https://web.biblemate.ai/?${query}` : 'https://web.biblemate.ai/'
}

async function openShare() {
  shareLocal.value = passageLink()
  shareWeb.value = webPassageURL()
  shareQR.value = (await callGo<string>('EncodeQR', shareWeb.value)) || ''
  shareOpen.value = true
}

async function copyShare(text: string) {
  if (!text) return
  try {
    await navigator.clipboard.writeText(text)
    $q.notify({ message: store.t('Link copied'), type: 'positive', timeout: 1500 })
  } catch {
    $q.notify({ message: text, timeout: 5000 })
  }
}

function toggleNotes() {
  store.settings.notes = store.settings.notes === false
  store.saveSettings()
}

function toggleSyncScroll() {
  store.syncScrollEnabled = !store.syncScrollEnabled
  store.settings.sync = store.syncScrollEnabled
  store.saveSettings()
  setupSyncScrollForActiveTabs()
}

watch(() => [store.activeArea1Tab, store.activeArea2Tab, store.activeTab1?.bible, store.activeTab1?.b, store.activeTab1?.c, store.activeTab1?.v, store.activeTab2?.title], () => {
  store.updateTitle()
  setupSyncScrollForActiveTabs()
})
watch(() => [store.activeArea1Tab, store.activeArea2Tab], () => {
  if (!store.ready) return
  void store.saveSettings()
})

type FabId = 'swap' | 'bible'
const swapFabPos = ref<[number, number]>([18, 18])
const bibleFabPos = ref<[number, number]>([72, 18])
const fabDrag = { id: '' as FabId | '', moved: 0, pointer: -1 }
let suppressFabClick: FabId | '' = ''

function clampFab(x: number, y: number): [number, number] {
  const maxX = Math.max(18, window.innerWidth - 56)
  const maxY = Math.max(18, window.innerHeight - 120)
  return [Math.min(maxX, Math.max(8, x)), Math.min(maxY, Math.max(8, y))]
}

function readFabPos(key: string, fallback: [number, number]): [number, number] {
  const raw = store.settings[key]
  const x = Number(raw?.x)
  const y = Number(raw?.y)
  if (!Number.isFinite(x) || !Number.isFinite(y)) return fallback
  return clampFab(x, y)
}

function applySavedFabPositions() {
  swapFabPos.value = readFabPos('layout_swap_button_pos', [18, 18])
  bibleFabPos.value = readFabPos('bible_select_button_pos', [72, 18])
}

function fabPosRef(id: FabId) {
  if (id === 'swap') return swapFabPos
  return bibleFabPos
}

function fabPosKey(id: FabId) {
  if (id === 'swap') return 'layout_swap_button_pos'
  return 'bible_select_button_pos'
}

function onFabMove(ev: PointerEvent) {
  if (ev.pointerId !== fabDrag.pointer || !fabDrag.id) return
  fabDrag.moved += Math.abs(ev.movementX) + Math.abs(ev.movementY)
  const pos = fabPosRef(fabDrag.id)
  pos.value = clampFab(pos.value[0] - ev.movementX, pos.value[1] - ev.movementY)
}

function onFabUp(ev: PointerEvent) {
  if (ev.pointerId !== fabDrag.pointer) return
  window.removeEventListener('pointermove', onFabMove)
  window.removeEventListener('pointerup', onFabUp)
  const id = fabDrag.id
  suppressFabClick = fabDrag.moved > 6 ? id : ''
  if (id && fabDrag.moved > 6) {
    const pos = fabPosRef(id).value
    store.settings[fabPosKey(id)] = { x: pos[0], y: pos[1] }
    store.saveSettings()
  }
  fabDrag.id = ''
  fabDrag.pointer = -1
}

function startFabDrag(ev: PointerEvent, id: FabId) {
  if (ev.button !== 0) return
  fabDrag.id = id
  fabDrag.moved = 0
  fabDrag.pointer = ev.pointerId
  window.addEventListener('pointermove', onFabMove)
  window.addEventListener('pointerup', onFabUp)
}

function onBibleFab() {
  if (suppressFabClick === 'bible') {
    suppressFabClick = ''
    return
  }
  openBiblePicker()
}

function onSwapFab() {
  if (suppressFabClick === 'swap') {
    suppressFabClick = ''
    return
  }
  store.swapLayout()
}

function openBiblePicker(area?: 1 | 2) {
  if (area === 1 || area === 2) store.setBibleTargetArea(area)
  store.bibleSelectDialogOpen = true
}

const bibleTabOptions = computed(() => groupedBibleOptions(store.resources.bibles || [], store.resources.bible_names || {}))

function addArea1Tab(bible: string) {
  if (!bible) return
  const bcv = store.currentBCV
  store.openInArea1(bible, bcv.b, bcv.c, bcv.v, true)
}

function addArea2Bible(bible: string) {
  if (!bible) return
  const bcv = store.currentBCV
  const readers = ['AHGB', 'AHGB-Int', 'AHGB-Par', 'AHGB-Dis', 'AHGB-Lin']
  const title = readers.includes(bible) ? bible : 'Bible'
  store.openInArea2(title, {
    bible,
    b: bcv.b,
    c: bcv.c,
    v: bcv.v,
    label: `${bible} ${store.bookName(bcv.b)} ${bcv.c}`,
  }, true, false)
}

function chooseTool(id: string, title: string) {
  if (title === 'VerseComparison') {
    const bcv = store.currentBCV
    const versions = verseComparisonBibles({
      bibles: store.resources.bibles || [],
      mode: store.settings.verse_comparison_mode,
      custom: store.settings.verse_comparison_bibles || [],
      active: store.currentBible,
      primary: store.settings.primary_bible,
    })
    const ref = `${store.bookName(bcv.b, true)} ${bcv.c}:${bcv.v}`
    store.fillToolPick(id, 'Verses', {
      query: versions.length ? `${versions.join(',')}:::${ref}` : ref,
      label: store.t('Verse Comparison'),
    })
    return
  }
  if (isNoteToolId(title)) {
    const bcv = store.currentBCV
    store.fillToolPick(id, 'Notes', noteTabPayload(title, bcv, store.bookName(bcv.b), store.t(toolLabel[title])))
    return
  }
  const query = isSearchTool(title) ? selectionForSearch() : ''
  store.fillToolPick(id, title, {
    label: store.t(toolLabel[title] || title),
    ...(query ? { query } : {}),
  })
}

function addArea2Tab(title: string) {
  if (title === 'VerseComparison') {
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
    }, true)
    return
  }
  if (isNoteToolId(title)) {
    const bcv = store.currentBCV
    store.openInArea2('Notes', noteTabPayload(title, bcv, store.bookName(bcv.b), store.t(toolLabel[title])), true)
    return
  }
  const query = isSearchTool(title) ? selectionForSearch() : ''
  store.openInArea2(title, {
    label: store.t(toolLabel[title] || title),
    ...(query ? { query } : {}),
  }, true)
}

let offDeepLink: (() => void) | null = null
let offLibrary: (() => void) | null = null
let booted = false

const library = reactive({
  visible: false,
  running: false,
  progress: {} as { phase?: string; action?: string; index?: number; total?: number; name?: string; bytes?: number; size?: number; message?: string },
  report: null as { changed?: number; errors?: string[]; offline?: boolean; missing?: boolean } | null,
})

function onLibraryProgress(progress: typeof library.progress) {
  library.progress = progress || {}
  if (progress?.action === 'download' || progress?.action === 'upgrade') library.visible = true
}

async function finishBoot() {
  if (booted) {
    await store.rescanResources()
    return
  }
  await store.init()
  booted = true
  if (isPhone.value && (!store.settings.layout || store.settings.layout === 2)) {
    store.setLayout(1)
  }
  store.applyDeepLink(await callGo('TakePendingDeepLink'))
  await reviewAppUpdate(false)
}

async function runLibrary(show: boolean) {
  if (library.running) return
  library.running = true
  library.report = null
  library.progress = { phase: 'databases', action: 'check' }
  if (show) library.visible = true
  const timer = window.setTimeout(() => {
    if (library.running) library.visible = true
  }, 450)
  try {
    const audio = store.libraryAudio
    store.libraryAudio = ''
    library.report = audio
      ? await callGo('InstallBibleAudio', audio)
      : await callGo('PrepareLibrary')
    if (audio || (library.report?.changed || 0) > 0) {
      clearTooltipCache()
      store.resources = await callGo('GetResources')
    }
  } catch (err) {
    library.report = { missing: !booted, errors: [String(err)] }
  } finally {
    window.clearTimeout(timer)
    library.running = false
  }
  const report = library.report
  const failed = !!report?.errors?.length && !report?.offline
  if (report?.missing || failed || (report?.changed || 0) > 0) {
    library.visible = true
    return
  }
  library.visible = false
  await finishBoot()
}

async function dismissLibrary() {
  library.visible = false
  if (!library.report?.missing) await finishBoot()
}

const quickSearch = ref<{ focus: () => void } | null>(null)

function onNavKey(e: KeyboardEvent) {
  if (e.key === '?' && !e.metaKey && !e.ctrlKey && !e.altKey && !e.repeat) {
    if (!document.querySelector('.q-dialog') && !isEditableTarget(e.target)) {
      e.preventDefault()
      store.shortcutsDialogOpen = true
    }
    return
  }
  if ((e.metaKey || e.ctrlKey) && !e.altKey && !e.shiftKey && !e.repeat) {
    if (document.querySelector('.q-dialog')) return
    const key = e.key.toLowerCase()
    const keyFor = (action: ShortcutAction) => shortcutKeyFor(store.settings, action)
    if (key === keyFor('quickSearch')) {
      e.preventDefault()
      quickSearch.value?.focus()
      return
    }
    if (key === keyFor('layoutBible')) {
      e.preventDefault()
      store.setLayout(1)
      return
    }
    if (key === keyFor('layoutTool')) {
      e.preventDefault()
      store.setLayout(3)
      return
    }
    if (key === keyFor('layoutBoth')) {
      e.preventDefault()
      store.setLayout(2)
      return
    }
    if (key === keyFor('fullscreen')) {
      e.preventDefault()
      store.setWindowFullscreen(!store.windowFullscreen)
      return
    }
    if (key === keyFor('drawer')) {
      e.preventDefault()
      store.leftDrawerOpen = !store.leftDrawerOpen
      return
    }
    if (key === keyFor('bibleMenu')) {
      e.preventDefault()
      openBiblePicker()
      return
    }
    if (key === keyFor('wordLookup')) {
      e.preventDefault()
      triggerEnglishLookup()
      return
    }
    if (key === keyFor('multiTool')) {
      e.preventDefault()
      store.openInArea2('MultiTool', {}, false)
      return
    }
    if (key === keyFor('agents')) {
      e.preventDefault()
      store.focusAgents()
      return
    }
    if (key === keyFor('print')) {
      e.preventDefault()
      if (layout.value === 1) shareArea('bible')
      else if (layout.value === 3) shareArea('tool')
      else shareOptionsOpen.value = true
      return
    }
    if (key === keyFor('shortcuts')) {
      e.preventDefault()
      store.shortcutsDialogOpen = true
      return
    }
  }
  if (!e.altKey || e.metaKey || e.ctrlKey || e.shiftKey) return
  if (e.key === 'ArrowLeft' && store.navBack.length) {
    e.preventDefault()
    store.goBack()
  } else if (e.key === 'ArrowRight' && store.navForward.length) {
    e.preventDefault()
    store.goForward()
  }
}

async function installAppUpdate() {
  $q.notify({ message: store.t('Downloading the update…'), timeout: 2000 })
  const err = await callGo<string>('ApplyAppUpdate')
  if (err) $q.notify({ message: store.t('The update could not be installed.'), caption: err, type: 'negative', timeout: 6000 })
}

function askToApplyUpdate() {
  $q.dialog({
    title: 'BibleMate AI',
    message: store.t('A newer BibleMate AI is published. Restart to install it?'),
    cancel: { label: store.t('Later'), flat: true },
    ok: { label: store.t('Restart and update'), color: 'primary' },
    persistent: true,
  }).onOk(() => { void installAppUpdate() })
}

async function reviewAppUpdate(manual: boolean) {
  if (!manual && store.settings.check_app_on_launch === false) return
  const status = await callGo<{ state?: string }>('CheckAppUpdate')
  const state = status?.state || 'offline'
  if (state === 'available') {
    askToApplyUpdate()
    return
  }
  if (!manual) return
  const text: Record<string, string> = {
    current: store.t('This is the published build.'),
    recorded: store.t('The published build is remembered. A newer file will be offered later.'),
    skipped: store.t('This copy is not the installed app, so it is left in place.'),
    offline: store.t('GitHub could not be reached.'),
  }
  $q.notify({ message: text[state] || text.offline, type: state === 'offline' ? 'warning' : 'info' })
}

watch(() => store.appUpdateNonce, (n) => {
  if (n) void reviewAppUpdate(true)
})

function dismissOrphanQuasarTooltips() {
  document.querySelectorAll<HTMLElement>('.q-tooltip[id]').forEach((tip) => {
    const anchor = document.querySelector(`[aria-describedby~="${CSS.escape(tip.id)}"]`)
    if (!anchor || anchor.getClientRects().length === 0) {
      anchor?.dispatchEvent(new PointerEvent('pointerleave', { bubbles: false }))
    }
  })
}

function onDocClickDismissTooltips(evt: MouseEvent) {
  const target = evt.target as Element | null
  if (target) {
    target.closest('button, .q-btn, .q-item, [role="button"]')?.dispatchEvent(new PointerEvent('pointerleave', { bubbles: false }))
    document.querySelectorAll<HTMLElement>('.q-tooltip[id]').forEach((tip) => {
      const anchor = document.querySelector(`[aria-describedby~="${CSS.escape(tip.id)}"]`)
      if (anchor && (anchor === target || anchor.contains(target))) {
        anchor.dispatchEvent(new PointerEvent('pointerleave', { bubbles: false }))
      }
    })
  }
  window.setTimeout(dismissOrphanQuasarTooltips, 60)
}

watch(() => [store.activeArea1Tab, store.activeArea2Tab, layout.value], () => {
  window.setTimeout(dismissOrphanQuasarTooltips, 60)
})

let offModuleProgress: (() => void) | null = null
let modNotifyHandle: ((props?: Record<string, any>) => void) | null = null

function onModuleProgress(p: any) {
  if (!p) return
  const name = p.name || 'Module'
  if (p.action === 'download') {
    const pct = p.size > 0 && p.bytes > 0 ? ` (${Math.min(100, Math.round((p.bytes * 100) / p.size))}%)` : ''
    const msg = `Downloading ${name}…${pct}`
    if (!modNotifyHandle) {
      modNotifyHandle = $q.notify({ group: false, timeout: 0, spinner: true, type: 'info', message: msg }) as any
    } else {
      modNotifyHandle({ message: msg, spinner: true })
    }
  } else if (p.action === 'done') {
    if (modNotifyHandle) {
      modNotifyHandle({ type: 'positive', icon: 'check_circle', spinner: false, message: `${name} ready`, timeout: 2000 })
      modNotifyHandle = null
    }
  } else if (p.action === 'error') {
    if (modNotifyHandle) {
      modNotifyHandle({ type: 'warning', icon: 'warning', spinner: false, message: `Could not download ${name}`, caption: p.message || '', timeout: 4500 })
      modNotifyHandle = null
    }
  }
}

onMounted(async () => {
  window.addEventListener('resize', () => {
    isPortrait.value = window.innerWidth < window.innerHeight
  })
  window.addEventListener('keydown', onNavKey, true)
  window.addEventListener('bm-open-share', openShare)
  document.addEventListener('click', onDocClickDismissTooltips, true)
  setupGlobalBibleEvents((b, c, v, bible, root) => {
    verseCtxMenu.value?.show(b, c, v, bible, root)
  })
  initTooltipListeners()
  initOriginalHighlightListeners()
  offDeepLink = onGoEvent('deeplink', (link) => store.applyDeepLink(link))
  offLibrary = onGoEvent('library-progress', onLibraryProgress)
  offModuleProgress = onGoEvent('module-progress', onModuleProgress)
  const [settings, translations] = await Promise.all([
    callGo('GetSettings'),
    callGo('GetTranslations'),
  ])
  store.settings = settings
  applySavedFabPositions()
  store.translations = translations
  store.applyTheme()
  if (store.settings.check_library_on_launch === false) await finishBoot()
  else await runLibrary(false)

  if (Capacitor.isNativePlatform()) {
    void CapApp.addListener('appUrlOpen', ({ url }) => {
      if (url) void callGo('AcceptDeepLink', url)
    })
    void CapApp.addListener('backButton', ({ canGoBack }) => {
      if (englishLookupState.value.visible) {
        hideEnglishLookup()
      } else if (tooltipState.value.visible) {
        hideTooltip()
      } else if (store.settingsDialogOpen) {
        store.settingsDialogOpen = false
      } else if (store.libraryDialogOpen) {
        store.libraryDialogOpen = false
      } else if (store.bibleSelectDialogOpen) {
        store.bibleSelectDialogOpen = false
      } else if (store.leftDrawerOpen) {
        store.leftDrawerOpen = false
      } else if (store.navBack.length) {
        store.goBack()
      } else if (canGoBack) {
        window.history.back()
      } else {
        void CapApp.exitApp()
      }
    })
  }
})

watch(() => store.libraryNonce, (n) => {
  if (n) void runLibrary(true)
})

onUnmounted(() => {
  offDeepLink?.()
  offLibrary?.()
  offModuleProgress?.()
  window.removeEventListener('keydown', onNavKey, true)
  window.removeEventListener('bm-open-share', openShare)
  document.removeEventListener('click', onDocClickDismissTooltips, true)
})
</script>

<style>
.bm-chapter {
  line-height: var(--bm-line-height, 1.6);
  max-width: var(--bm-max-reading-width, none);
  margin-left: auto;
  margin-right: auto;
}
.q-toolbar .bm-brand {
  flex: 0 0 auto;
  width: auto;
  min-width: max-content;
  padding-left: 8px;
  padding-right: 4px;
}
.bm-media-park {
  position: absolute;
  left: -10000px;
  top: 0;
  width: 1px;
  height: 1px;
  overflow: hidden;
  pointer-events: none;
}
:root.bm-ios .bm-mobile-header {
  padding-top: env(safe-area-inset-top);
}
:root.bm-ios .bm-mobile-footer {
  padding-bottom: env(safe-area-inset-bottom);
}
.bm-mobile-footer .q-tab {
  min-height: 46px;
  padding: 2px 4px;
}
.bm-mobile-footer .q-tab__label {
  font-size: 11px;
  line-height: 1.15;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
@media (max-width: 767px) {
  .bm-tabs-bar .q-tab {
    min-height: 32px;
    padding: 0 8px;
  }
}
</style>
