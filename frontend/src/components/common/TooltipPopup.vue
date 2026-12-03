<template>
  <div
    v-if="tooltipState.visible"
    class="tooltip-content"
    :class="{ 'bm-tooltip-sheet': isPhone }"
    :style="isPhone ? undefined : { top: tooltipState.top + 'px', left: tooltipState.left + 'px' }"
    @mouseenter="keepTooltipOpen"
    @mouseleave="scheduleTooltipHide"
  >
    <div v-if="isPhone" class="row items-center justify-between q-mb-xs">
      <div class="text-caption text-grey">Lexicon / Morphology</div>
      <q-btn flat dense round size="sm" icon="close" @click="hideTooltip">
        <q-tooltip>Close</q-tooltip>
      </q-btn>
    </div>
    <div v-html="tooltipState.html" />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useQuasar } from 'quasar'
import { tooltipState, keepTooltipOpen, scheduleTooltipHide, hideTooltip } from '../../composables/useTooltip'

const $q = useQuasar()
const isPhone = computed(() => $q.screen.width < 768)
</script>
