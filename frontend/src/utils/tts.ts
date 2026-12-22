import { Capacitor } from '@capacitor/core'
import { TextToSpeech } from '@capacitor-community/text-to-speech'
import { callGo } from '../bridge/wails'

export type EnglishAccent = 'american' | 'british'
export type ChineseAccent = 'mandarin' | 'cantonese'

const HAN_RE = /\p{Script=Han}/u
const HEB_RE = /[\u0590-\u05FF]/
const GRK_RE = /[\u0370-\u03FF\u1F00-\u1FFF]/

export function isChineseText(text: string): boolean {
  return HAN_RE.test(text)
}

export function isHebrewText(text: string): boolean {
  return HEB_RE.test(text)
}

export function isGreekText(text: string): boolean {
  return GRK_RE.test(text)
}

export function prepareOriginalForWebTTS(text: string, lang: 'hebrew' | 'greek'): string {
  const s = text.trim()
  if (!s) return ''
  if (lang === 'hebrew') {
    return s.replace(/[\u0591-\u05AF\u05C0\u05C3\u05C6]/g, '').trim()
  }
  return s
    .normalize('NFD')
    .replace(/[\u0300\u0342]/g, '\u0301')
    .replace(/[\u0313\u0314\u0345\u0306\u0304]/g, '')
    .normalize('NFC')
    .trim()
}

interface SpeakResult {
  mode: 'wav' | 'native' | 'web' | 'error'
  audioBase64?: string
  lang?: string
  engine?: string
  voice?: string
  error?: string
}

let activeAudio: HTMLAudioElement | null = null

export function stopEnglishSpeech() {
  if (activeAudio) {
    try {
      activeAudio.pause()
      activeAudio.currentTime = 0
    } catch {}
    activeAudio = null
  }
  if (Capacitor.isNativePlatform()) {
    void TextToSpeech.stop().catch(() => {})
  }
  if (typeof window !== 'undefined' && 'speechSynthesis' in window) {
    try {
      window.speechSynthesis.cancel()
    } catch {}
  }
}

function speakWeb(text: string, lang: string) {
  if (typeof window === 'undefined' || !('speechSynthesis' in window)) return
  try {
    window.speechSynthesis.cancel()
    const utter = new SpeechSynthesisUtterance(text)
    utter.lang = lang
    const voices = window.speechSynthesis.getVoices() || []
    const target = lang.toLowerCase()
    const exact = voices.find((v) => v.lang.toLowerCase() === target)
      || voices.find((v) => v.lang.toLowerCase().replace('_', '-') === target)
      || voices.find((v) => v.lang.toLowerCase().startsWith(target.slice(0, 2)))
    if (exact) utter.voice = exact
    window.speechSynthesis.speak(utter)
  } catch {}
}

export async function speakEnglish(text: string, accent?: string) {
  const clean = text.trim()
  if (!clean) return
  const normAccent: EnglishAccent = accent === 'british' ? 'british' : 'american'
  const lang = normAccent === 'british' ? 'en-GB' : 'en-US'
  stopEnglishSpeech()

  if (Capacitor.isNativePlatform()) {
    try {
      await TextToSpeech.speak({
        text: clean,
        lang,
        rate: 1.0,
        pitch: 1.0,
        volume: 1.0,
        category: 'ambient',
      })
      return
    } catch {
      // Fall through to web speech if native plugin fails.
    }
  }

  try {
    const res = await callGo<SpeakResult>('SpeakEnglish', clean, normAccent)
    if (res?.mode === 'wav' && res.audioBase64) {
      const audio = new Audio(`data:audio/wav;base64,${res.audioBase64}`)
      activeAudio = audio
      audio.onended = () => {
        if (activeAudio === audio) activeAudio = null
      }
      await audio.play()
      return
    }
    if (res?.mode === 'native') {
      return
    }
    speakWeb(clean, res?.lang || lang)
  } catch {
    speakWeb(clean, lang)
  }
}

export async function speakChinese(text: string, accent?: string) {
  const clean = text.trim()
  if (!clean) return
  const normAccent: ChineseAccent = accent === 'cantonese' ? 'cantonese' : 'mandarin'
  const lang = normAccent === 'cantonese' ? 'zh-HK' : 'zh-CN'
  stopEnglishSpeech()

  if (Capacitor.isNativePlatform()) {
    try {
      await TextToSpeech.speak({
        text: clean,
        lang,
        rate: 1.0,
        pitch: 1.0,
        volume: 1.0,
        category: 'ambient',
      })
      return
    } catch {
      // Fall through to backend/web speech if native plugin fails.
    }
  }

  try {
    const res = await callGo<SpeakResult>('SpeakChinese', clean, normAccent)
    if (res?.mode === 'wav' && res.audioBase64) {
      const audio = new Audio(`data:audio/wav;base64,${res.audioBase64}`)
      activeAudio = audio
      audio.onended = () => {
        if (activeAudio === audio) activeAudio = null
      }
      await audio.play()
      return
    }
    if (res?.mode === 'native') {
      return
    }
    speakWeb(clean, res?.lang || lang)
  } catch {
    speakWeb(clean, lang)
  }
}

export async function speakOriginal(text: string, lang: 'hebrew' | 'greek') {
  const clean = text.trim()
  if (!clean) return
  const bcp47 = lang === 'hebrew' ? 'he-IL' : 'el-GR'
  const prepared = prepareOriginalForWebTTS(clean, lang) || clean
  stopEnglishSpeech()

  if (Capacitor.isNativePlatform()) {
    try {
      await TextToSpeech.speak({
        text: prepared,
        lang: bcp47,
        rate: 1.0,
        pitch: 1.0,
        volume: 1.0,
        category: 'ambient',
      })
      return
    } catch {
      // Fall through to backend/web speech if native plugin fails.
    }
  }

  try {
    const res = await callGo<SpeakResult>('SpeakOriginal', clean, lang)
    if (res?.mode === 'wav' && res.audioBase64) {
      const audio = new Audio(`data:audio/wav;base64,${res.audioBase64}`)
      activeAudio = audio
      audio.onended = () => {
        if (activeAudio === audio) activeAudio = null
      }
      await audio.play()
      return
    }
    if (res?.mode === 'native') {
      return
    }
    speakWeb(prepared, res?.lang || bcp47)
  } catch {
    speakWeb(prepared, bcp47)
  }
}

export async function speakText(text: string, englishAccent?: string, chineseAccent?: string) {
  if (isHebrewText(text)) {
    return speakOriginal(text, 'hebrew')
  }
  if (isGreekText(text)) {
    return speakOriginal(text, 'greek')
  }
  if (isChineseText(text)) {
    return speakChinese(text, chineseAccent)
  }
  return speakEnglish(text, englishAccent)
}
