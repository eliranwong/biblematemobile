<template>
  <q-dialog v-model="store.shortcutsDialogOpen">
    <q-card style="width: min(94vw, 720px); max-width: 94vw">
      <q-card-section class="row items-center q-pb-none">
        <q-icon name="keyboard" color="primary" size="sm" class="q-mr-sm" />
        <div class="text-h6">{{ store.t('Keyboard Shortcuts') }}</div>
        <q-space />
        <q-btn flat dense round icon="close" v-close-popup>
          <q-tooltip>{{ store.t('Close') }}</q-tooltip>
        </q-btn>
      </q-card-section>

      <q-card-section class="scroll q-gutter-md" style="max-height: 70vh">
        <div>
          <div class="text-subtitle2 text-primary q-mb-xs">{{ store.t('Global Shortcuts') }}</div>
          <q-list dense bordered separator class="rounded-borders">
            <q-item v-for="item in SHORTCUT_ITEMS" :key="item.action">
              <q-item-section>{{ store.t(item.label) }}</q-item-section>
              <q-item-section side>
                <div class="row items-center q-gutter-xs">
                  <kbd class="bm-kbd">{{ formatShortcutCombo(shortcutKeyFor(store.settings, item.action), mac) }}</kbd>
                  <span v-if="item.action === 'shortcuts'" class="text-caption text-grey-6">{{ store.t('or') }} <kbd class="bm-kbd">?</kbd></span>
                </div>
              </q-item-section>
            </q-item>
          </q-list>
        </div>

        <div>
          <div class="text-subtitle2 text-primary q-mb-xs">{{ store.t('Context Shortcuts') }}</div>
          <q-list dense bordered separator class="rounded-borders">
            <q-item v-for="(item, idx) in FIXED_SHORTCUT_ITEMS" :key="idx">
              <q-item-section>
                <q-item-label>{{ store.t(item.action) }}</q-item-label>
                <q-item-label caption>{{ store.t(item.context) }}</q-item-label>
              </q-item-section>
              <q-item-section side>
                <kbd class="bm-kbd">{{ item.combo(mac) }}</kbd>
              </q-item-section>
            </q-item>
          </q-list>
        </div>
      </q-card-section>

      <q-separator />
      <q-card-actions align="right">
        <q-btn flat no-caps color="secondary" icon="tune" :label="store.t('Customize in Settings')" @click="openSettings" />
        <q-btn flat no-caps :label="store.t('Close')" v-close-popup />
      </q-card-actions>
    </q-card>
  </q-dialog>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useAppStore } from '../../stores/appStore'
import {
  FIXED_SHORTCUT_ITEMS,
  SHORTCUT_ITEMS,
  formatShortcutCombo,
  isMacPlatform,
  shortcutKeyFor,
} from '../../utils/shortcuts'

const store = useAppStore()
const mac = computed(() => isMacPlatform())

function openSettings() {
  store.shortcutsDialogOpen = false
  store.settingsDialogOpen = true
}
</script>

<style scoped>
.bm-kbd {
  display: inline-block;
  padding: 2px 7px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  line-height: 1.4;
  border-radius: 4px;
  border: 1px solid rgba(128, 128, 128, 0.35);
  background: rgba(128, 128, 128, 0.12);
}
</style>
