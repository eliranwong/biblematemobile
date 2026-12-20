<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs bm-minimal-hide">
      <q-input v-model="title" dense outlined class="col" style="min-width: 90px" :label="store.t('Journey title')" @change="remember" />
      <q-btn-toggle v-model="unit" dense no-caps toggle-color="primary" :options="[{ label: store.t('km'), value: 'km' }, { label: store.t('miles'), value: 'mi' }]" />
      <div v-if="totalLabel" class="text-subtitle2 text-secondary">{{ totalLabel }}</div>
      <q-btn flat dense round icon="swap_vert" :disable="stops.length < 2" @click="reverse">
        <q-tooltip>{{ store.t('Reverse the journey') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="content_copy" :disable="!stops.length" @click="copyItinerary">
        <q-tooltip>{{ store.t('Copy itinerary') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="clear" :disable="!stops.length" @click="clearStops">
        <q-tooltip>{{ store.t('Clear journey') }}</q-tooltip>
      </q-btn>
      <q-btn color="primary" dense round icon="image" :title="store.t('Export image')" :loading="exporting" :disable="!stops.length" @click="exportImage">
        <q-tooltip>{{ store.t('Export image') }}</q-tooltip>
      </q-btn>
    </div>
    <div class="row items-center q-gutter-xs q-px-xs q-pb-xs">
      <div class="relative-position col">
        <q-input
          v-model="query"
          dense
          outlined
          :placeholder="store.t('Search for a place or a passage')"
          @focus="showSuggestions"
          @blur="hideSuggestions"
          enterkeyhint="search"
          @keydown.enter.prevent="onEnter"
          @keyup.esc="query = ''"
        />
        <q-list v-if="suggestOpen && suggestions.length" class="bm-suggest absolute full-width" bordered separator>
          <q-item v-for="p in suggestions" :key="p.id" dense clickable @mousedown.prevent="addPlace(p)">
            <q-item-section>{{ p.name }}</q-item-section>
            <q-item-section side>{{ p.id }}</q-item-section>
          </q-item>
        </q-list>
      </div>
      <q-btn color="primary" dense icon="add" :loading="loading" @click="search">
        <q-tooltip>{{ store.t('Add to the journey') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense no-caps icon="menu_book" :label="chapterLabel" :loading="loading" @click="addChapter" />
    </div>
    <div ref="mapEl" class="col bm-leaflet" />
    <div v-if="stops.length" class="text-caption text-grey q-px-sm q-pt-xs">{{ store.t('Put the places in the order of the journey.') }}</div>
    <q-scroll-area v-if="stops.length" style="height: 168px">
      <div
        v-for="(s, i) in stops"
        :key="s.key"
        class="row items-center bm-stop"
        draggable="true"
        @dragstart="dragFrom = i"
        @dragover.prevent
        @drop="dropOn(i)"
        @click="focusStop(i)"
      >
        <div class="bm-stop-no">{{ i + 1 }}</div>
        <div class="col">
          <div>{{ s.name }}</div>
          <div class="text-caption text-grey">{{ i === 0 ? s.id : formatKm(legs[i - 1]) }}</div>
        </div>
        <q-btn flat dense round size="sm" icon="arrow_upward" :disable="i === 0" @click.stop="move(i, -1)">
          <q-tooltip>{{ store.t('Move up') }}</q-tooltip>
        </q-btn>
        <q-btn flat dense round size="sm" icon="arrow_downward" :disable="i === stops.length - 1" @click.stop="move(i, 1)">
          <q-tooltip>{{ store.t('Move down') }}</q-tooltip>
        </q-btn>
        <q-btn flat dense round size="sm" icon="article" @click.stop="openArticle(s)">
          <q-tooltip>{{ store.t('Article') }}</q-tooltip>
        </q-btn>
        <q-btn flat dense round size="sm" icon="close" @click.stop="removeStop(i)">
          <q-tooltip>{{ store.t('Remove') }}</q-tooltip>
        </q-btn>
      </div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onActivated, onMounted, onUnmounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'

interface Place {
  id: string
  name: string
  lat: number
  lng: number
}

interface Stop extends Place {
  key: string
}

interface JourneyPicture {
  png: string
  width: number
  height: number
  pins: { x: number; y: number; n: number }[]
  tiles: boolean
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()

const title = ref('')
const query = ref('')
const unit = ref<'km' | 'mi'>('km')
const catalog = ref<Place[]>([])
const stops = ref<Stop[]>([])
const loading = ref(false)
const exporting = ref(false)
const suggestOpen = ref(false)
const dragFrom = ref(-1)
const mapEl = ref<HTMLElement | null>(null)
let map: L.Map | null = null
let layer: L.LayerGroup | null = null
let route: L.Polyline | null = null
let stampN = 1
let ownQuery = ''
let restoring = false
let rememberTimer = 0

const suggestions = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (q.length < 2 || /\d/.test(q) || /[,;:]/.test(q)) return []
  return catalog.value.filter((p) => p.name.toLowerCase().includes(q) || p.id.toLowerCase().includes(q)).slice(0, 12)
})

const legs = computed(() => {
  const out: number[] = []
  for (let i = 1; i < stops.value.length; i++) {
    const a = stops.value[i - 1]
    const b = stops.value[i]
    out.push(haversine(a.lat, a.lng, b.lat, b.lng))
  }
  return out
})

const totalKm = computed(() => legs.value.reduce((sum, km) => sum + km, 0))

const totalLabel = computed(() => {
  if (stops.value.length < 2) return ''
  return formatKm(totalKm.value)
})

const chapterLabel = computed(() => {
  const { b, c } = store.currentBCV
  if (!(b > 0) || !(c >= 0)) return store.t('Add this chapter')
  return `${store.t('Add this chapter')}: ${store.bookName(b)} ${c}`
})

function stamp(p: Place): Stop {
  stampN += 1
  return { ...p, key: `${p.id}-${stampN}` }
}

function haversine(lat1: number, lon1: number, lat2: number, lon2: number) {
  const r = 6371
  const dLat = ((lat2 - lat1) * Math.PI) / 180
  const dLon = ((lon2 - lon1) * Math.PI) / 180
  const s1 = Math.sin(dLat / 2)
  const s2 = Math.sin(dLon / 2)
  const h = s1 * s1 + Math.cos((lat1 * Math.PI) / 180) * Math.cos((lat2 * Math.PI) / 180) * s2 * s2
  return 2 * r * Math.asin(Math.min(1, Math.sqrt(h)))
}

function formatKm(km: number) {
  return unit.value === 'mi' ? `${(km * 0.621371).toFixed(2)} ${store.t('miles')}` : `${km.toFixed(2)} ${store.t('km')}`
}

let hideTimer = 0
function hideSuggestions() {
  window.clearTimeout(hideTimer)
  hideTimer = window.setTimeout(() => {
    suggestOpen.value = false
  }, 160)
}
function showSuggestions() {
  window.clearTimeout(hideTimer)
  suggestOpen.value = true
}

function remember() {
  window.clearTimeout(rememberTimer)
  rememberTimer = window.setTimeout(() => {
    const payload = JSON.stringify({ title: title.value, unit: unit.value, ids: stops.value.map((s) => s.id) })
    ownQuery = payload
    if (props.tab.query !== payload) props.tab.query = payload
    const named = title.value.trim()
    props.tab.label = named || store.t('Journey')
    void store.saveSettings()
  }, 250)
}

function addPlace(p: Place) {
  stops.value = [...stops.value, stamp(p)]
  query.value = ''
  suggestOpen.value = false
}

function appendFound(found: Place[]) {
  if (!found.length) {
    $q.notify({ message: store.t('No places in that passage'), type: 'warning' })
    return
  }
  const seen = new Set(stops.value.map((s) => s.id))
  const added = found.filter((p) => p.id && !seen.has(p.id))
  if (!added.length) {
    $q.notify({ message: store.t('Those places are already in the journey.'), type: 'info' })
    return
  }
  stops.value = [...stops.value, ...added.map(stamp)]
  $q.notify({ message: `${added.length} ${store.t('places added to the journey')}`, type: 'positive' })
}

async function search() {
  const q = query.value.trim()
  if (!q) return
  loading.value = true
  try {
    const found = (await callGo<Place[]>('SearchMapLocations', q)) || []
    if (!found.length) {
      $q.notify({ message: store.t('Location not found'), type: 'warning' })
      return
    }
    appendFound(found)
    query.value = ''
  } finally {
    loading.value = false
  }
}

function onEnter() {
  const q = query.value.trim()
  if (!q) return
  if (suggestions.value.length && !/\d/.test(q) && !/[,;:]/.test(q)) {
    const exact = suggestions.value.find((p) => p.name.toLowerCase() === q.toLowerCase())
    addPlace(exact || suggestions.value[0])
    return
  }
  void search()
}

async function addChapter() {
  const { b, c } = store.currentBCV
  if (!(b > 0) || !(c >= 0)) return
  const ref = `${store.bookName(b, true)} ${c}`
  loading.value = true
  try {
    const found = (await callGo<Place[]>('SearchMapLocations', ref)) || []
    appendFound(found)
  } finally {
    loading.value = false
  }
}

function move(i: number, dir: number) {
  const j = i + dir
  if (j < 0 || j >= stops.value.length) return
  const next = stops.value.slice()
  const [item] = next.splice(i, 1)
  next.splice(j, 0, item)
  stops.value = next
}

function dropOn(i: number) {
  const from = dragFrom.value
  dragFrom.value = -1
  if (from < 0 || from === i || from >= stops.value.length) return
  const next = stops.value.slice()
  const [item] = next.splice(from, 1)
  next.splice(i, 0, item)
  stops.value = next
}

function removeStop(i: number) {
  stops.value = stops.value.filter((_, at) => at !== i)
}

function reverse() {
  stops.value = stops.value.slice().reverse()
}

function clearStops() {
  stops.value = []
}

function numberedIcon(n: number) {
  return L.divIcon({
    className: 'bm-journey-pin',
    html: `<span>${n}</span>`,
    iconSize: [22, 22],
    iconAnchor: [11, 11],
  })
}

function draw() {
  if (!map || !layer) return
  layer.clearLayers()
  route?.remove()
  route = null
  stops.value.forEach((s, i) => {
    const marker = L.marker([s.lat, s.lng], { icon: numberedIcon(i + 1) })
    marker.bindTooltip(`${i + 1}. ${s.name}`)
    marker.on('click', () => openArticle(s))
    marker.addTo(layer as L.LayerGroup)
  })
  if (stops.value.length >= 2) {
    route = L.polyline(stops.value.map((s) => [s.lat, s.lng] as [number, number]), { color: '#1d4ed8', weight: 3 }).addTo(map as L.Map)
  }
  fit()
}

function fit() {
  if (!map) return
  if (!stops.value.length) {
    map.setView([31.777, 35.235], 8)
    return
  }
  if (stops.value.length === 1) {
    map.setView([stops.value[0].lat, stops.value[0].lng], 9)
    return
  }
  const bounds = L.latLngBounds(stops.value.map((s) => [s.lat, s.lng] as [number, number]))
  map.fitBounds(bounds.pad(0.25), { maxZoom: 10 })
}

function focusStop(i: number) {
  const s = stops.value[i]
  if (s) map?.setView([s.lat, s.lng], 10)
}

function openArticle(place: Place) {
  store.openInArea2('Locations', { query: place.id, label: place.name || place.id }, true)
}

async function copyItinerary() {
  const lines = stops.value.map((s, i) => {
    const leg = i === 0 ? '' : ` (${formatKm(legs.value[i - 1])})`
    return `${i + 1}. ${s.name}${leg}`
  })
  if (stops.value.length >= 2) lines.push(`${store.t('Straight-line distance')}: ${formatKm(totalKm.value)}`)
  try {
    await navigator.clipboard.writeText(lines.join('\n'))
    $q.notify({ message: store.t('Itinerary copied'), type: 'positive' })
  } catch {
    $q.notify({ message: lines.join('\n'), timeout: 8000 })
  }
}

function loadImage(src: string) {
  return new Promise<HTMLImageElement>((resolve, reject) => {
    const img = new Image()
    img.onload = () => resolve(img)
    img.onerror = () => reject(new Error('image'))
    img.src = src
  })
}

function fileName() {
  const raw = title.value.trim() || 'journey'
  const safe = raw.replace(/[^\p{L}\p{N} _-]+/gu, '').trim() || 'journey'
  return `${safe}.png`
}

function paintLabel(ctx: CanvasRenderingContext2D, text: string, x: number, y: number) {
  ctx.strokeText(text, x, y)
  ctx.fillText(text, x, y)
}

async function exportImage() {
  if (!stops.value.length || exporting.value) return
  exporting.value = true
  try {
    const rendered = await callGo<JourneyPicture>('RenderJourneyMap', stops.value.map((s) => ({
      id: s.id, name: s.name, lat: s.lat, lng: s.lng,
    })))
    if (!rendered?.png) return
    const src = rendered.png.startsWith('data:') ? rendered.png : `data:image/png;base64,${rendered.png}`
    const img = await loadImage(src)
    const legend = 40 + stops.value.length * 18 + 24
    const canvas = document.createElement('canvas')
    canvas.width = Math.max(img.width, 420)
    canvas.height = img.height + legend
    const ctx = canvas.getContext('2d')
    if (!ctx) return
    ctx.fillStyle = '#f7f4ea'
    ctx.fillRect(0, 0, canvas.width, canvas.height)
    ctx.drawImage(img, 0, 0)
    const scaleX = img.width / (rendered.width || img.width)
    const scaleY = img.height / (rendered.height || img.height)
    ctx.font = '600 14px sans-serif'
    ctx.textBaseline = 'middle'
    ctx.lineWidth = 4
    ctx.lineJoin = 'round'
    ctx.strokeStyle = 'rgba(255,255,255,0.94)'
    ctx.fillStyle = '#1a2744'
    ;(rendered.pins || []).forEach((pin, i) => {
      const name = stops.value[i]?.name
      if (!name) return
      const wide = ctx.measureText(name).width
      let x = pin.x * scaleX + 16
      if (x + wide > img.width - 8) x = Math.max(8, pin.x * scaleX - 16 - wide)
      paintLabel(ctx, name, x, pin.y * scaleY)
    })
    if (rendered.tiles) {
      ctx.font = '12px sans-serif'
      ctx.textBaseline = 'alphabetic'
      paintLabel(ctx, '© OpenStreetMap contributors', 8, img.height - 8)
    }
    let y = img.height + 24
    ctx.textBaseline = 'middle'
    ctx.font = '600 16px sans-serif'
    paintLabel(ctx, title.value.trim() || store.t('Journey'), 12, y)
    y += 22
    ctx.font = '14px sans-serif'
    stops.value.forEach((s, i) => {
      const leg = i === 0 ? '' : `    ${formatKm(legs.value[i - 1])}`
      paintLabel(ctx, `${i + 1}. ${s.name}${leg}`, 12, y)
      y += 18
    })
    ctx.font = '600 14px sans-serif'
    paintLabel(ctx, `${store.t('Straight-line distance')}: ${formatKm(totalKm.value)}`, 12, y)
    const path = await callGo<string>('SavePNG', fileName(), canvas.toDataURL('image/png'))
    if (path) {
      $q.notify({
        message: `${store.t('Saved to')} ${path}`,
        caption: rendered.tiles ? '' : store.t('The picture was saved without map tiles.'),
        type: 'positive',
      })
    }
  } catch (err) {
    $q.notify({ message: String(err), type: 'negative' })
  } finally {
    exporting.value = false
  }
}

function plainJourneyQuery(raw: string) {
  const text = raw.trim()
  if (!text || text.startsWith('{')) return ''
  return text
}

async function openJourneyQuery(raw: string) {
  if (!raw || raw === ownQuery) return
  const typed = plainJourneyQuery(raw)
  if (!typed) {
    await restore(raw)
    return
  }
  query.value = typed
  await search()
}

async function restore(raw: string) {
  if (!raw || raw === ownQuery) return
  let saved: { title?: string; unit?: string; ids?: string[] } | null = null
  try {
    const parsed = JSON.parse(raw)
    if (parsed && Array.isArray(parsed.ids)) saved = parsed
  } catch {
    saved = null
  }
  if (!saved) return
  restoring = true
  title.value = String(saved.title || '')
  unit.value = saved.unit === 'mi' ? 'mi' : 'km'
  const next: Stop[] = []
  for (const id of saved.ids || []) {
    const place = catalog.value.find((p) => p.id === id)
    if (place) next.push(stamp(place))
  }
  stops.value = next
  ownQuery = raw
  restoring = false
}

onMounted(async () => {
  catalog.value = (await callGo<Place[]>('ListMapPlaces')) || []
  await openJourneyQuery(props.tab.query || '')
  await nextTick()
  if (!mapEl.value) return
  map = L.map(mapEl.value, { center: [31.777, 35.235], zoom: 8 })
  L.tileLayer(`${store.mediaBaseURL}/maptile/{z}/{x}/{y}.png`, {
    attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>',
    maxZoom: 19,
  }).addTo(map)
  layer = L.layerGroup().addTo(map)
  draw()
  setTimeout(() => map?.invalidateSize(), 200)
})

onActivated(() => {
  setTimeout(() => map?.invalidateSize(), 50)
})

onUnmounted(() => {
  window.clearTimeout(rememberTimer)
  map?.remove()
  map = null
})

watch(query, (q) => {
  if (q.trim()) showSuggestions()
})
watch(stops, () => {
  draw()
  if (!restoring) remember()
})
watch(unit, () => {
  if (!restoring) remember()
})
watch(() => props.tab.query, (q) => {
  if (q && q !== ownQuery) void openJourneyQuery(q)
})
</script>

<style scoped>
.bm-leaflet {
  min-height: 220px;
  z-index: 0;
}
.bm-suggest {
  z-index: 1100;
  top: 40px;
  background: #fff;
  max-height: 240px;
  overflow: auto;
}
.bm-stop {
  padding: 2px 6px;
  cursor: grab;
}
.bm-stop:hover {
  background: rgba(34, 197, 94, 0.12);
}
.bm-stop-no {
  width: 22px;
  height: 22px;
  margin-right: 8px;
  border-radius: 50%;
  background: #1d4ed8;
  color: #fff;
  font-size: 12px;
  font-weight: 700;
  line-height: 22px;
  text-align: center;
}
:global(.bm-journey-pin span) {
  display: block;
  width: 22px;
  height: 22px;
  border-radius: 50%;
  background: #1d4ed8;
  color: #fff;
  border: 2px solid #fff;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.45);
  font-size: 12px;
  font-weight: 700;
  line-height: 18px;
  text-align: center;
}
</style>

<style>
body.body--dark .bm-suggest {
  background: #1d1d1d;
  color: #f2f2f2;
}
</style>
