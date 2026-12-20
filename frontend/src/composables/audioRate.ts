export const audioRates = [0.5, 0.75, 1, 1.25, 1.5, 1.75, 2]

export function audioRateLabel(rate: number) {
  return `${rate}×`
}

export function savedAudioRate(value: unknown) {
  const n = Number(value)
  return audioRates.some((rate) => Math.abs(rate - n) < 0.001) ? n : 1
}

let chosenRate = 1
let seeded = false

export function currentAudioRate() {
  return chosenRate
}

export function seedAudioRate(value: unknown) {
  if (!seeded) {
    seeded = true
    chosenRate = savedAudioRate(value)
  }
  return chosenRate
}

let menuEl: HTMLDivElement | null = null
let menuAudio: HTMLAudioElement | null = null
let menuChange: ((rate: number) => void) | null = null
let applying = false

function hideMenu() {
  if (menuEl) menuEl.hidden = true
  menuAudio = null
  menuChange = null
}

function ensureMenu(label: string) {
  if (menuEl) {
    const title = menuEl.querySelector('.bm-speed-title')
    if (title) title.textContent = label
    return menuEl
  }
  const menu = document.createElement('div')
  menu.className = 'bm-speed-menu'
  menu.hidden = true
  const title = document.createElement('div')
  title.className = 'bm-speed-title'
  title.textContent = label
  menu.appendChild(title)
  for (const rate of audioRates) {
    const item = document.createElement('button')
    item.type = 'button'
    item.className = 'bm-speed-item'
    item.dataset.rate = String(rate)
    const mark = document.createElement('span')
    mark.className = 'bm-speed-mark'
    const name = document.createElement('span')
    name.textContent = audioRateLabel(rate)
    item.append(mark, name)
    item.addEventListener('click', (event) => {
      event.stopPropagation()
      const next = savedAudioRate(item.dataset.rate)
      applyAudioRate(next)
      menuChange?.(next)
      hideMenu()
    })
    menu.appendChild(item)
  }
  document.body.appendChild(menu)
  document.addEventListener('pointerdown', (event) => {
    if (!menuEl || menuEl.hidden) return
    const target = event.target
    if (!(target instanceof Node)) return
    if (menuEl.contains(target) || (target instanceof Element && target.closest('.bm-speed-btn'))) return
    hideMenu()
  })
  document.addEventListener('keydown', (event) => {
    if (event.key === 'Escape') hideMenu()
  })
  menuEl = menu
  return menu
}

function markMenu(rate: number) {
  menuEl?.querySelectorAll<HTMLButtonElement>('.bm-speed-item').forEach((item) => {
    const on = Math.abs(Number(item.dataset.rate) - rate) < 0.001
    item.querySelector('.bm-speed-mark')!.textContent = on ? '✓' : ''
  })
}

export function applyAudioRate(rate: number) {
  const next = savedAudioRate(rate)
  chosenRate = next
  seeded = true
  applying = true
  document.querySelectorAll('audio').forEach((node) => {
    const audio = node as HTMLAudioElement
    audio.defaultPlaybackRate = next
    if (Math.abs(audio.playbackRate - next) > 0.001) audio.playbackRate = next
  })
  applying = false
  markMenu(next)
  return next
}

function showMenu(anchor: HTMLElement, audio: HTMLAudioElement, onChange: (rate: number) => void, label: string) {
  const menu = ensureMenu(label)
  menuAudio = audio
  menuChange = onChange
  markMenu(audio.playbackRate)
  menu.hidden = false
  const box = anchor.getBoundingClientRect()
  const width = menu.offsetWidth || 160
  const height = menu.offsetHeight || 220
  let left = Math.min(box.right - width, window.innerWidth - width - 8)
  left = Math.max(8, left)
  let top = box.bottom + 6
  if (top + height > window.innerHeight - 8) top = Math.max(8, box.top - height - 6)
  menu.style.left = `${left}px`
  menu.style.top = `${top}px`
}

function holdRate(audio: HTMLAudioElement) {
  applying = true
  audio.defaultPlaybackRate = chosenRate
  if (Math.abs(audio.playbackRate - chosenRate) > 0.001) audio.playbackRate = chosenRate
  applying = false
}

export function attachAudioRateMenu(audio: HTMLAudioElement, rate: number, onChange: (rate: number) => void, label = 'Playback Speed') {
  if (!seeded) {
    chosenRate = savedAudioRate(rate)
    seeded = true
  }
  audio.classList.add('bm-audio')
  holdRate(audio)
  let host = audio.parentElement
  if (!host?.classList.contains('bm-audio-host')) {
    host = document.createElement('span')
    host.className = 'bm-audio-host'
    audio.replaceWith(host)
    host.appendChild(audio)
  }
  let button = host.querySelector<HTMLButtonElement>(':scope > .bm-speed-btn')
  if (!button) {
    button = document.createElement('button')
    button.type = 'button'
    button.className = 'bm-speed-btn'
    button.setAttribute('aria-label', label)
    button.addEventListener('click', (event) => {
      event.preventDefault()
      event.stopPropagation()
      const open = menuEl && !menuEl.hidden && menuAudio === audio
      if (open) hideMenu()
      else showMenu(button!, audio, onChange, label)
    })
    audio.addEventListener('ratechange', () => {
      if (applying) return
      const picked = savedAudioRate(audio.playbackRate)
      if (Math.abs(audio.playbackRate - picked) > 0.001) return
      applyAudioRate(picked)
      onChange(picked)
    })
    audio.addEventListener('loadedmetadata', () => holdRate(audio))
    audio.addEventListener('play', () => holdRate(audio))
    host.appendChild(button)
  }
  button.setAttribute('aria-label', label)
}

export function attachAudioRateMenus(root: ParentNode | null, rate: number, onChange: (rate: number) => void, label = 'Playback Speed') {
  if (!root) return
  root.querySelectorAll('audio').forEach((node) => {
    attachAudioRateMenu(node as HTMLAudioElement, rate, onChange, label)
  })
}
