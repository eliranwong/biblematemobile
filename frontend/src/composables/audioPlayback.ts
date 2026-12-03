import { Capacitor } from '@capacitor/core'

const stops = new Map<string, () => void>()
const iosBlobCache = new Map<string, string>()

export function bindAudioPlayer(id: string, stop: () => void) {
  stops.set(id, stop)
}

export function unbindAudioPlayer(id: string) {
  stops.delete(id)
}

// Starting a recording replaces any other one that is still playing.
export function claimAudioPlayer(id: string) {
  for (const [other, stop] of stops) {
    if (other !== id) stop()
  }
}

// On iOS WKWebView, AVPlayer/mediaserverd cannot stream directly from http://127.0.0.1:<port>
// inside the app process, so fetch via NSURLSession and play from a blob: URL.
export async function resolveAudioSrc(rawUrl: string): Promise<string> {
  if (!rawUrl || Capacitor.getPlatform() !== 'ios') return rawUrl
  if (rawUrl.startsWith('blob:') || rawUrl.startsWith('data:')) return rawUrl
  const cached = iosBlobCache.get(rawUrl)
  if (cached) return cached
  try {
    const resp = await fetch(rawUrl)
    if (!resp.ok) {
      console.warn('resolveAudioSrc HTTP error:', resp.status, rawUrl)
      return rawUrl
    }
    const blob = await resp.blob()
    const blobUrl = URL.createObjectURL(blob)
    if (iosBlobCache.size >= 24) {
      const oldestKey = iosBlobCache.keys().next().value
      if (oldestKey) {
        const oldUrl = iosBlobCache.get(oldestKey)
        if (oldUrl) URL.revokeObjectURL(oldUrl)
        iosBlobCache.delete(oldestKey)
      }
    }
    iosBlobCache.set(rawUrl, blobUrl)
    return blobUrl
  } catch {
    return rawUrl
  }
}
