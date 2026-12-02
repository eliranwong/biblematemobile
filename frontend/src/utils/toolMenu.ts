// Same sequence as the left menu: study tools, then search, then BibleMate Agents.
export const toolOptions = [
  'BookIndex', 'ChapterIndex', 'Indexes', 'Analysis', 'Summary',
  'Xrefs', 'Treasury', 'Commentary', 'Morphology', 'CompareChapter',
  'VerseComparison', 'Timelines', 'Chronology', 'Audio', 'Podcast',
  'ReadingPlan', 'Books', 'Notes', 'Notepad', 'MultiTool',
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
export const paneToolOptions = toolOptions.filter((id) => id !== 'MultiTool')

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
