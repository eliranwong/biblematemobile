import { nextTick, ref } from 'vue'
import { callGo } from '../bridge/wails'
import { placeTooltip } from './useTooltip'
import { selectionForLookup } from './useBibleEvents'
import { isChineseText, isGreekText, isHebrewText } from '../utils/tts'

export interface BibleNameAlias {
  nameEn: string
  nameTc?: string
  nameSc?: string
  note?: string
}

export interface BibleNameEntry {
  lexicalEntry?: string
  testament: string
  lexeme: string
  script?: string
  transliteration?: string
  nameEn: string
  nameTc?: string
  nameSc?: string
  category?: string
  meaningEn?: string
  meaningTc?: string
  meaningSc?: string
  confidence?: string
  firstBookNo?: number
  firstBook?: string
  firstChapter?: number
  firstVerse?: number
  firstReference?: string
  occCount?: number
  exlbpIds?: string[]
  exlblIds?: string[]
  aliases?: BibleNameAlias[]
}

export interface WordNetSense {
  definition: string
  examples?: string[]
  synonyms?: string[]
}

export interface WordNetEntry {
  lemma: string
  pos: string
  pron?: string
  senses: WordNetSense[]
}

export interface WordNetLookupResult {
  query: string
  cleaned: string
  entries: WordNetEntry[]
  bibleNames?: BibleNameEntry[]
  missing?: boolean
}

export interface ChineseMoedictDef {
  pos?: string
  def: string
  examples?: string[]
  synonyms?: string[]
  antonyms?: string[]
}

export interface ChineseMoedictEntry {
  trad: string
  simp: string
  pinyin?: string
  bopomofo?: string
  defs: ChineseMoedictDef[]
}

export interface ChineseCedictEntry {
  trad: string
  simp: string
  pinyin?: string
  defs: string[]
}

export interface ChineseLookupResult {
  query: string
  cleaned: string
  moedict: ChineseMoedictEntry[]
  cedict: ChineseCedictEntry[]
  bibleNames?: BibleNameEntry[]
  missing?: boolean
}

export interface OriginalPrefix {
  word: string
  lexeme?: string
  transliteration?: string
  gloss?: string
  morphology?: string
  lexicalEntry?: string
}

export interface OriginalWordEntry {
  language: 'hebrew' | 'greek'
  word: string
  lexeme: string
  transliteration?: string
  pronunciation?: string
  gloss?: string
  interlinear?: string
  chineseGloss?: string
  lexicalIds?: string[]
  morphologies?: string[]
  sources?: string[]
  occCount: number
  matchedAs?: string
}

export interface OriginalLookupResult {
  query: string
  cleaned: string
  language: 'hebrew' | 'greek' | ''
  prefixes?: OriginalPrefix[]
  entries: OriginalWordEntry[]
  missing?: boolean
}

type AnchorBox = { left: number; top: number; right: number; bottom: number; width: number; height: number }

export const englishLookupState = ref({
  visible: false,
  placed: false,
  loading: false,
  mode: 'en' as 'en' | 'zh' | 'orig',
  query: '',
  top: 64,
  left: 16,
  result: null as WordNetLookupResult | null,
  zhResult: null as ChineseLookupResult | null,
  origResult: null as OriginalLookupResult | null,
  history: [] as string[],
})

let lastAnchor: AnchorBox | null = null
let lookupSeq = 0

function defaultAnchor(): AnchorBox {
  const w = window.innerWidth
  const h = window.innerHeight
  const x = Math.round(w / 2)
  const y = Math.round(Math.min(140, h * 0.22))
  return { left: x - 1, top: y, right: x + 1, bottom: y + 20, width: 2, height: 20 }
}

function fitEnglishLookup() {
  if (!englishLookupState.value.visible) return
  const card = document.querySelector('.bm-english-lookup') as HTMLElement | null
  const anchor = lastAnchor || defaultAnchor()
  const rect = card?.getBoundingClientRect()
  const placed = placeTooltip(
    anchor,
    { width: rect?.width || 380, height: rect?.height || 260 },
    { width: window.innerWidth, height: window.innerHeight },
  )
  englishLookupState.value.top = placed.top
  englishLookupState.value.left = placed.left
  englishLookupState.value.placed = true
}

export function hideEnglishLookup() {
  lookupSeq++
  englishLookupState.value.visible = false
  englishLookupState.value.placed = false
  englishLookupState.value.loading = false
}

export async function lookupEnglishWord(word: string, opts?: { pushHistory?: boolean; keepHistory?: boolean; anchor?: AnchorBox | null }) {
  const seq = ++lookupSeq
  if (opts?.anchor !== undefined) {
    lastAnchor = opts.anchor
  }
  const trimmed = word.trim()
  const prev = englishLookupState.value.query.trim()
  if (opts?.pushHistory && prev && prev.toLowerCase() !== trimmed.toLowerCase()) {
    englishLookupState.value.history = [...englishLookupState.value.history.slice(-19), prev]
  } else if (!opts?.pushHistory && !opts?.keepHistory) {
    englishLookupState.value.history = []
  }

  const orig = isHebrewText(trimmed) || isGreekText(trimmed)
  const zh = !orig && isChineseText(trimmed)
  const anchor = lastAnchor || defaultAnchor()
  const guess = placeTooltip(anchor, { width: 380, height: 260 }, { width: window.innerWidth, height: window.innerHeight })
  englishLookupState.value.mode = orig ? 'orig' : zh ? 'zh' : 'en'
  englishLookupState.value.query = trimmed
  englishLookupState.value.visible = true
  englishLookupState.value.top = guess.top
  englishLookupState.value.left = guess.left
  englishLookupState.value.placed = false

  if (!trimmed) {
    englishLookupState.value.loading = false
    englishLookupState.value.result = null
    englishLookupState.value.zhResult = null
    englishLookupState.value.origResult = null
    await nextTick()
    fitEnglishLookup()
    return
  }

  englishLookupState.value.loading = true
  try {
    if (orig) {
      const res = await callGo<OriginalLookupResult>('LookupOriginalWord', trimmed)
      if (seq !== lookupSeq) return
      englishLookupState.value.origResult = res || { query: trimmed, cleaned: trimmed, language: isHebrewText(trimmed) ? 'hebrew' : 'greek', entries: [] }
      englishLookupState.value.result = null
      englishLookupState.value.zhResult = null
    } else if (zh) {
      const res = await callGo<ChineseLookupResult>('LookupChineseWord', trimmed)
      if (seq !== lookupSeq) return
      englishLookupState.value.zhResult = res || { query: trimmed, cleaned: trimmed, moedict: [], cedict: [] }
      englishLookupState.value.result = null
      englishLookupState.value.origResult = null
    } else {
      const res = await callGo<WordNetLookupResult>('LookupEnglishWord', trimmed)
      if (seq !== lookupSeq) return
      englishLookupState.value.result = res || { query: trimmed, cleaned: trimmed, entries: [] }
      englishLookupState.value.zhResult = null
      englishLookupState.value.origResult = null
    }
  } catch {
    if (seq !== lookupSeq) return
    if (orig) {
      englishLookupState.value.origResult = { query: trimmed, cleaned: trimmed, language: isHebrewText(trimmed) ? 'hebrew' : 'greek', entries: [] }
      englishLookupState.value.result = null
      englishLookupState.value.zhResult = null
    } else if (zh) {
      englishLookupState.value.zhResult = { query: trimmed, cleaned: trimmed, moedict: [], cedict: [] }
      englishLookupState.value.result = null
      englishLookupState.value.origResult = null
    } else {
      englishLookupState.value.result = { query: trimmed, cleaned: trimmed, entries: [] }
      englishLookupState.value.zhResult = null
      englishLookupState.value.origResult = null
    }
  } finally {
    if (seq === lookupSeq) {
      englishLookupState.value.loading = false
      await nextTick()
      fitEnglishLookup()
    }
  }
}

export function lookupEnglishBack() {
  const hist = englishLookupState.value.history
  if (!hist.length) return
  const prev = hist[hist.length - 1]
  englishLookupState.value.history = hist.slice(0, -1)
  void lookupEnglishWord(prev, { keepHistory: true, anchor: lastAnchor })
}

export function triggerEnglishLookup(fallbackAnchorEl?: Element | null) {
  const picked = selectionForLookup()
  let anchor: AnchorBox | null = null
  if (picked.rect) {
    anchor = {
      left: picked.rect.left,
      top: picked.rect.top,
      right: picked.rect.right,
      bottom: picked.rect.bottom,
      width: picked.rect.width,
      height: picked.rect.height,
    }
  } else if (fallbackAnchorEl) {
    const r = fallbackAnchorEl.getBoundingClientRect()
    if (r.width > 0 || r.height > 0) {
      anchor = { left: r.left, top: r.top, right: r.right, bottom: r.bottom, width: r.width, height: r.height }
    }
  }
  void lookupEnglishWord(picked.text, { pushHistory: false, anchor })
}
