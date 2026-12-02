<template>
  <svg
    ref="svgEl"
    viewBox="0 0 720 360"
    class="bm-rel-svg"
    @pointerdown="onBackgroundDown"
    @pointermove="onMove"
    @pointerup="onUp"
    @pointercancel="onUp"
    @wheel.prevent="onWheel"
  >
    <g :transform="`translate(${view.x} ${view.y}) scale(${view.k})`">
      <defs>
        <marker :id="markerId" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="7" markerHeight="7" orient="auto">
          <path d="M 0 0 L 10 5 L 0 10 z" :fill="lineColor" />
        </marker>
      </defs>
      <line
        v-for="(link, idx) in drawnLinks"
        :key="'e' + idx"
        :x1="link.x1"
        :y1="link.y1"
        :x2="link.x2"
        :y2="link.y2"
        :stroke="lineColor"
        stroke-width="1.2"
        :marker-end="`url(#${markerId})`"
      />
      <text
        v-for="(link, idx) in drawnLinks"
        :key="'t' + idx"
        :x="link.mx"
        :y="link.my"
        text-anchor="middle"
        :fill="textColor"
        :stroke="halo"
        stroke-width="3"
        paint-order="stroke"
        font-size="10"
      >{{ link.label }}</text>
      <g v-for="node in placed" :key="node.id" class="bm-rel-node" @pointerdown.stop="onNodeDown($event, node.id)">
        <circle :cx="node.x" :cy="node.y" :r="radius(node)" :fill="fill(node)" />
        <text :x="node.x + radius(node) + 4" :y="node.y + 4" :fill="textColor" font-size="12">{{ node.name }}</text>
      </g>
    </g>
  </svg>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useAppStore } from '../../stores/appStore'

export interface RelNode { id: number; name: string; sex: string }
export interface RelLink { from: number; to: number; label: string }

const props = defineProps<{ nodes: RelNode[]; links: RelLink[]; centerId?: number }>()
const emit = defineEmits<{ select: [id: number] }>()
const store = useAppStore()

interface Laid extends RelNode { x: number; y: number }
const placed = ref<Laid[]>([])
const svgEl = ref<SVGSVGElement | null>(null)
const view = ref({ x: 0, y: 0, k: 1 })
const markerId = `bm-rel-arrow-${Math.random().toString(36).slice(2)}`

function layout() {
  const nodes = props.nodes.map((n) => ({ ...n, x: 360, y: 180 }))
  const byId = new Map(nodes.map((n) => [n.id, n]))
  const center = props.centerId != null ? byId.get(props.centerId) : undefined
  const orbit = nodes.filter((n) => n !== center)
  orbit.forEach((n, i) => {
    const angle = (i / Math.max(orbit.length, 1)) * Math.PI * 2 - Math.PI / 2
    const ring = 130 + (i % 3) * 16
    n.x = 360 + Math.cos(angle) * ring
    n.y = 180 + Math.sin(angle) * ring * 0.72
  })
  if (center) {
    center.x = 360
    center.y = 180
  }
  const steps = Math.min(140, 50 + orbit.length * 2)
  for (let step = 0; step < steps; step++) {
    for (let i = 0; i < nodes.length; i++) {
      for (let j = i + 1; j < nodes.length; j++) {
        const a = nodes[i]
        const b = nodes[j]
        const dx = a.x - b.x
        const dy = a.y - b.y
        const dist = Math.hypot(dx, dy) || 0.01
        const push = Math.min(14, 2400 / (dist * dist))
        const ux = (dx / dist) * push
        const uy = (dy / dist) * push
        if (a !== center) {
          a.x += ux
          a.y += uy
        }
        if (b !== center) {
          b.x -= ux
          b.y -= uy
        }
      }
    }
    for (const link of props.links) {
      const a = byId.get(link.from)
      const b = byId.get(link.to)
      if (!a || !b) continue
      const dx = b.x - a.x
      const dy = b.y - a.y
      const dist = Math.hypot(dx, dy) || 1
      const pull = (dist - 100) * 0.045
      const ux = (dx / dist) * pull
      const uy = (dy / dist) * pull
      if (a !== center) {
        a.x += ux
        a.y += uy
      }
      if (b !== center) {
        b.x -= ux
        b.y -= uy
      }
    }
  }
  let minX = Infinity
  let minY = Infinity
  let maxX = -Infinity
  let maxY = -Infinity
  for (const node of nodes) {
    minX = Math.min(minX, node.x)
    minY = Math.min(minY, node.y)
    maxX = Math.max(maxX, node.x)
    maxY = Math.max(maxY, node.y)
  }
  const spanX = Math.max(maxX - minX, 1)
  const spanY = Math.max(maxY - minY, 1)
  const fit = Math.min(1, 620 / spanX, 260 / spanY)
  const midX = (minX + maxX) / 2
  const midY = (minY + maxY) / 2
  for (const node of nodes) {
    node.x = 360 + (node.x - midX) * fit
    node.y = 180 + (node.y - midY) * fit
  }
  placed.value = nodes
  view.value = { x: 0, y: 0, k: 1 }
}

watch(() => [props.nodes.map((n) => n.id).join(','), props.links.map((l) => `${l.from}-${l.to}-${l.label}`).join('|'), props.centerId], layout, { immediate: true })

const textColor = computed(() => (store.settings.dark_mode ? '#e5e7eb' : '#1f2937'))
const lineColor = computed(() => (store.settings.dark_mode ? '#9ca3af' : '#6b7280'))
const halo = computed(() => (store.settings.dark_mode ? '#1a1a1a' : '#ffffff'))

function fill(node: Laid) {
  const female = node.sex === 'F'
  if (props.centerId != null && node.id === props.centerId) return female ? '#db2777' : '#2563eb'
  return female ? '#f472b6' : '#60a5fa'
}
function radius(node: Laid) {
  return props.centerId != null && node.id === props.centerId ? 16 : 11
}

const drawnLinks = computed(() => {
  const byId = new Map(placed.value.map((n) => [n.id, n]))
  const out: { x1: number; y1: number; x2: number; y2: number; mx: number; my: number; label: string }[] = []
  for (const link of props.links) {
    const a = byId.get(link.from)
    const b = byId.get(link.to)
    if (!a || !b) continue
    const dx = b.x - a.x
    const dy = b.y - a.y
    const dist = Math.hypot(dx, dy) || 1
    const ux = dx / dist
    const uy = dy / dist
    out.push({
      x1: a.x + ux * (radius(a) + 2),
      y1: a.y + uy * (radius(a) + 2),
      x2: b.x - ux * (radius(b) + 10),
      y2: b.y - uy * (radius(b) + 10),
      mx: (a.x + b.x) / 2 - uy * 10,
      my: (a.y + b.y) / 2 + ux * 10,
      label: link.label,
    })
  }
  return out
})

let drag: { id: number; moved: boolean } | null = null
let pan: { x: number; y: number; vx: number; vy: number } | null = null

function localPoint(e: PointerEvent) {
  const svg = svgEl.value
  if (!svg) return { x: 0, y: 0 }
  const box = svg.getBoundingClientRect()
  const x = ((e.clientX - box.left) / Math.max(box.width, 1)) * 720
  const y = ((e.clientY - box.top) / Math.max(box.height, 1)) * 360
  return { x: (x - view.value.x) / view.value.k, y: (y - view.value.y) / view.value.k }
}

function onNodeDown(e: PointerEvent, id: number) {
  ;(e.currentTarget as Element).setPointerCapture?.(e.pointerId)
  drag = { id, moved: false }
}
function onBackgroundDown(e: PointerEvent) {
  pan = { x: e.clientX, y: e.clientY, vx: view.value.x, vy: view.value.y }
}
function onMove(e: PointerEvent) {
  if (drag) {
    const p = localPoint(e)
    const node = placed.value.find((n) => n.id === drag!.id)
    if (!node) return
    if (Math.hypot(node.x - p.x, node.y - p.y) > 4) drag.moved = true
    if (props.centerId != null && node.id === props.centerId) return
    node.x = p.x
    node.y = p.y
    return
  }
  if (!pan || !svgEl.value) return
  const box = svgEl.value.getBoundingClientRect()
  view.value.x = pan.vx + ((e.clientX - pan.x) / Math.max(box.width, 1)) * 720
  view.value.y = pan.vy + ((e.clientY - pan.y) / Math.max(box.height, 1)) * 360
}
function onUp() {
  if (drag && !drag.moved) emit('select', drag.id)
  drag = null
  pan = null
}
function onWheel(e: WheelEvent) {
  const next = Math.min(2.4, Math.max(0.45, view.value.k * (e.deltaY > 0 ? 0.9 : 1.1)))
  view.value.k = next
}
</script>

<style scoped>
.bm-rel-svg { width: 100%; height: 320px; display: block; touch-action: none; cursor: grab; }
.bm-rel-node { cursor: pointer; }
</style>
