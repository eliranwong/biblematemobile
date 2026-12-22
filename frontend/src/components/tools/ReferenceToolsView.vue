<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-input v-if="tab.title === 'Chronology'" v-model="filter" dense outlined class="col" style="min-width: 110px; max-width: 280px" :placeholder="store.t('Filter year, event, or reference')" enterkeyhint="search" @update:model-value="load(true)" @keydown.enter.prevent="load(true)" />
      <q-btn v-if="tab.title === 'Chronology'" flat dense round icon="content_copy" :title="store.t('Copy')" @click="copyChronology">
        <q-tooltip>{{ store.t('Copy') }}</q-tooltip>
      </q-btn>
      <q-btn v-if="tab.title === 'Chronology'" flat dense round icon="table_chart" title="XLSX" @click="exportChronology('xlsx')">
        <q-tooltip>XLSX</q-tooltip>
      </q-btn>
      <q-btn v-if="tab.title === 'Chronology'" flat dense round icon="download" title="TXT" @click="exportChronology('txt')">
        <q-tooltip>TXT</q-tooltip>
      </q-btn>
      <template v-if="tab.title === 'Timelines' && currentPeriod">
        <q-btn flat dense round icon="chevron_left" :disable="timelineIndex <= 0" @click="timelineIndex--">
          <q-tooltip>{{ store.t('Previous') }}</q-tooltip>
        </q-btn>
        <q-select
          :model-value="currentPeriod.id"
          :options="timelinePeriods.map((p) => ({ label: p.title, value: p.id }))"
          emit-value
          map-options
          dense
          outlined
          style="min-width: 110px; flex: 1 1 120px"
          @update:model-value="selectTimeline"
        />
        <q-btn flat dense round icon="chevron_right" :disable="timelineIndex >= timelinePeriods.length - 1" @click="timelineIndex++">
          <q-tooltip>{{ store.t('Next') }}</q-tooltip>
        </q-btn>
        <q-toggle v-model="fitTimeline" dense :label="store.t('Fit width')" />
        <q-btn flat dense round icon="image" :title="store.t('Export image')" @click="exportTimeline">
          <q-tooltip>{{ store.t('Export image') }}</q-tooltip>
        </q-btn>
      </template>
      <template v-if="tab.title === 'Books'">
        <q-select
          v-model="selectedBook"
          :options="filteredBookTitles"
          dense
          outlined
          use-input
          input-debounce="0"
          class="bm-one-line"
          style="min-width: 96px; max-width: 180px; flex: 1 1 100px"
          @filter="filterBookTitles"
          @popup-show="refreshBooks"
          @update:model-value="loadBookChapters()"
        />
        <q-btn flat dense round icon="chevron_left" :disable="bookChapterIndex <= 0" @click="stepBook(-1)">
          <q-tooltip>{{ store.t('Previous') }}</q-tooltip>
        </q-btn>
        <q-select
          v-if="bookChapters.length"
          v-model="selectedChapter"
          :options="filteredBookChapters"
          emit-value
          map-options
          use-input
          input-debounce="0"
          dense
          outlined
          options-dense
          class="bm-one-line"
          style="min-width: 96px; max-width: 220px; flex: 1 1 100px"
          @filter="filterBookChapters"
          @popup-show="refreshBookChapters"
          @update:model-value="loadBookContent"
        />
        <q-btn flat dense round icon="chevron_right" :disable="bookChapterIndex < 0 || bookChapterIndex >= bookChapters.length - 1" @click="stepBook(1)">
          <q-tooltip>{{ store.t('Next') }}</q-tooltip>
        </q-btn>
        <q-input v-model="bookQuery" dense outlined style="min-width: 100px; flex: 1 1 110px" :placeholder="store.t('Search this book')" enterkeyhint="search" @keydown.enter.prevent="searchBook" />
        <q-btn dense color="primary" icon="search" @click="searchBook">
          <q-tooltip>{{ store.t('Search') }}</q-tooltip>
        </q-btn>
        <q-btn flat dense round icon="content_copy" @click="copyBook">
          <q-tooltip>{{ store.t('Copy') }}</q-tooltip>
        </q-btn>
      </template>
      <q-select
        v-if="tab.title === 'Audio'"
        v-model="selectedAudio"
        :options="filteredAudio"
        emit-value
        map-options
        use-input
        input-debounce="0"
        dense
        outlined
        options-dense
        :display-value="selectedAudio"
        class="bm-tight-field"
        style="width: auto; min-width: 72px"
        @filter="filterAudio"
      />
      <template v-if="tab.title === 'Audio' || tab.title === 'Podcast'">
        <q-btn flat dense round icon="chevron_left" @click="stepPassage(-1)">
          <q-tooltip>{{ store.t('Previous') }}</q-tooltip>
        </q-btn>
        <q-select
          :model-value="tab.b"
          :options="filteredMediaBooks"
          emit-value
          map-options
          use-input
          input-debounce="0"
          dense
          outlined
          options-dense
          :display-value="store.bookName(tab.b) || store.bookName(tab.b, true)"
          class="bm-tight-field"
          style="width: auto; min-width: 78px"
          @filter="filterMediaBooks"
          @update:model-value="goMediaBook"
        >
          <template #option="scope">
            <q-item v-bind="scope.itemProps">
              <q-item-section>{{ bookListLabel(scope.opt.label, store.bookName(scope.opt.value, true)) }}</q-item-section>
            </q-item>
          </template>
        </q-select>
        <q-select
          v-if="tab.title === 'Podcast' && podcastChapters.length"
          :model-value="podcastChapter"
          :options="filteredPodcastChapters"
          emit-value
          map-options
          use-input
          input-debounce="0"
          dense
          outlined
          options-dense
          :display-value="String(podcastChapter)"
          class="bm-tight-field"
          style="width: auto; min-width: 60px"
          @filter="filterPodcastChapters"
          @update:model-value="goPodcastChapter"
        />
        <q-select
          v-if="tab.title === 'Audio'"
          :model-value="tab.c"
          :options="filteredAudioChapters"
          option-value="value"
          option-label="label"
          emit-value
          map-options
          use-input
          input-debounce="0"
          dense
          outlined
          options-dense
          :display-value="String(tab.c)"
          class="bm-tight-field"
          style="width: auto; min-width: 54px"
          @filter="filterAudioChapters"
          @update:model-value="goAudioChapter"
        />
        <q-select
          v-if="tab.title === 'Audio'"
          :model-value="tab.v"
          :options="filteredAudioVerses"
          option-value="value"
          option-label="label"
          emit-value
          map-options
          use-input
          input-debounce="0"
          dense
          outlined
          options-dense
          :display-value="String(tab.v)"
          class="bm-tight-field"
          style="width: auto; min-width: 54px"
          @filter="filterAudioVerses"
          @update:model-value="goAudioVerse"
        />
        <q-btn flat dense round icon="chevron_right" @click="stepPassage(1)">
          <q-tooltip>{{ store.t('Next') }}</q-tooltip>
        </q-btn>
      </template>
      <template v-else-if="tab.title === 'Indexes' || tab.title === 'Summary'">
        <q-btn flat dense round icon="chevron_left" @click="stepStudy(-1)">
          <q-tooltip>{{ store.t('Previous') }}</q-tooltip>
        </q-btn>
        <q-input v-model="passage" dense outlined style="min-width: 110px; flex: 1 1 120px" :placeholder="store.bookName(43, true) + ' 3:16'" enterkeyhint="go" @keydown.enter.prevent="jumpStudy" />
        <q-btn dense color="primary" icon="search" @click="jumpStudy">
          <q-tooltip>{{ store.t('Search') }}</q-tooltip>
        </q-btn>
        <q-btn flat dense round icon="chevron_right" @click="stepStudy(1)">
          <q-tooltip>{{ store.t('Next') }}</q-tooltip>
        </q-btn>
        <q-btn v-if="tab.title === 'Summary'" flat dense round icon="content_copy" :title="store.t('Copy')" @click="copySummary">
          <q-tooltip>{{ store.t('Copy') }}</q-tooltip>
        </q-btn>
        <q-btn v-if="tab.title === 'Summary'" flat dense round icon="description" title="DOCX" @click="exportSummary('docx')">
          <q-tooltip>DOCX</q-tooltip>
        </q-btn>
        <q-btn v-if="tab.title === 'Summary'" flat dense round icon="download" title="TXT" @click="exportSummary('txt')">
          <q-tooltip>TXT</q-tooltip>
        </q-btn>
      </template>
      <template v-else-if="tab.title === 'Analysis'">
        <q-select
          :model-value="tab.b"
          :options="filteredBibleBooks"
          emit-value
          map-options
          use-input
          input-debounce="0"
          dense
          outlined
          style="min-width: 110px; flex: 1 1 120px"
          @filter="filterBibleBooks"
          @update:model-value="chooseAnalysisBook"
        >
          <template #option="scope">
            <q-item v-bind="scope.itemProps">
              <q-item-section>{{ bookListLabel(scope.opt.label, store.bookName(scope.opt.value, true)) }}</q-item-section>
            </q-item>
          </template>
        </q-select>
        <q-btn flat dense round icon="content_copy" :title="store.t('Copy')" @click="copyAnalysis">
          <q-tooltip>{{ store.t('Copy') }}</q-tooltip>
        </q-btn>
        <q-btn flat dense round icon="description" title="DOCX" @click="exportAnalysis('docx')">
          <q-tooltip>DOCX</q-tooltip>
        </q-btn>
        <q-btn flat dense round icon="download" title="TXT" @click="exportAnalysis('txt')">
          <q-tooltip>TXT</q-tooltip>
        </q-btn>
      </template>
    </div>

    <!-- Audio / Podcast Player Bar -->
    <div v-if="tab.title === 'Audio' || tab.title === 'Podcast'" class="column q-px-md q-pt-sm q-pb-xs" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <div class="row items-center q-gutter-sm">
        <div class="bm-audio-host col">
          <audio ref="audioPlayerEl" controls class="bm-audio" :src="currentTrackURL" @loadedmetadata="applyRate()" @ended="onTrackEnded" @play="isPlaying = true" @pause="isPlaying = false" />
        </div>
        <span v-if="clipLabel" class="text-caption text-secondary">{{ clipLabel }}</span>
        <q-btn
          flat
          dense
          no-caps
          size="sm"
          :color="abLoop.a != null ? 'secondary' : undefined"
          :label="abLoopLabel()"
          @click="toggleABLoop(audioPlayerEl)"
        >
          <q-tooltip>{{ store.t('A–B Segment Loop (tap start, tap end, tap to clear)') }}</q-tooltip>
        </q-btn>
        <q-btn flat dense round size="sm" icon="bedtime" :color="sleepTimer.mode !== 'off' ? 'secondary' : undefined">
          <q-badge v-if="sleepTimerLabel()" color="secondary" floating transparent style="font-size: 9px">{{ sleepTimerLabel() }}</q-badge>
          <q-tooltip>{{ store.t('Sleep Timer') }}</q-tooltip>
          <q-menu>
            <q-list dense style="min-width: 150px">
              <q-item clickable v-close-popup @click="setSleepTimer('off')"><q-item-section>{{ store.t('Off') }}</q-item-section></q-item>
              <q-item clickable v-close-popup @click="setSleepTimer(15)"><q-item-section>15 {{ store.t('min') }}</q-item-section></q-item>
              <q-item clickable v-close-popup @click="setSleepTimer(30)"><q-item-section>30 {{ store.t('min') }}</q-item-section></q-item>
              <q-item clickable v-close-popup @click="setSleepTimer(60)"><q-item-section>60 {{ store.t('min') }}</q-item-section></q-item>
              <q-item clickable v-close-popup @click="setSleepTimer('end')"><q-item-section>{{ store.t('End of track') }}</q-item-section></q-item>
            </q-list>
          </q-menu>
        </q-btn>
        <q-toggle v-model="loopMedia" dense :label="store.t('Loop')" @update:model-value="saveLoop" />
      </div>
    </div>

    <q-scroll-area ref="readerScroll" class="col q-pa-md">
      <!-- Chronology -->
      <div v-if="tab.title === 'Chronology'" class="bm-chronology">
        <q-timeline v-if="chronology.length" color="primary" side="right">
          <q-timeline-entry
            v-for="(ev, idx) in chronology"
            :key="idx"
            :title="chronText(ev, 'event')"
            :subtitle="chronText(ev, 'year')"
            icon="menu_book"
          >
            <button v-if="chronText(ev, 'reference') && ev.linked" type="button" class="bm-chron-ref" @click="openRef(chronText(ev, 'reference'))">
              {{ chronText(ev, 'reference') }}
            </button>
            <div v-else-if="chronText(ev, 'reference')">{{ chronText(ev, 'reference') }}</div>
          </q-timeline-entry>
        </q-timeline>
        <div v-else class="text-grey">{{ store.t('No events match that filter.') }}</div>
      </div>

      <!-- Timelines: one period at a time, matching the web viewer -->
      <div v-else-if="tab.title === 'Timelines' && currentPeriod" :class="fitTimeline ? 'column items-center full-width' : 'bm-timeline-actual'">
        <img
          :src="`${store.mediaBaseURL}/timelines/${currentPeriod.file}`"
          :alt="currentPeriod.title"
          :style="fitTimeline ? 'width: 100%; height: auto; display: block;' : 'width: auto; max-width: none; display: block;'"
        />
        <div class="text-caption text-grey q-mt-sm">{{ currentPeriod.title }}</div>
      </div>

      <!-- Books -->
      <div v-else-if="tab.title === 'Books'">
        <div v-if="bookHits.length" class="text-caption text-grey q-mb-xs">{{ bookHits.length }} {{ store.t('results') }}</div>
        <q-list v-if="bookHits.length" dense bordered separator class="q-mb-sm">
          <q-item v-for="hit in bookHits" :key="hit.id" clickable @click="openBookHit(hit)">
            <q-item-section>
              <q-item-label>{{ hit.title || `${store.t('Chapter')} ${hit.id}` }}</q-item-label>
              <q-item-label caption>{{ hit.snippet }}</q-item-label>
            </q-item-section>
          </q-item>
        </q-list>
        <div ref="bookHost" class="bm-study-html bm-book" v-html="htmlContent" />
      </div>

      <div v-else-if="tab.title === 'Study'" ref="studyHost" class="bm-study-html bm-study" v-html="htmlContent" />

      <!-- Indexes -->
      <div v-else-if="tab.title === 'Indexes'" class="bm-index-list">
        <q-expansion-item
          v-for="section in verseIndexSections"
          :key="section.key"
          :icon="section.icon"
          :label="verseIndexHeading(section.key)"
          :model-value="!!verseOpen[section.key]"
          header-class="bg-primary text-white text-weight-bold"
          expand-icon-class="text-white"
          class="bm-index-section"
          @update:model-value="openVerseSection(section.key, $event)"
        >
          <div v-if="verseOpen[section.key]" class="q-pa-sm">
            <div v-if="!verseLoaded[section.key]" class="text-grey">{{ store.t('Loading...') }}</div>
            <template v-else-if="verseChipGroups(section.key).length">
              <div v-for="sub in verseChipGroups(section.key)" :key="sub.title || section.key" class="q-mb-xs">
                <div v-if="sub.title" class="text-caption text-weight-bold text-secondary">{{ sub.title }}</div>
                <q-chip
                  v-for="chip in sub.chips"
                  :key="chip.id"
                  clickable
                  dense
                  outline
                  color="primary"
                  :icon="section.icon"
                  @click="openVerseChip(section.key, chip)"
                >{{ chip.label || chip.id }}</q-chip>
              </div>
            </template>
            <div v-else class="text-grey">{{ store.t('No entries found for this category.') }}</div>
          </div>
        </q-expansion-item>
        <q-expansion-item
          v-if="verseCollections.promises.length"
          icon="verified"
          :label="`${store.t('Promises')} (${verseCollections.promises.length})`"
          :model-value="!!verseOpen.promises"
          header-class="bg-primary text-white text-weight-bold"
          expand-icon-class="text-white"
          class="bm-index-section"
          @update:model-value="verseOpen.promises = $event"
        >
          <div v-if="verseOpen.promises" class="q-pa-sm">
            <q-chip v-for="item in verseCollections.promises" :key="'p' + item.key" clickable dense outline color="primary" @click="openCollection('Promises', item)">{{ item.topic }}</q-chip>
          </div>
        </q-expansion-item>
        <q-expansion-item
          v-if="verseCollections.parallels.length"
          icon="compare_arrows"
          :label="`${store.t('Parallels')} (${verseCollections.parallels.length})`"
          :model-value="!!verseOpen.parallels"
          header-class="bg-primary text-white text-weight-bold"
          expand-icon-class="text-white"
          class="bm-index-section"
          @update:model-value="verseOpen.parallels = $event"
        >
          <div v-if="verseOpen.parallels" class="q-pa-sm">
            <q-chip v-for="item in verseCollections.parallels" :key="'a' + item.key" clickable dense outline color="primary" @click="openCollection('Parallels', item)">{{ item.topic }}</q-chip>
          </div>
        </q-expansion-item>
        <div class="row items-center q-gutter-xs q-mt-md">
          <span class="text-caption text-secondary">{{ store.t('Verse Tools') }}</span>
          <q-btn flat dense no-caps icon="headphones" :label="store.t('Bible Audio')" @click="openVerseTool('Audio')" />
          <q-btn flat dense no-caps icon="link" :label="store.t('Cross-references')" @click="openVerseTool('Xrefs')" />
          <q-btn flat dense no-caps icon="library_books" :label="store.t('Treasury')" @click="openVerseTool('Treasury')" />
          <q-btn flat dense no-caps icon="comment" :label="store.t('Commentary')" @click="openVerseTool('Commentary')" />
          <q-btn flat dense no-caps icon="route" :label="store.t('Journey')" @click="openVerseJourney" />
          <q-btn flat dense no-caps icon="translate" :label="store.t('Morphology')" @click="openVerseTool('Morphology')" />
          <q-btn flat dense no-caps icon="compare" :label="store.t('Verse Comparison')" @click="openComparison" />
          <q-btn flat dense no-caps icon="dashboard" :label="store.t('Verse Deep Dive')" @click="openVerseTool('MultiTool', { query: 'Verse Deep Dive', label: store.t('Verse Deep Dive') })" />
          <q-btn flat dense no-caps icon="list_alt" :label="store.t('Chapter Indexes')" @click="openVerseTool('ChapterIndex')" />
          <q-btn flat dense no-caps icon="edit_note" :label="store.t('Verse Note')" @click="openVerseTool('Notes', { label: `${store.bookName(props.tab.b)} ${props.tab.c}:${props.tab.v || 1} ${store.t('Verse Note')}` })" />
        </div>
      </div>

      <!-- Summary -->
      <div v-else-if="tab.title === 'Summary'" class="bm-study-html" v-html="htmlContent" />

      <!-- Analysis -->
      <div v-else-if="tab.title === 'Analysis'">
        <template v-for="(part, idx) in analysisParts" :key="idx">
          <q-expansion-item
            v-if="part.trim()"
            expand-separator
            :icon="analysisSections[idx]?.icon || 'article'"
            :label="store.t(analysisSections[idx]?.label || `Section ${idx + 1}`)"
            :model-value="!!sectionOpen[idx]"
            header-class="text-weight-bold text-secondary"
            @update:model-value="sectionOpen[idx] = $event"
          >
            <div class="bm-study-html q-pa-sm" v-html="part" />
          </q-expansion-item>
        </template>
        <div v-if="!analysisParts.length" class="text-grey">{{ store.t('No book analysis available.') }}</div>
      </div>

      <!-- Audio / Podcast Track List -->
      <div v-else-if="tab.title === 'Audio' || tab.title === 'Podcast'">
        <div v-if="tab.title === 'Podcast' && podcastChapterMissing" class="text-grey text-center q-pa-sm">
          {{ store.t('No podcast episode for this chapter.') }}
        </div>
        <div v-if="audioVerseMissing" class="text-grey text-center q-pa-sm">
          {{ store.t('No audio file for this verse.') }}
        </div>
        <q-list v-if="tracks.length > 0" bordered separator>
          <q-item
            v-for="(trk, idx) in tracks"
            :key="trk.url + idx"
            clickable
            :class="{ 'bm-track-active': currentTrackIndex === idx }"
            :data-track="`${tab.id}-${idx}`"
            @click="toggleTrack(idx)"
          >
            <q-item-section avatar>
              <q-btn flat round dense color="primary" :icon="currentTrackIndex === idx && isPlaying ? 'volume_up' : 'volume_off'">
                <q-tooltip>{{ store.t('Play') }}</q-tooltip>
              </q-btn>
            </q-item-section>
            <q-item-section>
              <div v-if="tab.title === 'Podcast'" class="bm-chapter">
                <vid>{{ passageTitle }}<template v-if="trk.verse"> {{ trk.verse }}</template></vid>
                {{ trk.text || trk.label }}
              </div>
              <div v-else-if="trk.text" class="bm-chapter" v-html="`<vid>${trk.verse}</vid> ${trk.text}`" />
              <div v-else class="bm-chapter"><vid>{{ trk.verse }}</vid> {{ trk.label }}</div>
              <div v-if="trk.clips && trk.clips.length > 1" class="text-caption text-grey">{{ trk.clips.length }} {{ store.t('words') }}</div>
            </q-item-section>
          </q-item>
        </q-list>
        <div v-else class="text-grey text-center q-pa-lg">
          {{ tab.title === 'Podcast' ? store.t('No podcast episodes found for this book.') : store.t('No audio files found for this chapter.') }}
        </div>
      </div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { bindAudioPlayer, claimAudioPlayer, isAudioOwner, unbindAudioPlayer } from '../../composables/audioPlayback'
import { abLoop, abLoopLabel, clearABLoop, setSleepTimer, shouldStopAtTrackEnd, sleepTimer, sleepTimerLabel, toggleABLoop } from '../../composables/audioExtras'
import { attachAudioRateMenu, currentAudioRate, savedAudioRate, seedAudioRate } from '../../composables/audioRate'
import { useQuasar } from 'quasar'
import { marked } from 'marked'
import { callGo } from '../../bridge/wails'
import { useAudioDownload } from '../../composables/useAudioDownload'
import { TabItem, useAppStore } from '../../stores/appStore'
import { activeTranslation, bookListLabel, bookMatches, labeledBibleOptions, renameBible, septuagintAudioModule, verseComparisonBibles } from '../../utils/bibleOptions'

interface AudioTrack {
  verse: number
  label: string
  text?: string
  url: string
  clips?: string[]
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const { promptAudioDownload } = useAudioDownload()
const toolTitles: Record<string, string> = {
  Chronology: 'Bible Chronology',
  Timelines: 'Bible Timelines',
  Books: 'Books',
  Indexes: 'Verse Indexes',
  Summary: 'Chapter Summary',
  Analysis: 'Book Analysis',
  Audio: 'Bible Audio',
  Podcast: 'Bible Podcast',
  Study: 'Introduction',
}
const $q = useQuasar()
const filter = ref('')
const chronology = ref<any[]>([])
const timelines = ref<Record<string, string[]>>({})
const timelineIndex = ref(0)
const fitTimeline = ref(true)
const bookTimeline: Record<number, number> = {
  1: 0, 2: 4, 3: 6, 4: 6, 5: 6, 6: 6, 7: 7, 8: 7, 9: 10, 10: 10,
  11: 10, 12: 11, 13: 10, 14: 10, 15: 14, 16: 15, 17: 14, 18: 6, 19: 10, 20: 10,
  21: 10, 22: 10, 23: 12, 24: 13, 25: 13, 26: 13, 27: 13, 28: 12, 29: 11, 30: 12,
  31: 11, 32: 12, 33: 12, 34: 13, 35: 13, 36: 13, 37: 14, 38: 14, 39: 15, 40: 20,
  41: 21, 42: 22, 43: 23, 44: 19, 45: 19, 46: 19, 47: 19, 48: 19, 49: 19, 50: 19,
  51: 19, 52: 19, 53: 19, 54: 19, 55: 19, 56: 19, 57: 19, 58: 19, 59: 19, 60: 19,
  61: 19, 62: 19, 63: 19, 64: 19, 65: 19, 66: 19,
}
const bookHost = ref<HTMLElement | null>(null)
const readerScroll = ref<{ setScrollPosition?: (axis: 'vertical' | 'horizontal', offset: number, duration?: number) => void } | null>(null)
const studyHost = ref<HTMLElement | null>(null)
const selectedBook = ref('')
const filteredBookTitles = ref<string[]>([])
const bookTitleQuery = ref('')

function applyBookTitles() {
  const books = store.resources.books || []
  const q = bookTitleQuery.value.trim().toLowerCase()
  filteredBookTitles.value = q ? books.filter((name) => name.toLowerCase().includes(q)) : books
}

function filterBookTitles(val: string, update: (fn: () => void) => void) {
  update(() => {
    bookTitleQuery.value = val
    applyBookTitles()
  })
}

async function refreshBooks() {
  const books = (await callGo<string[]>('ListReferenceBooks')) || []
  store.resources.books = books
  applyBookTitles()
  if (!selectedBook.value || books.includes(selectedBook.value)) return
  selectedBook.value = books[0] || ''
  bookChapters.value = []
  bookHits.value = []
  if (!selectedBook.value) {
    htmlContent.value = store.t('No books found.')
    return
  }
  await loadBookChapters()
}
const bookChapters = ref<{ id: number; title: string }[]>([])
const bookChapterOptions = computed(() => bookChapters.value.map((chapter) => ({ label: chapter.title, value: chapter.id })))
const filteredBookChapters = ref<{ label: string; value: number }[]>([])
function filterBookChapters(val: string, update: (fn: () => void) => void) {
  update(() => {
    const q = val.trim().toLowerCase()
    filteredBookChapters.value = q
      ? bookChapterOptions.value.filter((opt) => opt.label.toLowerCase().includes(q))
      : bookChapterOptions.value
  })
}
watch(bookChapterOptions, (opts) => {
  filteredBookChapters.value = opts
}, { immediate: true })
const selectedChapter = ref<number | null>(null)

function sameChapters(left: { id: number; title: string }[], right: { id: number; title: string }[]) {
  return left.length === right.length && left.every((row, i) => row.id === right[i].id && row.title === right[i].title)
}

async function refreshBookChapters() {
  if (!selectedBook.value) return
  const rows = (await callGo<{ id: number; title: string }[]>('GetBookChapters', selectedBook.value)) || []
  if (sameChapters(bookChapters.value, rows)) return
  const previous = selectedChapter.value
  const previousTitle = bookChapters.value.find((chapter) => chapter.id === previous)?.title || ''
  bookChapters.value = rows
  if (!rows.length) {
    selectedChapter.value = null
    htmlContent.value = store.t('Unable to read this book.')
    return
  }
  if (rows.some((chapter) => chapter.id === previous)) return
  const byTitle = previousTitle ? rows.find((chapter) => chapter.title === previousTitle) : undefined
  selectedChapter.value = (byTitle || rows[0]).id
  await loadBookContent()
}
const bookQuery = ref('')
interface BookHit { id: number; title: string; snippet: string }
const bookHits = ref<BookHit[]>([])
const bookChapterIndex = computed(() => bookChapters.value.findIndex((chapter) => chapter.id === selectedChapter.value))
const htmlContent = ref('')
const analysisParts = ref<string[]>([])
const sectionOpen = ref<boolean[]>([])
const bibleBooks = computed(() =>
  Array.from({ length: 66 }, (_, i) => ({ label: store.bookName(i + 1) || store.bookName(i + 1, true) || String(i + 1), value: i + 1 }))
)
const mediaBookIds = ref<number[]>([])
const mediaChapterIds = ref<number[]>([])
const mediaBooks = computed(() => {
  const ids = props.tab.title === 'Audio' && mediaBookIds.value.length
    ? mediaBookIds.value
    : Array.from({ length: 66 }, (_, i) => i + 1)
  return ids.map((id) => ({ label: store.bookName(id) || store.bookName(id, true) || String(id), value: id }))
})
const filteredMediaBooks = ref<{ label: string; value: number }[]>([])
function filterMediaBooks(val: string, update: (fn: () => void) => void) {
  update(() => {
    filteredMediaBooks.value = mediaBooks.value.filter((book) => bookMatches(store.booksData.abbrev, book.value, val))
  })
}
watch(mediaBooks, (books) => {
  filteredMediaBooks.value = books
}, { immediate: true })

async function loadMediaOutline() {
  if (props.tab.title !== 'Audio' || !selectedAudio.value) return
  const books = (await callGo<number[]>('GetBibleBookList', selectedAudio.value)) || []
  mediaBookIds.value = books.filter((id) => id > 0)
  const chapters = (await callGo<number[]>('GetBibleChapterList', selectedAudio.value, props.tab.b)) || []
  mediaChapterIds.value = chapters
}
const filteredBibleBooks = ref<{ label: string; value: number }[]>([])

function filterBibleBooks(val: string, update: (fn: () => void) => void) {
  update(() => {
    filteredBibleBooks.value = bibleBooks.value.filter((book) => bookMatches(store.booksData.abbrev, book.value, val))
  })
}
watch(bibleBooks, (books) => {
  filteredBibleBooks.value = books
}, { immediate: true })

function chooseAnalysisBook(book: number) {
  if (!book || book === props.tab.b) return
  props.tab.b = book
  props.tab.c = 1
  props.tab.v = 1
}

const analysisSections = [
  { label: 'Overview', icon: 'info' },
  { label: 'Structural Outline', icon: 'account_tree' },
  { label: 'Logical Flow', icon: 'low_priority' },
  { label: 'Historical Setting', icon: 'history_edu' },
  { label: 'Themes', icon: 'style' },
  { label: 'Keywords', icon: 'vpn_key' },
  { label: 'Theology', icon: 'auto_stories' },
  { label: 'Canonical Placement', icon: 'format_list_numbered' },
  { label: 'Practical Living', icon: 'volunteer_activism' },
  { label: 'Summary', icon: 'summarize' },
]
const passage = ref('')
const verseIndexSections = [
  { key: 'exlbp', icon: 'person' },
  { key: 'exlbl', icon: 'place' },
  { key: 'exlbt', icon: 'topic' },
  { key: 'dictionaries', icon: 'import_contacts' },
  { key: 'encyclopedia', icon: 'school' },
]
const verseChipsMap = ref<Record<string, { id: string; label: string }[]>>({})
const verseLoaded = ref<Record<string, boolean>>({})
const verseOpen = ref<Record<string, boolean>>({ exlbt: true })
let verseGeneration = 0
const verseJobs = new Map<string, Promise<void>>()
const summarySource = ref('')
interface CollectionHit { tool: number; number: number; topic: string; key: string }
interface VerseChip { id: string; label: string }
const verseCollections = ref<{ promises: CollectionHit[]; parallels: CollectionHit[] }>({ promises: [], parallels: [] })

function verseModuleOf(kind: string, id: string) {
  if (kind === 'encyclopedia') return id.split(':::')[0] || 'Encyclopedia'
  return id.match(/^[A-Za-z]+/)?.[0] || 'Other'
}

function verseChipGroups(key: string): { title: string; chips: VerseChip[] }[] {
  const chips = verseChipsMap.value[key] || []
  if (!chips.length) return []
  if (!['exlbt', 'dictionaries', 'encyclopedia'].includes(key)) {
    return [{ title: '', chips }]
  }
  const buckets = new Map<string, VerseChip[]>()
  for (const chip of chips) {
    const title = verseModuleOf(key, chip.id)
    buckets.set(title, [...(buckets.get(title) || []), chip])
  }
  return [...buckets.entries()]
    .sort((a, b) => a[0].localeCompare(b[0]))
    .map(([title, list]) => ({ title, chips: list }))
}

function openVerseChip(key: string, chip: VerseChip) {
  if (key === 'exlbp') store.openInArea2('Characters', { query: chip.id, label: chip.label }, true)
  else if (key === 'exlbl') store.openInArea2('Locations', { query: chip.id, label: chip.label }, true)
  else if (key === 'exlbt') store.openInArea2('Topics', { query: chip.id, label: chip.label }, true)
  else if (key === 'dictionaries') store.openInArea2('Dictionaries', { query: chip.id, label: chip.label }, true)
  else store.openInArea2('Encyclopedias', { query: chip.id, label: chip.label }, true)
}

function openCollection(title: 'Promises' | 'Parallels', item: CollectionHit) {
  store.openInArea2(title, { query: item.key, b: props.tab.b, c: props.tab.c, v: props.tab.v, label: item.topic }, true)
}

async function bibleForPassage() {
  const asked = renameBible(props.tab.bible || '') || renameBible(store.currentBible)
  const chapters = (await callGo<number[]>('GetBibleChapterList', asked, props.tab.b)) || []
  if (chapters.length) return asked
  const pane = renameBible(store.currentBible)
  if (pane && pane !== asked) {
    const paneChapters = (await callGo<number[]>('GetBibleChapterList', pane, props.tab.b)) || []
    if (paneChapters.length) return pane
  }
  return asked
}

async function stepStudy(dir: 1 | -1) {
  const bible = await bibleForPassage()
  const byChapter = props.tab.title === 'Summary'
  const next = await store.stepPassage(bible, props.tab.b, props.tab.c, props.tab.v, dir, byChapter)
  props.tab.b = next.b
  props.tab.c = next.c
  props.tab.v = next.v
  if (props.tab.title === 'Summary' || props.tab.title === 'Indexes') store.followFromTool(next.b, next.c, props.tab.v)
}

async function jumpStudy() {
  const raw = passage.value.trim()
  let refs = (await callGo<{ b: number; c: number; v: number }[]>('CommentaryPassages', raw)) || []
  if (!refs.length) refs = (await callGo<{ b: number; c: number; v: number }[]>('FindReferences', raw)) || []
  if (!refs.length) {
    $q.notify({ message: store.t('No passage in that reference'), type: 'warning' })
    return
  }
  props.tab.b = refs[0].b
  props.tab.c = refs[0].c
  const bible = await bibleForPassage()
  const typed = raw.includes(':')
  props.tab.v = typed ? (refs[0].v === 0 ? 0 : (refs[0].v || 1)) : await store.openingVerse(bible, props.tab.b, props.tab.c)
  if (props.tab.title === 'Summary' || props.tab.title === 'Indexes') store.followFromTool(props.tab.b, props.tab.c, props.tab.v)
}

function analysisMarkdown() {
  const title = store.bookName(props.tab.b, true)
  const body = analysisParts.value
    .map((html, i) => {
      const tmp = document.createElement('div')
      tmp.innerHTML = html
      const label = store.t(analysisSections[i]?.label || `Section ${i + 1}`)
      return `## ${label}\n\n${tmp.innerText.trim()}`
    })
    .filter((part) => part.trim())
    .join('\n\n')
  return body ? `# ${title}\n\n${body}` : ''
}

async function copyText(text: string) {
  const body = text.trim()
  if (!body) {
    $q.notify({ message: store.t('Nothing to export'), type: 'warning' })
    return
  }
  await navigator.clipboard.writeText(body)
  $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
}

function copyAnalysis() {
  void copyText(analysisMarkdown())
}

function copySummary() {
  void copyText(summarySource.value)
}

function copyChronology() {
  const rows = chronology.value.map((ev) => [chronText(ev, 'year'), chronText(ev, 'event'), chronText(ev, 'reference')])
  void copyText(rows.map((r) => `${r[0]} — ${r[1]} (${r[2]})`).join('\n'))
}

async function exportAnalysis(fmt: 'txt' | 'docx') {
  const text = analysisMarkdown()
  if (!text) {
    $q.notify({ message: store.t('Nothing to export'), type: 'warning' })
    return
  }
  const saved = await callGo<string>(fmt === 'docx' ? 'ExportDOCX' : 'ExportTXT', `Analysis_${store.bookName(props.tab.b, true)}`, text)
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

async function exportSummary(fmt: 'txt' | 'docx') {
  const name = `Summary_${store.bookName(props.tab.b)}_${props.tab.c}`
  const saved = await callGo<string>(fmt === 'docx' ? 'ExportDOCX' : 'ExportTXT', name, summarySource.value)
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

const audioVersions = computed(() => {
  const list = [...(store.resources.audio || [])]
  if (!list.includes('BHS5')) list.push('BHS5')
  if (!list.includes('OGNT')) list.push('OGNT')
  return list.sort()
})
const filteredAudio = ref<{ label: string; value: string }[]>([])
function filterAudio(val: string, update: (fn: () => void) => void) {
  update(() => {
    filteredAudio.value = labeledBibleOptions(audioVersions.value, store.resources.bible_names, val)
  })
}
watch(audioVersions, (codes) => {
  filteredAudio.value = labeledBibleOptions(codes, store.resources.bible_names)
}, { immediate: true })
const originalReaders = new Set(['AHGB', 'AHGB-Int', 'AHGB-Par', 'AHGB-Dis', 'AHGB-Lin'])
function literalAudioModule(name: string) {
  const named = renameBible(name)
  if (named === 'ABT-LXX-L' || named === 'ABT-LXX-literal') return 'ABT-LXX-literal'
  if (named === 'ABT-LXX-L-a' || named === 'ABT-LXX-literal-a') return 'ABT-LXX-literal-a'
  return ''
}
function defaultAudioVersion() {
  const installed = store.resources.audio || []
  const asked = renameBible(props.tab.bible || '')
  const askedSept = septuagintAudioModule(asked)
  if (askedSept) return askedSept
  if (originalReaders.has(asked)) return 'AHGB'
  const askedLiteral = literalAudioModule(asked)
  if (askedLiteral && installed.includes(askedLiteral)) return askedLiteral
  if (asked && installed.includes(asked)) return asked
  const pane = renameBible(store.currentBible)
  if (originalReaders.has(pane)) return 'AHGB'
  const paneSept = septuagintAudioModule(pane)
  if (paneSept) return paneSept
  const paneLiteral = literalAudioModule(pane)
  if (paneLiteral && installed.includes(paneLiteral)) return paneLiteral
  const windowBible = store.windowBible()
  if (installed.includes(windowBible)) return windowBible
  if (installed.includes('NET')) return 'NET'
  return [...installed].sort()[0] || 'NET'
}
const selectedAudio = ref(defaultAudioVersion())
watch(() => props.tab.bible, () => {
  if (props.tab.title === 'Audio') selectedAudio.value = defaultAudioVersion()
})
watch(() => [store.resources.audio, store.resources.podcasts], () => {
  if (props.tab.title === 'Audio') {
    selectedAudio.value = defaultAudioVersion()
    void load()
  } else if (props.tab.title === 'Podcast') {
    void load()
  }
})
const tracks = ref<AudioTrack[]>([])
const currentTrackIndex = ref(-1)
const clipIndex = ref(0)
const isPlaying = ref(false)
const loopMedia = ref(props.tab.title === 'Podcast' ? store.settings.loop_podcast !== false : store.settings.loop_audio !== false)
seedAudioRate(store.settings.media_rate)
const mediaRate = ref(currentAudioRate())
const audioPlayerEl = ref<HTMLAudioElement | null>(null)

const timelinePeriods = computed(() =>
  Object.entries(timelines.value)
    .map(([k, pair]) => ({
      id: Number(k),
      title: String(pair?.[0] || '').replace(/_/g, ' '),
      file: String(pair?.[1] || ''),
    }))
    .filter((p) => Number.isFinite(p.id) && p.file)
    .sort((a, b) => a.id - b.id)
)
const currentPeriod = computed(() => timelinePeriods.value[timelineIndex.value])
const timelineBook = ref(-1)

function selectTimeline(id: number) {
  const idx = timelinePeriods.value.findIndex((p) => p.id === id)
  timelineIndex.value = idx >= 0 ? idx : 0
}

const passageTitle = computed(() => {
  if (props.tab.title === 'Podcast') return store.bookName(props.tab.b, true)
  return `${store.bookName(props.tab.b, true)} ${props.tab.c}`
})
const nowPlayingTitle = computed(() => {
  const trk = currentTrackIndex.value >= 0 ? tracks.value[currentTrackIndex.value] : undefined
  if (!trk) return passageTitle.value
  if (props.tab.title === 'Podcast') {
    const n = trk.verse === 0 ? store.t('Overview') : String(trk.verse)
    return `${passageTitle.value} ${n}`
  }
  return `${passageTitle.value}:${trk.verse}`
})

const currentTrackURL = computed(() => {
  const trk = tracks.value[currentTrackIndex.value]
  if (!trk) return ''
  const clips = trk.clips?.length ? trk.clips : [trk.url]
  return clips[Math.min(clipIndex.value, clips.length - 1)] || ''
})
const clipLabel = computed(() => {
  const trk = tracks.value[currentTrackIndex.value]
  const n = trk?.clips?.length || 0
  if (n <= 1) return ''
  return `${clipIndex.value + 1} / ${n}`
})

function isTabActive(): boolean {
  const active = store.activeArea2Tab
  return props.tab.id === active || props.tab.id.startsWith(`${active}__`)
}

async function playTrack(idx: number) {
  if (idx < 0 || idx >= tracks.value.length) return
  claimAudioPlayer(props.tab.id)
  currentTrackIndex.value = idx
  clipIndex.value = 0
  isPlaying.value = true
  const trk = tracks.value[idx]
  if (props.tab.title === 'Audio' && trk?.verse > 0 && props.tab.v !== trk.verse) {
    props.tab.v = trk.verse
    if (store.syncScrollEnabled) store.selectVerse(store.activeArea1Tab, trk.verse)
  } else if (props.tab.title === 'Podcast' && trk?.verse > 0 && props.tab.c !== trk.verse) {
    props.tab.c = trk.verse
    props.tab.v = 1
    store.followFromTool(props.tab.b, trk.verse, 1)
  }
  await nextTick()
  if (!isAudioOwner(props.tab.id)) {
    isPlaying.value = false
    return
  }
  document.querySelector(`[data-track="${props.tab.id}-${idx}"]`)?.scrollIntoView({ block: 'nearest' })
  if (audioPlayerEl.value) {
    audioPlayerEl.value.load()
    try {
      await audioPlayerEl.value.play()
    } catch {
      isPlaying.value = false
    }
  }
}

function toggleTrack(idx: number) {
  if (currentTrackIndex.value === idx && isPlaying.value) {
    audioPlayerEl.value?.pause()
    isPlaying.value = false
  } else {
    playTrack(idx)
  }
}

async function onTrackEnded() {
  clearABLoop()
  if (shouldStopAtTrackEnd()) {
    isPlaying.value = false
    return
  }
  const trk = tracks.value[currentTrackIndex.value]
  const clips = trk?.clips || []
  if (clips.length > 1 && clipIndex.value < clips.length - 1) {
    clipIndex.value++
    isPlaying.value = true
    await nextTick()
    if (audioPlayerEl.value) {
      audioPlayerEl.value.load()
      try {
        await audioPlayerEl.value.play()
      } catch {
        isPlaying.value = false
      }
    }
    return
  }
  const nextIdx = currentTrackIndex.value + 1
  if (nextIdx < tracks.value.length) {
    playTrack(nextIdx)
    return
  }
  if (loopMedia.value && tracks.value.length > 0) {
    const chapter = props.tab.title === 'Podcast' ? tracks.value.findIndex((t) => t.verse > 0) : 0
    playTrack(chapter >= 0 ? chapter : 0)
    return
  }
  isPlaying.value = false
  stepPassage(1)
}

function applyRate(rate?: number) {
  if (typeof rate !== 'number') seedAudioRate(store.settings.media_rate)
  const next = typeof rate === 'number' ? savedAudioRate(rate) : currentAudioRate()
  mediaRate.value = next
  if (audioPlayerEl.value) {
    audioPlayerEl.value.defaultPlaybackRate = next
    audioPlayerEl.value.playbackRate = next
  }
}

function chooseRate(rate: number) {
  applyRate(rate)
  store.settings.media_rate = mediaRate.value
  store.saveSettings()
}

watch(() => store.settings.media_rate, (value) => {
  const next = savedAudioRate(value)
  if (Math.abs(mediaRate.value - next) < 0.001) return
  applyRate(next)
})

function saveLoop(v: boolean) {
  if (props.tab.title === 'Podcast') store.settings.loop_podcast = v
  else store.settings.loop_audio = v
  store.saveSettings()
}

const podcastChapter = computed(() => {
  const trk = currentTrackIndex.value >= 0 ? tracks.value[currentTrackIndex.value] : undefined
  return trk ? trk.verse : props.tab.c
})
const podcastChapterMissing = computed(() => props.tab.title === 'Podcast' && tracks.value.length > 0 && !tracks.value.some((trk) => trk.verse === props.tab.c))
const audioVerseMissing = computed(() => props.tab.title === 'Audio' && tracks.value.length > 0 && props.tab.v > 0 && !tracks.value.some((trk) => trk.verse === props.tab.v))
const podcastChapters = computed(() =>
  tracks.value.map((trk) => ({
    label: trk.verse === 0 ? store.t('Overview') : String(trk.verse),
    value: trk.verse,
  }))
)

function goPodcastChapter(verse: number) {
  const idx = tracks.value.findIndex((trk) => trk.verse === Number(verse))
  if (idx >= 0) void playTrack(idx)
}

const audioChapters = computed(() => {
  if (mediaChapterIds.value.length) return mediaChapterIds.value
  const count = store.booksData.chapters[String(props.tab.b)] || 1
  return Array.from({ length: count }, (_, i) => i + 1)
})
const audioVerses = computed(() => {
  const count = store.booksData.verses?.[String(props.tab.b)]?.[String(props.tab.c)] || tracks.value.length || 1
  return Array.from({ length: count }, (_, i) => i + 1)
})
const filteredAudioChapters = ref<{ value: number; label: string }[]>([])
const filteredAudioVerses = ref<{ value: number; label: string }[]>([])
const filteredPodcastChapters = ref<{ label: string; value: number }[]>([])
function filterByNumber(all: number[], val: string) {
  const q = val.trim()
  return q ? all.filter((n) => String(n).startsWith(q)) : all
}
function numberOptions(ids: number[]) {
  return ids.map((n) => ({ value: n, label: String(n) }))
}
function filterAudioChapters(val: string, update: (fn: () => void) => void) {
  update(() => {
    filteredAudioChapters.value = numberOptions(filterByNumber(audioChapters.value, val))
  })
}
function filterAudioVerses(val: string, update: (fn: () => void) => void) {
  update(() => {
    filteredAudioVerses.value = numberOptions(filterByNumber(audioVerses.value, val))
  })
}
function filterPodcastChapters(val: string, update: (fn: () => void) => void) {
  update(() => {
    const q = val.trim().toLowerCase()
    filteredPodcastChapters.value = q
      ? podcastChapters.value.filter((opt) => opt.label.toLowerCase().includes(q) || String(opt.value).startsWith(q))
      : podcastChapters.value
  })
}
watch(audioChapters, (opts) => {
  filteredAudioChapters.value = numberOptions(opts)
}, { immediate: true })
watch(audioVerses, (opts) => {
  filteredAudioVerses.value = numberOptions(opts)
}, { immediate: true })
watch(podcastChapters, (opts) => {
  filteredPodcastChapters.value = opts
}, { immediate: true })

function inPane() {
  return props.tab.id.includes('__')
}

function placeMedia(title: string, opts: Partial<TabItem>) {
  // Keep the move on this Audio or Podcast tab. The active tool tab may be
  // something else while a chapter is still playing.
  if (title === props.tab.title) {
    if (opts.b != null) props.tab.b = opts.b
    if (opts.c != null) props.tab.c = opts.c
    if (opts.v != null) props.tab.v = opts.v
    if (opts.bible) props.tab.bible = opts.bible
    if (opts.label) props.tab.label = opts.label
    // A podcast overview is chapter 0. The Bible text for that book starts at chapter 1.
    const followChapter = title === 'Podcast' && props.tab.c === 0 ? 1 : props.tab.c
    store.followFromTool(props.tab.b, followChapter, props.tab.v === 0 ? 0 : (props.tab.v || 1))
    return
  }
  store.openInArea2(title, opts, inPane())
}

async function goMediaBook(book: number) {
  const b = Number(book)
  if (b < 1) return
  if (props.tab.title === 'Podcast') {
    const list = (await callGo<AudioTrack[]>('GetPodcastFilesByBook', b)) || []
    placeMedia('Podcast', { b, c: list[0]?.verse ?? 1, v: 1, label: store.bookName(b, true) })
    return
  }
  const chapters = (await callGo<number[]>('GetBibleChapterList', selectedAudio.value, b)) || []
  const c = chapters.length ? chapters[0] : 1
  placeMedia('Audio', { b, c, v: 1, bible: selectedAudio.value, label: `${store.bookName(b)} ${c}` })
}

function goAudioChapter(chapter: number) {
  const c = Number(chapter)
  if (!Number.isFinite(c) || c < 0) return
  placeMedia('Audio', { b: props.tab.b, c, v: 1, bible: selectedAudio.value, label: `${store.bookName(props.tab.b)} ${c}` })
}

function goAudioVerse(verse: number) {
  const v = Number(verse)
  if (v < 1) return
  props.tab.v = v
}

async function stepPassage(dir: number) {
  if (props.tab.title === 'Podcast') {
    const list = tracks.value
    let at = currentTrackIndex.value
    if (at < 0) at = list.findIndex((t) => t.verse === props.tab.c)
    if (dir > 0) {
      const next = at >= 0 ? list[at + 1] : list.find((t) => t.verse > props.tab.c)
      if (next) {
        goPodcastChapter(next.verse)
        return
      }
    } else if (at > 0) {
      goPodcastChapter(list[at - 1].verse)
      return
    } else if (at < 0) {
      const prev = [...list].reverse().find((t) => t.verse < props.tab.c)
      if (prev) {
        goPodcastChapter(prev.verse)
        return
      }
    }
    let b = props.tab.b + dir
    if (b > 66) b = 1
    if (b < 1) b = 66
    let chapter = 1
    const neighbor = (await callGo<AudioTrack[]>('GetPodcastFilesByBook', b)) || []
    if (dir < 0) {
      const last = [...neighbor].reverse().find((t) => t.verse > 0) || neighbor[neighbor.length - 1]
      chapter = last?.verse ?? 1
    } else {
      chapter = neighbor[0]?.verse ?? 1
    }
    placeMedia('Podcast', { b, c: chapter, v: 1, label: store.bookName(b, true) })
    return
  }
  const books = mediaBookIds.value.length ? mediaBookIds.value : Array.from({ length: 66 }, (_, i) => i + 1)
  let bi = books.indexOf(props.tab.b)
  if (bi < 0) bi = 0
  let chapters = mediaChapterIds.value
  if (!chapters.length) {
    chapters = (await callGo<number[]>('GetBibleChapterList', selectedAudio.value, props.tab.b)) || []
  }
  if (!chapters.length) {
    const count = Number(store.booksData.chapters[String(props.tab.b)] || 1)
    chapters = Array.from({ length: count }, (_, i) => i + 1)
  }
  const ci = chapters.indexOf(props.tab.c)
  if (dir > 0 && ci >= 0 && ci < chapters.length - 1) {
    goAudioChapter(chapters[ci + 1])
    return
  }
  if (dir < 0 && ci > 0) {
    goAudioChapter(chapters[ci - 1])
    return
  }
  const next = dir > 0 ? books[(bi + 1) % books.length] : books[(bi - 1 + books.length) % books.length]
  let chapter = 1
  const neighbor = (await callGo<number[]>('GetBibleChapterList', selectedAudio.value, next)) || []
  if (dir < 0) {
    chapter = neighbor.length ? neighbor[neighbor.length - 1] : Number(store.booksData.chapters[String(next)] || 1)
  } else if (neighbor.length) {
    chapter = neighbor[0]
  }
  placeMedia('Audio', {
    b: next,
    c: chapter,
    v: 1,
    label: `${store.bookName(next)} ${chapter}`,
    bible: selectedAudio.value,
  })
}

function parseBookQuery(raw: string) {
  const text = raw.trim()
  const idx = text.lastIndexOf(':::')
  if (idx > 0) return { book: text.slice(0, idx).trim(), chapter: text.slice(idx + 3).trim() }
  return { book: text, chapter: '' }
}

function rememberBook() {
  if (!selectedBook.value) return
  const title = bookChapters.value.find((chapter) => chapter.id === selectedChapter.value)?.title || ''
  store.settings.favorite_book = selectedBook.value
  props.tab.query = title ? `${selectedBook.value}:::${title}` : selectedBook.value
  store.saveSettings()
}

async function loadBookChapters(preferredTitle = '') {
  if (!selectedBook.value) return
  bookHits.value = []
  bookChapters.value = (await callGo<{ id: number; title: string }[]>('GetBookChapters', selectedBook.value)) || []
  if (bookChapters.value.length > 0) {
    const match = preferredTitle ? bookChapters.value.find((chapter) => chapter.title === preferredTitle) : undefined
    selectedChapter.value = (match || bookChapters.value[0]).id
    await loadBookContent()
  }
}

function stepBook(dir: number) {
  const next = bookChapters.value[bookChapterIndex.value + dir]
  if (!next) return
  selectedChapter.value = next.id
  void loadBookContent()
}

function shortBookQuery(q: string) {
  const chars = [...q]
  if (chars.length === 0) return true
  if (chars.length >= 2) return false
  return chars[0].charCodeAt(0) <= 127
}

async function searchBook() {
  const q = bookQuery.value.trim()
  if (!selectedBook.value || shortBookQuery(q)) {
    bookHits.value = []
    return
  }
  bookHits.value = (await callGo<BookHit[]>('SearchBook', selectedBook.value, q)) || []
  if (!bookHits.value.length) $q.notify({ message: store.t('No chapters contain that text'), type: 'warning' })
}

async function openBookHit(hit: BookHit) {
  selectedChapter.value = hit.id
  await loadBookContent()
  scrollBookTop()
}

async function loadBookContent() {
  if (!selectedBook.value || !selectedChapter.value) return
  htmlContent.value = await callGo<string>('GetBookContent', selectedBook.value, selectedChapter.value)
  rememberBook()
  scrollBookTop()
}

function scrollBookTop() {
  void nextTick(() => {
    readerScroll.value?.setScrollPosition?.('vertical', 0, 0)
    bookHost.value?.scrollIntoView({ block: 'start' })
  })
}

async function openLinkedBook(book: string, chapter: string) {
  const books = store.resources.books || []
  if (!books.includes(book)) {
    $q.notify({ message: `${store.t('Book not installed')}: ${book}`, type: 'warning' })
    return
  }
  bookHits.value = []
  if (selectedBook.value !== book || !bookChapters.value.length) {
    selectedBook.value = book
    await loadBookChapters(chapter)
    scrollBookTop()
    return
  }
  const match = bookChapters.value.find((item) => item.title === chapter)
  if (!match) {
    $q.notify({ message: `${store.t('Chapter not found')}: ${chapter}`, type: 'warning' })
    return
  }
  selectedChapter.value = match.id
  await loadBookContent()
  scrollBookTop()
}

function openLinkedStudy(book: number) {
  if (book <= 0) return
  props.tab.b = book
  props.tab.c = 0
  props.tab.v = 0
  props.tab.query = String(book)
  props.tab.label = book <= 66 ? `${store.bookName(book)} ${store.t('Introduction')}` : store.t('Introduction')
}

watch(studyHost, (el, prev) => {
  const previous = prev as (HTMLElement & { __bmOpenStudy?: unknown }) | null
  if (previous) delete previous.__bmOpenStudy
  if (el) (el as HTMLElement & { __bmOpenStudy?: (book: number) => void }).__bmOpenStudy = openLinkedStudy
}, { immediate: true })

watch(bookHost, (el, prev) => {
  const previous = prev as (HTMLElement & { __bmOpenBook?: unknown }) | null
  if (previous) delete previous.__bmOpenBook
  if (el) (el as HTMLElement & { __bmOpenBook?: (book: string, chapter: string) => void }).__bmOpenBook = openLinkedBook
}, { immediate: true })

async function load(scroll = false) {
  switch (props.tab.title) {
    case 'Chronology':
      chronology.value = (await callGo<any[]>('GetChronology', filter.value)) || []
      break
    case 'Timelines':
      timelines.value = (await callGo<Record<string, string[]>>('GetTimelines')) || {}
      if (timelineBook.value !== props.tab.b) {
        timelineBook.value = props.tab.b
        selectTimeline(bookTimeline[props.tab.b] ?? 0)
      }
      break
    case 'Study': {
      const bible = props.tab.bible || store.currentBible
      const book = Number(props.tab.query || props.tab.b)
      const html = (await callGo<string>('GetStudyArticle', bible, book)) || ''
      htmlContent.value = html || store.t('No study article for this book.')
      break
    }
    case 'Books':
      await refreshBooks()
      if (!bookChapters.value.length) {
        const asked = parseBookQuery(props.tab.query || '')
        const books = store.resources.books || []
        const fav = String(store.settings.favorite_book || '')
        selectedBook.value = books.includes(asked.book) ? asked.book : books.includes(fav) ? fav : books[0] || ''
        applyBookTitles()
        if (selectedBook.value) await loadBookChapters(asked.chapter)
        else htmlContent.value = store.t('No books found.')
      }
      break
    case 'Indexes':
      passage.value = `${store.bookName(props.tab.b, true)} ${props.tab.c}:${props.tab.v}`
      resetVerseIndexes()
      break
    case 'Summary': {
      passage.value = `${store.bookName(props.tab.b, true)} ${props.tab.c}`
      const md = (await callGo<string>('GetChapterSummary', props.tab.b, props.tab.c)) || ''
      summarySource.value = md
      const text = md.trim() ? md : store.t('No summary available.')
      htmlContent.value = text.trimStart().startsWith('<') ? text : (marked.parse(text) as string)
      break
    }
    case 'Analysis': {
      analysisParts.value = (await callGo<string[]>('GetBookAnalysis', props.tab.b)) || []
      focusAnalysis()
      break
    }
    case 'Audio': {
      claimAudioPlayer(props.tab.id)
      await loadMediaOutline()
      tracks.value = (await callGo<AudioTrack[]>('GetAudioFiles', selectedAudio.value, props.tab.b, props.tab.c)) || []
      const idx = tracks.value.findIndex((t) => t.verse === props.tab.v)
      if (idx >= 0) {
        currentTrackIndex.value = idx
        isPlaying.value = false
        if (isTabActive()) await playTrack(idx)
      } else {
        audioPlayerEl.value?.pause()
        currentTrackIndex.value = -1
        isPlaying.value = false
        const target = props.tab.bible || store.currentBible
        const installed = store.resources.audio || []
        const named = renameBible(target)
        const mapped = septuagintAudioModule(named) || literalAudioModule(named) || (originalReaders.has(named) ? 'AHGB' : target)
        if (!installed.includes(mapped)) {
          void promptAudioDownload(target, true)
        }
      }
      break
    }
    case 'Podcast': {
      claimAudioPlayer(props.tab.id)
      tracks.value = (await callGo<AudioTrack[]>('GetPodcastFilesByBook', props.tab.b)) || []
      const idx = tracks.value.findIndex((t) => t.verse === props.tab.c)
      if (idx >= 0) {
        currentTrackIndex.value = idx
        isPlaying.value = false
        if (isTabActive()) await playTrack(idx)
      } else {
        audioPlayerEl.value?.pause()
        currentTrackIndex.value = -1
        isPlaying.value = false
        if (!(store.resources.podcasts || []).length) {
          void promptAudioDownload('Podcast', true)
        }
      }
      break
    }
  }
  if (scroll && props.tab.title !== 'Audio' && props.tab.title !== 'Podcast' && props.tab.title !== 'Books') scrollBookTop()
}

function focusAnalysis() {
  const wanted = (props.tab.query || '').trim().toLowerCase()
  const idx = analysisSections.findIndex((section) => section.label.toLowerCase() === wanted)
  const open = idx >= 0 && idx < analysisParts.value.length ? idx : 0
  sectionOpen.value = analysisParts.value.map((_, i) => i === open)
}

function indexBase(key: string) {
  return key.replace(/_(tc|sc)$/, '')
}

function indexTitle(key: string) {
  const names: Record<string, string> = {
    dictionaries: 'Bible Dictionaries',
    encyclopedia: 'Bible Encyclopedia',
    exlbp: 'Bible People',
    exlbt: 'Bible Topics',
    exlbl: 'Bible Locations',
  }
  return store.t(names[indexBase(key)] || key)
}

function verseIndexHeading(key: string) {
  const title = indexTitle(key)
  if (!verseLoaded.value[key]) return title
  const count = (verseChipsMap.value[key] || []).length
  return count ? `${title} (${count})` : title
}

function resetVerseIndexes() {
  verseGeneration += 1
  verseJobs.clear()
  verseChipsMap.value = {}
  verseLoaded.value = {}
  verseOpen.value = { exlbt: true }
  verseCollections.value = { promises: [], parallels: [] }
  const gen = verseGeneration
  void ensureVerseSection('exlbt', gen)
  void loadVerseCollections(gen)
}

async function ensureVerseSection(key: string, gen = verseGeneration) {
  if (verseLoaded.value[key]) return
  const pending = verseJobs.get(key)
  if (pending) return pending
  const book = props.tab.b
  const chapter = props.tab.c
  const verse = props.tab.v
  const job = (async () => {
    const chips = (await callGo<VerseChip[]>('GetVerseIndexSection', book, chapter, verse, key)) || []
    if (gen !== verseGeneration) return
    verseChipsMap.value = { ...verseChipsMap.value, [key]: chips }
    verseLoaded.value = { ...verseLoaded.value, [key]: true }
  })()
  verseJobs.set(key, job)
  try {
    await job
  } finally {
    if (verseJobs.get(key) === job) verseJobs.delete(key)
  }
}

async function loadVerseCollections(gen: number) {
  const collections = (await callGo<{ promises: CollectionHit[]; parallels: CollectionHit[] }>('GetVerseCollections', props.tab.b, props.tab.c, props.tab.v)) || { promises: [], parallels: [] }
  if (gen !== verseGeneration) return
  verseCollections.value = collections
}

function openVerseSection(key: string, open: boolean) {
  verseOpen.value = { ...verseOpen.value, [key]: open }
  if (open) void ensureVerseSection(key)
}

function openVerseTool(title: string, extra: Partial<TabItem> = {}) {
  store.openInNextArea2(title, {
    b: props.tab.b,
    c: props.tab.c,
    v: props.tab.v === 0 ? 0 : (props.tab.v || 1),
    bible: store.currentBible,
    label: `${store.bookName(props.tab.b)} ${props.tab.c}:${props.tab.v}`,
    ...extra,
  })
}

function openAiCommentary() {
  const lang = store.settings.ui_language
  const ai = lang === 'tc' ? 'AICTC' : lang === 'sc' ? 'AICSC' : 'AIC'
  if ((store.resources.commentaries || []).includes(ai)) {
    store.settings.favorite_commentary = ai
    store.saveSettings()
  }
  openVerseTool('Commentary')
}

function openComparison() {
  const versions = verseComparisonBibles({
    bibles: store.resources.bibles || [],
    mode: store.settings.verse_comparison_mode,
    custom: store.settings.verse_comparison_bibles || [],
    active: store.currentBible,
    primary: store.settings.primary_bible,
  })
  const ref = `${store.bookName(props.tab.b, true)} ${props.tab.c}:${props.tab.v}`
  openVerseTool('Verses', { query: versions.length ? `${versions.join(',')}:::${ref}` : ref, label: ref })
}

function openVerseJourney() {
  const ref = `${store.bookName(props.tab.b, true)} ${props.tab.c}:${props.tab.v || 1}`
  openVerseTool('Journey', { query: ref, label: store.t('Journey') })
}

function chronText(ev: Record<string, unknown>, key: string) {
  const value = ev[key] ?? ev[key.charAt(0).toUpperCase() + key.slice(1)]
  return typeof value === 'string' ? value : ''
}

function openRef(refText: string) {
  const bible = activeTranslation(
    store.currentBible,
    store.settings.primary_bible || 'NET',
    store.resources.bibles || [],
  )
  store.openInArea2('Verses', { query: refText, label: refText, bible }, true)
}

async function exportTimeline() {
  const period = currentPeriod.value
  if (!period?.file) return
  try {
    const saved = await callGo<string>('ExportTimeline', period.file)
    if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
  } catch {
    $q.notify({ message: store.t('Could not export the timeline'), type: 'warning' })
  }
}

async function copyBook() {
  const text = bookHost.value?.innerText?.trim() || ''
  if (!text) return
  await navigator.clipboard.writeText(text)
  $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
}

async function exportChronology(fmt: 'txt' | 'xlsx') {
  const rows = chronology.value.map((ev) => [ev.year, ev.event, ev.reference])
  const saved =
    fmt === 'xlsx'
      ? await callGo<string>('ExportXLSX', 'Chronology', ['Year', 'Event', 'Reference'], rows, 'Chronology')
      : await callGo<string>(
          'ExportTXT',
          'Chronology',
          rows.map((r) => `${r[0]} — ${r[1]} (${r[2]})`).join('\n')
        )
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

watch(
  () => [props.tab.title, props.tab.b, props.tab.c, props.tab.v, props.tab.query, store.settings.dark_mode],
  () => {
    if (props.tab.title === 'Audio' || props.tab.title === 'Podcast') return
    load(false)
  }
)
watch(selectedAudio, (version) => {
  if (props.tab.title === 'Audio' && version) props.tab.bible = version
})
watch(
  () => [props.tab.title, props.tab.b, props.tab.c, selectedAudio.value] as const,
  (next, prev) => {
    if (props.tab.title !== 'Audio' && props.tab.title !== 'Podcast') return
    if (props.tab.title === 'Podcast' && prev && next[0] === prev[0] && next[1] === prev[1] && tracks.value.length) {
      const idx = tracks.value.findIndex((t) => t.verse === props.tab.c)
      if (idx >= 0 && idx !== currentTrackIndex.value) playTrack(idx)
      else if (idx < 0 && currentTrackIndex.value >= 0) {
        audioPlayerEl.value?.pause()
        currentTrackIndex.value = -1
        isPlaying.value = false
      }
      return
    }
    load()
  }
)
watch(
  () => props.tab.v,
  (v) => {
    if (props.tab.title !== 'Audio' || tracks.value.length === 0) return
    const idx = tracks.value.findIndex((t) => t.verse === v)
    if (idx >= 0 && idx !== currentTrackIndex.value) playTrack(idx)
    else if (idx < 0 && currentTrackIndex.value >= 0) {
      audioPlayerEl.value?.pause()
      currentTrackIndex.value = -1
      isPlaying.value = false
    }
  }
)
watch(audioPlayerEl, (el) => {
  if (!el) return
  attachAudioRateMenu(el, currentAudioRate(), (next) => chooseRate(next), store.t('Playback Speed'))
})
onMounted(() => {
  filteredBibleBooks.value = bibleBooks.value
  if (props.tab.title === 'Audio' || props.tab.title === 'Podcast') {
    bindAudioPlayer(props.tab.id, () => {
      audioPlayerEl.value?.pause()
      isPlaying.value = false
    })
    if (audioPlayerEl.value) attachAudioRateMenu(audioPlayerEl.value, currentAudioRate(), (next) => chooseRate(next), store.t('Playback Speed'))
  }
  load()
})
onUnmounted(() => {
  if (props.tab.title === 'Audio' || props.tab.title === 'Podcast') unbindAudioPlayer(props.tab.id)
})
</script>

<style scoped>
.bm-index-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.bm-index-section {
  border: 1px solid rgba(128, 128, 128, 0.35);
  border-radius: 4px;
  overflow: hidden;
}
.bm-chronology {
  padding: 12px 8px 12px 12px;
}
.bm-chronology :deep(.q-timeline--dense--right .q-timeline__entry) {
  padding-left: 56px;
}
.bm-chronology :deep(.q-timeline--dense--right .q-timeline__entry--icon .q-timeline__dot) {
  left: 8px;
}
.bm-timeline-actual {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  width: max-content;
  min-width: 100%;
}
.bm-timeline-actual img,
.bm-timeline-actual .text-caption {
  margin-left: auto;
  margin-right: auto;
}
.bm-chron-ref {
  border: 0;
  background: transparent;
  color: var(--bm-ref-color);
  cursor: pointer;
  font: inherit;
  padding: 0;
  text-align: left;
  text-decoration: underline;
}
.bm-tight-field :deep(.q-field__bottom) {
  display: none;
}
.bm-tight-field :deep(.q-field--auto-height .q-field__control),
.bm-tight-field :deep(.q-field--auto-height .q-field__native),
.bm-tight-field :deep(.q-field--dense .q-field__control),
.bm-tight-field :deep(.q-field--dense .q-field__marginal) {
  min-height: 32px;
  height: 32px;
}
.bm-tight-field :deep(.q-field__native) {
  flex-wrap: nowrap;
  align-items: center;
  padding-top: 0;
  padding-bottom: 0;
}
.bm-tight-field :deep(.q-field__input) {
  min-width: 1px !important;
  width: 1px !important;
  flex: 0 1 1px;
  align-self: center;
}
.bm-tight-field :deep(.q-select__selected-value) {
  align-self: center;
  line-height: 18px;
}
</style>
