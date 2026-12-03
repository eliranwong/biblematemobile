<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-input
        v-model="query"
        dense
        outlined
        class="col"
        style="min-width: 100px"
        :placeholder="store.t('Search for a name or meaning')"
        enterkeyhint="search"
        @keydown.enter.prevent="remember"
        @keyup.up="restore"
      >
        <template #append>
          <q-btn flat dense round size="sm" icon="history" @click="restore">
            <q-tooltip>{{ store.t('Restore last entry') }}</q-tooltip>
          </q-btn>
        </template>
      </q-input>
      <q-badge color="primary">{{ shown.length }}</q-badge>
      <q-btn flat dense round icon="table_chart" title="XLSX" :disable="!shown.length" @click="exportAs(true)">
        <q-tooltip>XLSX</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="content_copy" :title="store.t('Copy')" :disable="!shown.length" @click="copyNames">
        <q-tooltip>{{ store.t('Copy') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="download" title="TXT" :disable="!shown.length" @click="exportAs(false)">
        <q-tooltip>TXT</q-tooltip>
      </q-btn>
    </div>
    <div v-if="showingSimilar" class="text-caption text-secondary q-px-sm q-pt-xs">{{ store.t('Similar names') }}</div>
    <q-virtual-scroll class="col" :items="shown" :virtual-scroll-item-size="52" v-slot="{ item }">
      <q-item dense class="q-py-xs">
        <q-item-section side>
          <q-chip clickable dense color="primary" text-color="white" icon="badge">
            {{ item.name }}
            <q-menu>
              <q-list dense style="min-width: 180px">
                <q-item v-for="dest in destinations" :key="dest.title" clickable v-close-popup @click="open(dest.title, item.name)">
                  <q-item-section>{{ dest.label }}</q-item-section>
                </q-item>
              </q-list>
            </q-menu>
          </q-chip>
        </q-item-section>
        <q-item-section>
          <span v-if="seeTarget(item.meaning)" class="cursor-pointer text-primary" @click="jumpTo(item.meaning)">{{ item.meaning }}</span>
          <span v-else>{{ item.meaning }}</span>
        </q-item-section>
        <q-item-section side>
          <q-btn flat dense round size="sm" icon="close" @click="removeName(item)">
            <q-tooltip>{{ store.t('Remove') }}</q-tooltip>
          </q-btn>
        </q-item-section>
      </q-item>
    </q-virtual-scroll>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'

interface BibleName { name: string; meaning: string }

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()
const names = ref<BibleName[]>([])
const query = ref(props.tab.query || '')
const lastQuery = ref('')

const destinations = computed(() => [
  { title: 'Characters', label: store.t('Search: Characters') },
  { title: 'Locations', label: store.t('Search: Locations') },
  { title: 'Dictionaries', label: store.t('Search: Dictionaries') },
  { title: 'Encyclopedias', label: store.t('Search: Encyclopedias') },
])

function seeTarget(meaning: string) {
  const match = String(meaning || '').match(/^See (.+)$/)
  return match ? match[1].trim() : ''
}

function jumpTo(meaning: string) {
  const name = seeTarget(meaning)
  if (!name) return
  showingSimilar.value = false
  similar.value = []
  query.value = name
}

function removeName(item: BibleName) {
  if (showingSimilar.value) similar.value = similar.value.filter((n) => n.name !== item.name)
  else names.value = names.value.filter((n) => n.name !== item.name)
  $q.notify({ message: `${store.t('Removed')}: ${item.name}`, type: 'warning', timeout: 1200 })
}

function nameLocale() {
  if (store.settings.ui_language === 'sc') return 'zh-Hans'
  if (store.settings.ui_language === 'tc') return 'zh-Hant'
  return 'en'
}

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return names.value
  return names.value.filter((n) => n.name.toLowerCase().includes(q) || n.meaning.toLowerCase().includes(q))
})
const similar = ref<BibleName[]>([])
const showingSimilar = ref(false)
const shown = computed(() => (showingSimilar.value ? similar.value : filtered.value))

async function load() {
  const res = (await callGo<Record<string, string>>('GetBibleNames', '')) || {}
  const locale = nameLocale()
  names.value = Object.keys(res)
    .map((name) => ({ name, meaning: res[name] || '' }))
    .sort((a, b) => a.name.localeCompare(b.name, locale))
  if (query.value.trim()) await remember()
}

async function remember() {
  const q = query.value.trim()
  if (q) lastQuery.value = q
  if (!q || filtered.value.length) {
    showingSimilar.value = false
    similar.value = []
    return
  }
  const hits = (await callGo<{ path: string; title: string }[]>('SearchBibleNames', q)) || []
  similar.value = hits.map((hit) => ({ name: hit.path, meaning: hit.title || '' }))
  showingSimilar.value = similar.value.length > 0
}

function restore() {
  if (!query.value.trim() && lastQuery.value) query.value = lastQuery.value
}

function open(title: string, name: string) {
  store.openInArea2(title, { query: name, label: name }, true)
}

async function copyNames() {
  const body = shown.value.map((n) => `${n.name}: ${n.meaning}`).join('\n')
  if (!body) return
  await navigator.clipboard.writeText(body)
  $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
}

async function exportAs(xlsx: boolean) {
  const rows = shown.value.map((n) => [n.name, n.meaning])
  if (!rows.length) return
  if (xlsx) {
    const saved = await callGo<string>('ExportXLSX', 'BibleNames', ['Name', 'Meaning'], rows, 'Bible Names')
    if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
    return
  }
  const body = rows.map(([n, m]) => `${n}: ${m}`).join('\n')
  const saved = await callGo<string>('ExportTXT', 'BibleNames', body)
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

watch(query, () => {
  showingSimilar.value = false
})
watch(() => props.tab.query, (q) => {
  if (!q) return
  query.value = q
  void remember()
})
watch(() => store.settings.ui_language, () => {
  void load()
})
onMounted(load)
</script>
