<template>
  <div
    v-if="englishLookupState.visible"
    class="tooltip-content bm-english-lookup"
    :style="{ top: englishLookupState.top + 'px', left: englishLookupState.left + 'px', visibility: englishLookupState.placed ? 'visible' : 'hidden' }"
    @pointerdown.stop
    @click.stop
  >
    <div class="bm-el-head row items-center no-wrap q-gutter-xs">
      <q-btn
        v-if="englishLookupState.history.length > 0"
        flat
        dense
        round
        size="sm"
        icon="arrow_back"
        @click="lookupEnglishBack"
      >
        <q-tooltip>{{ store.t('Back') }}</q-tooltip>
      </q-btn>
      <input
        ref="inputEl"
        v-model="draft"
        type="text"
        class="bm-el-input col"
        :placeholder="store.t('Enter word...')"
        @keydown.enter.prevent="submit"
        @keydown.escape.prevent="hideEnglishLookup"
      />
      <q-btn flat dense round size="sm" icon="search" @click="submit">
        <q-tooltip>{{ store.t('Search') }}</q-tooltip>
      </q-btn>
      <q-btn v-if="draft.trim()" flat dense round size="sm" icon="menu_book" @click="searchInBible">
        <q-tooltip>{{ store.t('Search Bible') }}</q-tooltip>
      </q-btn>
      <q-btn v-if="draft.trim()" flat dense round size="sm" icon="construction">
        <q-tooltip>{{ store.t('Search Tools') }}</q-tooltip>
        <q-menu class="bm-el-tools-menu">
          <q-list dense style="min-width: 170px">
            <q-item
              v-for="id in popupSearchTools"
              :key="id"
              clickable
              v-close-popup
              @click="searchInTool(id)"
            >
              <q-item-section>{{ store.t(toolLabel[id] || id) }}</q-item-section>
            </q-item>
          </q-list>
        </q-menu>
      </q-btn>
      <q-btn v-if="draft.trim()" flat dense round size="sm" icon="volume_up" @click="speak(draft)">
        <q-tooltip>{{ store.t('Pronounce') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round size="sm" icon="close" @click="hideEnglishLookup">
        <q-tooltip>{{ store.t('Close') }}</q-tooltip>
      </q-btn>
    </div>

    <div class="bm-el-body">
      <div v-if="englishLookupState.loading" class="text-caption text-grey q-py-xs">
        {{ store.t('Loading...') }}
      </div>
      <div v-else-if="!englishLookupState.query" class="text-caption text-grey q-py-xs">
        {{ store.t('Highlight a word or type one above.') }}
      </div>
      <template v-else-if="englishLookupState.mode === 'orig'">
        <div v-if="englishLookupState.origResult?.missing" class="text-caption text-warning q-py-xs">
          {{ store.t('Morphology database (morphology.sqlite) is not installed.') }}
        </div>
        <div
          v-else-if="!englishLookupState.origResult?.entries?.length"
          class="text-caption text-grey q-py-xs"
        >
          {{ store.t('No definition found for') }} “{{ englishLookupState.origResult?.cleaned || englishLookupState.query }}”.
        </div>
        <template v-else>
          <div v-if="englishLookupState.origResult?.prefixes?.length" class="bm-el-entry bm-el-bname">
            <div class="bm-el-pron q-mb-xs">{{ store.t('Prefixes') }}</div>
            <div
              v-for="(pref, pi) in englishLookupState.origResult.prefixes"
              :key="'pref:' + pi"
              class="row items-baseline q-gutter-xs"
            >
              <heb>{{ pref.word }}</heb>
              <span v-if="pref.transliteration" class="bm-el-pron">({{ pref.transliteration }})</span>
              <span v-if="pref.gloss">{{ pref.gloss }}</span>
              <span v-if="pref.morphology" class="bm-el-pos">{{ pref.morphology }}</span>
              <button
                v-if="pref.lexicalEntry"
                type="button"
                class="bm-el-syn bm-el-link"
                @click="openLexicon(pref.lexicalEntry)"
              >
                {{ pref.lexicalEntry }}
              </button>
            </div>
          </div>
          <div
            v-for="(entry, oi) in englishLookupState.origResult.entries"
            :key="'orig:' + entry.lexeme + ':' + oi"
            class="bm-el-entry"
          >
            <div class="bm-el-entry-head row items-baseline q-gutter-xs">
              <heb v-if="entry.language === 'hebrew'">{{ entry.word }}</heb>
              <grk v-else>{{ entry.word }}</grk>
              <q-btn flat dense round size="xs" icon="volume_up" class="bm-el-speak" @click="speak(entry.word)">
                <q-tooltip>{{ store.t('Pronounce') }}</q-tooltip>
              </q-btn>
              <template v-if="entry.lexeme && entry.lexeme !== entry.word">
                <span class="bm-el-from">←</span>
                <heb v-if="entry.language === 'hebrew'">{{ entry.lexeme }}</heb>
                <grk v-else>{{ entry.lexeme }}</grk>
              </template>
              <span v-for="src in (entry.sources || [])" :key="src" class="bm-el-pos bm-el-badge-bn">{{ src }}</span>
              <span v-if="entry.occCount" class="bm-el-pron">{{ entry.occCount }}×</span>
            </div>
            <div v-if="entry.transliteration || entry.pronunciation" class="bm-el-pron">
              <span v-if="entry.transliteration">{{ entry.transliteration }}</span>
              <span v-if="entry.pronunciation" class="q-ml-xs">/{{ entry.pronunciation }}/</span>
            </div>
            <div v-if="entry.gloss || entry.interlinear || entry.chineseGloss" class="bm-el-bn-meaning">
              <div v-if="entry.gloss">{{ entry.gloss }}</div>
              <div v-if="entry.interlinear && entry.interlinear !== entry.gloss" class="bm-el-pron">{{ entry.interlinear }}</div>
              <div v-if="entry.chineseGloss" class="bm-el-pron">{{ entry.chineseGloss }}</div>
            </div>
            <div v-if="entry.morphologies?.length" class="bm-el-syns">
              <span v-for="(m, mi) in entry.morphologies" :key="mi" class="bm-el-morph">{{ m }}</span>
            </div>
            <div v-if="entry.lexicalIds?.length" class="bm-el-syns">
              <button
                v-for="lid in entry.lexicalIds"
                :key="lid"
                type="button"
                class="bm-el-syn bm-el-link"
                @click="openLexicon(lid)"
              >
                {{ lid }}
              </button>
              <button
                type="button"
                class="bm-el-syn bm-el-link"
                @click="openWordStudy(entry.lexicalIds[0] || entry.lexeme || entry.word, entry.lexeme || entry.word)"
              >
                {{ store.t('Word Study') }}
              </button>
            </div>
          </div>
        </template>
      </template>
      <template v-else-if="englishLookupState.mode === 'zh'">
        <div
          v-if="englishLookupState.zhResult?.missing && !englishLookupState.zhResult?.bibleNames?.length"
          class="text-caption text-warning q-py-xs"
        >
          {{ store.t('Chinese dictionary database (lookup/chinese.sqlite) is not installed.') }}
        </div>
        <div
          v-else-if="!englishLookupState.zhResult?.bibleNames?.length && !englishLookupState.zhResult?.moedict?.length && !englishLookupState.zhResult?.cedict?.length"
          class="text-caption text-grey q-py-xs"
        >
          {{ store.t('No definition found for') }} “{{ englishLookupState.zhResult?.cleaned || englishLookupState.query }}”.
        </div>
        <template v-else>
          <div
            v-for="(bn, bi) in (englishLookupState.zhResult?.bibleNames || [])"
            :key="'zh-bn:' + bn.testament + ':' + bn.lexeme + ':' + bi"
            class="bm-el-entry bm-el-bname"
          >
            <div class="bm-el-entry-head row items-baseline q-gutter-xs">
              <span class="bm-el-lemma">{{ chineseNameText(bn) }}</span>
              <span v-if="bn.nameEn" class="bm-el-pron">{{ bn.nameEn }}</span>
              <q-btn flat dense round size="xs" icon="volume_up" class="bm-el-speak" @click="speak(chineseNameText(bn))">
                <q-tooltip>{{ store.t('Pronounce') }}</q-tooltip>
              </q-btn>
              <span class="bm-el-pos bm-el-badge-bn">{{ bn.testament }}</span>
              <span v-if="bn.category" class="bm-el-pos">{{ bn.category }}</span>
              <span v-if="bn.occCount" class="bm-el-pron">{{ bn.occCount }}×</span>
            </div>
            <div class="bm-el-bn-orig">
              <heb v-if="isHebrewText(bn.lexeme)">{{ bn.lexeme }}</heb>
              <grk v-else-if="isGreekText(bn.lexeme)">{{ bn.lexeme }}</grk>
              <span v-else class="bm-el-bn-lexeme">{{ bn.lexeme }}</span>
              <span v-if="bn.transliteration" class="bm-el-pron">({{ bn.transliteration }})</span>
              <button
                v-for="lid in splitLexicalIds(bn.lexicalEntry)"
                :key="lid"
                type="button"
                class="bm-el-syn bm-el-link"
                @click="openLexicon(lid)"
              >
                {{ lid }}
              </button>
            </div>
            <div v-if="chineseMeaningText(bn) || bn.meaningEn" class="bm-el-bn-meaning">
              <div v-if="chineseMeaningText(bn)">{{ chineseMeaningText(bn) }}</div>
              <div v-if="bn.meaningEn" class="bm-el-pron">
                {{ bn.meaningEn }}
                <span v-if="bn.confidence && bn.confidence !== 'unknown'" class="bm-el-conf">({{ bn.confidence }})</span>
              </div>
            </div>
            <div v-if="bn.firstReference || bn.exlbpIds?.length || bn.exlblIds?.length" class="bm-el-syns">
              <button
                v-if="bn.firstReference && bn.firstBookNo"
                type="button"
                class="bm-el-syn bm-el-link"
                @click="jumpToFirstOccurrence(bn)"
              >
                {{ store.t('First') }}: {{ bn.firstReference }}
              </button>
              <button
                v-for="pid in (bn.exlbpIds || [])"
                :key="pid"
                type="button"
                class="bm-el-syn bm-el-link"
                @click="openPerson(pid, chineseNameText(bn))"
              >
                {{ pid }}
              </button>
              <button
                v-for="lid in (bn.exlblIds || [])"
                :key="lid"
                type="button"
                class="bm-el-syn bm-el-link"
                @click="openLocation(lid, chineseNameText(bn))"
              >
                {{ lid }}
              </button>
            </div>
            <div v-if="bn.aliases?.length" class="bm-el-syns">
              <span class="bm-el-pron">{{ store.t('Also') }}:</span>
              <button
                v-for="(al, ai) in bn.aliases"
                :key="ai"
                type="button"
                class="bm-el-syn"
                :title="al.note || ''"
                @click="pickSynonym(chineseAliasText(al))"
              >
                {{ chineseAliasText(al) }}
              </button>
            </div>
          </div>
          <div
            v-for="(entry, ei) in (englishLookupState.zhResult?.moedict || [])"
            :key="'moe:' + entry.trad + ':' + ei"
            class="bm-el-entry"
          >
            <div class="bm-el-entry-head row items-baseline q-gutter-xs">
              <span class="bm-el-lemma">{{ entry.trad }}</span>
              <span v-if="entry.simp && entry.simp !== entry.trad" class="bm-el-pron">({{ entry.simp }})</span>
              <q-btn flat dense round size="xs" icon="volume_up" class="bm-el-speak" @click="speak(entry.trad)">
                <q-tooltip>{{ store.t('Pronounce') }}</q-tooltip>
              </q-btn>
              <span v-if="entry.pinyin" class="bm-el-pron">{{ entry.pinyin }}</span>
              <span v-if="entry.bopomofo" class="bm-el-pron">{{ entry.bopomofo }}</span>
            </div>
            <ol class="bm-el-senses">
              <li v-for="(d, di) in entry.defs" :key="di" class="bm-el-sense">
                <div class="bm-el-def">
                  <span v-if="d.pos" class="bm-el-pos q-mr-xs">{{ d.pos }}</span>{{ d.def }}
                </div>
                <div v-for="(ex, xi) in (d.examples || [])" :key="xi" class="bm-el-ex">{{ ex }}</div>
                <div v-if="d.synonyms?.length" class="bm-el-syns">
                  <button
                    v-for="syn in d.synonyms"
                    :key="syn"
                    type="button"
                    class="bm-el-syn"
                    @click="pickSynonym(syn)"
                  >
                    {{ syn }}
                  </button>
                </div>
              </li>
            </ol>
          </div>
          <div
            v-for="(entry, ci) in (englishLookupState.zhResult?.cedict || [])"
            :key="'ce:' + entry.trad + ':' + ci"
            class="bm-el-entry"
          >
            <div class="bm-el-entry-head row items-baseline q-gutter-xs">
              <span class="bm-el-lemma">{{ entry.trad }}</span>
              <span v-if="entry.simp && entry.simp !== entry.trad" class="bm-el-pron">({{ entry.simp }})</span>
              <q-btn flat dense round size="xs" icon="volume_up" class="bm-el-speak" @click="speak(entry.trad)">
                <q-tooltip>{{ store.t('Pronounce') }}</q-tooltip>
              </q-btn>
              <span v-if="entry.pinyin" class="bm-el-pron">{{ entry.pinyin }}</span>
              <span class="bm-el-pos">EN</span>
            </div>
            <ol class="bm-el-senses">
              <li v-for="(gloss, gi) in entry.defs" :key="gi" class="bm-el-sense">
                <div class="bm-el-def">{{ gloss }}</div>
              </li>
            </ol>
          </div>
        </template>
      </template>
      <div v-else-if="englishLookupState.result?.missing" class="text-caption text-warning q-py-xs">
        {{ store.t('English dictionary database (lookup/english.sqlite) is not installed.') }}
      </div>
      <div
        v-else-if="!englishLookupState.result?.bibleNames?.length && !englishLookupState.result?.entries?.length"
        class="text-caption text-grey q-py-xs"
      >
        {{ store.t('No definition found for') }} “{{ englishLookupState.result?.cleaned || englishLookupState.query }}”.
      </div>
      <template v-else>
        <div
          v-for="(bn, bi) in (englishLookupState.result?.bibleNames || [])"
          :key="'en-bn:' + bn.testament + ':' + bn.lexeme + ':' + bi"
          class="bm-el-entry bm-el-bname"
        >
          <div class="bm-el-entry-head row items-baseline q-gutter-xs">
            <span class="bm-el-lemma">{{ bn.nameEn }}</span>
            <span v-if="chineseNameText(bn)" class="bm-el-pron">{{ chineseNameText(bn) }}</span>
            <q-btn flat dense round size="xs" icon="volume_up" class="bm-el-speak" @click="speak(bn.nameEn)">
              <q-tooltip>{{ store.t('Pronounce') }}</q-tooltip>
            </q-btn>
            <span class="bm-el-pos bm-el-badge-bn">{{ bn.testament }}</span>
            <span v-if="bn.category" class="bm-el-pos">{{ bn.category }}</span>
            <span v-if="bn.occCount" class="bm-el-pron">{{ bn.occCount }}×</span>
          </div>
          <div class="bm-el-bn-orig">
            <heb v-if="isHebrewText(bn.lexeme)">{{ bn.lexeme }}</heb>
            <grk v-else-if="isGreekText(bn.lexeme)">{{ bn.lexeme }}</grk>
            <span v-else class="bm-el-bn-lexeme">{{ bn.lexeme }}</span>
            <span v-if="bn.transliteration" class="bm-el-pron">({{ bn.transliteration }})</span>
            <button
              v-for="lid in splitLexicalIds(bn.lexicalEntry)"
              :key="lid"
              type="button"
              class="bm-el-syn bm-el-link"
              @click="openLexicon(lid)"
            >
              {{ lid }}
            </button>
          </div>
          <div v-if="bn.meaningEn || chineseMeaningText(bn)" class="bm-el-bn-meaning">
            <div v-if="bn.meaningEn">
              {{ bn.meaningEn }}
              <span v-if="bn.confidence && bn.confidence !== 'unknown'" class="bm-el-conf">({{ bn.confidence }})</span>
            </div>
            <div v-if="chineseMeaningText(bn)" class="bm-el-pron">{{ chineseMeaningText(bn) }}</div>
          </div>
          <div v-if="bn.firstReference || bn.exlbpIds?.length || bn.exlblIds?.length" class="bm-el-syns">
            <button
              v-if="bn.firstReference && bn.firstBookNo"
              type="button"
              class="bm-el-syn bm-el-link"
              @click="jumpToFirstOccurrence(bn)"
            >
              {{ store.t('First') }}: {{ bn.firstReference }}
            </button>
            <button
              v-for="pid in (bn.exlbpIds || [])"
              :key="pid"
              type="button"
              class="bm-el-syn bm-el-link"
              @click="openPerson(pid, bn.nameEn)"
            >
              {{ pid }}
            </button>
            <button
              v-for="lid in (bn.exlblIds || [])"
              :key="lid"
              type="button"
              class="bm-el-syn bm-el-link"
              @click="openLocation(lid, bn.nameEn)"
            >
              {{ lid }}
            </button>
          </div>
          <div v-if="bn.aliases?.length" class="bm-el-syns">
            <span class="bm-el-pron">{{ store.t('Also') }}:</span>
            <button
              v-for="(al, ai) in bn.aliases"
              :key="ai"
              type="button"
              class="bm-el-syn"
              :title="al.note || ''"
              @click="pickSynonym(al.nameEn)"
            >
              {{ al.nameEn }}
            </button>
          </div>
        </div>
        <div
          v-for="(entry, ei) in (englishLookupState.result?.entries || [])"
          :key="entry.lemma + ':' + entry.pos + ':' + ei"
          class="bm-el-entry"
        >
          <div class="bm-el-entry-head row items-baseline q-gutter-xs">
            <span class="bm-el-lemma">{{ entry.lemma }}</span>
            <q-btn flat dense round size="xs" icon="volume_up" class="bm-el-speak" @click="speak(entry.lemma)">
              <q-tooltip>{{ store.t('Pronounce') }}</q-tooltip>
            </q-btn>
            <span v-if="entry.pron" class="bm-el-pron">/{{ entry.pron }}/</span>
            <span class="bm-el-pos">{{ posLabel(entry.pos) }}</span>
            <span
              v-if="englishLookupState.result.cleaned && entry.lemma.toLowerCase() !== englishLookupState.result.cleaned.toLowerCase()"
              class="bm-el-from"
            >
              ← {{ englishLookupState.result.cleaned }}
            </span>
          </div>
          <ol class="bm-el-senses">
            <li v-for="(sense, si) in entry.senses" :key="si" class="bm-el-sense">
              <div class="bm-el-def">{{ sense.definition }}</div>
              <div v-for="(ex, xi) in (sense.examples || [])" :key="xi" class="bm-el-ex">“{{ ex }}”</div>
              <div v-if="sense.synonyms?.length" class="bm-el-syns">
                <button
                  v-for="syn in sense.synonyms"
                  :key="syn"
                  type="button"
                  class="bm-el-syn"
                  @click="pickSynonym(syn)"
                >
                  {{ syn }}
                </button>
              </div>
            </li>
          </ol>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  type BibleNameAlias,
  type BibleNameEntry,
  englishLookupState,
  hideEnglishLookup,
  lookupEnglishBack,
  lookupEnglishWord,
} from '../../composables/useEnglishLookup'
import { useAppStore } from '../../stores/appStore'
import { isGreekText, isHebrewText, speakText } from '../../utils/tts'
import { searchToolIds, toolLabel } from '../../utils/toolMenu'

const popupSearchTools = searchToolIds.filter((id) => id !== 'Verses')

const store = useAppStore()
const draft = ref('')
const inputEl = ref<HTMLInputElement | null>(null)

function speak(word: string) {
  void speakText(word, store.settings.english_accent, store.settings.chinese_accent)
}

function isSC(): boolean {
  return store.settings.ui_language === 'sc'
}

function chineseNameText(bn: BibleNameEntry): string {
  if (isSC()) return bn.nameSc || bn.nameTc || ''
  return bn.nameTc || bn.nameSc || ''
}

function chineseMeaningText(bn: BibleNameEntry): string {
  if (isSC()) return bn.meaningSc || bn.meaningTc || ''
  return bn.meaningTc || bn.meaningSc || ''
}

function chineseAliasText(al: BibleNameAlias): string {
  if (isSC()) return al.nameSc || al.nameTc || al.nameEn
  return al.nameTc || al.nameSc || al.nameEn
}

function splitLexicalIds(raw?: string): string[] {
  if (!raw) return []
  return raw.split(';').map((s) => s.trim()).filter(Boolean)
}

function openLexicon(id: string) {
  store.openInArea2('Lexicons', { query: id, label: `${store.t('Lexicon')}: ${id}` }, true)
  hideEnglishLookup()
}

function openWordStudy(query: string, label?: string) {
  store.openInArea2('WordStudy', { query, label: `${store.t('Word Study')}: ${label || query}` }, true)
  hideEnglishLookup()
}

function openPerson(id: string, label: string) {
  store.openInArea2('Characters', { query: id, label: label || id }, true)
  hideEnglishLookup()
}

function openLocation(id: string, label: string) {
  store.openInArea2('Locations', { query: id, label: label || id }, true)
  hideEnglishLookup()
}

function jumpToFirstOccurrence(bn: BibleNameEntry) {
  if (!bn.firstBookNo) return
  store.openInArea1(store.currentBible, bn.firstBookNo, bn.firstChapter || 1, bn.firstVerse || 1)
  hideEnglishLookup()
}

function posLabel(pos: string) {
  switch (pos) {
    case 'n': return 'noun'
    case 'v': return 'verb'
    case 'a': return 'adj'
    case 'r': return 'adv'
    default: return pos
  }
}

function submit() {
  const q = draft.value.trim()
  if (!q) return
  void lookupEnglishWord(q, { pushHistory: true })
}

function searchInBible() {
  const q = draft.value.trim()
  if (!q) return
  const bible = store.currentBible || store.settings.primary_bible || 'NET'
  store.openInArea2('Verses', {
    bible,
    query: q,
    label: `${store.t('Search')}: ${q.slice(0, 24)}`,
  }, true)
  hideEnglishLookup()
}

function searchInTool(id: string) {
  const q = draft.value.trim()
  if (!q) return
  store.openInArea2(id, {
    query: q,
    label: `${store.t(toolLabel[id] || id)}: ${q.slice(0, 24)}`,
  }, true)
  hideEnglishLookup()
}

function pickSynonym(word: string) {
  void lookupEnglishWord(word, { pushHistory: true })
}

watch(
  () => [englishLookupState.value.visible, englishLookupState.value.query] as const,
  async ([visible, query]) => {
    draft.value = query
    if (visible && !query) {
      await nextTick()
      inputEl.value?.focus()
    }
  },
)

function onOutsidePointerDown(ev: PointerEvent) {
  if (!englishLookupState.value.visible) return
  const target = ev.target as Element | null
  if (target?.closest('.bm-english-lookup, .bm-lookup-fab, .bm-el-tools-menu')) return
  hideEnglishLookup()
}

function onEscape(ev: KeyboardEvent) {
  if (ev.key === 'Escape' && englishLookupState.value.visible) {
    hideEnglishLookup()
  }
}

onMounted(() => {
  document.addEventListener('pointerdown', onOutsidePointerDown, true)
  window.addEventListener('keydown', onEscape, true)
})

onUnmounted(() => {
  document.removeEventListener('pointerdown', onOutsidePointerDown, true)
  window.removeEventListener('keydown', onEscape, true)
})
</script>

<style scoped>
.bm-english-lookup {
  position: fixed;
  z-index: 9500;
  width: min(92vw, 420px);
  max-height: min(62vh, 460px);
  display: flex;
  flex-direction: column;
  padding: 8px 10px;
}
.bm-english-lookup heb,
.bm-english-lookup grk {
  cursor: default;
}
.bm-el-morph {
  font-size: 0.84em;
  opacity: 0.85;
  padding: 1px 6px;
  border-radius: 4px;
  background: rgba(128, 128, 128, 0.16);
}
.bm-el-head {
  padding-bottom: 6px;
  border-bottom: 1px solid rgba(128, 128, 128, 0.25);
  flex-shrink: 0;
}
.bm-el-input {
  background: transparent;
  color: inherit;
  border: 1px solid rgba(128, 128, 128, 0.35);
  border-radius: 4px;
  padding: 2px 6px;
  font-size: 0.95em;
  outline: none;
  min-width: 0;
}
.bm-el-input:focus {
  border-color: var(--q-primary);
}
.bm-el-body {
  overflow-y: auto;
  padding-top: 6px;
  flex: 1 1 auto;
}
.bm-el-entry + .bm-el-entry {
  margin-top: 10px;
  padding-top: 8px;
  border-top: 1px solid rgba(128, 128, 128, 0.18);
}
.bm-el-lemma {
  font-weight: 700;
  font-size: 1.08em;
}
.bm-el-pron {
  opacity: 0.72;
  font-size: 0.9em;
}
.bm-el-pos {
  font-size: 0.78em;
  font-weight: 600;
  text-transform: uppercase;
  padding: 1px 5px;
  border-radius: 3px;
  background: rgba(128, 128, 128, 0.2);
}
.bm-el-from {
  font-size: 0.85em;
  opacity: 0.7;
  font-style: italic;
}
.bm-el-senses {
  margin: 4px 0 0 0;
  padding-left: 18px;
}
.bm-el-sense + .bm-el-sense {
  margin-top: 5px;
}
.bm-el-ex {
  font-style: italic;
  opacity: 0.78;
  font-size: 0.92em;
  margin-top: 2px;
}
.bm-el-syns {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 4px;
}
.bm-el-syn {
  border: 1px solid rgba(128, 128, 128, 0.35);
  background: transparent;
  color: inherit;
  border-radius: 10px;
  padding: 0 7px;
  font-size: 0.84em;
  cursor: pointer;
  line-height: 1.5;
}
.bm-el-syn:hover {
  border-color: var(--q-primary);
  color: var(--q-primary);
}
.bm-el-bname {
  background: rgba(184, 177, 88, 0.08);
  border-radius: 6px;
  padding: 6px 8px;
}
.bm-el-badge-bn {
  background: rgba(184, 177, 88, 0.28);
}
.bm-el-bn-orig {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 5px;
  margin-top: 2px;
}
.bm-el-bn-lexeme {
  font-size: 1.05em;
  font-weight: 600;
}
.bm-el-bn-meaning {
  margin-top: 3px;
}
.bm-el-conf {
  font-size: 0.85em;
  opacity: 0.68;
  font-style: italic;
}
.bm-el-link {
  border-color: rgba(184, 177, 88, 0.55);
}
</style>
