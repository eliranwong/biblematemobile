// Book names for the search boxes that suggest a book as you type.
export function bookNameSuggestions(
  abbrev: Record<string, Record<string, string[]>> | undefined,
  lang: string,
  text: string,
  limit = 8,
): string[] {
  const q = text.trim().toLowerCase()
  if (q.length < 1 || q.includes(':::') || /[:.]/.test(q)) return []
  const langs = [lang || 'eng', 'eng', 'tc', 'sc'].filter((code, i, all) => code && all.indexOf(code) === i)
  const names: string[] = []
  const seen = new Set<string>()
  const add = (name: string) => {
    const trimmed = name.trim()
    const key = trimmed.toLowerCase()
    if (!trimmed || trimmed.startsWith('Book ') || seen.has(key)) return
    seen.add(key)
    names.push(trimmed)
  }
  for (const code of langs) {
    const table = abbrev?.[code]
    if (!table) continue
    const ids = Object.keys(table).map(Number).filter((id) => id > 0).sort((a, b) => a - b)
    for (const id of ids) {
      for (const name of table[String(id)] || []) add(name)
    }
  }
  if (names.some((name) => name.toLowerCase() === q)) return []
  const out: string[] = []
  for (const name of names) {
    if (!name.toLowerCase().startsWith(q)) continue
    out.push(name)
    if (out.length >= limit) break
  }
  return out
}
