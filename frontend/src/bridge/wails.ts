// Universal bridge: connects Vue 3 + Quasar to either the embedded Mobile Go HTTP+WS
// server (via Capacitor BibleMateCore plugin or dev server URL) or Wails desktop runtime.

import { Capacitor, registerPlugin } from '@capacitor/core'
import { Browser } from '@capacitor/browser'
import { Share } from '@capacitor/share'
import { StatusBar } from '@capacitor/status-bar'

export interface BibleMateCorePlugin {
  startServer(): Promise<{ url: string; dataDir?: string }>
  getServerUrl(): Promise<{ url: string }>
  getPendingDeepLink(): Promise<{ url?: string }>
}

const BibleMateCore = registerPlugin<BibleMateCorePlugin>('BibleMateCore')

declare global {
  interface Window {
    __BIBLEMATE_API_URL__?: string
    go?: {
      main?: {
        App?: Record<string, (...args: any[]) => Promise<any>>
      }
    }
    runtime?: {
      EventsOn: (eventName: string, callback: (...data: any[]) => void) => () => void
      EventsOff: (eventName: string) => void
      WindowSetTitle?: (title: string) => void
    }
    emitEvent?: (name: string, args: any[]) => void
  }
}

let resolvedBaseURL = ''
let initPromise: Promise<string> | null = null
let ws: WebSocket | null = null
let wsReconnectTimer: any = null
const eventListeners = new Map<string, Set<(...data: any[]) => void>>()
let builtInHandlersRegistered = false

function isWailsAvailable(): boolean {
  return Boolean(window.go?.main?.App)
}

export function getApiBaseUrl(): string {
  if (resolvedBaseURL) return resolvedBaseURL
  const envUrl = (import.meta as any).env?.VITE_API_URL as string | undefined
  return (
    window.__BIBLEMATE_API_URL__ ||
    envUrl ||
    localStorage.getItem('bm_api_url') ||
    'http://127.0.0.1:33356'
  ).replace(/\/+$/, '')
}

export async function initMobileBridge(): Promise<string> {
  if (isWailsAvailable()) return ''
  if (initPromise) return initPromise

  initPromise = (async () => {
    if (Capacitor.isNativePlatform()) {
      try {
        const res = await BibleMateCore.startServer()
        if (res?.url) {
          resolvedBaseURL = res.url.replace(/\/+$/, '')
        }
      } catch (err) {
        console.warn('BibleMateCore.startServer failed, falling back to default URL', err)
      }
    }
    if (!resolvedBaseURL) {
      resolvedBaseURL = getApiBaseUrl()
    }
    registerBuiltInMobileHandlers()
    connectEventSocket()
    return resolvedBaseURL
  })()

  return initPromise
}

function registerBuiltInMobileHandlers() {
  if (builtInHandlersRegistered) return
  builtInHandlersRegistered = true

  onGoEvent('mobile:open-url', async (url: string) => {
    if (!url) return
    if (Capacitor.isNativePlatform()) {
      try {
        await Browser.open({ url })
        return
      } catch {
        // fallback below
      }
    }
    window.open(url, '_blank', 'noopener')
  })

  onGoEvent('mobile:fullscreen', async (on: boolean) => {
    if (Capacitor.isNativePlatform()) {
      try {
        if (on) await StatusBar.hide()
        else await StatusBar.show()
        return
      } catch {
        // fallback below
      }
    }
    try {
      if (on && !document.fullscreenElement) {
        await document.documentElement.requestFullscreen()
      } else if (!on && document.fullscreenElement) {
        await document.exitFullscreen()
      }
    } catch {
      // ignore if browser blocks programmatic fullscreen
    }
  })

  onGoEvent('mobile:export', async (payload: { filename: string; downloadUrl: string; path?: string }) => {
    if (!payload?.downloadUrl) return
    const fullUrl = `${getApiBaseUrl()}${payload.downloadUrl}`
    if (Capacitor.isNativePlatform()) {
      try {
        await Share.share({
          title: payload.filename || 'BibleMate Export',
          url: payload.path ? `file://${payload.path}` : fullUrl,
        })
        return
      } catch {
        // fallback to browser download
      }
    }
    const a = document.createElement('a')
    a.href = fullUrl
    a.download = payload.filename || 'export'
    document.body.appendChild(a)
    a.click()
    a.remove()
  })
}

function connectEventSocket() {
  if (isWailsAvailable()) return
  const base = getApiBaseUrl()
  if (!base) return
  const wsUrl = base.replace(/^http/i, 'ws') + '/events'
  try {
    ws?.close()
  } catch {
    // ignore
  }
  ws = new WebSocket(wsUrl)
  ws.onmessage = (ev) => {
    try {
      const msg = JSON.parse(ev.data) as { event: string; args?: any[] }
      const set = eventListeners.get(msg.event)
      if (!set) return
      const args = Array.isArray(msg.args) ? msg.args : []
      for (const cb of set) {
        try {
          cb(...args)
        } catch (err) {
          console.error('Event listener error:', msg.event, err)
        }
      }
    } catch {
      // ignore malformed frames
    }
  }
  ws.onclose = () => {
    clearTimeout(wsReconnectTimer)
    wsReconnectTimer = setTimeout(connectEventSocket, 1500)
  }
  ws.onerror = () => {
    try {
      ws?.close()
    } catch {
      // ignore
    }
  }
}

export async function callGo<T = any>(method: string, ...args: any[]): Promise<T> {
  if (isWailsAvailable()) {
    const fn = window.go?.main?.App?.[method]
    if (!fn) {
      throw new Error(`Wails Go method "${method}" is not available`)
    }
    return await fn(...args)
  }

  const base = await initMobileBridge()
  const resp = await fetch(`${base}/rpc/${encodeURIComponent(method)}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ args }),
  })
  if (!resp.ok) {
    throw new Error(`RPC ${method} failed (${resp.status})`)
  }
  const data = (await resp.json()) as { result?: T; error?: string }
  if (data.error) {
    throw new Error(data.error)
  }
  return data.result as T
}

export function onGoEvent(eventName: string, cb: (...data: any[]) => void): () => void {
  if (isWailsAvailable() && window.runtime?.EventsOn) {
    return window.runtime.EventsOn(eventName, cb)
  }
  let set = eventListeners.get(eventName)
  if (!set) {
    set = new Set()
    eventListeners.set(eventName, set)
  }
  set.add(cb)
  if (!ws && !initPromise) {
    void initMobileBridge()
  }
  return () => {
    set?.delete(cb)
  }
}
