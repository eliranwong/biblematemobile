import { useAppStore } from '../stores/appStore'
import { lxxPartnerIds, wordIdSelector } from './lxxHighlight'

function paintPartners(raw: string, color: string, text?: string) {
  for (const id of lxxPartnerIds(raw)) paint(wordIdSelector(id), color, text)
}

function wordSelector(id: string) {
  let selector = `[id="w${id}"]`
  if (/^\d+$/.test(id)) {
    const padded = id.padStart(6, '0')
    const unpadded = String(parseInt(id, 10))
    if (padded !== unpadded) selector = `[id="w${padded}"], [id="w${unpadded}"]`
  } else if (/^l\d+$/.test(id)) {
    const digits = id.slice(1)
    const padded = digits.padStart(6, '0')
    const unpadded = String(parseInt(digits, 10))
    if (padded !== unpadded) selector = `[id="wl${padded}"], [id="wl${unpadded}"]`
  }
  return selector
}

function clauseColor(dark: boolean) {
  return dark ? '#5a64b0' : 'PAPAYAWHIP'
}

function paint(selector: string, color: string, text?: string) {
  if (!selector) return
  document.querySelectorAll(selector).forEach((node) => {
    const el = node as HTMLElement
    el.style.backgroundColor = color
    if (text !== undefined) el.style.color = text
  })
}

// The hovered word uses the same chip as a verse-search hit.
function wordMark(dark: boolean, active: boolean) {
  if (!active) return { bg: '', ink: '' }
  if (!dark) return { bg: '#C9CFFF', ink: '' }
  return { bg: '#f9a8d4', ink: '#1f2937' }
}

// clauseSelector joins a clause class to its clause panel.
// AHGB uses c and ch. The Septuagint uses cl, and the panel id is c plus the same number.
function clauseSelector(token: string) {
  const marked = /^(cl|ch|c)(\d+)$/.exec(token)
  if (!marked) return ''
  if (marked[1] === 'cl') return `.cl${marked[2]}, #c${marked[2]}`
  return `.${marked[1]}${marked[2]}`
}

function clauseArgument(cl: string) {
  if (!cl) return ''
  if (/^l\d+$/.test(cl)) return `.c${cl}, #c${cl.slice(1)}`
  return `.c${cl}`
}

function highlightTarget(target: EventTarget | null) {
  const node = target as HTMLElement | null
  if (!node?.closest) return null
  const word = node.closest('heb[id], grk[id], en[id], zh[id], eng[class]') as HTMLElement | null
  if (word) return word
  return node.closest('cl[id]') as HTMLElement | null
}

export function initOriginalHighlightListeners() {
  const store = useAppStore()

  const applyHighlight = (el: HTMLElement, active: boolean) => {
    const dark = !!store.settings.dark_mode
    if (el.tagName === 'CL') {
      const n = /^c(\d+)$/.exec(el.id || '')
      paint(n ? `.cl${n[1]}, #c${n[1]}` : '', active ? (clauseColor(dark)) : '')
      return
    }
    let id = ''
    if (el.id && el.id.startsWith('w')) id = el.id.slice(1)
    let cl = ''
    let sn = ''
    let heb = ''
    el.classList.forEach((c) => {
      if (!cl && /^(?:cl|ch|c)\d+$/.test(c)) cl = c
      else if (!sn && /^GE?\d+$/.test(c)) sn = c.slice(1)
      else if (!heb && /^[HL]\d+$/.test(c)) heb = c
    })
    const strong = active ? (dark ? '#5d85fc' : '#E7EDFF') : ''
    paint(clauseSelector(cl), active ? (clauseColor(dark)) : '')
    paint(sn ? `.G${sn}` : '', strong)
    paint(heb ? `.${heb}` : '', strong)
    const word = wordMark(dark, active)
    paint(id ? wordSelector(id) : '', word.bg, word.ink)
    paintPartners(el.id || id, word.bg, word.ink)
  }

  const w = window as any
  w.hl1 = (id: string, cl: string, sn: string) => {
    const dark = !!store.settings.dark_mode
    paint(clauseArgument(cl), clauseColor(dark))
    paint(sn ? `.G${sn}` : '', dark ? '#5d85fc' : '#E7EDFF')
    const word = wordMark(dark, true)
    paint(id ? wordSelector(id) : '', word.bg, word.ink)
    paintPartners(id, word.bg, word.ink)
  }
  w.hl0 = (id: string, cl: string, sn: string) => {
    paint(clauseArgument(cl), '')
    paint(sn ? `.G${sn}` : '', '')
    paint(id ? wordSelector(id) : '', '', '')
    paintPartners(id, '', '')
  }

  document.addEventListener('click', (e) => {
    const wlex = (e.target as HTMLElement)?.closest?.('wlex') as HTMLElement | null
    if (!wlex) return
    const ref = wlex.closest('ref')
    if (ref?.hasAttribute('onclick')) return
    let sn = wlex.getAttribute('data-sn') || ''
    if (!sn) {
      const word = wlex.closest('.int')?.querySelector('heb[class], grk[class]')
      word?.classList.forEach((c) => {
        if (!sn && /^[HGL]\d+$/.test(c)) sn = c
      })
    }
    if (sn && window.emitEvent) {
      window.emitEvent('lex', [sn])
      e.preventDefault()
    }
  })

  document.addEventListener('mouseover', (e) => {
    const el = highlightTarget(e.target)
    if (!el || el.hasAttribute('onmouseover')) return
    if (e.relatedTarget && el.contains(e.relatedTarget as Node)) return
    applyHighlight(el, true)
  })

  document.addEventListener('mouseout', (e) => {
    const el = highlightTarget(e.target)
    if (!el || el.hasAttribute('onmouseout')) return
    if (e.relatedTarget && el.contains(e.relatedTarget as Node)) return
    applyHighlight(el, false)
  })
}
