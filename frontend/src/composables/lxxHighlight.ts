import { isOriginalTextBible, isSeptuagintReader, renameBible } from '../utils/bibleOptions'

export interface LXXPair {
  hebrew: number
  greek: number
  hebrewWord?: string
  greekWord?: string
}

export interface LXXAlignRow {
  kind: string
  hebrewId: number
  hebrew: string
  hebrewGloss: string
  greekIds: number[]
  greek: string[]
  greekGloss: string[]
}

export interface LXXMappedVerse {
  chapter: number
  verse: number
}

type Stored = { conf: number; pairs: LXXPair[] }

const chapters = new Map<string, Stored>()
let activeConf = 50
const partners = new Map<string, string[]>()
const partnerWords = new Map<string, string[]>()

export function lxxMinConf(value: unknown) {
  const n = Number(value)
  if (!Number.isFinite(n) || n <= 0) return 50
  return Math.min(97, Math.max(30, Math.round(n)))
}

export function isLXXBible(name: string) {
  const n = (name || '').toUpperCase()
  return isSeptuagintReader(name) || n.startsWith('LXX') || n.startsWith('ABT-LXX')
}

export function isLXXAlternate(name: string) {
  return (name || '').toLowerCase().endsWith('-a')
}

export function setLXXPairs(book: number, chapter: number, conf: number, pairs: LXXPair[]) {
  activeConf = conf
  chapters.set(`${book}:${chapter}`, { conf, pairs: pairs || [] })
  rebuild()
}

function rebuild() {
  const sets = new Map<string, Set<string>>()
  const words = new Map<string, string[]>()
  for (const stored of chapters.values()) {
    if (stored.conf !== activeConf) continue
    for (const pair of stored.pairs) {
      if (!pair.hebrew || !pair.greek) continue
      link(sets, `wh${pair.hebrew}`, `wl${pair.greek}`)
      link(sets, `wl${pair.greek}`, `wh${pair.hebrew}`)
      addWord(words, `wh${pair.hebrew}`, pair.greekWord || '')
      addWord(words, `wl${pair.greek}`, pair.hebrewWord || '')
    }
  }
  partners.clear()
  for (const [id, dest] of sets) partners.set(id, [...dest])
  partnerWords.clear()
  for (const [id, dest] of words) partnerWords.set(id, dest)
}

function addWord(words: Map<string, string[]>, id: string, word: string) {
  const text = word.trim()
  if (!text) return
  const list = words.get(id) || []
  if (!list.includes(text)) list.push(text)
  words.set(id, list)
}

export function decorateLXXWords(root: ParentNode | null, show: boolean) {
  if (!root) return
  root.querySelectorAll('.bm-lxx-partner').forEach((node) => node.remove())
  root.querySelectorAll('.bm-lxx-gap').forEach((node) => node.classList.remove('bm-lxx-gap'))
  if (!show) return
  root.querySelectorAll('[id^="wh"], [id^="wl"]').forEach((node) => {
    const el = node as HTMLElement
    const id = canonicalWordId(el.id)
    if (!id) return
    const mapped = partnerWords.get(id) || []
    if (!mapped.length) {
      el.classList.add('bm-lxx-gap')
      return
    }
    const span = document.createElement('span')
    // A Hebrew word's partner is Greek. A Septuagint word's partner is Hebrew.
    span.className = 'bm-lxx-partner ' + (id.startsWith('wh') ? 'is-greek' : 'is-hebrew')
    span.textContent = mapped.join(' ')
    el.insertAdjacentElement('afterend', span)
  })
}

function link(sets: Map<string, Set<string>>, from: string, to: string) {
  let dest = sets.get(from)
  if (!dest) {
    dest = new Set()
    sets.set(from, dest)
  }
  dest.add(to)
}

export function lxxPartnerIds(raw: string) {
  const id = canonicalWordId(raw)
  if (!id) return []
  return partners.get(id) || []
}

export function canonicalWordId(raw: string) {
  const id = (raw || '').trim()
  let prefix = ''
  let digits = ''
  if (/^wh\d+$/i.test(id)) {
    prefix = 'wh'
    digits = id.slice(2)
  } else if (/^wl\d+$/i.test(id)) {
    prefix = 'wl'
    digits = id.slice(2)
  } else if (/^h\d+$/i.test(id)) {
    prefix = 'wh'
    digits = id.slice(1)
  } else if (/^l\d+$/i.test(id)) {
    prefix = 'wl'
    digits = id.slice(1)
  } else {
    return ''
  }
  const n = parseInt(digits, 10)
  if (!Number.isFinite(n) || n < 1) return ''
  return prefix + String(n)
}

export interface RevGloss {
  id: string
  word: string
}

const originalGlossBibles = new Set(['AHGB', 'ARLXX', 'ARLXX-a'])

export function decorateReverseInterlinear(root: ParentNode | null, words: RevGloss[] | null, show: boolean, onlyBible?: string) {
  if (!root) return
  if (!onlyBible) root.querySelectorAll('gloss.bm-rev').forEach((node) => node.remove())
  if (!show) return
  const forms = new Map<string, string>()
  for (const item of words || []) {
    const text = (item.word || '').trim()
    if (item.id && text) forms.set(item.id, text)
  }
  const scopes: { el: Element; english: boolean }[] = []
  const wanted = onlyBible ? renameBible(onlyBible) : ''
  const consider = (el: Element) => {
    if (!el.classList.contains('bm-chapter')) return
    const named = renameBible(el.getAttribute('data-bm-bible') || '')
    if (wanted && named !== wanted) return
    const english = originalGlossBibles.has(named)
    if (!english) {
      if (el.getAttribute('data-bm-original') === '1') return
      if (isOriginalTextBible(named)) return
    }
    scopes.push({ el, english })
  }
  if (root instanceof Element) consider(root)
  root.querySelectorAll('.bm-chapter').forEach((el) => consider(el))
  for (const scope of scopes) {
    scope.el.querySelectorAll('gloss.bm-rev').forEach((node) => node.remove())
    if (!forms.size) continue
    scope.el.querySelectorAll('[id^="w"]').forEach((node) => {
      const el = node as HTMLElement
      const tagged = reverseWordId(el.id)
      if (!tagged) return
      const form = forms.get(tagged.id)
      if (!form) return
      const gloss = document.createElement('gloss')
      gloss.className = scope.english ? 'bm-rev bm-rev-en' : 'bm-rev ' + (tagged.hebrew ? 'bm-rev-heb' : 'bm-rev-grk')
      gloss.textContent = form
      el.insertAdjacentElement('afterend', gloss)
    })
  }
}

function reverseWordId(raw: string) {
  const id = (raw || '').trim()
  const prefixed = /^(wh|wl)(\d+)$/i.exec(id)
  if (prefixed) {
    const kind = prefixed[1].toLowerCase()
    return { id: kind + String(parseInt(prefixed[2], 10)), hebrew: kind === 'wh' }
  }
  const nt = /^w(\d+)$/i.exec(id)
  if (!nt) return null
  return { id: 'w' + String(parseInt(nt[1], 10)), hebrew: false }
}

export function wordIdSelector(full: string) {
  const id = canonicalWordId(full)
  if (!id) return ''
  const prefix = id.startsWith('wl') ? 'wl' : 'wh'
  const n = id.slice(prefix.length)
  const padded = n.padStart(6, '0')
  if (padded !== n) return `[id="${prefix}${padded}"], [id="${prefix}${n}"]`
  return `[id="${prefix}${n}"]`
}
