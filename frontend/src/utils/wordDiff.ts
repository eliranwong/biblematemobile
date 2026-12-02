type Token = { kind: 'tag' | 'space' | 'word'; text: string }

function tokenize(html: string): Token[] {
  const tokens: Token[] = []
  for (const part of (html || '').split(/(<[^>]+>)/)) {
    if (!part) continue
    if (part.startsWith('<')) {
      tokens.push({ kind: 'tag', text: part })
      continue
    }
    for (const piece of part.split(/(\s+)/)) {
      if (!piece) continue
      if (/^\s+$/.test(piece)) {
        tokens.push({ kind: 'space', text: piece })
        continue
      }
      // A Chinese verse has no spaces. Compare those characters one by one.
      const bits = /[\u3400-\u9fff\uf900-\ufaff]/.test(piece)
        ? piece.match(/[\u3400-\u9fff\uf900-\ufaff]|[^\u3400-\u9fff\uf900-\ufaff]+/g) || [piece]
        : [piece]
      for (const bit of bits) tokens.push({ kind: 'word', text: bit })
    }
  }
  return tokens
}

function wordTexts(tokens: Token[]) {
  return tokens.filter((token) => token.kind === 'word').map((token) => token.text)
}

function changedWords(base: string[], other: string[]) {
  const n = base.length
  const m = other.length
  const dp: number[][] = Array.from({ length: n + 1 }, () => Array(m + 1).fill(0))
  for (let i = n - 1; i >= 0; i--) {
    for (let j = m - 1; j >= 0; j--) {
      dp[i][j] = base[i] === other[j] ? dp[i + 1][j + 1] + 1 : Math.max(dp[i + 1][j], dp[i][j + 1])
    }
  }
  const flags = Array(m).fill(false)
  let i = 0
  let j = 0
  while (i < n && j < m) {
    if (base[i] === other[j]) {
      i++
      j++
    } else if (dp[i + 1][j] >= dp[i][j + 1]) {
      i++
    } else {
      flags[j] = true
      j++
    }
  }
  while (j < m) flags[j++] = true
  return flags
}

export function wordDiff(baseHtml: string, otherHtml: string, wrap: (word: string) => string) {
  const otherTokens = tokenize(otherHtml)
  const other = wordTexts(otherTokens)
  if (!other.length) return otherHtml || ''
  const base = wordTexts(tokenize(baseHtml))
  // A long Chinese verse is one token per character. 500 by 500 still finishes
  // immediately, and a verse does not reach that size.
  if (base.length * other.length > 250000) return otherHtml
  const flags = changedWords(base, other)
  let word = 0
  let out = ''
  for (let i = 0; i < otherTokens.length; ) {
    const token = otherTokens[i]
    if (token.kind !== 'word') {
      out += token.text
      i++
      continue
    }
    if (!flags[word]) {
      out += token.text
      word++
      i++
      continue
    }
    let chunk = ''
    while (i < otherTokens.length && otherTokens[i].kind === 'word' && flags[word]) {
      chunk += otherTokens[i].text
      word++
      i++
    }
    out += wrap(chunk)
  }
  return out
}
