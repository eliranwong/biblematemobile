import { defineStore } from 'pinia'
import { Dark, setCssVar } from 'quasar'
import { callGo } from '../bridge/wails'
import { activeTranslation, bibleCode, originalBibleOrder, renameBible } from '../utils/bibleOptions'

export interface AgentQuote {
  label: string
  text: string
}

export interface TabItem {
  id: string
  label: string
  title: string // e.g. 'Bible', 'Commentary', 'Agents', 'API'
  bible?: string
  b: number
  c: number
  v: number
  query?: string
  workspace?: { cols: number; panels: unknown[] }
}

export interface NavSpot {
  area: 1 | 2
  id: string
  title: string
  label: string
  bible?: string
  b: number
  c: number
  v: number
  query?: string
}

const defaultTabKey: Record<string, string> = {
  Bible: 'Bible Translation',
  AHGB: 'Accord Hebrew-Greek Bible (Reader Edition)',
  'AHGB-Int': 'Accord Hebrew-Greek Bible (Interlinear Edition)',
  'AHGB-Par': 'Accord Hebrew-Greek Bible (Parallel Edition)',
  'AHGB-Dis': 'Accord Hebrew-Greek Bible (Discourse Edition)',
  'AHGB-Lin': 'Accord Hebrew-Greek Bible (Linguistic Edition)',
  Commentary: 'Commentary',
  Morphology: 'Morphology',
  Xrefs: 'Cross-references',
  Treasury: 'Treasury',
  CompareChapter: 'Chapter Comparison',
  MultiTool: 'Multi-Tool Workspace',
  Notes: 'Notes',
  Notepad: 'Notepad',
  Indexes: 'Verse Indexes',
  BookIndex: 'Book Indexes',
  ChapterIndex: 'Chapter Indexes',
  Summary: 'Chapter Summary',
  Analysis: 'Book Analysis',
  Books: 'Books',
  Chronology: 'Bible Chronology',
  Timelines: 'Bible Timelines',
  ReadingPlan: 'Bible Reading Plan',
  Audio: 'Bible Audio',
  Podcast: 'Bible Podcast',
  Verses: 'Verses',
  Lexicons: 'Lexicons',
  Dictionaries: 'Dictionaries',
  Encyclopedias: 'Encyclopedia',
  Topics: 'Topics',
  Characters: 'Characters',
  Locations: 'Locations',
  Maps: 'Maps',
  Journey: 'Journey',
  Names: 'Names',
  Relationships: 'Relationships',
  Promises: 'Promises',
  Parallels: 'Parallels',
  API: 'API Query Console',
  Study: 'Introduction',
  Parousia: 'Parousia',
  Agents: 'BibleMate Agents',
}

function highestTabNumber(tabs: { id: string }[], prefix: string) {
  let n = 0
  for (const tab of tabs) {
    if (!tab.id?.startsWith(prefix)) continue
    const value = Number(tab.id.slice(prefix.length))
    if (value > n) n = value
  }
  return n
}

// Saved tabs can share an id after one is closed. Quasar then shows the first
// pane with that id, so a new Agents tab can display whichever tool already
// owned the id.
function assignUniqueTabIds(tabs: TabItem[], prefix: string) {
  const seen = new Set<string>()
  let n = highestTabNumber(tabs, prefix)
  for (const tab of tabs) {
    if (!tab.id || seen.has(tab.id)) {
      n += 1
      tab.id = `${prefix}${n}`
    }
    seen.add(tab.id)
  }
  return n
}

export const useAppStore = defineStore('app', {
  state: () => ({
    ready: false,
    mediaBaseURL: '',
    settings: {} as Record<string, any>,
    resources: {
      bibles: [] as string[],
      bible_names: {} as Record<string, string>,
      clauses: [] as string[],
      clauses_lxx: [] as string[],
      clauses_lxx_a: [] as string[],
      commentaries: [] as string[],
      commentary_names: {} as Record<string, string>,
      lexicons: [] as string[],
      books: [] as string[],
      topics: {} as Record<string, string>,
      dictionaries: {} as Record<string, string>,
      encyclopedias: {} as Record<string, string>,
      audio: [] as string[],
      podcasts: [] as string[],
      data_dir: '',
      data_available: false,
    },
    translations: {
      eng: {} as Record<string, string>,
      tc: {} as Record<string, string>,
      sc: {} as Record<string, string>,
    },
    booksData: {
      abbrev: {} as Record<string, Record<string, string[]>>,
      chapters: {} as Record<string, number>,
      verses: {} as Record<string, Record<string, number>>,
    },
    highlightPalette: {} as Record<string, any>,
    crBooks: {} as Record<string, number>,
    bibleBooksCache: {} as Record<string, number[]>,
    area1Tabs: [] as TabItem[],
    area2Tabs: [] as TabItem[],
    activeArea1Tab: 'tab1_1',
    activeArea2Tab: 'tab2_1',
    leftDrawerOpen: false,
    settingsDialogOpen: false,
    shortcutsDialogOpen: false,
    libraryDialogOpen: false,
    libraryNonce: 0,
    libraryAudio: '',
    appUpdateNonce: 0,
    bibleSelectDialogOpen: false,
    bibleSelectTargetArea: 1 as 1 | 2,
    syncScrollEnabled: true,
    windowFullscreen: false,
    minimalMode: localStorage.getItem('bm-minimal') === '1',
    tabCounter1: 3,
    tabCounter2: 3,
    agentInbox: null as null | { n: number; quotes: AgentQuote[]; prompt: string },
    noteRevision: 0,
    navBack: [] as NavSpot[],
    navForward: [] as NavSpot[],
    navSilent: false,
  }),

  getters: {
    activeTab1(state): TabItem | undefined {
      return state.area1Tabs.find((t) => t.id === state.activeArea1Tab)
    },
    activeTab2(state): TabItem | undefined {
      return state.area2Tabs.find((t) => t.id === state.activeArea2Tab)
    },
    currentBible(state): string {
      const t = state.area1Tabs.find((x) => x.id === state.activeArea1Tab)
      return t?.bible || state.settings.primary_bible || 'NET'
    },
    currentBCV(state): { b: number; c: number; v: number } {
      const t = state.area1Tabs.find((x) => x.id === state.activeArea1Tab)
      return { b: t?.b || 1, c: t?.c || 1, v: t?.v || 1 }
    },
  },

  actions: {
    askLibrary() {
      this.libraryAudio = ''
      this.libraryNonce += 1
    },

    askAppUpdate() {
      this.appUpdateNonce += 1
    },

    askAudio(label: string) {
      this.libraryAudio = label
      this.libraryNonce += 1
    },

    setMinimalMode(on: boolean) {
      this.minimalMode = on
      localStorage.setItem('bm-minimal', on ? '1' : '0')
      document.body.classList.toggle('bm-minimal', on)
    },

    toggleMinimalMode() {
      this.setMinimalMode(!this.minimalMode)
    },

    async init() {
      document.body.classList.toggle('bm-minimal', this.minimalMode)
      const [mediaBaseURL, settings, resources, translations, booksData, palette, crBooks] = await Promise.all([
        callGo<string>('GetMediaBaseURL'),
        callGo('GetSettings'),
        callGo('GetResources'),
        callGo('GetTranslations'),
        callGo('GetBooksData'),
        callGo('GetHighlightPalette'),
        callGo<Record<string, number>>('GetCRBooks'),
      ])
      this.mediaBaseURL = mediaBaseURL || ''
      if (settings && typeof settings.show_focus_button !== 'boolean') {
        settings.show_focus_button = true
      }
      this.settings = settings
      this.resources = resources
      this.translations = translations
      this.booksData = booksData
      this.highlightPalette = palette
      this.crBooks = crBooks || {}

      this.applyTheme()

      const rawTabs1 = settings.tabs_state?.area1 as TabItem[] | undefined
      const rawTabs2 = settings.tabs_state?.area2 as TabItem[] | undefined
      const keepTab = (tab: TabItem) => tab?.title !== 'PickBible' && tab?.title !== 'PickTool'
      const savedTabs1 = (rawTabs1 || []).filter(keepTab)
      const savedTabs2 = (rawTabs2 || []).filter(keepTab)
      const droppedPlaceholders = (rawTabs1?.length || 0) + (rawTabs2?.length || 0) - savedTabs1.length - savedTabs2.length
      if (savedTabs1.length > 0) {
        this.area1Tabs = savedTabs1
      } else {
        const pb = settings.primary_bible || 'NET'
        this.area1Tabs = [
          { id: 'tab1_1', label: `${pb} Gen 1`, title: 'Bible', bible: pb, b: 1, c: 1, v: 1 },
        ]
      }
      this.tabCounter1 = assignUniqueTabIds(this.area1Tabs, 'tab1_')
      this.activeArea1Tab = this.area1Tabs[0].id
      if (savedTabs2.length > 0) {
        const legacy = new Set(['Chat', 'Partner', 'Agent', 'Workspace'])
        this.area2Tabs = savedTabs2.map((t) => (legacy.has(t.title) ? { ...t, title: 'Agents', label: 'BibleMate Agents' } : t))
      } else {
        this.area2Tabs = [
          { id: 'tab2_1', label: 'Commentary', title: 'Commentary', b: 1, c: 1, v: 1 },
        ]
      }
      this.tabCounter2 = assignUniqueTabIds(this.area2Tabs, 'tab2_')
      this.activeArea2Tab = this.area2Tabs[0].id
      const added = this.ensureDefaultTabs()
      this.ready = true
      if (added || droppedPlaceholders > 0) void this.saveSettings()
      this.updateTitle()
    },

    captureNav(area: 1 | 2): NavSpot | null {
      const tab = area === 1 ? this.activeTab1 : this.activeTab2
      if (!tab) return null
      return {
        area,
        id: tab.id,
        title: tab.title,
        label: tab.label,
        bible: tab.bible,
        b: tab.b,
        c: tab.c,
        v: tab.v,
        query: tab.query,
      }
    },

    pushNav(spot: NavSpot) {
      const last = this.navBack[this.navBack.length - 1]
      if (last && last.area === spot.area && last.id === spot.id && last.title === spot.title && (last.bible || '') === (spot.bible || '') && last.b === spot.b && last.c === spot.c && last.v === spot.v && (last.query || '') === (spot.query || '')) {
        return
      }
      this.navBack.push(spot)
      if (this.navBack.length > 50) this.navBack.shift()
      this.navForward = []
    },

    rememberArea1(bible: string, b: number, c: number, v: number, newTab: boolean) {
      if (this.navSilent) return
      const cur = this.activeTab1
      if (!cur) return
      if (!newTab && (cur.bible || '') === bible && cur.b === b && cur.c === c && cur.v === v) return
      const spot = this.captureNav(1)
      if (spot) this.pushNav(spot)
    },

    rememberArea2(title: string, opts: Partial<TabItem>, b: number, c: number, newTab: boolean) {
      if (this.navSilent) return
      const cur = this.activeTab2
      if (!cur) return
      const bible = opts.bible ?? cur.bible
      const verse = opts.v ?? cur.v
      const query = 'query' in opts ? opts.query : (cur.title === title ? cur.query : '')
      if (!newTab && cur.title === title && (cur.bible || '') === (bible || '') && cur.b === b && cur.c === c && cur.v === verse && (cur.query || '') === (query || '')) return
      const spot = this.captureNav(2)
      if (spot) this.pushNav(spot)
    },

    restoreNav(spot: NavSpot) {
      this.navSilent = true
      try {
        if (spot.area === 1) {
          if (this.area1Tabs.some((t) => t.id === spot.id)) this.activeArea1Tab = spot.id
          this.openInArea1(spot.bible || this.currentBible, spot.b, spot.c, spot.v)
        } else {
          if (this.area2Tabs.some((t) => t.id === spot.id)) this.activeArea2Tab = spot.id
          this.openInArea2(spot.title, {
            bible: spot.bible,
            b: spot.b,
            c: spot.c,
            v: spot.v,
            query: spot.query,
            label: spot.label,
          })
        }
      } finally {
        this.navSilent = false
      }
    },

    goBack() {
      const spot = this.navBack.pop()
      if (!spot) return
      const current = this.captureNav(spot.area)
      if (current) this.navForward.push(current)
      this.restoreNav(spot)
    },

    goForward() {
      const spot = this.navForward.pop()
      if (!spot) return
      const current = this.captureNav(spot.area)
      if (current) this.navBack.push(current)
      this.restoreNav(spot)
    },

    updateTitle() {
      const tab = this.activeTab1
      if (!tab) return
      let title = `[${tab.bible || 'Bible'}] ${this.bookName(tab.b, true)} ${tab.c}:${tab.v}`
      const tool = this.activeTab2
      if (tool?.title && tool.title !== 'Bible') title += ` · ${this.tabCaption(tool)}`
      document.title = title
      window.runtime?.WindowSetTitle?.(title)
    },

    selectVerse(tabId: string, v: number) {
      if (!tabId || v <= 0) return
      const area1 = this.area1Tabs.find((t) => t.id === tabId)
      const area2 = this.area2Tabs.find((t) => t.id === tabId)
      const tab = area1 || area2
      if (!tab || tab.v === v) return
      tab.v = v
      if (area1 && this.syncScrollEnabled) {
        const other = this.activeTab2
        const follows = ['Bible', 'AHGB', 'AHGB-Int', 'AHGB-Par', 'AHGB-Dis', 'AHGB-Lin', 'Commentary', 'Morphology', 'Xrefs', 'Treasury', 'Indexes', 'MultiTool', 'Audio']
        if (other && other.id !== tab.id && follows.includes(other.title) && other.b === tab.b && other.c === tab.c) {
          other.v = v
        }
      }
      if (area1 && area1.id === this.activeArea1Tab) this.updateTitle()
    },

    t(key: string): string {
      const lang = this.settings.ui_language || 'eng'
      const dict = (this.translations as any)[lang] || this.translations.eng || {}
      return dict[key] || key
    },

    tabCaption(tab: TabItem): string {
      if (tab.title === 'PickBible') return this.t('Bible Translation')
      if (tab.title === 'PickTool') return this.t('Tool')
      if (['Bible', 'AHGB', 'AHGB-Int', 'AHGB-Par', 'AHGB-Dis', 'AHGB-Lin'].includes(tab.title) && tab.b > 0) {
        const version = tab.bible || tab.title
        return `${version} ${this.bookName(tab.b)} ${tab.c}`
      }
      const bare = tab.label === tab.title || tab.label === 'Search' || tab.label === 'Tool'
      if (!bare) return tab.label
      if (tab.title === 'Verses' && (tab.label === 'Search' || tab.label === 'Verses' || tab.label === 'Tool')) {
        return this.t('Verses')
      }
      return this.t(defaultTabKey[tab.title] || tab.label)
    },

    bookName(b: number, full = false): string {
      const lang = this.settings.ui_language || 'eng'
      const map = this.booksData.abbrev[lang] || this.booksData.abbrev.eng || {}
      const pair = map[String(b)] || this.booksData.abbrev.eng?.[String(b)]
      if (!pair || pair.length === 0) return `Book ${b}`
      return full && pair[1] ? pair[1] : pair[0]
    },

    async bibleBooks(bible?: string) {
      const key = bible || this.currentBible || 'NET'
      const cached = this.bibleBooksCache[key]
      if (cached?.length) return cached
      const list = ((await callGo<number[]>('GetBibleBookList', key)) || []).filter((id) => id > 0)
      const ids = list.length ? list : Array.from({ length: 66 }, (_, i) => i + 1)
      this.bibleBooksCache[key] = ids
      return ids
    },

    async neighborBook(bible: string | undefined, book: number, dir: number) {
      const books = await this.bibleBooks(bible)
      const at = books.indexOf(book)
      const i = at < 0 ? 0 : at
      return dir > 0 ? books[(i + 1) % books.length] : books[(i - 1 + books.length) % books.length]
    },

    async chapterCountFor(bible: string | undefined, book: number) {
      const list = (await callGo<number[]>('GetBibleChapterList', bible || this.currentBible, book)) || []
      const last = list.length ? list[list.length - 1] : 0
      if (last > 0) return last
      const known = Number(this.booksData.chapters[String(book)] || 0)
      return known || 1
    },

    async verseCountFor(bible: string | undefined, book: number, chapter: number) {
      const list = (await callGo<number[]>('GetBibleVerseList', bible || this.currentBible, book, chapter)) || []
      const last = list.length ? list[list.length - 1] : 0
      if (last > 0) return last
      const known = Number(this.booksData.verses?.[String(book)]?.[String(chapter)] || 0)
      return known || 1
    },

    applyTheme() {
      Dark.set(!!this.settings.dark_mode)
      setCssVar('primary', this.settings.primary_color || '#827e67')
      setCssVar('secondary', this.settings.secondary_color || '#b8b158')
      setCssVar('negative', this.settings.negative_color || '#ff384f')
      const size = Math.min(200, Math.max(50, Number(this.settings.font_size) || 100))
      document.documentElement.style.fontSize = `${size}%`
      document.body.classList.toggle('bm-bigger-interlinear', this.settings.bigger_interlinear === true)
    },

    async saveSettings() {
      this.settings.tabs_state = {
        area1: this.area1Tabs,
        area2: this.area2Tabs,
      }
      this.applyTheme()
      await callGo('SaveSettings', this.settings)
    },

    async rescanResources() {
      this.resources = await callGo('RescanResources')
    },

    setLayout(mode: 1 | 2 | 3) {
      this.settings.layout = mode
      this.saveSettings()
    },

    setWindowFullscreen(on: boolean) {
      this.windowFullscreen = !!on
      void callGo('SetFullscreen', this.windowFullscreen).catch(() => {})
    },

    swapLayout() {
      const cur = this.settings.layout || 2
      this.setLayout(((cur % 3) + 1) as 1 | 2 | 3)
    },

    applyDeepLink(link: {
      bible?: string
      b?: number
      c?: number
      v?: number
      hasPassage?: boolean
      tool?: string
      toolBible?: string
      tb?: number
      tc?: number
      tv?: number
      hasToolPassage?: boolean
      query?: string
      layout?: number
      lang?: string
      setDark?: boolean
      dark?: boolean
      setSync?: boolean
      sync?: boolean
      fontSize?: number
      primaryColor?: string
      secondaryColor?: string
      negativeColor?: string
    } | null) {
      if (!link) return
      if (link.layout === 1 || link.layout === 2 || link.layout === 3) this.setLayout(link.layout)
      if (link.lang === 'eng' || link.lang === 'tc' || link.lang === 'sc') this.settings.ui_language = link.lang
      if (link.setDark) this.settings.dark_mode = !!link.dark
      if (link.setSync) this.syncScrollEnabled = !!link.sync
      if (link.fontSize) this.settings.font_size = link.fontSize
      if (link.primaryColor) this.settings.primary_color = link.primaryColor
      if (link.secondaryColor) this.settings.secondary_color = link.secondaryColor
      if (link.negativeColor) this.settings.negative_color = link.negativeColor
      this.applyTheme()
      const b = link.hasPassage ? link.b || 1 : this.currentBCV.b
      const c = link.hasPassage ? link.c || 1 : this.currentBCV.c
      const v = link.hasPassage ? link.v || 1 : this.currentBCV.v
      if (link.hasPassage) this.openInArea1(link.bible || this.currentBible, b, c, v)
      if (link.tool) {
        const tb = link.hasToolPassage ? link.tb || b : b
        const tc = link.hasToolPassage ? link.tc || c : c
        const tv = link.hasToolPassage ? link.tv || v : v
        this.openInArea2(link.tool, {
          bible: link.toolBible,
          b: tb,
          c: tc,
          v: tv,
          query: link.query || '',
          label: link.tool,
        })
      }
      this.saveSettings()
    },

    openReference(b: number, c: number, v = 1, fromTabId = '') {
      if (b <= 0 || c <= 0) return
      const verse = v > 0 ? v : 1
      const readers = ['Bible', 'AHGB', 'AHGB-Int', 'AHGB-Par', 'AHGB-Dis', 'AHGB-Lin']
      const inArea1 = this.area1Tabs.some((t) => t.id === fromTabId)
      const inArea2 = this.area2Tabs.some((t) => t.id === fromTabId)
      const source = (inArea1 ? this.area1Tabs : this.area2Tabs).find((t) => t.id === fromTabId)
      // A citation inside a commentary or another study page moves the Bible.
      // It must not replace that study page with a Bible chapter.
      if (source && !readers.includes(source.title)) {
        this.openInArea1(this.currentBible, b, c, verse)
        return
      }
      const fromBible = inArea1 || inArea2
      const stayOnBible = !fromBible || (this.syncScrollEnabled ? inArea1 : inArea2)
      if (stayOnBible) {
        this.openInArea1(this.currentBible, b, c, verse)
        return
      }
      const other = this.area2Tabs.find((t) => t.id === (inArea2 ? fromTabId : this.activeArea2Tab))
      const version = inArea2
        ? other?.bible || this.settings.secondary_bible || 'KJV'
        : other && readers.includes(other.title) && other.bible
          ? other.bible
          : this.settings.secondary_bible || 'KJV'
      const title = readers.includes(version) && version !== 'Bible' ? version : 'Bible'
      this.openInArea2(title, {
        bible: version,
        b,
        c,
        v: verse,
        label: `${version} ${this.bookName(b)} ${c}`,
      })
    },

    followFromTool(b: number, c: number, v = 1) {
      if (!this.syncScrollEnabled || this.navSilent) return
      const bibleTab = this.activeTab1
      if (!bibleTab || (bibleTab.b === b && bibleTab.c === c)) return
      this.openInArea1(bibleTab.bible || this.currentBible, b, c, v || 1, false, false, false)
    },

    openInArea1(bible: string, b: number, c: number, v = 1, newTab = false, syncTools = true, reveal = true) {
      bible = renameBible(bibleCode(bible) || this.settings.primary_bible || 'NET')
      this.rememberArea1(bible, b, c, v, newTab)
      const title = originalBibleOrder.includes(bible) ? bible : 'Bible'
      const label = `${bible} ${this.bookName(b)} ${c}`
      if (newTab || this.area1Tabs.length === 0) {
        const id = this.nextTabId(1)
        this.area1Tabs.push({ id, label, title, bible, b, c, v })
        this.activeArea1Tab = id
      } else {
        const idx = this.area1Tabs.findIndex((t) => t.id === this.activeArea1Tab)
        if (idx >= 0) {
          this.area1Tabs[idx] = { ...this.area1Tabs[idx], label, title, bible, b, c, v }
        }
      }
      if (reveal && this.settings.layout === 3) this.settings.layout = 2
      if (syncTools && this.syncScrollEnabled) {
        const t2Idx = this.area2Tabs.findIndex((t) => t.id === this.activeArea2Tab)
        if (t2Idx >= 0) {
          const t2 = this.area2Tabs[t2Idx]
          const syncable = ['Bible', 'AHGB', 'AHGB-Int', 'AHGB-Par', 'AHGB-Dis', 'AHGB-Lin', 'Commentary', 'Morphology', 'Xrefs', 'Treasury', 'CompareChapter', 'MultiTool', 'Indexes', 'BookIndex', 'ChapterIndex', 'Summary', 'Analysis', 'Audio', 'Podcast', 'Notes']
          if (syncable.includes(t2.title)) {
            const readers = ['Bible', 'AHGB', 'AHGB-Int', 'AHGB-Par', 'AHGB-Dis', 'AHGB-Lin']
            let nc = c
            let nv = v
            let newLabel = readers.includes(t2.title)
              ? `${t2.bible || 'KJV'} ${this.bookName(b)} ${c}`
              : t2.label
            if (t2.title === 'Notes') {
              const bookNote = (t2.c || 0) <= 0
              const chapterNote = !bookNote && (t2.v || 0) <= 0
              const name = this.bookName(b)
              if (bookNote) {
                nc = 0
                nv = 0
                newLabel = `${name} ${this.t('Book Note')}`
              } else if (chapterNote) {
                nv = 0
                newLabel = `${name} ${c} ${this.t('Chapter Note')}`
              } else {
                newLabel = `${name} ${c}:${v || 1} ${this.t('Verse Note')}`
              }
            }
            this.area2Tabs[t2Idx] = { ...t2, b, c: nc, v: nv, label: newLabel }
          }
        }
      }
      this.recordHistory(b, c, v, bible)
      this.updateTitle()
      this.saveSettings()
    },

    focusNotes(opts: Partial<TabItem> = {}) {
      const existing = this.area2Tabs.find((t) => t.title === 'Notes')
      const label = opts.label || 'Notes'
      if (existing) {
        if (!this.navSilent && this.activeArea2Tab !== existing.id) {
          const spot = this.captureNav(2)
          if (spot) this.pushNav(spot)
        }
        existing.label = label
        existing.b = opts.b ?? existing.b
        existing.c = opts.c ?? existing.c
        existing.v = opts.v ?? existing.v
        if (opts.query !== undefined) existing.query = opts.query
        this.activeArea2Tab = existing.id
        return
      }
      this.openInArea2('Notes', { ...opts, label }, true)
    },

    windowBible() {
      return activeTranslation(
        this.currentBible,
        this.settings.primary_bible || 'NET',
        this.resources.bibles || [],
      )
    },

    ensureDefaultTabs() {
      const before = this.area1Tabs.length + this.area2Tabs.length
      if (this.area1Tabs.length === 0) {
        const pb = this.settings.primary_bible || 'NET'
        this.area1Tabs.push({ id: this.nextTabId(1), label: `${pb} Gen 1`, title: 'Bible', bible: pb, b: 1, c: 1, v: 1 })
      }
      if (this.area2Tabs.length === 0) {
        this.area2Tabs.push({ id: this.nextTabId(2), label: 'Commentary', title: 'Commentary', b: 1, c: 1, v: 1 })
      }
      return this.area1Tabs.length + this.area2Tabs.length > before
    },

    fillBiblePick(id: string, bible: string) {
      const idx = this.area1Tabs.findIndex((t) => t.id === id)
      if (idx < 0 || !bible) return
      const src = this.area1Tabs.find((t) => t.b > 0) || this.activeTab1
      const b = src?.b || 1
      const c = src?.c || 1
      const v = src?.v || 1
      const named = renameBible(bible)
      const title = originalBibleOrder.includes(named) ? named : 'Bible'
      this.area1Tabs[idx] = {
        id,
        title,
        bible: named,
        b,
        c,
        v,
        label: `${named} ${this.bookName(b)} ${c}`,
      }
      this.activeArea1Tab = id
      this.saveSettings()
    },

    fillToolPick(id: string, title: string, extra?: { query?: string; label?: string }) {
      const idx = this.area2Tabs.findIndex((t) => t.id === id)
      if (idx < 0 || !title) return
      const src = this.activeTab1
      this.area2Tabs[idx] = {
        id,
        title,
        label: extra?.label || title,
        bible: this.windowBible(),
        b: src?.b || 1,
        c: src?.c || 1,
        v: src?.v || 1,
        query: extra?.query,
      }
      this.activeArea2Tab = id
      this.saveSettings()
    },

    nextTabId(area: 1 | 2) {
      const tabs = area === 1 ? this.area1Tabs : this.area2Tabs
      const prefix = area === 1 ? 'tab1_' : 'tab2_'
      let n = Math.max(area === 1 ? this.tabCounter1 : this.tabCounter2, highestTabNumber(tabs, prefix))
      const used = new Set(tabs.map((tab) => tab.id))
      let id = ''
      do {
        n += 1
        id = `${prefix}${n}`
      } while (used.has(id))
      if (area === 1) this.tabCounter1 = n
      else this.tabCounter2 = n
      return id
    },

    focusAgents(payload?: { quotes?: AgentQuote[]; prompt?: string }) {
      if (this.settings.layout === 1) this.settings.layout = 2
      this.agentInbox = {
        n: Date.now(),
        quotes: payload?.quotes || [],
        prompt: payload?.prompt || '',
      }
      const label = this.t('BibleMate Agents')
      const existing = this.area2Tabs.find((t) => t.title === 'Agents')
      if (existing) {
        if (!this.navSilent && this.activeArea2Tab !== existing.id) {
          const spot = this.captureNav(2)
          if (spot) this.pushNav(spot)
        }
        existing.label = label
        this.activeArea2Tab = existing.id
        this.saveSettings()
        return
      }
      this.openInArea2('Agents', { label, query: '' }, true)
    },

    readerTitle(bible: string) {
      const named = renameBible(bible)
      return originalBibleOrder.includes(named) ? named : 'Bible'
    },

    openInNextArea2(title: string, opts: Partial<TabItem> = {}) {
      if (title === 'CompareChapter' && this.settings.compare_chapter_in_bible_area) {
        this.openInArea2(title, opts, true, false)
        return
      }
      if (this.area2Tabs.length <= 1) {
        const id = this.nextTabId(2)
        const here = this.currentBCV
        this.area2Tabs.push({ id, label: 'Tool', title: 'Commentary', b: here.b, c: here.c, v: here.v })
        this.activeArea2Tab = id
      } else {
        const idx = this.area2Tabs.findIndex((t) => t.id === this.activeArea2Tab)
        const next = this.area2Tabs[(idx + 1) % this.area2Tabs.length]
        this.activeArea2Tab = next.id
      }
      this.openInArea2(title, opts, false, false)
    },

    openBibleInNextTab(bible: string, b: number, c: number, v: number) {
      const version = bible || this.currentBible
      this.openInNextArea2(this.readerTitle(version), {
        bible: version,
        b,
        c,
        v,
        label: `${version} ${this.bookName(b)} ${c}`,
      })
    },

    openInArea2(title: string, opts: Partial<TabItem> = {}, newTab = false, follow = true) {
      if (title === 'CompareChapter' && this.settings.compare_chapter_in_bible_area) {
        const bcv = this.currentBCV
        const b = opts.b ?? bcv.b
        const c = opts.c ?? bcv.c
        const v = opts.v ?? bcv.v
        const label = opts.label || this.t(title)
        const bible = 'bible' in opts ? opts.bible : this.windowBible()
        if (newTab || this.area1Tabs.length === 0) {
          const id = this.nextTabId(1)
          this.area1Tabs.push({ id, label, title, b, c, v, bible, query: opts.query })
          this.activeArea1Tab = id
        } else {
          const idx = this.area1Tabs.findIndex((t) => t.id === this.activeArea1Tab)
          if (idx >= 0) {
            this.area1Tabs[idx] = { ...this.area1Tabs[idx], label, title, b, c, v, bible, query: opts.query }
          }
        }
        if (this.settings.layout === 3) this.settings.layout = 2
        this.updateTitle()
        this.saveSettings()
        return
      }
      const bcv = this.currentBCV
      const b = opts.b ?? bcv.b
      const c = opts.c ?? bcv.c
      const v = opts.v ?? bcv.v
      this.rememberArea2(title, opts, b, c, newTab)
      const label = opts.label || this.t(title)
      // A caller that names a Bible, such as a word search or a comparison, keeps it.
      // Opening a tool from the menu uses the Bible showing in the Bible window.
      const bible = 'bible' in opts ? opts.bible : this.windowBible()
      const reader = title === 'Bible' || originalBibleOrder.includes(renameBible(title))
      const emptyIdx = newTab && !reader ? this.area2Tabs.findIndex((t) => t.title === 'PickTool') : -1
      if ((newTab || this.area2Tabs.length === 0) && emptyIdx < 0) {
        const id = this.nextTabId(2)
        this.area2Tabs.push({ id, label, title, b, c, v, bible, query: opts.query })
        this.activeArea2Tab = id
      } else {
        const idx = emptyIdx >= 0 ? emptyIdx : this.area2Tabs.findIndex((t) => t.id === this.activeArea2Tab)
        if (idx >= 0) {
          this.activeArea2Tab = this.area2Tabs[idx].id
          this.area2Tabs[idx] = {
            ...this.area2Tabs[idx],
            label,
            title,
            b,
            c,
            v,
            bible,
            query: 'query' in opts ? opts.query : (this.area2Tabs[idx].title === title ? this.area2Tabs[idx].query : undefined),
          }
        }
      }
      if (this.settings.layout === 1) this.settings.layout = 2
      const followsBible = ['Audio', 'Podcast', 'CompareChapter', 'Summary', 'ChapterIndex', 'Bible', 'AHGB', 'AHGB-Int', 'AHGB-Par', 'AHGB-Dis', 'AHGB-Lin']
      if (follow && followsBible.includes(title)) this.followFromTool(b, c, v)
      this.saveSettings()
    },

    moveTab(area: 1 | 2, dir: -1 | 1) {
      const tabs = area === 1 ? [...this.area1Tabs] : [...this.area2Tabs]
      const active = area === 1 ? this.activeArea1Tab : this.activeArea2Tab
      const idx = tabs.findIndex((t) => t.id === active)
      const next = idx + dir
      if (idx < 0 || next < 0 || next >= tabs.length) return
      const [tab] = tabs.splice(idx, 1)
      tabs.splice(next, 0, tab)
      if (area === 1) this.area1Tabs = tabs
      else this.area2Tabs = tabs
      this.saveSettings()
    },

    closeOtherTabs(area: 1 | 2) {
      if (area === 1) {
        const keep = this.activeArea1Tab
        if (this.area1Tabs.length <= 1) return
        this.area1Tabs = this.area1Tabs.filter((t) => t.id === keep)
      } else {
        const keep = this.activeArea2Tab
        if (this.area2Tabs.length <= 1) return
        this.area2Tabs = this.area2Tabs.filter((t) => t.id === keep)
      }
      this.saveSettings()
    },

    closeTab(area: 1 | 2, id: string) {
      if (area === 1) {
        if (this.area1Tabs.length <= 1) return
        const idx = this.area1Tabs.findIndex((t) => t.id === id)
        this.area1Tabs = this.area1Tabs.filter((t) => t.id !== id)
        if (this.activeArea1Tab === id && this.area1Tabs.length > 0) {
          this.activeArea1Tab = this.area1Tabs[Math.max(0, idx - 1)].id
        }
      } else {
        if (this.area2Tabs.length <= 1) return
        const idx = this.area2Tabs.findIndex((t) => t.id === id)
        this.area2Tabs = this.area2Tabs.filter((t) => t.id !== id)
        if (this.activeArea2Tab === id && this.area2Tabs.length > 0) {
          this.activeArea2Tab = this.area2Tabs[Math.max(0, idx - 1)].id
        }
      }
      this.saveSettings()
    },

    setVerseHighlight(b: number, c: number, v: number, color: string) {
      if (!this.settings.verse_highlights) this.settings.verse_highlights = {}
      const key = `${b}.${c}.${v}`
      if (!color) delete this.settings.verse_highlights[key]
      else this.settings.verse_highlights[key] = color
      this.saveSettings()
    },

    bookmarkLabel(bm: { bible?: unknown; b?: number; c?: number; v?: number; chapter?: boolean; label?: string }) {
      const code = bibleCode(bm?.bible)
      if (!bm?.b || !bm?.c) return bm?.label || code
      const ref = bm.chapter ? `${this.bookName(bm.b)} ${bm.c}` : `${this.bookName(bm.b)} ${bm.c}:${bm.v || 1}`
      return code ? `${code} ${ref}` : ref
    },

    isBookmarked(b: number, c: number, v: number, bible?: string) {
      const version = bible || this.currentBible
      const verse = v > 0 ? v : 1
      return (this.settings.bookmarks || []).some((x: any) => x.bible === version && x.b === b && x.c === c && x.v === verse && !!x.chapter === (v <= 0))
    },

    addBookmark(b: number, c: number, v: number, bible?: string) {
      if (!this.settings.bookmarks) this.settings.bookmarks = []
      const version = bible || this.currentBible
      const verse = v > 0 ? v : 1
      const label = v > 0 ? `${version} ${this.bookName(b)} ${c}:${v}` : `${version} ${this.bookName(b)} ${c}`
      const idx = this.settings.bookmarks.findIndex((x: any) => x.bible === version && x.b === b && x.c === c && x.v === verse && !!x.chapter === (v <= 0))
      if (idx >= 0) {
        this.settings.bookmarks.splice(idx, 1)
        this.saveSettings()
        return false
      }
      this.settings.bookmarks.unshift({ bible: version, b, c, v: verse, chapter: v <= 0, label, ts: Date.now() })
      this.saveSettings()
      return true
    },

    removeBookmark(index: number) {
      const list = [...(this.settings.bookmarks || [])]
      list.splice(index, 1)
      this.settings.bookmarks = list
      this.saveSettings()
    },

    clearBookmarks() {
      this.settings.bookmarks = []
      this.saveSettings()
    },

    clearHistory() {
      this.settings.reading_history = []
      this.saveSettings()
    },

    recordHistory(b: number, c: number, v: number, bible: string) {
      if (!this.settings.reading_history) this.settings.reading_history = []
      bible = bibleCode(bible) || this.settings.primary_bible || 'NET'
      const label = `${bible} ${this.bookName(b)} ${c}:${v}`
      this.settings.reading_history = [
        { b, c, v, bible, label, ts: Date.now() },
        ...this.settings.reading_history.filter((x: any) => !(x.b === b && x.c === c && x.bible === bible)),
      ].slice(0, 50)
    },
  },
})
