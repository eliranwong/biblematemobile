<template>
  <button
    type="button"
    class="bm-floating-minimal-btn"
    :class="{ 'bm-floating-minimal-active': store.minimalMode }"
    :style="{ left: pos.x + 'px', top: pos.y + 'px' }"
    :title="store.minimalMode ? store.t('Full View') : store.t('Minimal View')"
    :aria-label="store.minimalMode ? 'Exit minimal view' : 'Enter minimal view'"
    @pointerdown="onPointerDown"
    @pointermove="onPointerMove"
    @pointerup="onPointerUp"
    @pointercancel="onPointerCancel"
  >
    <q-icon :name="store.minimalMode ? 'fullscreen_exit' : 'chrome_reader_mode'" size="20px" />
  </button>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, reactive } from 'vue'
import { useAppStore } from '../../stores/appStore'

const STORAGE_KEY = 'bm-minimal-btn-pos'
const BTN_SIZE = 42
const MARGIN = 8
const DRAG_THRESHOLD = 6

const store = useAppStore()

function clampPos(x: number, y: number) {
  const maxX = Math.max(MARGIN, window.innerWidth - BTN_SIZE - MARGIN)
  const maxY = Math.max(MARGIN, window.innerHeight - BTN_SIZE - MARGIN)
  return {
    x: Math.min(maxX, Math.max(MARGIN, Math.round(x))),
    y: Math.min(maxY, Math.max(MARGIN, Math.round(y))),
  }
}

function loadInitialPos() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (raw) {
      const parsed = JSON.parse(raw) as { x?: number; y?: number }
      if (typeof parsed.x === 'number' && typeof parsed.y === 'number') {
        return clampPos(parsed.x, parsed.y)
      }
    }
  } catch {
    // ignore
  }
  const bottomOffset = window.innerWidth < 768 ? 78 : 24
  return clampPos(window.innerWidth - BTN_SIZE - 16, window.innerHeight - BTN_SIZE - bottomOffset)
}

const pos = reactive(loadInitialPos())

let dragging = false
let moved = false
let activePointerId: number | null = null
let startPointerX = 0
let startPointerY = 0
let startPosX = 0
let startPosY = 0

function savePos() {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify({ x: pos.x, y: pos.y }))
  } catch {
    // ignore
  }
}

function onPointerDown(e: PointerEvent) {
  if (e.button !== 0 && e.pointerType === 'mouse') return
  dragging = true
  moved = false
  activePointerId = e.pointerId
  startPointerX = e.clientX
  startPointerY = e.clientY
  startPosX = pos.x
  startPosY = pos.y
  ;(e.currentTarget as HTMLElement)?.setPointerCapture?.(e.pointerId)
}

function onPointerMove(e: PointerEvent) {
  if (!dragging || e.pointerId !== activePointerId) return
  const dx = e.clientX - startPointerX
  const dy = e.clientY - startPointerY
  if (!moved && Math.hypot(dx, dy) > DRAG_THRESHOLD) {
    moved = true
  }
  if (moved) {
    const next = clampPos(startPosX + dx, startPosY + dy)
    pos.x = next.x
    pos.y = next.y
  }
}

function onPointerUp(e: PointerEvent) {
  if (!dragging || e.pointerId !== activePointerId) return
  dragging = false
  activePointerId = null
  if (moved) {
    savePos()
  } else {
    store.toggleMinimalMode()
  }
}

function onPointerCancel(e: PointerEvent) {
  if (e.pointerId !== activePointerId) return
  dragging = false
  activePointerId = null
}

function onResize() {
  const next = clampPos(pos.x, pos.y)
  pos.x = next.x
  pos.y = next.y
}

onMounted(() => {
  window.addEventListener('resize', onResize)
})

onUnmounted(() => {
  window.removeEventListener('resize', onResize)
})
</script>

<style scoped>
.bm-floating-minimal-btn {
  position: fixed;
  z-index: 7000;
  width: 42px;
  height: 42px;
  border-radius: 50%;
  border: 1px solid rgba(255, 255, 255, 0.25);
  background: rgba(45, 45, 45, 0.62);
  color: #ffffff;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: grab;
  touch-action: none;
  user-select: none;
  backdrop-filter: blur(6px);
  box-shadow: 0 3px 12px rgba(0, 0, 0, 0.32);
  transition: background 0.15s ease, transform 0.15s ease, opacity 0.15s ease;
  opacity: 0.78;
}

.bm-floating-minimal-btn:hover {
  opacity: 1;
}

.bm-floating-minimal-btn:active {
  cursor: grabbing;
  transform: scale(0.95);
}

.bm-floating-minimal-active {
  background: var(--q-primary, #5d4037);
  opacity: 0.86;
}
</style>
