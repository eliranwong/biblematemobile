// A keyboard apostrophe and the curly mark printed in the NET or the KJV are the same letter.
export function foldApostrophes(text: string) {
  return text.replace(/['’‘ʼ`]/g, "'")
}

export function containsFolded(haystack: string, needle: string) {
  return foldApostrophes(haystack).toLowerCase().includes(foldApostrophes(needle).toLowerCase())
}
