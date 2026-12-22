<template>
  <q-dialog v-model="open">
    <q-card style="width: min(94vw, 560px); max-width: 94vw; height: min(82vh, 620px)" class="column no-wrap">
      <q-card-section class="row items-center q-py-sm">
        <div class="text-subtitle1 text-weight-bold">{{ store.t('Manage Modules') }}</div>
        <q-space />
        <q-btn flat dense round icon="refresh" :loading="loading" @click="load(true)">
          <q-tooltip>{{ store.t('Refresh catalog from GitHub') }}</q-tooltip>
        </q-btn>
        <q-btn flat dense round icon="close" v-close-popup />
      </q-card-section>
      <q-separator />
      <q-card-section class="q-py-xs">
        <div class="row items-center q-gutter-xs">
          <q-btn-toggle
            v-model="category"
            dense
            no-caps
            toggle-color="primary"
            :options="[
              { label: store.t('Bibles'), value: 'bibles' },
              { label: store.t('Commentaries'), value: 'commentaries' },
              { label: store.t('Books'), value: 'books' },
            ]"
          />
          <q-space />
          <q-toggle v-model="installedOnly" dense :label="store.t('Installed')" />
        </div>
        <q-input
          v-model="filter"
          dense
          outlined
          clearable
          class="q-mt-xs"
          :placeholder="store.t('Filter modules...')"
        />
      </q-card-section>
      <q-separator />
      <q-scroll-area class="col q-pa-xs">
        <div v-if="loading && !modules.length" class="text-center text-grey q-pa-lg">
          <q-spinner size="24px" color="primary" class="q-mr-xs" />
          {{ store.t('Loading...') }}
        </div>
        <div v-else-if="!filtered.length" class="text-center text-grey q-pa-lg">
          {{ store.t('No modules found.') }}
        </div>
        <q-list v-else dense separator>
          <q-item v-for="m in filtered" :key="(m.custom ? 'custom:' : '') + m.category + '/' + m.name">
            <q-item-section>
              <q-item-label class="row items-center q-gutter-xs">
                <span class="text-weight-medium">{{ m.name }}</span>
                <q-badge v-if="m.custom" color="amber-8" text-color="white" :label="store.t('Custom')" />
                <q-badge v-if="m.core" color="secondary" text-color="dark" :label="store.t('Core')" />
                <q-badge v-else-if="m.installed" color="positive" outline :label="store.t('Installed')" />
              </q-item-label>
              <q-item-label caption>{{ formatSize(m.sizeBytes) }}</q-item-label>
            </q-item-section>
            <q-item-section side>
              <q-btn
                v-if="!m.installed"
                flat
                dense
                no-caps
                color="primary"
                icon="download"
                :label="store.t('Install')"
                :loading="busyKey === (m.custom ? 'custom:' : '') + m.category + '/' + m.name"
                @click="installMod(m)"
              />
              <q-btn
                v-else-if="!m.core"
                flat
                dense
                no-caps
                color="negative"
                icon="delete"
                :label="store.t('Delete')"
                :loading="busyKey === (m.custom ? 'custom:' : '') + m.category + '/' + m.name"
                @click="confirmDelete(m)"
              />
            </q-item-section>
          </q-item>
        </q-list>
      </q-scroll-area>
    </q-card>
  </q-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { useAppStore } from '../../stores/appStore'

interface ModuleInfo {
  category: string
  name: string
  targetRel: string
  zipRel: string
  sizeBytes: number
  installed: boolean
  core?: boolean
  custom?: boolean
}

const props = defineProps<{ modelValue: boolean }>()
const emit = defineEmits<{ (e: 'update:modelValue', v: boolean): void }>()

const store = useAppStore()
const $q = useQuasar()
const category = ref<'bibles' | 'commentaries' | 'books'>('bibles')
const installedOnly = ref(false)
const filter = ref('')
const loading = ref(false)
const busyKey = ref('')
const modules = ref<ModuleInfo[]>([])

const open = computed({
  get: () => props.modelValue,
  set: (v: boolean) => emit('update:modelValue', v),
})

function formatSize(bytes: number) {
  if (!bytes || bytes <= 0) return ''
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(0)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

const filtered = computed(() => {
  const q = filter.value.trim().toLowerCase()
  return modules.value.filter((m) => {
    if (m.category !== category.value) return false
    if (installedOnly.value && !m.installed) return false
    if (q && !m.name.toLowerCase().includes(q)) return false
    return true
  })
})

async function load(refresh = false) {
  loading.value = true
  try {
    modules.value = (await callGo<ModuleInfo[]>('ListInstallableModules', '', refresh)) || []
  } finally {
    loading.value = false
  }
}

async function installMod(m: ModuleInfo) {
  const key = `${m.custom ? 'custom:' : ''}${m.category}/${m.name}`
  busyKey.value = key
  try {
    await callGo('InstallDataModule', m.category, m.name, !!m.custom)
    m.installed = true
    await store.rescanResources()
    $q.notify({ message: `${m.name} ${store.t('installed')}`, type: 'positive', timeout: 2000 })
  } catch (err: any) {
    $q.notify({ message: String(err?.message || err || 'Download failed'), type: 'warning', timeout: 4000 })
  } finally {
    busyKey.value = ''
  }
}

function confirmDelete(m: ModuleInfo) {
  const sizeStr = formatSize(m.sizeBytes)
  $q.dialog({
    title: store.t('Delete'),
    message: `${store.t('Delete')} ${m.name}${sizeStr ? ` (${sizeStr})` : ''}?`,
    cancel: true,
    ok: { label: store.t('Delete'), color: 'negative', flat: true },
  }).onOk(async () => {
    const key = `${m.custom ? 'custom:' : ''}${m.category}/${m.name}`
    busyKey.value = key
    try {
      const freed = (await callGo<number>('DeleteDataModule', m.category, m.name, !!m.custom)) || 0
      m.installed = false
      await store.rescanResources()
      $q.notify({
        message: `${m.name} ${store.t('deleted')}${freed ? ` (${formatSize(freed)} freed)` : ''}`,
        type: 'info',
        timeout: 2500,
      })
    } catch (err: any) {
      $q.notify({ message: String(err?.message || err || 'Delete failed'), type: 'warning', timeout: 4000 })
    } finally {
      busyKey.value = ''
    }
  })
}

watch(open, (v) => {
  if (v) void load(false)
})
</script>
