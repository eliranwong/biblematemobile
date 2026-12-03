// Same sequence as the left menu: study tools, then search, then BibleMate Agents.
export const toolOptions = [
  'BookIndex', 'ChapterIndex', 'Indexes', 'Analysis', 'Summary',
  'Xrefs', 'Treasury', 'Commentary', 'Morphology', 'CompareChapter',
  'VerseComparison', 'Timelines', 'Chronology', 'Audio', 'Podcast',
  'ReadingPlan', 'Books', 'BookNote', 'ChapterNote', 'VerseNote', 'Notepad', 'MultiTool',
  'Verses', 'Parallels', 'Promises', 'Topics', 'Relationships',
  'Characters', 'Names', 'Maps', 'Journey', 'Locations', 'Dictionaries',
  'Encyclopedias', 'Lexicons', 'Agents',
]

export const searchToolIds = [
  'Verses', 'Parallels', 'Promises', 'Topics', 'Relationships',
  'Characters', 'Names', 'Maps', 'Journey', 'Locations', 'Dictionaries',
  'Encyclopedias', 'Lexicons',
]

export function isSearchTool(id: string) {
  return (searchToolIds as readonly string[]).includes(id)
}

export const studyToolIds = toolOptions.filter((id) => !isSearchTool(id) && id !== 'Agents')

// A pane cannot contain the workspace that holds the panes.
export const paneToolOptions = ['Notes', ...toolOptions.filter((id) => id !== 'MultiTool' && id !== 'BookNote' && id !== 'ChapterNote' && id !== 'VerseNote')]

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
