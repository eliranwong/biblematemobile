export const originalBibleOrder = ['ORB', 'OIB', 'OPB', 'ODB', 'OLB']
export const lxxBibleOrder = ['LXX', 'LXX-a', 'LXX-int', 'LXX-int-a']
const originalGroupOrder = [...originalBibleOrder, ...lxxBibleOrder]

const originalBibleLabels: Record<string, string> = {
  ORB: 'Original Reader Bible',
  OIB: 'Original Interlinear Bible',
  OPB: 'Original Parallel Bible',
  ODB: 'Original Discourse Bible',
  OLB: 'Original Linguistic Bible',
  LXX: 'Septuagint (LXX)',
  'LXX-a': 'Septuagint Alternate (LXX-a)',
  'LXX-int': 'Septuagint Interlinear (LXX-int)',
  'LXX-int-a': 'Septuagint Interlinear Alternate (LXX-int-a)',
}

export function chapterComparisonBibles(opts: {
  bibles: string[]
  mode?: string
  custom?: string[]
  active?: string
  primary?: string
  secondary?: string
}) {
  const installed = new Set(opts.bibles.filter((name) => !originalBibleOrder.includes(name)))
  const unique = (list: Array<string | undefined>) => {
    const out: string[] = []
    for (const name of list) {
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
  const picked = unique([opts.active, opts.primary || 'NET', opts.secondary || 'KJV', 'OHGBi'])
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
  const installed = new Set(opts.bibles)
  const unique = (list: Array<string | undefined>) => {
    const out: string[] = []
    for (const name of list) {
      if (name && installed.has(name) && !out.includes(name)) out.push(name)
    }
    return out
  }
  if (opts.mode === 'custom') {
    const custom = unique(opts.custom || [])
    if (custom.length) return custom
  }
  return unique([opts.primary || 'NET', 'OHGBi', opts.active]).sort()
}

// searchableBible is the translation a verse search can query. Original readers
// display ORB, OIB, OPB, ODB, and OLB, whose words live in OHGB or OHGBi.
export function searchableBible(bible: string, installed: string[], fallback = 'NET') {
  const mapped: Record<string, string> = {
    OIB: 'OHGBi',
    ORB: 'OHGB',
    OPB: 'OHGB',
    ODB: 'OHGB',
    OLB: 'OHGB',
    BHS5: 'OHGB',
    OGNT: 'OHGB',
  }
  const target = mapped[bible] || bible
  if (installed.includes(target) && !originalBibleOrder.includes(target)) return target
  if (installed.includes(fallback) && !originalBibleOrder.includes(fallback)) return fallback
  return installed.find((name) => !originalBibleOrder.includes(name)) || fallback
}

export function readerTitle(bible: string) {
  return originalBibleOrder.includes(bible) ? bible : 'Bible'
}

const readerCodes = new Set([...originalBibleOrder, ...lxxBibleOrder, 'BHS5', 'OGNT'])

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
