<template>
  <div class="bm-library-setup">
    <q-card class="bm-library-card">
      <q-card-section>
        <div class="text-h6 text-secondary">{{ title }}</div>
        <div class="text-body2 q-mt-sm">{{ detail }}</div>
        <q-linear-progress
          class="q-mt-md"
          rounded
          size="10px"
          color="secondary"
          :indeterminate="indeterminate"
          :value="ratio"
        />
        <div v-if="countLabel" class="text-caption q-mt-sm">{{ countLabel }}</div>
        <div v-if="progress.name" class="text-caption ellipsis">{{ progress.name }}</div>
      </q-card-section>
      <q-card-actions v-if="!running" align="right">
        <q-btn v-if="report?.missing" color="primary" no-caps :label="store.t('Retry')" @click="$emit('retry')" />
        <q-btn v-else flat no-caps color="primary" :label="store.t('Continue')" @click="$emit('dismiss')" />
      </q-card-actions>
    </q-card>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useAppStore } from '../../stores/appStore'

const props = defineProps<{
  running: boolean
  progress: { phase?: string; action?: string; index?: number; total?: number; name?: string; bytes?: number; size?: number }
  report: { changed?: number; errors?: string[]; offline?: boolean; missing?: boolean } | null
}>()
defineEmits<{ retry: []; dismiss: [] }>()

const store = useAppStore()

const title = computed(() => {
  if (props.running) {
    if (props.progress.action === 'upgrade') return store.t('Upgrading')
    if (props.progress.action === 'download') return store.t('Downloading')
    return store.t('Checking BibleMate data…')
  }
  return store.t('BibleMate data')
})

const detail = computed(() => {
  if (props.running) {
    if (props.progress.phase === 'podcast') return store.t('Checking the podcast…')
    if (props.progress.phase === 'audio') return store.t('Checking Bible audio…')
    if (props.progress.phase === 'workspace') return store.t('Checking the agent workspace…')
    if (props.progress.phase === 'custom_data') return store.t('Checking custom data…')
    return store.t('Checking Bible data…')
  }
  const report = props.report
  if (!report) return ''
  if (report.offline && report.missing) return store.t('Bible data is not installed and GitHub could not be reached.')
  if (report.offline) return store.t('Could not check for updates. The data already on this computer will be used.')
  if (report.missing) return store.t('Bible data is still missing.')
  if (report.errors && report.errors.length) {
    const joined = report.errors.join(' ')
    if (/dial tcp|no such host|network is unreachable|connection refused|timeout|deadline exceeded|eof|tls|offline/i.test(joined)) {
      return store.t('Internet connection is required to download.')
    }
    return store.t('Some files could not be downloaded.')
  }
  if ((report.changed || 0) > 0) return store.t('Updated {n} files.').replace('{n}', String(report.changed))
  return store.t('Library is up to date.')
})

const ratio = computed(() => {
  const size = Number(props.progress.size || 0)
  const bytes = Number(props.progress.bytes || 0)
  if (size > 0) return Math.min(1, bytes / size)
  const total = Number(props.progress.total || 0)
  const index = Number(props.progress.index || 0)
  if (total > 0) return Math.min(1, index / total)
  return 0
})

const indeterminate = computed(() => props.running && ratio.value <= 0)

const countLabel = computed(() => {
  const total = Number(props.progress.total || 0)
  const index = Number(props.progress.index || 0)
  if (!props.running || total <= 0) return ''
  return `${index} / ${total}`
})
</script>

<style scoped>
.bm-library-setup {
  position: fixed;
  inset: 0;
  z-index: 7000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  background: rgba(0, 0, 0, 0.46);
}
.bm-library-card {
  width: 480px;
  max-width: 100%;
}
</style>
