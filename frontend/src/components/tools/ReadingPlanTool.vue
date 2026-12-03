<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-sm bm-minimal-hide" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-btn flat dense round icon="chevron_left" :disable="day <= 1" @click="setDay(day - 1)">
        <q-tooltip>{{ store.t('Previous Day') }}</q-tooltip>
      </q-btn>
      <q-select
        v-model="day"
        :options="filteredDays"
        emit-value
        map-options
        use-input
        input-debounce="0"
        dense
        outlined
        options-dense
        class="bm-one-line"
        style="width: 112px"
        @filter="filterDays"
      />
      <q-btn flat dense round icon="chevron_right" :disable="day >= 365" @click="setDay(day + 1)">
        <q-tooltip>{{ store.t('Next Day') }}</q-tooltip>
      </q-btn>
      <q-space />
      <q-btn flat dense round icon="today" :title="store.t('Today')" @click="setDay(today)">
        <q-tooltip>{{ store.t('Today') }}</q-tooltip>
      </q-btn>
      <q-btn flat dense round icon="fast_forward" :title="store.t('Next Unread')" @click="jumpUnread">
        <q-tooltip>{{ store.t('Next Unread') }}</q-tooltip>
      </q-btn>
    </div>

    <q-scroll-area class="col q-pa-md">
      <q-card flat bordered class="q-mb-md">
        <q-card-section class="q-py-sm">
          <div class="row items-center">
            <div class="text-weight-medium">{{ doneCount }} / 365 {{ store.t('days') }} ({{ percent }}%)</div>
            <q-space />
            <q-badge :color="streak > 0 ? 'orange' : 'grey'">{{ store.t('Streak') }}: {{ streak }} {{ store.t('days') }}</q-badge>
          </div>
          <q-linear-progress class="q-mt-sm" :value="doneCount / 365" rounded size="10px" />
        </q-card-section>
      </q-card>

      <div class="row items-center q-mb-sm">
        <div class="text-h6">{{ store.t('Day') }} {{ day }}</div>
        <q-space />
        <q-checkbox :model-value="isDone" :label="store.t('Mark Day Complete')" @update:model-value="toggleDone" />
      </div>

      <q-card v-for="(p, idx) in passages" :key="idx" flat bordered class="q-mb-sm">
        <q-card-section class="row items-center q-py-sm">
          <q-icon name="menu_book" color="primary" class="q-mr-sm" />
          <div class="text-body1">{{ p.ref }}</div>
          <q-space />
          <q-btn flat dense no-caps color="primary" icon="open_in_new" :label="store.t('Read')" @click="read(p)" />
        </q-card-section>
      </q-card>
      <div v-if="!passages.length" class="text-grey">{{ store.t('No readings for this day.') }}</div>

      <div class="row justify-end q-mt-sm q-gutter-sm">
        <q-btn flat dense no-caps color="secondary" icon="auto_stories" :label="store.t('Read All in Verses')" :disable="!passages.length" @click="readAll" />
      </div>

      <q-expansion-item class="q-mt-md" icon="grid_view" :label="store.t('365-Day Overview')" header-class="rounded-borders" style="border: 1px solid rgba(128,128,128,0.3)">
        <div class="row q-gutter-xs q-pa-sm">
          <q-btn
            v-for="n in 365"
            :key="n"
            dense
            no-caps
            :outline="n !== day && !completed.has(n)"
            :color="n === day ? 'primary' : completed.has(n) ? 'positive' : 'grey'"
            :label="String(n)"
            style="width: 40px"
            @click="setDay(n)"
          />
        </div>
        <div class="row justify-end q-pa-sm">
          <q-btn flat dense no-caps color="negative" icon="restart_alt" :label="store.t('Reset Progress')" @click="resetProgress" />
        </div>
      </q-expansion-item>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'

interface Passage { ref: string; b: number; c: number; v: number; chapter_only: boolean }

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()

function dayOfYear() {
  const now = new Date()
  const start = new Date(now.getFullYear(), 0, 1)
  const today = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  const yday = Math.round((today.getTime() - start.getTime()) / 86400000) + 1
  return Math.min(365, Math.max(1, yday))
}

const today = dayOfYear()
const fromQuery = Number(props.tab.query)
const day = ref(fromQuery >= 1 && fromQuery <= 365 ? fromQuery : today)
const passages = ref<Passage[]>([])
const dayOptions = computed(() =>
  Array.from({ length: 365 }, (_, i) => ({ label: `${store.t('Day')} ${i + 1}`, value: i + 1 })),
)
const filteredDays = ref<{ label: string; value: number }[]>([])
function filterDays(val: string, update: (fn: () => void) => void) {
  update(() => {
    const q = val.trim().toLowerCase()
    filteredDays.value = q
      ? dayOptions.value.filter((opt) => opt.label.toLowerCase().includes(q) || String(opt.value).startsWith(q))
      : dayOptions.value
  })
}
watch(dayOptions, (opts) => {
  filteredDays.value = opts
}, { immediate: true })

const completed = computed(() => new Set<number>((store.settings.reading_plan_completed || []).map(Number)))
const doneCount = computed(() => completed.value.size)
const percent = computed(() => Math.round((doneCount.value / 365) * 1000) / 10)
const isDone = computed(() => completed.value.has(day.value))
const streak = computed(() => {
  const set = completed.value
  if (!set.size) return 0
  let anchor = set.has(today) ? today : today - 1
  let n = 0
  while (anchor >= 1 && set.has(anchor)) {
    n++
    anchor--
  }
  return n
})

function setDay(n: number) {
  day.value = Math.min(365, Math.max(1, n))
}

async function load() {
  passages.value = (await callGo<Passage[]>('GetReadingDay', day.value)) || []
}

function saveCompleted(next: number[]) {
  store.settings.reading_plan_completed = next
  store.saveSettings()
}

function toggleDone(on: boolean) {
  const cur = new Set(completed.value)
  if (on) cur.add(day.value)
  else cur.delete(day.value)
  saveCompleted([...cur].sort((a, b) => a - b))
}

function jumpUnread() {
  for (let n = 1; n <= 365; n++) {
    if (!completed.value.has(n)) {
      setDay(n)
      return
    }
  }
  $q.notify({ message: store.t('All 365 days completed!'), type: 'positive' })
}

function resetProgress() {
  saveCompleted([])
  $q.notify({ message: store.t('Progress reset'), type: 'info' })
}

function read(p: Passage) {
  store.openInArea1(store.currentBible, p.b, p.c, p.v)
}

function readAll() {
  const query = passages.value
    .map((p) => (p.chapter_only ? `${p.ref}:1-180` : p.ref))
    .join('; ')
  store.openInArea2('Verses', { query, label: `${store.t('Day')} ${day.value}` }, true)
}

watch(day, load)
watch(() => store.settings.ui_language, load)
onMounted(load)
</script>
