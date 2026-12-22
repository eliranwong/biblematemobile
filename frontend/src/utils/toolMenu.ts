import { selectionForSearch } from '../composables/useBibleEvents'
import { verseComparisonBibles } from './bibleOptions'

// Same sequence as the left menu: study tools, then search, then BibleMate Agents.
export const toolOptions = [
  'BookIndex', 'ChapterIndex', 'Indexes', 'Analysis', 'Summary',
  'Xrefs', 'Treasury', 'Commentary', 'Morphology', 'CompareChapter',
  'VerseComparison', 'Timelines', 'Chronology', 'Audio', 'Podcast',
  'ReadingPlan', 'Books', 'BookNote', 'ChapterNote', 'VerseNote', 'Notepad', 'StudyHub', 'MultiTool',
  'Verses', 'Parallels', 'Promises', 'Topics', 'Relationships',
  'Characters', 'Maps', 'Journey', 'Locations', 'Dictionaries',
  'Encyclopedias', 'Lexicons', 'Agents',
]

export const searchToolIds = [
  'Verses', 'Parallels', 'Promises', 'Topics', 'Relationships',
  'Characters', 'Maps', 'Journey', 'Locations', 'Dictionaries',
  'Encyclopedias', 'Lexicons',
]

export function isSearchTool(id: string) {
  return (searchToolIds as readonly string[]).includes(id)
}

export const studyToolIds = toolOptions.filter((id) => !isSearchTool(id) && id !== 'Agents')

// A pane cannot contain the workspace that holds the panes.
export const paneToolOptions = toolOptions.filter((id) => id !== 'MultiTool')

export function isNoteToolId(id: string): id is 'BookNote' | 'ChapterNote' | 'VerseNote' {
  return id === 'BookNote' || id === 'ChapterNote' || id === 'VerseNote'
}

export function noteTabPayload(
  id: 'BookNote' | 'ChapterNote' | 'VerseNote',
  bcv: { b: number; c: number; v?: number },
  bookName: string,
  labelSuffix: string,
) {
  if (id === 'BookNote') {
    return { b: bcv.b, c: 0, v: 0, label: `${bookName} ${labelSuffix}` }
  }
  if (id === 'ChapterNote') {
    return { b: bcv.b, c: bcv.c, v: 0, label: `${bookName} ${bcv.c} ${labelSuffix}` }
  }
  const v = bcv.v || 1
  return { b: bcv.b, c: bcv.c, v, label: `${bookName} ${bcv.c}:${v} ${labelSuffix}` }
}

export const toolLabel: Record<string, string> = {
  Commentary: 'Commentary',
  Morphology: 'Morphology',
  Xrefs: 'Cross-references',
  Treasury: 'Treasury',
  Summary: 'Chapter Summary',
  Indexes: 'Verse Indexes',
  ChapterIndex: 'Chapter Indexes',
  BookIndex: 'Book Indexes',
  CompareChapter: 'Chapter Comparison',
  VerseComparison: 'Verse Comparison',
  Audio: 'Bible Audio',
  Podcast: 'Bible Podcast',
  Analysis: 'Book Analysis',
  Timelines: 'Bible Timelines',
  Chronology: 'Bible Chronology',
  Books: 'Books',
  ReadingPlan: 'Bible Reading Plan',
  Notes: 'Notes',
  BookNote: 'Book Note',
  ChapterNote: 'Chapter Note',
  VerseNote: 'Verse Note',
  Notepad: 'Notepad',
  StudyHub: 'Study Hub',
  MultiTool: 'Multi-Tool Workspace',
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
  Agents: 'BibleMate Agents',
}

// Compact single-word labels for the mobile bottom navigation bar.
export const toolShortLabel: Record<string, string> = {
  BookIndex: 'BookIdx',
  ChapterIndex: 'ChapIdx',
  Indexes: 'Indexes',
  Analysis: 'Analysis',
  Summary: 'Summary',
  Xrefs: 'X-Refs',
  Treasury: 'Treasury',
  Commentary: 'Commentary',
  Morphology: 'Morphology',
  CompareChapter: 'Ch-Compare',
  VerseComparison: 'V-Compare',
  Timelines: 'Timelines',
  Chronology: 'Chronology',
  Audio: 'Audio',
  Podcast: 'Podcast',
  ReadingPlan: 'Plan',
  Books: 'Books',
  BookNote: 'BookNote',
  ChapterNote: 'ChapNote',
  VerseNote: 'VerseNote',
  Notepad: 'Notepad',
  StudyHub: 'Study Hub',
  MultiTool: 'MultiTool',
  Verses: 'Verses',
  Parallels: 'Parallels',
  Promises: 'Promises',
  Topics: 'Topics',
  Relationships: 'Relations',
  Characters: 'People',
  Names: 'Names',
  Maps: 'Maps',
  Journey: 'Journey',
  Locations: 'Places',
  Dictionaries: 'Dicts',
  Encyclopedias: 'Encyc',
  Lexicons: 'Lexicons',
  Agents: 'Agents',
}

export const toolIcon: Record<string, string> = {
  BookIndex: 'collections_bookmark',
  ChapterIndex: 'list_alt',
  Indexes: 'format_list_numbered',
  Analysis: 'analytics',
  Summary: 'summarize',
  Xrefs: 'link',
  Treasury: 'menu_book',
  Commentary: 'comment',
  Morphology: 'spellcheck',
  CompareChapter: 'compare',
  VerseComparison: 'difference',
  Timelines: 'timeline',
  Chronology: 'history',
  Audio: 'headphones',
  Podcast: 'podcasts',
  ReadingPlan: 'event_available',
  Books: 'book',
  BookNote: 'edit_note',
  ChapterNote: 'edit_note',
  VerseNote: 'edit_note',
  Notepad: 'note_alt',
  StudyHub: 'workspaces',
  MultiTool: 'dashboard',
  Verses: 'search',
  Parallels: 'compare_arrows',
  Promises: 'verified',
  Topics: 'topic',
  Relationships: 'hub',
  Characters: 'person',
  Names: 'badge',
  Maps: 'map',
  Journey: 'route',
  Locations: 'place',
  Dictionaries: 'import_contacts',
  Encyclopedias: 'school',
  Lexicons: 'translate',
  Agents: 'smart_toy',
}

export function favoriteToolTabTitle(id: string) {
  if (id === 'VerseComparison') return 'Verses'
  if (isNoteToolId(id)) return 'Notes'
  return id || 'Xrefs'
}

export function openQuickTool(store: any, id: string) {
  if (!id || id === 'Agents') {
    store.focusAgents()
    return
  }
  if (id === 'VerseComparison') {
    const bcv = store.currentBCV
    const versions = verseComparisonBibles({
      bibles: store.resources.bibles || [],
      mode: store.settings.verse_comparison_mode,
      custom: store.settings.verse_comparison_bibles || [],
      active: store.currentBible,
      primary: store.settings.primary_bible,
    })
    const ref = `${store.bookName(bcv.b, true)} ${bcv.c}:${bcv.v}`
    store.openInArea2('Verses', {
      b: bcv.b,
      c: bcv.c,
      v: bcv.v,
      query: versions.length ? `${versions.join(',')}:::${ref}` : ref,
      label: store.t('Verse Comparison'),
    }, false)
    return
  }
  if (isNoteToolId(id)) {
    const bcv = store.currentBCV
    store.focusNotes(noteTabPayload(id, bcv, store.bookName(bcv.b), store.t(toolLabel[id])))
    return
  }
  const query = isSearchTool(id) ? selectionForSearch() : ''
  store.openInArea2(id, query ? { query } : {}, false)
}
