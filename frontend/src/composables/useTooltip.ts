import { nextTick, ref } from 'vue'
import { callGo } from '../bridge/wails'
import { useAppStore } from '../stores/appStore'
import { lxxMinConf } from './lxxHighlight'

export type TooltipKind = 'note' | 'morph' | 'lex'

export const tooltipState = ref({
  visible: false,
  html: '',
  kind: 'lex' as TooltipKind,
  top: 0,
  left: 0,
  placed: false,
})

function tooltipKindFor(word: string): TooltipKind {
  if (word.startsWith('bn,')) return 'note'
  if (/^(wh|wl|w)\d+$/.test(word)) return 'morph'
  return 'lex'
}

type TooltipBox = { left: number; top: number; right: number; bottom: number; width: number; height: number }

// Place the card on the side of the word that can hold it, then keep it inside the window.
export function placeTooltip(
  anchor: TooltipBox,
  card: { width: number; height: number },
  view: { width: number; height: number },
  margin = 12,
) {
  const gap = 8
  const spaceBelow = view.height - anchor.bottom - margin
  const spaceAbove = anchor.top - margin
  let top = anchor.bottom + gap
  if (card.height > spaceBelow && spaceAbove > spaceBelow) {
    top = anchor.top - card.height - gap
  }
  let left = anchor.left + anchor.width / 2 - card.width / 2
  const maxLeft = view.width - card.width - margin
  if (left < margin) left = margin
  if (left > maxLeft) left = Math.max(margin, maxLeft)
  const maxTop = view.height - card.height - margin
  if (top < margin) top = margin
  if (top > maxTop) top = Math.max(margin, maxTop)
  return { top, left }
}

const cache = new Map<string, string>()
let hideTimer: any = null
let showTimer: any = null
let pinned = false
let tooltipBible = ''
let anchorEl: HTMLElement | null = null

function tooltipViewport() {
  const isPhone = window.innerWidth < 768
  return {
    width: window.innerWidth,
    height: isPhone ? window.innerHeight - 64 : window.innerHeight,
  }
}

function fitOpenTooltip() {
  if (!tooltipState.value.visible || !anchorEl?.isConnected) return
  const card = document.querySelector('.bm-word-tooltip') as HTMLElement | null
  if (!card) return
  const placed = placeTooltip(anchorEl.getBoundingClientRect(), card.getBoundingClientRect(), tooltipViewport())
  tooltipState.value = { ...tooltipState.value, ...placed, placed: true }
}

export function clearTooltipCache() {
  cache.clear()
}

export function tooltipBibleNow() {
  return tooltipBible
}

export async function showAnchoredTooltip(anchor: Element | null, html: string) {
  const el = anchor as HTMLElement | null
  if (!el || !html.trim()) return
  clearTimeout(hideTimer)
  clearTimeout(showTimer)
  anchorEl = el
  pinned = true
  const guess = placeTooltip(el.getBoundingClientRect(), { width: 340, height: 220 }, tooltipViewport())
  tooltipState.value = {
    visible: true,
    html,
    kind: 'note',
    top: guess.top,
    left: guess.left,
    placed: false,
  }
  await nextTick()
  requestAnimationFrame(() => fitOpenTooltip())
}

export function initTooltipListeners() {
  const store = useAppStore()

  const showForElement = async (el: HTMLElement) => {
    const word = el.getAttribute('data-word')
    if (!word) return
    const root = el.closest('[data-bm-bible]') as HTMLElement | null
    tooltipBible = root?.dataset.bmBible || ''

    const key = `${word}@${lxxMinConf(store.settings.lxx_pair_min_conf)}`
    let html = cache.get(key)
    if (!html) {
      const res = await callGo<{ description: string } | null>('GetTooltipData', word)
      if (!res || !res.description) return
      html = res.description
      cache.set(key, html)
    }

    anchorEl = el
    const guess = placeTooltip(el.getBoundingClientRect(), { width: 340, height: 260 }, tooltipViewport())
    tooltipState.value = {
      visible: true,
      html,
      kind: tooltipKindFor(word),
      top: guess.top,
      left: guess.left,
      placed: false,
    }
    await nextTick()
    requestAnimationFrame(() => fitOpenTooltip())
  }

  document.addEventListener('mouseover', (e) => {
    if (store.settings.hover_tooltip === false) return
    const target = (e.target as HTMLElement)?.closest?.('.tooltip-word') as HTMLElement | null
    if (!target) return
    clearTimeout(hideTimer)
    clearTimeout(showTimer)
    showTimer = setTimeout(() => showForElement(target), 180)
  })

  document.addEventListener('mouseout', (e) => {
    if (pinned) return
    const target = (e.target as HTMLElement)?.closest?.('.tooltip-word')
    if (!target) return
    clearTimeout(showTimer)
    hideTimer = setTimeout(() => {
      tooltipState.value.visible = false
    }, 320)
  })

  document.addEventListener('scroll', () => fitOpenTooltip(), true)
  window.addEventListener('resize', () => fitOpenTooltip())

  document.addEventListener('click', (e) => {
    const target = (e.target as HTMLElement)?.closest?.('.tooltip-word') as HTMLElement | null
    if (target?.hasAttribute('data-bm-lex')) return
    if (target) {
      pinned = true
      clearTimeout(hideTimer)
      showForElement(target)
    } else if (!(e.target as HTMLElement)?.closest?.('.tooltip-content')) {
      pinned = false
      tooltipState.value.visible = false
    }
  })
}

export function keepTooltipOpen() {
  clearTimeout(hideTimer)
}

export function scheduleTooltipHide() {
  if (pinned) return
  hideTimer = setTimeout(() => {
    tooltipState.value.visible = false
  }, 320)
}

export function hideTooltip() {
  pinned = false
  clearTimeout(showTimer)
  clearTimeout(hideTimer)
  tooltipState.value.visible = false
}
