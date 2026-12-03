<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs bm-minimal-hide">
      <q-select
        v-model="personId"
        :options="filtered"
        emit-value
        map-options
        use-input
        input-debounce="150"
        dense
        outlined
        options-dense
        virtual-scroll
        class="col"
        :label="store.t('Person')"
        @filter="onFilter"
        @update:model-value="load"
      />
      <q-btn flat dense round icon="person" @click="openCharacter">
        <q-tooltip>{{ store.t('Bible Characters') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="auto_stories" :title="store.t('Show All Verses')" @click="openVerses">
        <q-tooltip>{{ store.t('Show All Verses') }}</q-tooltip>
      </q-btn>
    </div>
    <q-scroll-area class="col q-pa-md bm-family">
      <div v-if="loading" class="text-center q-pa-lg"><q-spinner color="primary" /></div>
      <div v-else-if="graph.name" class="column q-gutter-md" style="max-width: 720px; margin: 0 auto">
        <div v-if="graph.parents.length">
          <div class="text-caption text-weight-bold bm-rel-label">{{ store.t('Parents') }}</div>
          <div class="row q-gutter-xs q-mt-xs">
            <q-btn v-for="p in graph.parents" :key="p.id" outline dense no-caps :color="sexColor(p.sex)" :icon="sexIcon(p.sex)" :label="p.name" @click="select(p.id)" />
          </div>
        </div>
        <q-card flat bordered class="text-center q-pa-md bm-person" :class="graph.sex === 'F' ? 'is-f' : 'is-m'">
          <div class="text-h5 text-weight-bold">{{ graph.name }}</div>
          <div v-if="graph.spouses.length" class="q-mt-sm">
            <div class="text-caption">{{ store.t(graph.spouses.length === 1 ? 'Spouse' : 'Spouses') }}</div>
            <div class="row justify-center q-gutter-xs q-mt-xs">
              <q-btn v-for="p in graph.spouses" :key="p.id" outline dense no-caps :color="sexColor(p.sex)" :icon="sexIcon(p.sex)" :label="p.name" @click="select(p.id)" />
            </div>
          </div>
        </q-card>
        <div v-if="graph.children.length">
          <div class="text-caption text-weight-bold bm-rel-label">{{ store.t('Children') }}</div>
          <div class="row q-gutter-xs q-mt-xs">
            <q-btn v-for="p in graph.children" :key="p.id" outline dense no-caps :color="sexColor(p.sex)" :icon="sexIcon(p.sex)" :label="p.name" @click="select(p.id)" />
          </div>
        </div>
        <q-expansion-item v-if="graph.siblings.length" dense icon="group" :label="`${store.t('Siblings')} (${graph.siblings.length})`">
          <div class="row q-gutter-xs q-pa-sm">
            <q-btn v-for="p in graph.siblings" :key="p.id" outline dense no-caps :color="sexColor(p.sex)" :label="p.name" @click="select(p.id)" />
          </div>
        </q-expansion-item>
        <q-expansion-item v-if="graph.siblings_same_father.length" dense icon="group" :label="`${store.t('Half-Siblings [same father]')} (${graph.siblings_same_father.length})`">
          <div class="row q-gutter-xs q-pa-sm">
            <q-btn v-for="p in graph.siblings_same_father" :key="p.id" outline dense no-caps :color="sexColor(p.sex)" :label="p.name" @click="select(p.id)" />
          </div>
        </q-expansion-item>
        <q-expansion-item v-if="graph.siblings_same_mother.length" dense icon="group" :label="`${store.t('Half-Siblings [same mother]')} (${graph.siblings_same_mother.length})`">
          <div class="row q-gutter-xs q-pa-sm">
            <q-btn v-for="p in graph.siblings_same_mother" :key="p.id" outline dense no-caps :color="sexColor(p.sex)" :label="p.name" @click="select(p.id)" />
          </div>
        </q-expansion-item>
        <q-expansion-item v-if="familyNodes.length > 1" dense icon="hub" :label="store.t('Relationship Graph')">
          <RelationGraph :nodes="familyNodes" :links="familyLinks" :center-id="graph.id" @select="select" />
        </q-expansion-item>
      </div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'
import RelationGraph, { RelLink, RelNode } from './RelationGraph.vue'

interface Person { id: number; name: string; sex: string; role?: string }
interface Graph {
  id: number
  name: string
  sex: string
  parents: Person[]
  spouses: Person[]
  children: Person[]
  siblings: Person[]
  siblings_same_father: Person[]
  siblings_same_mother: Person[]
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const people = ref<Person[]>([])
const filtered = ref<{ label: string; value: number }[]>([])
const personId = ref<number | null>(null)
const graph = ref<Graph>({
  id: 0, name: '', sex: '', parents: [], spouses: [], children: [], siblings: [], siblings_same_father: [], siblings_same_mother: [],
})
const loading = ref(false)

const familyNodes = computed<RelNode[]>(() => {
  const g = graph.value
  if (!g.name) return []
  const out: RelNode[] = [{ id: g.id, name: g.name, sex: g.sex }]
  const seen = new Set([g.id])
  for (const group of [g.parents, g.spouses, g.children, g.siblings, g.siblings_same_father, g.siblings_same_mother]) {
    for (const person of group) {
      if (seen.has(person.id)) continue
      seen.add(person.id)
      out.push({ id: person.id, name: person.name, sex: person.sex })
    }
  }
  return out
})

const familyLinks = computed<RelLink[]>(() => {
  const g = graph.value
  const links: RelLink[] = []
  const add = (people: Person[], label: string, reverse: boolean) => {
    for (const person of people) {
      links.push(reverse ? { from: person.id, to: g.id, label } : { from: g.id, to: person.id, label })
    }
  }
  add(g.parents, store.t('Parents'), true)
  add(g.spouses, store.t(g.spouses.length === 1 ? 'Spouse' : 'Spouses'), false)
  add(g.children, store.t('Children'), false)
  add(g.siblings, store.t('Siblings'), false)
  add(g.siblings_same_father, store.t('Half-Siblings [same father]'), false)
  add(g.siblings_same_mother, store.t('Half-Siblings [same mother]'), false)
  return links
})

function sexColor(sex: string) {
  if (store.settings.dark_mode) return sex === 'F' ? 'pink-3' : 'light-blue-4'
  return sex === 'F' ? 'pink' : 'primary'
}
function sexIcon(sex: string) {
  return sex === 'F' ? 'face_3' : 'face'
}

function resolveId() {
  const q = (props.tab.query || '').trim()
  if (!q) return 994
  const asId = q.match(/^(?:BP)?(\d+)$/i)
  if (asId) return Number(asId[1])
  const needle = q.toLowerCase()
  const exact = people.value.find((p) => p.name.toLowerCase() === needle)
  if (exact) return exact.id
  const starts = people.value.find((p) => p.name.toLowerCase().startsWith(needle))
  if (starts) return starts.id
  const partial = people.value.find((p) => p.name.toLowerCase().includes(needle))
  return partial?.id || 0
}

function showMatches(id: number) {
  const needle = (props.tab.query || '').trim().toLowerCase()
  let rows = needle ? people.value.filter((p) => p.name.toLowerCase().includes(needle)) : people.value.slice()
  const current = people.value.find((p) => p.id === id)
  if (current && !rows.some((p) => p.id === current.id)) rows = [current, ...rows]
  else if (current && !needle) rows = [current, ...rows.filter((p) => p.id !== current.id)]
  filtered.value = rows.map((p) => ({ label: p.name, value: p.id }))
}

function onFilter(val: string, update: (fn: () => void) => void) {
  update(() => {
    const q = val.trim().toLowerCase()
    let rows = q ? people.value.filter((p) => p.name.toLowerCase().includes(q)) : people.value
    const current = people.value.find((p) => p.id === personId.value)
    if (current && !rows.some((p) => p.id === current.id)) rows = [current, ...rows]
    filtered.value = rows.map((p) => ({ label: p.name, value: p.id }))
  })
}

async function load(id = personId.value) {
  if (!id) return
  loading.value = true
  try {
    graph.value = await callGo<Graph>('GetFamilyGraph', id)
  } finally {
    loading.value = false
  }
}

function rememberPerson(id: number) {
  const next = `BP${id}`
  if (props.tab.query !== next) props.tab.query = next
}

function select(id: number) {
  personId.value = id
  rememberPerson(id)
  if (!filtered.value.some((o) => o.value === id)) {
    const p = people.value.find((x) => x.id === id)
    if (p) filtered.value = [{ label: p.name, value: p.id }, ...filtered.value]
  }
  load(id)
}

function openCharacter() {
  if (!personId.value) return
  store.openInArea2('Characters', { query: `BP${personId.value}`, label: graph.value.name || store.t('Person') }, true)
}
function openVerses() {
  if (!personId.value) return
  store.openInArea2('Verses', { query: `BP${personId.value}`, label: graph.value.name || `BP${personId.value}` }, true)
}

watch(() => props.tab.query, () => {
  if (!people.value.length) return
  const id = resolveId()
  showMatches(id)
  if (!id) {
    personId.value = null
    graph.value = { id: 0, name: '', sex: '', parents: [], spouses: [], children: [], siblings: [], siblings_same_father: [], siblings_same_mother: [] }
    return
  }
  if (id !== personId.value) select(id)
})

onMounted(async () => {
  people.value = (await callGo<Person[]>('ListPeople')) || []
  personId.value = resolveId() || null
  if (personId.value) rememberPerson(personId.value)
  showMatches(personId.value || 0)
  if (personId.value) await load()
})
</script>

<style scoped>
.bm-rel-label { color: #6b7280; letter-spacing: 0.04em; text-transform: uppercase; }
.bm-person.is-m { background: #dbeafe; color: #1e40af; }
.bm-person.is-f { background: #fce7f3; color: #9d174d; }
</style>
