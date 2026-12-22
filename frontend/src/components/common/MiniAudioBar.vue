<template>
  <div v-if="visible" class="bm-mini-audio row items-center no-wrap q-gutter-xs" @click.stop>
    <q-btn flat dense round size="sm" :icon="paused ? 'play_arrow' : 'pause'" @click="togglePlay">
      <q-tooltip>{{ store.t(paused ? 'Play' : 'Pause') }}</q-tooltip>
    </q-btn>
    <q-btn flat dense round size="xs" icon="replay_10" @click="seek(-10)">
      <q-tooltip>-10s</q-tooltip>
    </q-btn>
    <q-btn flat dense round size="xs" icon="forward_10" @click="seek(10)">
      <q-tooltip>+10s</q-tooltip>
    </q-btn>
    <span class="bm-mini-audio-time">{{ fmt(currentTime) }}<template v-if="duration"> / {{ fmt(duration) }}</template></span>
    <q-btn flat dense no-caps size="xs" :label="`${rate}x`" @click="cycleRate">
      <q-tooltip>{{ store.t('Playback speed') }}</q-tooltip>
    </q-btn>
    <q-btn
      flat
      dense
      no-caps
      size="xs"
      :color="abLoop.a != null ? 'secondary' : undefined"
      :label="abLoopLabel()"
      @click="toggleABLoop(activeEl)"
    >
      <q-tooltip>{{ store.t('A–B Segment Loop (tap start, tap end, tap to clear)') }}</q-tooltip>
    </q-btn>
    <q-btn flat dense round size="xs" icon="bedtime" :color="sleepTimer.mode !== 'off' ? 'secondary' : undefined">
      <q-badge v-if="sleepTimerLabel()" color="secondary" floating transparent style="font-size: 9px">{{ sleepTimerLabel() }}</q-badge>
      <q-tooltip>{{ store.t('Sleep Timer') }}</q-tooltip>
      <q-menu>
        <q-list dense style="min-width: 140px">
          <q-item clickable v-close-popup @click="setSleepTimer('off')"><q-item-section>{{ store.t('Off') }}</q-item-section></q-item>
          <q-item clickable v-close-popup @click="setSleepTimer(15)"><q-item-section>15 {{ store.t('min') }}</q-item-section></q-item>
          <q-item clickable v-close-popup @click="setSleepTimer(30)"><q-item-section>30 {{ store.t('min') }}</q-item-section></q-item>
          <q-item clickable v-close-popup @click="setSleepTimer(60)"><q-item-section>60 {{ store.t('min') }}</q-item-section></q-item>
          <q-item clickable v-close-popup @click="setSleepTimer('end')"><q-item-section>{{ store.t('End of track') }}</q-item-section></q-item>
        </q-list>
      </q-menu>
    </q-btn>
    <q-btn flat dense round size="xs" icon="close" @click="stopAndClose">
      <q-tooltip>{{ store.t('Stop') }}</q-tooltip>
    </q-btn>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { abLoop, abLoopLabel, setSleepTimer, sleepTimer, sleepTimerLabel, toggleABLoop } from '../../composables/audioExtras'
import { useAppStore } from '../../stores/appStore'

const store = useAppStore()
const activeEl = ref<HTMLAudioElement | null>(null)
const paused = ref(true)
const currentTime = ref(0)
const duration = ref(0)
const rate = ref(1)
const dismissed = ref(false)

const visible = computed(() => {
  if (!store.settings.keep_audio_playing || dismissed.value || !activeEl.value) return false
  if (!activeEl.value.isConnected) return false
  if (paused.value && currentTime.value <= 0) return false
  // Hide when the user is already looking at the Audio or Podcast tab directly
  const activeTitle = store.activeTab2?.title || ''
  if ((activeTitle === 'Audio' || activeTitle === 'Podcast') && store.settings.layout !== 1) {
    return false
  }
  return true
})

function fmt(sec: number) {
  if (!Number.isFinite(sec) || sec < 0) return '0:00'
  const m = Math.floor(sec / 60)
  const s = Math.floor(sec % 60)
  return `${m}:${s < 10 ? '0' : ''}${s}`
}

function syncFrom(el: HTMLAudioElement) {
  activeEl.value = el
  paused.value = el.paused
  currentTime.value = el.currentTime || 0
  duration.value = Number.isFinite(el.duration) ? el.duration : 0
  rate.value = el.playbackRate || 1
}

function onPlay(ev: Event) {
  const el = ev.target
  if (!(el instanceof HTMLAudioElement)) return
  dismissed.value = false
  syncFrom(el)
}

function onPauseOrEnd(ev: Event) {
  const el = ev.target
  if (!(el instanceof HTMLAudioElement) || el !== activeEl.value) return
  syncFrom(el)
  if (ev.type === 'ended') {
    paused.value = true
  }
}

function onTimeUpdate(ev: Event) {
  const el = ev.target
  if (!(el instanceof HTMLAudioElement) || el !== activeEl.value) return
  currentTime.value = el.currentTime || 0
  duration.value = Number.isFinite(el.duration) ? el.duration : 0
}

function togglePlay() {
  const el = activeEl.value
  if (!el) return
  if (el.paused) void el.play()
  else el.pause()
}

function seek(delta: number) {
  const el = activeEl.value
  if (!el) return
  const next = Math.max(0, Math.min(el.duration || Infinity, (el.currentTime || 0) + delta))
  el.currentTime = next
  currentTime.value = next
}

const RATES = [1, 1.25, 1.5, 0.75]
function cycleRate() {
  const el = activeEl.value
  if (!el) return
  const idx = RATES.indexOf(rate.value)
  const next = RATES[(idx + 1) % RATES.length]
  el.playbackRate = next
  rate.value = next
}

function stopAndClose() {
  if (activeEl.value) {
    activeEl.value.pause()
  }
  dismissed.value = true
}

onMounted(() => {
  document.addEventListener('play', onPlay, true)
  document.addEventListener('pause', onPauseOrEnd, true)
  document.addEventListener('ended', onPauseOrEnd, true)
  document.addEventListener('timeupdate', onTimeUpdate, true)
})

onUnmounted(() => {
  document.removeEventListener('play', onPlay, true)
  document.removeEventListener('pause', onPauseOrEnd, true)
  document.removeEventListener('ended', onPauseOrEnd, true)
  document.removeEventListener('timeupdate', onTimeUpdate, true)
})
</script>

<style scoped>
.bm-mini-audio {
  position: fixed;
  left: 50%;
  bottom: 62px;
  transform: translateX(-50%);
  z-index: 6200;
  padding: 4px 10px;
  border-radius: 999px;
  background: var(--q-dark-page, #1e1e1e);
  color: #f5f5f5;
  border: 1px solid rgba(184, 177, 88, 0.55);
  box-shadow: 0 6px 20px rgba(0, 0, 0, 0.35);
  font-size: 12px;
}
body.body--light .bm-mini-audio {
  background: #ffffff;
  color: #1f2937;
}
.bm-mini-audio-time {
  font-variant-numeric: tabular-nums;
  opacity: 0.85;
  min-width: 68px;
  text-align: center;
}
</style>
