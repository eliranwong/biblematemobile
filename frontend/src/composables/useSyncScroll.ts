import { useAppStore } from '../stores/appStore'

let cleanupSync: (() => void) | null = null

export function setupSyncScrollForActiveTabs() {
  if (cleanupSync) {
    cleanupSync()
    cleanupSync = null
  }

  const store = useAppStore()
  if (!store.syncScrollEnabled) return

  const tab1 = store.activeArea1Tab
  const tab2 = store.activeArea2Tab
  if (!tab1 || !tab2) return

  setTimeout(() => {
    const area1 = document.querySelector(`.${tab1}_scroll`)
    const area2 = document.querySelector(`.${tab2}_scroll`)
    if (!area1 || !area2) return

    const scrollRoot1 = area1.querySelector('.q-scrollarea__container') as HTMLElement | null
    const scrollRoot2 = area2.querySelector('.q-scrollarea__container') as HTMLElement | null
    if (!scrollRoot1 || !scrollRoot2) return

    const verses1 = Array.from(area1.querySelectorAll(`.${tab1}_chapter vid`)) as HTMLElement[]
    const verses2 = Array.from(area2.querySelectorAll(`.${tab2}_chapter vid`)) as HTMLElement[]
    if (!verses1.length || !verses2.length) return

    const verses1Map = new Map(verses1.map((v) => [v.id, v]))
    const verses2Map = new Map(verses2.map((v) => [v.id, v]))

    let timer1: any
    let timer2: any
    let lastScroller: 'area1' | 'area2' | null = null

    function blockOf(verse: HTMLElement) {
      return verse.parentElement || verse
    }

    function getTopVerse(scrollRoot: HTMLElement, verses: HTMLElement[]) {
      const edge = scrollRoot.getBoundingClientRect().top + 8
      let topVerse = verses[0]
      for (let i = 0; i < verses.length; i++) {
        if (blockOf(verses[i]).getBoundingClientRect().top >= edge) {
          topVerse = verses[i - 1] || verses[0]
          break
        }
        topVerse = verses[i]
      }
      return topVerse
    }

    function alignVerse(scrollRoot: HTMLElement, verse: HTMLElement) {
      const delta = blockOf(verse).getBoundingClientRect().top - scrollRoot.getBoundingClientRect().top
      scrollRoot.scrollTop += delta
    }

    const onScroll1 = () => {
      if (lastScroller === 'area2') return
      clearTimeout(timer1)
      timer1 = setTimeout(() => {
        lastScroller = 'area1'
        const topVerse = getTopVerse(scrollRoot1, verses1)
        const target = topVerse ? verses2Map.get(topVerse.id) : null
        if (target) {
          alignVerse(scrollRoot2, target)
          setTimeout(() => { lastScroller = null }, 150)
        } else {
          lastScroller = null
        }
      }, 40)
    }

    const onScroll2 = () => {
      if (lastScroller === 'area1') return
      clearTimeout(timer2)
      timer2 = setTimeout(() => {
        lastScroller = 'area2'
        const topVerse = getTopVerse(scrollRoot2, verses2)
        const target = topVerse ? verses1Map.get(topVerse.id) : null
        if (target) {
          alignVerse(scrollRoot1, target)
          setTimeout(() => { lastScroller = null }, 150)
        } else {
          lastScroller = null
        }
      }, 40)
    }

    scrollRoot1.addEventListener('scroll', onScroll1)
    scrollRoot2.addEventListener('scroll', onScroll2)

    cleanupSync = () => {
      clearTimeout(timer1)
      clearTimeout(timer2)
      scrollRoot1.removeEventListener('scroll', onScroll1)
      scrollRoot2.removeEventListener('scroll', onScroll2)
    }
  }, 300)
}
