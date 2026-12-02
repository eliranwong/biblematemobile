import { ref } from 'vue'
import { callGo } from '../bridge/wails'
import { useAppStore } from '../stores/appStore'

export const tooltipState = ref({
  visible: false,
  html: '',
  top: 0,
  left: 0,
})

const cache = new Map<string, string>()
let hideTimer: any = null
let showTimer: any = null
let pinned = false
let tooltipBible = ''

export function tooltipBibleNow() {
  return tooltipBible
}

export function initTooltipListeners() {
  const store = useAppStore()

  const showForElement = async (el: HTMLElement) => {
    const word = el.getAttribute('data-word')
    if (!word) return
    const root = el.closest('[data-bm-bible]') as HTMLElement | null
    tooltipBible = root?.dataset.bmBible || ''

    let html = cache.get(word)
    if (!html) {
      const res = await callGo<{ description: string } | null>('GetTooltipData', word)
      if (!res || !res.description) return
      html = res.description
      cache.set(word, html)
    }

    const rect = el.getBoundingClientRect()
    const vw = window.innerWidth
    const vh = window.innerHeight
    const estW = 340
    const estH = 260

    let left = rect.left + rect.width / 2 - estW / 2
    if (left < 12) left = 12
    if (left + estW > vw - 12) left = vw - estW - 12

    let top = rect.bottom + 8
    if (top + estH > vh - 12 && rect.top > estH + 12) {
      top = rect.top - estH - 8
    }

    tooltipState.value = {
      visible: true,
      html,
      top: Math.max(12, top),
      left,
    }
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

  document.addEventListener('click', (e) => {
    const target = (e.target as HTMLElement)?.closest?.('.tooltip-word') as HTMLElement | null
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
