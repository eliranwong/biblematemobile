import { useAppStore } from '../stores/appStore'
import { lxxPartnerIds, wordIdSelector } from './lxxHighlight'

function paintPartners(raw: string, color: string) {
  for (const id of lxxPartnerIds(raw)) paint(wordIdSelector(id), color)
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

function paint(selector: string, color: string) {
  if (!selector) return
  document.querySelectorAll(selector).forEach((node) => {
    ;(node as HTMLElement).style.backgroundColor = color
  })
}

export function initOriginalHighlightListeners() {
  const store = useAppStore()

  const applyHighlight = (el: HTMLElement, active: boolean) => {
    const dark = !!store.settings.dark_mode
    let id = ''
    if (el.id && el.id.startsWith('w')) id = el.id.slice(1)
    let cl = ''
    let sn = ''
    let heb = ''
    el.classList.forEach((c) => {
      if (!cl && /^ch?\d+$/.test(c)) cl = c.slice(1)
      else if (!sn && /^GE?\d+$/.test(c)) sn = c.slice(1)
      else if (!heb && /^[HL]\d+$/.test(c)) heb = c
    })
    const strong = active ? (dark ? '#5d85fc' : '#E7EDFF') : ''
    paint(cl ? `.c${cl}` : '', active ? (dark ? '#d48f28' : 'PAPAYAWHIP') : '')
    paint(sn ? `.G${sn}` : '', strong)
    paint(heb ? `.${heb}` : '', strong)
    const wordColor = active ? (dark ? '#5a64b0' : '#C9CFFF') : ''
    paint(id ? wordSelector(id) : '', wordColor)
    paintPartners(el.id || id, wordColor)
  }

  const w = window as any
  w.hl1 = (id: string, cl: string, sn: string) => {
    const dark = !!store.settings.dark_mode
    paint(cl ? `.c${cl}` : '', dark ? '#d48f28' : 'PAPAYAWHIP')
    paint(sn ? `.G${sn}` : '', dark ? '#5d85fc' : '#E7EDFF')
    const wordColor = dark ? '#5a64b0' : '#C9CFFF'
    paint(id ? wordSelector(id) : '', wordColor)
    paintPartners(id, wordColor)
  }
  w.hl0 = (id: string, cl: string, sn: string) => {
    paint(cl ? `.c${cl}` : '', '')
    paint(sn ? `.G${sn}` : '', '')
    paint(id ? wordSelector(id) : '', '')
    paintPartners(id, '')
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
    const el = (e.target as HTMLElement)?.closest?.('heb[id], grk[id], en[id], zh[id], eng[class]') as HTMLElement | null
    if (!el || el.hasAttribute('onmouseover')) return
    if (e.relatedTarget && el.contains(e.relatedTarget as Node)) return
    applyHighlight(el, true)
  })

  document.addEventListener('mouseout', (e) => {
    const el = (e.target as HTMLElement)?.closest?.('heb[id], grk[id], en[id], zh[id], eng[class]') as HTMLElement | null
    if (!el || el.hasAttribute('onmouseout')) return
    if (e.relatedTarget && el.contains(e.relatedTarget as Node)) return
    applyHighlight(el, false)
  })
}
