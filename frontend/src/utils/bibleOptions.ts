export const originalBibleOrder = ['AHGB', 'AHGB-Int', 'AHGB-Par', 'AHGB-Dis', 'AHGB-Lin']
export const lxxBibleOrder = ['ARLXX', 'ARLXX-a', 'ARLXX-Int', 'ARLXX-Int-a', 'ARLXX-Par', 'ARLXX-Par-a']

const legacyOriginal = new Set(['ORB', 'OIB', 'OPB', 'ODB', 'OLB', 'OHGB', 'OHGBi'])

const originalTextBibles = new Set([
  ...originalBibleOrder,
  ...lxxBibleOrder,
  'BHS5',
  'OGNT',
  ...legacyOriginal,
])

// renameBible maps a saved original-language name onto the reader that holds its text.
export function renameBible(name: string) {
  switch (name) {
    case 'ORB':
    case 'OHGB':
      return 'AHGB'
    case 'OIB':
    case 'OHGBi':
      return 'AHGB-Int'
    case 'OPB':
      return 'AHGB-Par'
    case 'ODB':
      return 'AHGB-Dis'
    case 'OLB':
      return 'AHGB-Lin'
    case 'LXX':
      return 'ARLXX'
    case 'LXX-a':
      return 'ARLXX-a'
    case 'LXX-int':
    case 'LXX-Int':
    case 'ARLXX-int':
      return 'ARLXX-Int'
    case 'LXX-int-a':
    case 'LXX-Int-a':
    case 'ARLXX-int-a':
      return 'ARLXX-Int-a'
    case 'ARLXX-par':
      return 'ARLXX-Par'
    case 'ARLXX-par-a':
      return 'ARLXX-Par-a'
    default:
      return name
  }
}

export function isSeptuagintReader(name: string) {
  switch (renameBible(name)) {
    case 'ARLXX':
    case 'ARLXX-a':
    case 'ARLXX-Int':
    case 'ARLXX-Int-a':
    case 'ARLXX-Par':
    case 'ARLXX-Par-a':
      return true
    default:
      return false
  }
}

// Books the Septuagint file contains beyond the Protestant canon.
// Book 76 is a 1 Esdras citation; that file stores the text at book 77.
const septuagintOnlyBooks = new Set([70, 73, 75, 76, 77, 79, 80, 81, 82, 83, 84, 87, 88, 89, 90, 91])

function septuagintCanon(name: string) {
  const named = renameBible(name)
  return isSeptuagintReader(named) || named.startsWith('ABT-LXX')
}

// bibleContainingBook keeps a citation on a Bible that has that book.
// A Septuagint reader has no New Testament. A Protestant Bible has no Baruch or Sirach.
export function bibleContainingBook(opts: {
  bible: string
  book: number
  installed: string[]
  primary?: string
  secondary?: string
}) {
  const named = renameBible(opts.bible || '')
  const installed = new Set((opts.installed || []).map((name) => renameBible(name)))
  const choose = (candidates: string[]) => {
    for (const name of candidates) {
      const next = renameBible(name)
      if (next && installed.has(next)) return next
    }
    return named
  }
  if (opts.book >= 40 && opts.book <= 66 && septuagintCanon(named)) {
    const primary = opts.primary && !septuagintCanon(opts.primary) ? opts.primary : ''
    const secondary = opts.secondary && !septuagintCanon(opts.secondary) ? opts.secondary : ''
    return choose([primary, secondary, 'NET', 'KJV', 'AHGB', ...installed].filter((name) => !!name && !septuagintCanon(name)))
  }
  if (septuagintOnlyBooks.has(opts.book) && !septuagintCanon(named)) {
    const greek = originalBibleOrder.includes(named)
    const order = greek
      ? ['ARLXX', 'ARLXX-Int', 'ARLXX-Par', 'ARLXX-a', 'ARLXX-Int-a', 'ARLXX-Par-a', 'ABT-LXX', 'ABT-LXX-L', 'ABT-LXX-a', 'ABT-LXX-L-a']
      : ['ABT-LXX', 'ABT-LXX-L', 'ABT-LXX-a', 'ABT-LXX-L-a', 'ARLXX', 'ARLXX-Int', 'ARLXX-Par', 'ARLXX-a', 'ARLXX-Int-a', 'ARLXX-Par-a']
    const extras = [...installed].filter((name) => septuagintCanon(name) && !order.includes(name))
    return choose([...order, ...extras])
  }
  return named
}

export function isOriginalChapterBible(name: string) {
  const named = renameBible(name)
  return originalBibleOrder.includes(named) || isSeptuagintReader(named)
}

export function septuagintAudioModule(name: string) {
  const named = renameBible(name).toLowerCase()
  if (named === 'lxx1' || named === 'lxx1i') return 'LXX'
  if (named === 'lxx2' || named === 'lxx2i') return 'LXX-a'
  if (!isSeptuagintReader(name)) return ''
  return named.endsWith('-a') ? 'LXX-a' : 'LXX'
}

export function isOriginalTextBible(name: string) {
  return originalTextBibles.has(renameBible(name || ''))
}
const originalGroupOrder = [...originalBibleOrder, ...lxxBibleOrder]

const originalBibleLabels: Record<string, string> = {
  AHGB: 'Accord Hebrew-Greek Bible (Reader Edition)',
  'AHGB-Int': 'Accord Hebrew-Greek Bible (Interlinear Edition)',
  'AHGB-Par': 'Accord Hebrew-Greek Bible (Parallel Edition)',
  'AHGB-Dis': 'Accord Hebrew-Greek Bible (Discourse Edition)',
  'AHGB-Lin': 'Accord Hebrew-Greek Bible (Linguistic Edition)',
  ARLXX: 'Accord Rahlfs Septuagint',
  'ARLXX-a': 'Accord Rahlfs Septuagint [alternate]',
  'ARLXX-Int': 'Accord Rahlfs Septuagint (Interlinear Edition)',
  'ARLXX-Int-a': 'Accord Rahlfs Septuagint [alternate] (Interlinear Edition)',
  'ARLXX-Par': 'Accord Rahlfs Septuagint (Parallel Edition)',
  'ARLXX-Par-a': 'Accord Rahlfs Septuagint [alternate] (Parallel Edition)',
}

export function chapterComparisonBibles(opts: {
  bibles: string[]
  mode?: string
  custom?: string[]
  active?: string
  primary?: string
  secondary?: string
}) {
  const installed = new Set(opts.bibles.map((name) => renameBible(name)))
  const unique = (list: Array<string | undefined>) => {
    const out: string[] = []
    for (const raw of list) {
      const name = raw ? renameBible(raw) : ''
      if (name && installed.has(name) && !out.includes(name)) out.push(name)
    }
    return out
  }
  if (opts.mode === 'custom') {
    const custom = unique(opts.custom || [])
    if (custom.length) {
      return opts.active && installed.has(opts.active) ? unique([opts.active, ...custom]) : custom
    }
  }
  const picked = unique([opts.active, opts.primary || 'NET', opts.secondary || 'KJV', 'AHGB-Int'])
  if (picked.length) return picked
  const first = [...installed][0]
  return first ? [first] : []
}

export function verseComparisonBibles(opts: {
  bibles: string[]
  mode?: string
  custom?: string[]
  active?: string
  primary?: string
}) {
  const installed = new Set(opts.bibles.map((name) => renameBible(name)))
  const unique = (list: Array<string | undefined>) => {
    const out: string[] = []
    for (const raw of list) {
      const name = raw ? renameBible(raw) : ''
      if (name && installed.has(name) && !out.includes(name)) out.push(name)
    }
    return out
  }
  if (opts.mode === 'custom') {
    const custom = unique(opts.custom || [])
    if (custom.length) return custom
  }
  return unique([opts.primary || 'NET', 'AHGB-Int', opts.active]).sort()
}

// searchableBible is the text a verse search reads. Each original reader searches
// its own file. BHS5 and OGNT are word recordings, so their text search uses AHGB.
export function searchableBible(bible: string, installed: string[], fallback = 'NET') {
  const named = renameBible(bible)
  if (originalBibleOrder.includes(named)) return named
  const target = bible === 'BHS5' || bible === 'OGNT' ? 'AHGB' : named
  if (originalBibleOrder.includes(target)) return target
  const pool = installed.filter((name) => !originalBibleOrder.includes(name) && !legacyOriginal.has(name))
  if (pool.includes(target)) return target
  if (pool.includes(fallback)) return fallback
  return pool[0] || fallback
}

export function readerTitle(bible: string) {
  const named = renameBible(bible)
  return originalBibleOrder.includes(named) ? named : 'Bible'
}

const readerCodes = new Set([...originalBibleOrder, ...lxxBibleOrder, 'BHS5', 'OGNT', ...legacyOriginal])

// activeTranslation is the Bible a study link should open. An original-language
// reader is not a searchable translation, so those links use the primary Bible.
export function activeTranslation(bible: string, primary = 'NET', installed: string[] = []) {
  const usable = (name: string) => {
    if (!name || readerCodes.has(name)) return false
    return installed.length === 0 || installed.includes(name)
  }
  if (usable(bible)) return bible
  if (usable(primary)) return primary
  return installed.find((name) => usable(name)) || primary || 'NET'
}

// bibleCode is the version abbreviation stored on a tab, bookmark, or history row.
// A grouped version menu once saved the whole group, which displayed as "[object Object]".
export function bibleCode(value: unknown): string {
  if (typeof value === 'string') return value.trim()
  if (!value || typeof value !== 'object') return ''
  const obj = value as { value?: unknown; options?: unknown }
  if (typeof obj.value === 'string' && obj.value.trim()) return obj.value.trim()
  if (Array.isArray(obj.options)) {
    for (const opt of obj.options) {
      const code = bibleCode(opt)
      if (code) return code
    }
  }
  return ''
}

export function optionCode(opt: unknown) {
  if (opt && typeof opt === 'object' && 'value' in opt) {
    const value = (opt as { value?: unknown }).value
    if (value != null && String(value) !== '') return String(value)
  }
  return opt == null ? '' : String(opt)
}

export function bibleOptionLabel(code: string, names: Record<string, string> = {}) {
  if (originalBibleLabels[code]) return `${code} — ${originalBibleLabels[code]}`
  const name = names[code]
  return name && name !== code ? `${code} — ${name}` : code
}

// bibleFullName is the Details.Title stored for an abbreviation.
// An empty result means that title is missing, so the caller shows the abbreviation.
export function bibleFullName(code: string, names: Record<string, string> = {}) {
  const named = renameBible(code)
  const name = (names[named] || names[code] || '').trim()
  if (!name || name === named || name === code) return ''
  return name
}

export function labeledBibleOptions(codes: string[], names: Record<string, string> = {}, needle = '') {
  const n = needle.trim().toLowerCase()
  return [...codes]
    .sort((a, b) => a.localeCompare(b))
    .filter((code) => !n || code.toLowerCase().includes(n) || bibleOptionLabel(code, names).toLowerCase().includes(n))
    .map((code) => ({ label: bibleOptionLabel(code, names), value: code }))
}

export type BibleSelectOption = {
  label: string
  value?: string
  header?: boolean
  disable?: boolean
}

// A flat list with heading rows. Quasar option groups showed only the two
// headings and would not select a version.
export function groupedBibleOptions(bibles: string[], names: Record<string, string> = {}, needle = ''): BibleSelectOption[] {
  const n = needle.trim().toLowerCase()
  const match = (code: string) => {
    if (!n) return true
    return code.toLowerCase().includes(n) || bibleOptionLabel(code, names).toLowerCase().includes(n)
  }
  const originals = originalGroupOrder.filter((c) => bibles.includes(c) && match(c))
  const translations = bibles.filter((c) => !originalGroupOrder.includes(c) && match(c)).sort()
  const out: BibleSelectOption[] = []
  if (originals.length) {
    out.push({ label: 'Original languages', header: true, disable: true })
    for (const c of originals) out.push({ label: bibleOptionLabel(c, names), value: c })
  }
  if (translations.length) {
    out.push({ label: 'Translations', header: true, disable: true })
    for (const c of translations) out.push({ label: bibleOptionLabel(c, names), value: c })
  }
  return out
}

// The closed book menu shows the short name. Typing still finds the full name,
// and the same book in English, Traditional Chinese, or Simplified Chinese.
export function bookHaystack(abbrev: Record<string, Record<string, string[]>> | undefined, id: number) {
  const parts = [String(id)]
  for (const names of Object.values(abbrev || {})) {
    const pair = names?.[String(id)]
    if (!pair) continue
    for (const name of pair) if (name) parts.push(name)
  }
  return parts.join('\n').toLowerCase()
}

export function bookMatches(abbrev: Record<string, Record<string, string[]>> | undefined, id: number, query: string) {
  const q = query.trim().toLowerCase()
  return !q || bookHaystack(abbrev, id).includes(q)
}

// The closed field keeps the short name. The open list adds the full name.
export function bookListLabel(short: string, full: string) {
  if (full && short && full !== short) return `${short} — ${full}`
  return short || full
}
