import { useAppStore } from '../stores/appStore'

let cleanupSync: (() => void) | null = null
let setupTimer: ReturnType<typeof setTimeout> | null = null
let setupGen = 0

export function setupSyncScrollForActiveTabs() {
  setupGen++
  const gen = setupGen

  if (setupTimer !== null) {
    clearTimeout(setupTimer)
    setupTimer = null
  }
  if (cleanupSync) {
    cleanupSync()
    cleanupSync = null
  }

  const store = useAppStore()
  if (!store.syncScrollEnabled) return

  const tab1 = store.activeArea1Tab
  const tab2 = store.activeArea2Tab
  if (!tab1 || !tab2) return

  setupTimer = setTimeout(() => {
    setupTimer = null
    if (gen !== setupGen) return
    if (!store.syncScrollEnabled) return
    if (store.activeArea1Tab !== tab1 || store.activeArea2Tab !== tab2) return

    const area1 = document.querySelector(`.${tab1}_scroll`)
    const area2 = document.querySelector(`.${tab2}_scroll`)
    if (!area1 || !area2) return

    const scrollRoot1 = area1.querySelector('.q-scrollarea__container') as HTMLElement | null
    const scrollRoot2 = area2.querySelector('.q-scrollarea__container') as HTMLElement | null
    if (!scrollRoot1 || !scrollRoot2) return

    const el1 = area1
    const el2 = area2
    const root1 = scrollRoot1
    const root2 = scrollRoot2

    function liveVerses(area: Element, tabId: string): HTMLElement[] {
      return Array.from(area.querySelectorAll(`.${tabId}_chapter vid`)) as HTMLElement[]
    }

    if (!liveVerses(el1, tab1).length || !liveVerses(el2, tab2).length) return

    let timer1: ReturnType<typeof setTimeout> | null = null
    let timer2: ReturnType<typeof setTimeout> | null = null
    let releaseTimer: ReturnType<typeof setTimeout> | null = null
    let ignoringArea: 'area1' | 'area2' | null = null

    function clearReleaseTimer() {
      if (releaseTimer !== null) {
        clearTimeout(releaseTimer)
        releaseTimer = null
      }
    }

    function isVisible(el: HTMLElement) {
      return el.isConnected && el.getClientRects().length > 0
    }

    function blockOf(verse: HTMLElement) {
      const parent = verse.parentElement
      if (parent && parent.tagName === 'VERSE' && window.getComputedStyle(parent).display !== 'inline') {
        return parent
      }
      return verse
    }

    function getTopVerse(scrollRoot: HTMLElement, verses: HTMLElement[]) {
      const edge = scrollRoot.getBoundingClientRect().top + 8
      let topVerse = verses[0]
      for (let i = 0; i < verses.length; i++) {
        const el = blockOf(verses[i])
        if (!isVisible(el)) continue
        if (el.getBoundingClientRect().top >= edge) {
          topVerse = verses[i - 1] || verses[0]
          break
        }
        topVerse = verses[i]
      }
      return topVerse
    }

    function alignVerse(targetArea: 'area1' | 'area2', targetRoot: HTMLElement, verse: HTMLElement) {
      const el = blockOf(verse)
      if (!isVisible(el) || !isVisible(targetRoot)) return
      const delta = el.getBoundingClientRect().top - targetRoot.getBoundingClientRect().top
      if (Math.abs(delta) < 1) return
      const before = targetRoot.scrollTop
      const maxTop = Math.max(0, targetRoot.scrollHeight - targetRoot.clientHeight)
      const next = Math.min(maxTop, Math.max(0, before + delta))
      if (Math.abs(next - before) < 1) return
      ignoringArea = targetArea
      clearReleaseTimer()
      targetRoot.scrollTop = next
      releaseTimer = setTimeout(() => {
        if (ignoringArea === targetArea) ignoringArea = null
        releaseTimer = null
      }, 220)
    }

    function syncFrom(sourceArea: 'area1' | 'area2') {
      if (!store.syncScrollEnabled) return
      const sourceRoot = sourceArea === 'area1' ? root1 : root2
      const targetRoot = sourceArea === 'area1' ? root2 : root1
      const targetArea: 'area1' | 'area2' = sourceArea === 'area1' ? 'area2' : 'area1'
      const sourceEl = sourceArea === 'area1' ? el1 : el2
      const targetEl = sourceArea === 'area1' ? el2 : el1
      const sourceTab = sourceArea === 'area1' ? tab1 : tab2
      const targetTab = sourceArea === 'area1' ? tab2 : tab1

      if (!isVisible(sourceRoot) || !isVisible(targetRoot)) return
      if (sourceRoot.scrollHeight <= sourceRoot.clientHeight) return

      const sourceVerses = liveVerses(sourceEl, sourceTab)
      const targetVerses = liveVerses(targetEl, targetTab)
      if (!sourceVerses.length || !targetVerses.length) return

      const topVerse = getTopVerse(sourceRoot, sourceVerses)
      if (!topVerse || !topVerse.id) return
      const targetVerse = targetVerses.find((v) => v.id === topVerse.id)
      if (!targetVerse) return

      alignVerse(targetArea, targetRoot, targetVerse)
    }

    const onInteract1 = () => {
      if (ignoringArea === 'area1') {
        ignoringArea = null
        clearReleaseTimer()
      }
    }

    const onInteract2 = () => {
      if (ignoringArea === 'area2') {
        ignoringArea = null
        clearReleaseTimer()
      }
    }

    const onScroll1 = () => {
      if (ignoringArea === 'area1') return
      if (timer1 !== null) clearTimeout(timer1)
      timer1 = setTimeout(() => {
        timer1 = null
        syncFrom('area1')
      }, 40)
    }

    const onScroll2 = () => {
      if (ignoringArea === 'area2') return
      if (timer2 !== null) clearTimeout(timer2)
      timer2 = setTimeout(() => {
        timer2 = null
        syncFrom('area2')
      }, 40)
    }

    scrollRoot1.addEventListener('scroll', onScroll1, { passive: true })
    scrollRoot2.addEventListener('scroll', onScroll2, { passive: true })
    scrollRoot1.addEventListener('wheel', onInteract1, { passive: true })
    scrollRoot2.addEventListener('wheel', onInteract2, { passive: true })
    scrollRoot1.addEventListener('pointerdown', onInteract1, { passive: true })
    scrollRoot2.addEventListener('pointerdown', onInteract2, { passive: true })
    scrollRoot1.addEventListener('touchstart', onInteract1, { passive: true })
    scrollRoot2.addEventListener('touchstart', onInteract2, { passive: true })

    cleanupSync = () => {
      if (timer1 !== null) clearTimeout(timer1)
      if (timer2 !== null) clearTimeout(timer2)
      clearReleaseTimer()
      scrollRoot1.removeEventListener('scroll', onScroll1)
      scrollRoot2.removeEventListener('scroll', onScroll2)
      scrollRoot1.removeEventListener('wheel', onInteract1)
      scrollRoot2.removeEventListener('wheel', onInteract2)
      scrollRoot1.removeEventListener('pointerdown', onInteract1)
      scrollRoot2.removeEventListener('pointerdown', onInteract2)
      scrollRoot1.removeEventListener('touchstart', onInteract1)
      scrollRoot2.removeEventListener('touchstart', onInteract2)
    }
  }, 300)
}
