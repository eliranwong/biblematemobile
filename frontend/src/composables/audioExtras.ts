import { ref } from 'vue'

export interface ABLoopState {
  src: string
  a: number | null
  b: number | null
}

export interface SleepTimerState {
  mode: 'off' | 'mins' | 'end'
  endsAt: number
  remainingSec: number
}

export const abLoop = ref<ABLoopState>({ src: '', a: null, b: null })
export const sleepTimer = ref<SleepTimerState>({ mode: 'off', endsAt: 0, remainingSec: 0 })

let sleepInterval = 0
let globalHooksInstalled = false

function formatMMSS(sec: number): string {
  if (!Number.isFinite(sec) || sec < 0) return '0:00'
  const m = Math.floor(sec / 60)
  const s = Math.floor(sec % 60)
  return `${m}:${s < 10 ? '0' : ''}${s}`
}

export function abLoopLabel(): string {
  const st = abLoop.value
  if (st.a != null && st.b != null) return `A–B ${formatMMSS(st.a)}–${formatMMSS(st.b)}`
  if (st.a != null) return `A ${formatMMSS(st.a)}…`
  return 'A–B'
}

export function sleepTimerLabel(): string {
  const st = sleepTimer.value
  if (st.mode === 'end') return 'End'
  if (st.mode === 'mins' && st.remainingSec > 0) {
    const mins = Math.ceil(st.remainingSec / 60)
    return `${mins}m`
  }
  return ''
}

export function clearABLoop() {
  abLoop.value = { src: '', a: null, b: null }
}

export function toggleABLoop(el: HTMLAudioElement | null) {
  if (!el) return
  ensureAudioExtraHooks()
  const src = el.currentSrc || el.src || ''
  const st = abLoop.value
  if (st.src && st.src !== src) {
    abLoop.value = { src, a: el.currentTime || 0, b: null }
    return
  }
  if (st.a == null) {
    abLoop.value = { src, a: el.currentTime || 0, b: null }
    return
  }
  if (st.b == null) {
    const now = el.currentTime || 0
    if (now > st.a + 0.5) {
      abLoop.value = { src, a: st.a, b: now }
      el.currentTime = st.a
      if (el.paused) void el.play().catch(() => {})
    } else {
      clearABLoop()
    }
    return
  }
  clearABLoop()
}

function pauseAllAudio() {
  document.querySelectorAll('audio').forEach((a) => {
    try {
      if (!a.paused) a.pause()
    } catch {}
  })
}

export function clearSleepTimer() {
  if (sleepInterval) {
    window.clearInterval(sleepInterval)
    sleepInterval = 0
  }
  sleepTimer.value = { mode: 'off', endsAt: 0, remainingSec: 0 }
}

export function setSleepTimer(option: 'off' | 'end' | number) {
  ensureAudioExtraHooks()
  clearSleepTimer()
  if (option === 'off') return
  if (option === 'end') {
    sleepTimer.value = { mode: 'end', endsAt: 0, remainingSec: 0 }
    return
  }
  const mins = Math.max(1, Number(option) || 15)
  const endsAt = Date.now() + mins * 60 * 1000
  sleepTimer.value = { mode: 'mins', endsAt, remainingSec: mins * 60 }
  sleepInterval = window.setInterval(() => {
    const rem = Math.max(0, Math.round((sleepTimer.value.endsAt - Date.now()) / 1000))
    sleepTimer.value.remainingSec = rem
    if (rem <= 0) {
      pauseAllAudio()
      clearSleepTimer()
    }
  }, 1000)
}

export function shouldStopAtTrackEnd(): boolean {
  if (sleepTimer.value.mode === 'end') {
    clearSleepTimer()
    return true
  }
  return false
}

export function ensureAudioExtraHooks() {
  if (globalHooksInstalled || typeof document === 'undefined') return
  globalHooksInstalled = true
  document.addEventListener('timeupdate', (ev) => {
    const el = ev.target
    if (!(el instanceof HTMLAudioElement)) return
    const st = abLoop.value
    if (st.a == null || st.b == null) return
    const src = el.currentSrc || el.src || ''
    if (st.src && src && st.src !== src) {
      clearABLoop()
      return
    }
    if (el.currentTime >= st.b) {
      el.currentTime = st.a
    }
  }, true)
}
