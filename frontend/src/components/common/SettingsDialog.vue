<template>
  <q-dialog v-model="store.settingsDialogOpen" class="bm-settings-dialog" @hide="onHide">
    <q-card class="bm-settings-card">
      <q-card-section class="row items-center bm-settings-head">
        <div class="text-h6">{{ store.t('Settings') }}</div>
        <q-space />
        <q-btn icon="close" flat round dense @click="cancel">
          <q-tooltip>{{ store.t('Close') }}</q-tooltip>
        </q-btn>
      </q-card-section>

      <q-separator />

      <q-card-section class="bm-settings-body">
        <div class="bm-settings-columns">
        <div class="bm-settings-col">
        <div class="text-subtitle2">{{ store.t('Appearance') }}</div>
        <div class="bm-grid">
          <div class="bm-span-4">
            <q-select
              v-model="store.settings.ui_language"
              :options="[
                { label: 'English', value: 'eng' },
                { label: '繁體中文', value: 'tc' },
                { label: '简体中文', value: 'sc' },
              ]"
              emit-value
              map-options
              outlined
              dense
              :label="store.t('Language')"
            />
          </div>
          <div class="bm-span-4">
            <q-select
              :model-value="store.settings.english_accent === 'british' ? 'british' : 'american'"
              :options="[
                { label: store.t('American'), value: 'american' },
                { label: store.t('British'), value: 'british' },
              ]"
              emit-value
              map-options
              outlined
              dense
              :label="store.t('English Accent')"
              @update:model-value="store.settings.english_accent = $event"
            />
          </div>
          <div class="bm-span-4">
            <q-select
              :model-value="store.settings.chinese_accent === 'cantonese' ? 'cantonese' : 'mandarin'"
              :options="[
                { label: store.t('Mandarin'), value: 'mandarin' },
                { label: store.t('Cantonese'), value: 'cantonese' },
              ]"
              emit-value
              map-options
              outlined
              dense
              :label="store.t('Chinese Accent')"
              @update:model-value="store.settings.chinese_accent = $event"
            />
          </div>
          <div class="bm-span-12">
            <div class="row items-center">
              <div class="text-caption">{{ store.t('Font Size (%)') }}</div>
              <q-space />
              <div class="text-caption">{{ fontSize }}%</div>
            </div>
            <q-slider :model-value="fontSize" :min="50" :max="200" :step="5" label color="primary" @update:model-value="store.settings.font_size = $event" />
          </div>
          <div class="bm-span-6">
            <div class="row items-center">
              <div class="text-caption">{{ store.t('Line Height') }}</div>
              <q-space />
              <div class="text-caption">{{ (Number(store.settings.line_height) || 1.6).toFixed(1) }}</div>
            </div>
            <q-slider :model-value="Number(store.settings.line_height) || 1.6" :min="1.2" :max="2.2" :step="0.1" label color="primary" @update:model-value="store.settings.line_height = $event" />
          </div>
          <div class="bm-span-6">
            <div class="row items-center">
              <div class="text-caption">{{ store.t('Reading Width') }}</div>
              <q-space />
              <div class="text-caption">{{ (Number(store.settings.max_reading_width) || 0) >= 480 ? `${store.settings.max_reading_width}px` : store.t('Full') }}</div>
            </div>
            <q-slider :model-value="Number(store.settings.max_reading_width) || 0" :min="0" :max="1200" :step="40" label color="primary" @update:model-value="store.settings.max_reading_width = $event && $event < 480 ? 480 : ($event || 0)" />
          </div>
          <div class="bm-span-4">
            <q-input :model-value="colorValue('primary_color', '#827e67')" :label="store.t('Primary')" dense outlined @update:model-value="store.settings.primary_color = String($event || '')">
              <template #prepend>
                <div class="bm-swatch" :style="{ background: colorValue('primary_color', '#827e67') }" />
              </template>
              <template #append>
                <q-icon name="colorize" class="cursor-pointer">
                  <q-popup-proxy cover>
                    <q-color :model-value="colorValue('primary_color', '#827e67')" @update:model-value="store.settings.primary_color = $event" />
                  </q-popup-proxy>
                </q-icon>
              </template>
            </q-input>
          </div>
          <div class="bm-span-4">
            <q-input :model-value="colorValue('secondary_color', '#b8b158')" :label="store.t('Secondary')" dense outlined @update:model-value="store.settings.secondary_color = String($event || '')">
              <template #prepend>
                <div class="bm-swatch" :style="{ background: colorValue('secondary_color', '#b8b158') }" />
              </template>
              <template #append>
                <q-icon name="colorize" class="cursor-pointer">
                  <q-popup-proxy cover>
                    <q-color :model-value="colorValue('secondary_color', '#b8b158')" @update:model-value="store.settings.secondary_color = $event" />
                  </q-popup-proxy>
                </q-icon>
              </template>
            </q-input>
          </div>
          <div class="bm-span-4">
            <q-input :model-value="colorValue('negative_color', '#ff384f')" :label="store.t('Negative')" dense outlined @update:model-value="store.settings.negative_color = String($event || '')">
              <template #prepend>
                <div class="bm-swatch" :style="{ background: colorValue('negative_color', '#ff384f') }" />
              </template>
              <template #append>
                <q-icon name="colorize" class="cursor-pointer">
                  <q-popup-proxy cover>
                    <q-color :model-value="colorValue('negative_color', '#ff384f')" @update:model-value="store.settings.negative_color = $event" />
                  </q-popup-proxy>
                </q-icon>
              </template>
            </q-input>
          </div>
          <div class="bm-span-12 q-mt-xs">
            <div class="text-caption q-mb-xs">{{ store.t('Highlight Category Labels') }}</div>
            <div class="row q-col-gutter-xs">
              <div v-for="(item, colorKey) in store.highlightPalette" :key="colorKey" class="col-6 col-sm-3">
                <q-input
                  :model-value="highlightLabelValue(String(colorKey))"
                  :placeholder="store.t(item.label)"
                  dense
                  outlined
                  @update:model-value="setHighlightLabel(String(colorKey), String($event || ''))"
                >
                  <template #prepend>
                    <div class="bm-swatch" :style="{ background: item.swatch }" />
                  </template>
                </q-input>
              </div>
            </div>
          </div>
        </div>
        <q-input
          :model-value="verseLimit"
          type="number"
          outlined
          class="q-mt-sm bm-verse-limit"
          :min="1"
          :max="50000"
          :label="store.t('Verse display limit')"
          :hint="store.t('Maximum verses shown at one time.')"
          @update:model-value="store.settings.verses_limit = clampVerseLimit($event)"
        >
          <template #append>
            <div class="bm-limit-step column">
              <button type="button" class="bm-limit-btn" @click="stepVerseLimit(1)">
                <q-icon name="arrow_drop_up" />
              </button>
              <button type="button" class="bm-limit-btn" @click="stepVerseLimit(-1)">
                <q-icon name="arrow_drop_down" />
              </button>
            </div>
          </template>
        </q-input>
        <q-separator />
        <div class="text-subtitle2">{{ store.t('Toggle Features') }}</div>
        <div class="bm-grid items-center bm-toggles">
          <div class="bm-span-4">
            <q-toggle v-model="store.settings.dark_mode" :label="store.t('Dark Mode')" />
            <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="260px">{{ store.t('Use dark colors for the window.') }}</q-tooltip>
          </div>
          <div class="bm-span-4">
            <q-toggle v-model="store.settings.simple_bible_menu" :label="store.t('Bible Grid')" />
            <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="260px">{{ store.t('Use a three-step Book → Chapter → Verse grid menu, ideal for mobile screens.') }}</q-tooltip>
          </div>
          <div class="bm-span-4">
            <q-toggle v-model="store.settings.compare_chapter_in_bible_area" :label="store.t('Bible Compare')" />
            <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="260px">{{ store.t('Open Chapter Comparison in the Bible Area instead of the Tool Area.') }}</q-tooltip>
          </div>
          <div class="bm-span-4">
            <q-toggle v-model="store.settings.show_focus_button" :label="store.t('Focus Button')" />
            <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="260px">{{ store.t('Show the floating Focus Mode button.') }}</q-tooltip>
          </div>
          <div class="bm-span-4">
            <q-toggle v-model="store.settings.layout_swap_button" :label="store.t('Swap Layout')" />
            <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="260px">{{ store.t('Toggle Display of Swap Layout Button') }}</q-tooltip>
          </div>
          <div class="bm-span-4">
            <q-toggle v-model="store.settings.bible_select_button" :label="store.t('Bible Menu')" />
            <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="260px">{{ store.t('Toggle Display of Bible Selection Button') }}</q-tooltip>
          </div>
          <div class="bm-span-4">
            <q-toggle v-model="store.settings.selection_action_bar" :label="store.t('Selection Bar')" />
            <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="260px">{{ store.t('Show a quick action bar whenever text is selected.') }}</q-tooltip>
          </div>
          <div class="bm-span-4">
            <q-toggle v-model="store.settings.hover_tooltip" :label="store.t('Hover Tooltip')" />
            <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="260px">{{ store.t('Show a short note when the pointer rests on a word.') }}</q-tooltip>
          </div>
          <div class="bm-span-4">
            <q-toggle v-model="store.settings.cache_bible_search" :label="store.t('In-Memory Search')">
              <q-tooltip>{{ store.t('Caches recently searched Bibles and the Morphology index in memory for instant search. Disable to minimize RAM usage and use concurrent streaming instead.') }}</q-tooltip>
            </q-toggle>
          </div>
          <div class="bm-span-4">
            <q-toggle v-model="store.settings.show_ahgb_bibles" :label="store.t('AHGB Bibles')" />
            <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="280px">{{ store.t('Show AHGB, AHGB-Int, AHGB-Par, AHGB-Dis, and AHGB-Lin in the left menu.') }}</q-tooltip>
          </div>
          <div class="bm-span-4">
            <q-toggle v-model="store.settings.show_arlxx_bibles" :label="store.t('ARLXX Bibles')" />
            <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="280px">{{ store.t('Show ARLXX, ARLXX-Int, and ARLXX-Par in the left menu.') }}</q-tooltip>
          </div>
          <div class="bm-span-4">
            <q-toggle v-model="store.settings.show_arlxx_a_bibles" :label="store.t('ARLXX-a Bibles')" />
            <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="280px">{{ store.t('Show ARLXX-a, ARLXX-Int-a, and ARLXX-Par-a in the left menu.') }}</q-tooltip>
          </div>
          <div class="bm-span-4">
            <q-toggle v-model="store.settings.notes" :label="store.t('Note Markers')" />
            <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="260px">{{ store.t('Place a mark beside a verse that has a saved note.') }}</q-tooltip>
          </div>
          <div class="bm-span-4">
            <q-toggle v-model="store.settings.reverse_interlinear" :label="store.t('Reverse Interlinear')" />
            <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="280px">{{ store.t('On a translation, show the original word as a superscript after each tagged word. On AHGB, ARLXX, and ARLXX-a, show the English gloss the same way. When Mapped words is also on, the order is the translation, this word, then the partner.') }}</q-tooltip>
          </div>
          <div class="bm-span-4">
            <q-toggle v-model="store.settings.bigger_interlinear" :label="store.t('Larger Interlinear')" />
            <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="280px">{{ store.t('Show the reverse interlinear word and the mapped partner at the same size as the translated word, each after a space. The reverse interlinear word is not a superscript.') }}</q-tooltip>
          </div>
          <div class="bm-span-4">
            <q-toggle v-model="store.settings.keep_audio_playing" :label="store.t('Keep Audio')" />
            <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="260px">{{ store.t('Bible Audio and the Bible Podcast keep playing until another recording starts.') }}</q-tooltip>
          </div>
          <div class="bm-span-4">
            <q-toggle :model-value="store.syncScrollEnabled" :label="store.t('Sync')" @update:model-value="setSyncScroll" />
            <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="260px">{{ store.t('Sync scrolling and verse selection between the Bible and Tool areas.') }}</q-tooltip>
          </div>
          <div class="bm-span-4">
            <q-toggle :model-value="store.windowFullscreen" :label="store.t('Fullscreen')" @update:model-value="store.setWindowFullscreen" />
            <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="260px">{{ store.t('Enter or exit fullscreen mode.') }}</q-tooltip>
          </div>
        </div>

        <q-separator />
        <div class="text-subtitle2">{{ store.t('Bible & Study Resources') }}</div>
        <div class="bm-grid">
          <div class="bm-span-6">
            <q-select v-model="store.settings.primary_bible" :options="store.resources.bibles" outlined dense :label="store.t('Primary Bible')" />
          </div>
          <div class="bm-span-6">
            <q-select v-model="store.settings.secondary_bible" :options="store.resources.bibles" outlined dense :label="store.t('Secondary Bible')" />
          </div>
          <div class="bm-span-6">
            <div class="text-caption q-mb-xs">{{ store.t('Verse Comparison') }}</div>
            <q-option-group
              v-model="store.settings.verse_comparison_mode"
              :options="[
                { label: store.t('Default'), value: 'default' },
                { label: store.t('Custom'), value: 'custom' },
              ]"
              inline
              dense
            />
            <q-select
              v-if="store.settings.verse_comparison_mode === 'custom'"
              :model-value="store.settings.verse_comparison_bibles || []"
              :options="store.resources.bibles"
              multiple
              use-chips
              outlined
              dense
              :label="store.t('Comparison Versions')"
              @update:model-value="store.settings.verse_comparison_bibles = $event"
            />
          </div>
          <div class="bm-span-6">
            <div class="text-caption q-mb-xs">{{ store.t('Chapter Comparison') }}</div>
            <q-option-group
              v-model="store.settings.chapter_comparison_mode"
              :options="[
                { label: store.t('Default'), value: 'default' },
                { label: store.t('Custom'), value: 'custom' },
              ]"
              inline
              dense
            />
            <q-select
              v-if="store.settings.chapter_comparison_mode === 'custom'"
              :model-value="store.settings.chapter_comparison_bibles || []"
              :options="store.resources.bibles"
              multiple
              use-chips
              outlined
              dense
              :label="store.t('Comparison Versions')"
              @update:model-value="store.settings.chapter_comparison_bibles = $event"
            />
          </div>
          <div class="bm-span-12">
            <q-select
              :model-value="store.settings.favorite_tool || 'Xrefs'"
              :options="favoriteToolOptions"
              emit-value
              map-options
              outlined
              dense
              :label="store.t('Favorite Tool')"
              @update:model-value="store.settings.favorite_tool = $event"
            >
              <template #option="scope">
                <q-item v-bind="scope.itemProps">
                  <q-item-section avatar><q-icon :name="scope.opt.icon" size="xs" /></q-item-section>
                  <q-item-section>{{ scope.opt.label }}</q-item-section>
                </q-item>
              </template>
            </q-select>
          </div>
          <div class="bm-span-12">
            <q-select
              :model-value="store.settings.favorite_commentaries || []"
              :options="commentaryOptions"
              emit-value
              map-options
              multiple
              use-chips
              outlined
              dense
              :max-values="3"
              :label="store.t('Favorite commentaries')"
              :hint="store.t('Up to 3. Leave empty for AI, Cambridge, and the Biblical Illustrator.')"
              @update:model-value="store.settings.favorite_commentaries = $event"
            />
          </div>
          <div class="bm-span-6">
            <q-select v-model="store.settings.hebrew_lexicon" :options="store.resources.lexicons" outlined dense :label="store.t('Hebrew Lexicon')" />
          </div>
          <div class="bm-span-6">
            <q-select v-model="store.settings.greek_lexicon" :options="store.resources.lexicons" outlined dense :label="store.t('Greek Lexicon')" />
          </div>
          <div class="bm-span-6">
            <q-select v-model="store.settings.opb_ot_trans1" :options="store.resources.clauses" outlined dense :label="store.t('AHGB-Par OT Translation 1')" />
          </div>
          <div class="bm-span-6">
            <q-select v-model="store.settings.opb_ot_trans2" :options="store.resources.clauses" outlined dense :label="store.t('AHGB-Par OT Translation 2')" />
          </div>
          <div class="bm-span-6">
            <q-select v-model="store.settings.opb_nt_trans1" :options="store.resources.clauses" outlined dense :label="store.t('AHGB-Par NT Translation 1')" />
          </div>
          <div class="bm-span-6">
            <q-select v-model="store.settings.opb_nt_trans2" :options="store.resources.clauses" outlined dense :label="store.t('AHGB-Par NT Translation 2')" />
          </div>
          <div class="bm-span-6">
            <q-select v-model="store.settings.odb_ot_trans" :options="translationBibles" outlined dense :label="store.t('AHGB-Dis OT Translation')" />
          </div>
          <div class="bm-span-6">
            <q-select v-model="store.settings.odb_nt_trans" :options="translationBibles" outlined dense :label="store.t('AHGB-Dis NT Translation')" />
          </div>
          <div class="bm-span-6">
            <q-select v-model="store.settings.arlxx_par_trans1" :options="store.resources.clauses_lxx" outlined dense :label="store.t('ARLXX-Par Translation 1')" />
          </div>
          <div class="bm-span-6">
            <q-select v-model="store.settings.arlxx_par_trans2" :options="store.resources.clauses_lxx" outlined dense :label="store.t('ARLXX-Par Translation 2')" />
          </div>
          <div class="bm-span-6">
            <q-select v-model="store.settings.arlxx_par_a_trans1" :options="store.resources.clauses_lxx_a" outlined dense :label="store.t('ARLXX-Par-a Translation 1')" />
          </div>
          <div class="bm-span-6">
            <q-select v-model="store.settings.arlxx_par_a_trans2" :options="store.resources.clauses_lxx_a" outlined dense :label="store.t('ARLXX-Par-a Translation 2')" />
          </div>
          <div class="bm-span-6">
            <q-input
              :model-value="Number(store.settings.lxx_pair_min_conf) > 0 ? store.settings.lxx_pair_min_conf : 50"
              type="number"
              dense
              outlined
              class="bm-verse-limit bm-lxx-conf"
              min="30"
              max="97"
              :label="store.t('Septuagint pairing')"
              @update:model-value="store.settings.lxx_pair_min_conf = Number($event)"
            >
              <template #append>
                <div class="bm-limit-step column">
                  <button type="button" class="bm-limit-btn" @click="stepLxxConf(1)">
                    <q-icon name="arrow_drop_up" />
                  </button>
                  <button type="button" class="bm-limit-btn" @click="stepLxxConf(-1)">
                    <q-icon name="arrow_drop_down" />
                  </button>
                </div>
              </template>
              <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="280px">{{ store.t('How closely a Hebrew word must match a Septuagint word before they highlight together. 50 is the default. A higher number keeps only the closer pairs.') }}</q-tooltip>
            </q-input>
          </div>
          <div class="bm-span-6">
            <q-toggle v-model="store.settings.lxx_show_mapped_words" :label="store.t('Mapped words')" />
            <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="280px">{{ store.t('Show the mapped Hebrew or Septuagint word beside each word, and mark a word that has no partner.') }}</q-tooltip>
          </div>
        </div>

        </div>
        <div class="bm-settings-col">
        <div class="text-subtitle2">{{ store.t('Cloud Notes Sync') }}</div>
        <div class="text-caption text-grey-7">
          {{ store.t('Notes can sync through Google Drive. The client id and secret come from a Google Cloud OAuth client.') }}
        </div>
        <q-btn flat dense no-caps color="primary" icon="menu_book" class="q-mt-xs" :label="store.t('Notes sync instructions')" @click="openLink(notesDocsURL)" />
        <q-input
          v-model="store.settings.google_client_id"
          :type="showGoogleId ? 'text' : 'password'"
          outlined
          dense
          autocomplete="off"
          class="q-mt-sm"
          :label="store.t('Google client ID')"
        >
          <template #append>
            <q-icon :name="showGoogleId ? 'visibility_off' : 'visibility'" class="cursor-pointer" @click="showGoogleId = !showGoogleId" />
          </template>
        </q-input>
        <q-input
          v-model="store.settings.google_client_secret"
          :type="showGoogleSecret ? 'text' : 'password'"
          outlined
          dense
          autocomplete="off"
          class="q-mt-sm"
          :label="store.t('Google client secret')"
        >
          <template #append>
            <q-icon :name="showGoogleSecret ? 'visibility_off' : 'visibility'" class="cursor-pointer" @click="showGoogleSecret = !showGoogleSecret" />
          </template>
        </q-input>

        <q-separator />
        <div class="text-subtitle2">{{ store.t('Smart Searches') }}</div>
        <div class="text-caption text-grey-7">{{ store.t('How many closest articles or verses to keep for offline fuzzy and smart searches.') }}</div>
        <div class="bm-grid">
          <div class="bm-span-6">
            <div class="text-caption">{{ store.t('Similar articles') }}: {{ store.settings.top_similar_entries || 20 }}</div>
            <q-slider
              :model-value="store.settings.top_similar_entries || 20"
              :min="3"
              :max="100"
              :step="1"
              label
              color="primary"
              @update:model-value="store.settings.top_similar_entries = $event"
            />
          </div>
          <div class="bm-span-6">
            <div class="text-caption">{{ store.t('Similar verses') }}: {{ store.settings.top_similar_verses || 20 }}</div>
            <q-slider
              :model-value="store.settings.top_similar_verses || 20"
              :min="5"
              :max="200"
              :step="1"
              label
              color="primary"
              @update:model-value="store.settings.top_similar_verses = $event"
            />
          </div>
        </div>

        <q-separator />
        <div class="text-subtitle2">{{ store.t('BibleMate Agents') }}</div>
        <div class="text-caption text-grey-7">
          {{ store.t('Agents run through the signed-in Antigravity, Claude Code, Grok Build, or Codex CLI. Choose the CLI, a persona, and a skill in the Agents panel. No API key is used.') }}
        </div>
        <q-btn flat dense no-caps color="primary" icon="menu_book" class="q-mt-xs" :label="store.t('Agents instructions')" @click="openLink(agentsDocsURL)" />
        <div class="row q-col-gutter-sm q-mt-xs">
          <div class="col-12 col-sm-6">
            <q-input
              v-model="store.settings.remote_agent_url"
              dense
              outlined
              clearable
              autocomplete="off"
              :label="store.t('Remote Agent Server URL')"
              placeholder="http://192.168.1.x:33356 or https://..."
            />
          </div>
          <div class="col-12 col-sm-6">
            <q-input
              v-model="store.settings.remote_agent_token"
              dense
              outlined
              autocomplete="off"
              :type="showRemoteToken ? 'text' : 'password'"
              :label="store.t('Remote Agent Token (optional)')"
            >
              <template #append>
                <q-icon :name="showRemoteToken ? 'visibility_off' : 'visibility'" class="cursor-pointer" @click="showRemoteToken = !showRemoteToken" />
              </template>
            </q-input>
          </div>
        </div>

        <q-separator />
        <div class="text-subtitle2">{{ store.t('Local HTTP API') }}</div>
        <div class="bm-inline">
          <q-toggle v-model="store.settings.enable_local_http_api" :label="store.t('Enable Local HTTP API (restart required)')" />
          <q-input
            :model-value="httpPort"
            type="number"
            outlined
            class="bm-verse-limit bm-port"
            :min="1"
            :max="65535"
            :label="store.t('Port')"
            @update:model-value="store.settings.http_port = clampPort($event)"
          >
            <template #append>
              <div class="bm-limit-step column">
                <button type="button" class="bm-limit-btn" @click="stepPort(1)">
                  <q-icon name="arrow_drop_up" />
                </button>
                <button type="button" class="bm-limit-btn" @click="stepPort(-1)">
                  <q-icon name="arrow_drop_down" />
                </button>
              </div>
            </template>
          </q-input>
        </div>

        <q-separator />
        <div class="text-subtitle2">{{ store.t('Data') }}</div>
            <div class="bm-inline">
              <q-btn
                outline
                no-caps
                color="primary"
                icon="storage"
                :label="store.t('Manage Modules')"
                @click="manageModulesOpen = true"
              />
              <q-btn
                outline
                no-caps
                :color="deleteAudioMode ? 'negative' : 'primary'"
                :label="store.t(deleteAudioMode ? 'Installed Audio' : 'More Audio')"
                @click="openAudio"
              />
              <q-toggle
                v-if="!deleteAudioMode"
                :model-value="store.settings.replace_audio === true"
                :label="store.t('Replace')"
                @update:model-value="val => { store.settings.replace_audio = val; void callGo('SaveSettings', store.settings) }"
              >
                <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="260px">
                  {{ store.t('Overwrite existing audio files when downloading. When off, only missing or updated files are downloaded.') }}
                </q-tooltip>
              </q-toggle>
              <q-toggle
                :model-value="deleteAudioMode"
                color="negative"
                :label="store.t('Delete')"
                @update:model-value="onToggleDeleteAudio"
              >
                <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="260px">
                  {{ store.t('Switch to delete mode to remove installed audio sets and free storage space.') }}
                </q-tooltip>
              </q-toggle>
            </div>
            <q-input
              v-model="store.settings.developer_data_token"
              outlined
              dense
              clearable
              autocomplete="off"
              :type="showDevToken ? 'text' : 'password'"
              :label="store.t('Developer Data Token')"
              @blur="checkDevToken"
              @clear="devTokenState = 'idle'"
            >
              <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="280px">
                {{ store.t('Optional read-only GitHub token for experimental developer datasets and audio.') }}
              </q-tooltip>
              <template #append>
                <q-icon
                  v-if="devTokenState === 'ok'"
                  name="check_circle"
                  color="positive"
                  size="xs"
                  class="q-mr-xs"
                >
                  <q-tooltip>{{ store.t('Developer data access verified') }}</q-tooltip>
                </q-icon>
                <q-icon
                  v-else-if="devTokenState === 'err'"
                  name="error_outline"
                  color="warning"
                  size="xs"
                  class="q-mr-xs"
                >
                  <q-tooltip>{{ devTokenError || store.t('Invalid or unauthorized token') }}</q-tooltip>
                </q-icon>
                <q-icon :name="showDevToken ? 'visibility_off' : 'visibility'" class="cursor-pointer" @click="showDevToken = !showDevToken" />
              </template>
            </q-input>

        <q-separator />
        <div class="text-subtitle2">{{ store.t('Updates') }}</div>
            <div class="bm-inline">
              <div>
                <q-toggle v-model="store.settings.check_library_on_launch" :label="store.t('Data updates at launch')" />
                <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="260px">{{ store.t('Automatically check for Bible, commentary, and study data updates when the app starts.') }}</q-tooltip>
              </div>
              <div>
                <q-toggle v-model="store.settings.check_app_on_launch" :label="store.t('App updates at launch')" />
                <q-tooltip anchor="bottom middle" self="top middle" :offset="[0, 8]" max-width="260px">{{ store.t('Automatically check for a new version of BibleMate AI when the app starts.') }}</q-tooltip>
              </div>
            </div>
            <div class="bm-inline">
              <q-btn outline no-caps color="secondary" :label="store.t('Check for data updates')" @click="checkDataUpdates" />
              <q-btn outline no-caps color="secondary" :label="store.t('Check for app updates')" @click="store.askAppUpdate()" />
            </div>
        </div>
        </div>
        <q-separator class="q-my-md" />
        <div class="row items-center justify-between q-mb-sm">
          <div>
            <div class="text-subtitle2">{{ store.t('Keyboard Shortcuts') }}</div>
            <div class="text-caption text-grey-6">
              {{ store.t('Click a shortcut key and press a new key to customize.') }}
            </div>
          </div>
          <q-btn flat dense no-caps color="secondary" icon="restart_alt" :label="store.t('Reset Defaults')" @click="resetShortcuts" />
        </div>
        <div class="bm-shortcuts-grid">
          <div v-for="item in SHORTCUT_ITEMS" :key="item.action" class="bm-shortcut-row">
            <span class="bm-shortcut-label">{{ store.t(item.label) }}</span>
            <q-input
              :model-value="formatShortcutCombo(shortcutKeyFor(store.settings, item.action), mac)"
              dense
              outlined
              readonly
              class="bm-shortcut-input"
              @keydown.prevent="onShortcutKey(item.action, $event)"
            />
          </div>
        </div>
      </q-card-section>

      <q-separator />
      <q-card-actions align="right" class="bm-settings-actions">
        <q-btn flat no-caps :label="store.t('Rescan Data')" color="secondary" @click="store.rescanResources()" />
        <q-btn flat no-caps :label="store.t('Reset All Preferences')" color="secondary" @click="confirmReset" />
        <q-btn flat dense no-caps color="primary" icon="code" :label="store.t('Source code')" @click="openLink(sourceURL)" />
        <q-btn flat dense no-caps color="primary" icon="menu_book" :label="store.t('Documentation')" @click="openLink(docsURL)" />
        <q-space />
        <q-btn flat :label="store.t('Cancel')" @click="cancel" />
        <q-btn color="primary" :label="store.t('Save')" @click="saveAndClose" />
      </q-card-actions>
    </q-card>
  </q-dialog>

  <q-dialog v-model="audioOpen">
    <q-card style="width: min(94vw, 520px); max-width: 94vw">
      <q-card-section class="text-h6">{{ store.t(deleteAudioMode ? 'Installed Audio' : 'More Audio') }}</q-card-section>
      <q-card-section class="q-pt-none text-body2">
        {{ store.t(deleteAudioMode
          ? 'Select an installed audio set to delete and free storage space.'
          : 'Download Bible audio, word-level pronunciation, or Bible Podcast on demand. Choosing another edition replaces the audio already installed for that module.') }}
      </q-card-section>
      <q-card-section>
        <q-select v-model="audioLabel" :options="audioOptions" emit-value map-options outlined dense :label="store.t('Audio')" />
      </q-card-section>
      <q-card-actions align="right">
        <q-btn flat no-caps :label="store.t('Cancel')" v-close-popup />
        <q-btn
          v-if="deleteAudioMode"
          color="negative"
          no-caps
          :label="store.t('Delete')"
          :disable="!audioLabel"
          @click="confirmDeleteAudio"
        />
        <q-btn v-else color="primary" no-caps :label="store.t('Download')" :disable="!audioLabel" @click="downloadAudio" />
      </q-card-actions>
    </q-card>
  </q-dialog>
  <ManageModulesDialog v-model="manageModulesOpen" />
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { formatBytes, useAudioDownload } from '../../composables/useAudioDownload'
import { clearTooltipCache } from '../../composables/useTooltip'
import { setupSyncScrollForActiveTabs } from '../../composables/useSyncScroll'
import { paneToolOptions, toolIcon, toolLabel } from '../../utils/toolMenu'
import { useAppStore } from '../../stores/appStore'
import ManageModulesDialog from './ManageModulesDialog.vue'
import { isSeptuagintReader } from '../../utils/bibleOptions'
import {
  SHORTCUT_ITEMS,
  type ShortcutAction,
  formatShortcutCombo,
  isMacPlatform,
  normalizeShortcutKey,
  shortcutKeyFor,
} from '../../utils/shortcuts'
const store = useAppStore()
const { promptAudioDownload } = useAudioDownload()
const $q = useQuasar()
const mac = computed(() => isMacPlatform())

function onShortcutKey(action: ShortcutAction, e: KeyboardEvent) {
  if (['Meta', 'Control', 'Shift', 'Alt', 'CapsLock', 'Tab', 'Escape'].includes(e.key)) return
  const key = normalizeShortcutKey(e.key)
  if (!key) {
    $q.notify({ message: store.t('Use a letter, number, or / . , ; - = [ ] \\ \' key.'), type: 'warning', timeout: 1800 })
    return
  }
  const conflict = SHORTCUT_ITEMS.find(
    (item) => item.action !== action && shortcutKeyFor(store.settings, item.action) === key,
  )
  if (conflict) {
    $q.notify({
      message: `${formatShortcutCombo(key, mac.value)} — ${store.t(conflict.label)}`,
      type: 'warning',
      timeout: 2000,
    })
    return
  }
  store.settings.shortcuts = { ...(store.settings.shortcuts || {}), [action]: key }
}

function resetShortcuts() {
  store.settings.shortcuts = {}
}
const showGoogleId = ref(false)
const showGoogleSecret = ref(false)
const showRemoteToken = ref(false)
const showDevToken = ref(false)
const devTokenState = ref<'idle' | 'ok' | 'err'>('idle')
const devTokenError = ref('')

async function checkDevToken() {
  const token = String(store.settings.developer_data_token || '').trim()
  if (!token) {
    devTokenState.value = 'idle'
    devTokenError.value = ''
    return
  }
  try {
    const res = await callGo<{ ok: boolean; error?: string }>('VerifyDeveloperDataToken', token)
    if (res?.ok) {
      devTokenState.value = 'ok'
      devTokenError.value = ''
    } else {
      devTokenState.value = 'err'
      devTokenError.value = res?.error || ''
    }
  } catch (err) {
    devTokenState.value = 'err'
    devTokenError.value = String(err)
  }
}

async function syncDevTokenIfChanged() {
  const next = String(store.settings.developer_data_token || '').trim()
  store.settings.developer_data_token = next
  if (snapshot && String(snapshot.developer_data_token || '') !== next) {
    await store.saveSettings()
    snapshot.developer_data_token = next
  }
}

async function checkDataUpdates() {
  await syncDevTokenIfChanged()
  store.askLibrary()
}
const sourceURL = 'https://github.com/eliranwong/biblematemobile'
const docsURL = computed(() => {
  const lang = store.settings.ui_language
  const folder = lang === 'tc' ? 'traditional_chinese' : lang === 'sc' ? 'simplified_chinese' : 'english'
  return `https://github.com/eliranwong/biblematemobile/tree/main/docs/${folder}`
})
const agentsDocsURL = computed(() => {
  if (store.settings.ui_language === 'tc') return 'https://github.com/eliranwong/biblematemobile/blob/main/docs/traditional_chinese/agents/README.md'
  if (store.settings.ui_language === 'sc') return 'https://github.com/eliranwong/biblematemobile/blob/main/docs/simplified_chinese/agents/README.md'
  return 'https://github.com/eliranwong/biblematemobile/blob/main/docs/english/agents/README.md'
})
const notesDocsURL = computed(() => {
  if (store.settings.ui_language === 'tc') return 'https://github.com/eliranwong/biblematemobile/blob/main/docs/traditional_chinese/tools/tool_notes_notepad.md'
  if (store.settings.ui_language === 'sc') return 'https://github.com/eliranwong/biblematemobile/blob/main/docs/simplified_chinese/tools/tool_notes_notepad.md'
  return 'https://github.com/eliranwong/biblematemobile/blob/main/docs/english/tools/tool_notes_notepad.md'
})
const ollamaDocsURL = computed(() => {
  if (store.settings.ui_language === 'tc') return 'https://github.com/eliranwong/biblematemobile/blob/main/docs/traditional_chinese/basics/getting_started.md#選用啟用語義搜索'
  if (store.settings.ui_language === 'sc') return 'https://github.com/eliranwong/biblematemobile/blob/main/docs/simplified_chinese/basics/getting_started.md#可选启用语义搜索'
  return 'https://github.com/eliranwong/biblematemobile/blob/main/docs/english/basics/getting_started.md#optional-enable-semantic-search'
})
const keptOnReset = ['bookmarks', 'reading_history', 'verse_highlights', 'reading_plan_completed', 'google_client_id', 'google_client_secret', 'google_redirect_uri', 'multitool_custom_presets']

function openLink(url: string) {
  void callGo('OpenExternalURL', url)
}

function confirmReset() {
  $q.dialog({
    title: store.t('Reset All Preferences'),
    message: `${store.t('Clear all preferences and restore the default settings?')} ${store.t('Bookmarks, highlights, notes, and reading progress stay.')}`,
    cancel: { label: store.t('Cancel'), flat: true },
    ok: { label: store.t('Reset All Preferences'), color: 'primary' },
    persistent: true,
  }).onOk(() => { void resetSettings() })
}

async function resetSettings() {
  const previous = store.settings
  try {
    const defaults = await callGo<Record<string, any>>('DefaultSettings')
    const next: Record<string, any> = { ...defaults }
    for (const key of keptOnReset) next[key] = previous[key]
    for (const key of Object.keys(store.settings)) {
      if (!(key in next)) delete store.settings[key]
    }
    Object.assign(store.settings, next)
    store.applyTheme()
    await store.saveSettings()
    snapshot = JSON.parse(JSON.stringify(store.settings))
    $q.notify({ message: store.t('Settings restored'), type: 'positive', timeout: 1500 })
  } catch {
    $q.notify({ message: store.t('Could not save settings'), type: 'negative' })
  }
}
const audioOpen = ref(false)
const audioLabel = ref('')
const audioOptions = ref<{ label: string; value: string }[]>([])
const deleteAudioMode = ref(false)
const manageModulesOpen = ref(false)

async function onToggleDeleteAudio(val: boolean) {
  if (!val) {
    deleteAudioMode.value = false
    return
  }
  $q.loading?.show({ message: store.t('Installed Audio') })
  try {
    await syncDevTokenIfChanged()
    const rows = (await callGo<{ label: string; installed: boolean }[]>('ListBibleAudio')) || []
    const installed = rows.filter((row) => row.installed)
    if (!installed.length) {
      deleteAudioMode.value = false
      $q.notify({ message: store.t('No installed audio found.'), type: 'info', timeout: 2000 })
      return
    }
    deleteAudioMode.value = true
  } finally {
    $q.loading?.hide()
  }
}

async function openAudio() {
  $q.loading?.show({ message: store.t(deleteAudioMode.value ? 'Installed Audio' : 'More Audio') })
  try {
    await syncDevTokenIfChanged()
    const rows = (await callGo<{ label: string; installed: boolean }[]>('ListBibleAudio')) || []
    if (deleteAudioMode.value) {
      const installed = rows.filter((row) => row.installed)
      if (!installed.length) {
        deleteAudioMode.value = false
        $q.notify({ message: store.t('No installed audio found.'), type: 'info', timeout: 2000 })
        return
      }
      audioOptions.value = installed.map((row) => ({
        label: row.label,
        value: row.label,
      }))
      if (!installed.some((r) => r.label === audioLabel.value)) {
        audioLabel.value = installed[0].label
      }
    } else {
      audioOptions.value = rows.map((row) => ({
        label: row.installed ? `${row.label} ✓` : row.label,
        value: row.label,
      }))
    }
    audioOpen.value = true
  } finally {
    $q.loading?.hide()
  }
}

function downloadAudio() {
  const label = audioLabel.value
  audioOpen.value = false
  if (label) void promptAudioDownload(label, false)
}

async function confirmDeleteAudio() {
  const label = audioLabel.value
  if (!label) return
  audioOpen.value = false
  let bytes = 0
  $q.loading?.show({ message: store.t('Delete Audio') })
  try {
    bytes = (await callGo<number>('GetBibleAudioSize', label)) || 0
  } finally {
    $q.loading?.hide()
  }
  const msg = bytes > 0
    ? `${label}\n\n${store.t('Space to be freed')}: ${formatBytes(bytes)}`
    : label
  $q.dialog({
    title: store.t('Delete Audio'),
    message: msg,
    style: 'white-space: pre-line',
    cancel: { label: store.t('Cancel'), flat: true, noCaps: true },
    ok: { label: store.t('Delete'), color: 'negative', noCaps: true },
  }).onOk(async () => {
    const res = await callGo<{ freedBytes?: number; error?: string }>('DeleteBibleAudio', label)
    if (res?.error) {
      $q.notify({ message: res.error, type: 'negative' })
      return
    }
    clearTooltipCache()
    store.resources = await callGo('GetResources')
    const freed = res?.freedBytes || bytes
    $q.notify({
      message: freed > 0 ? `${store.t('Audio deleted')} (${formatBytes(freed)} ${store.t('freed')})` : store.t('Audio deleted'),
      type: 'positive',
      timeout: 2200,
    })
    const remaining = (await callGo<{ installed: boolean }[]>('ListBibleAudio')) || []
    if (!remaining.some((r) => r.installed)) {
      deleteAudioMode.value = false
    }
    audioLabel.value = ''
  })
}
let snapshot: Record<string, any> | null = null
let saving = false

const originalModes = new Set(['AHGB', 'AHGB-Int', 'AHGB-Par', 'AHGB-Dis', 'AHGB-Lin'])
const translationBibles = computed(() => (store.resources.bibles || []).filter((name) => !originalModes.has(name) && !isSeptuagintReader(name)))
const favoriteToolOptions = computed(() => paneToolOptions.map((id) => ({
  label: store.t(toolLabel[id] || id),
  value: id,
  icon: toolIcon[id] || 'build',
})))
const commentaryOptions = computed(() => (store.resources.commentaries || []).map((code) => {
  const name = store.resources.commentary_names?.[code]
  return { label: name && name !== code ? `${code} — ${name}` : code, value: code }
}))

function clampLxxConf(raw: unknown) {
  const n = Number(raw)
  if (!Number.isFinite(n) || n <= 0) return 50
  return Math.min(97, Math.max(30, Math.round(n)))
}

function stepLxxConf(delta: number) {
  const current = Number(store.settings.lxx_pair_min_conf) > 0 ? Number(store.settings.lxx_pair_min_conf) : 50
  store.settings.lxx_pair_min_conf = clampLxxConf(current + delta)
}

function clampVerseLimit(raw: unknown) {
  const n = Number(raw)
  if (!Number.isFinite(n) || n <= 0) return 2000
  return Math.min(50000, Math.max(1, Math.round(n)))
}

function stepVerseLimit(delta: number) {
  store.settings.verses_limit = clampVerseLimit(verseLimit.value + delta)
}
const verseLimit = computed(() => clampVerseLimit(store.settings.verses_limit))

function clampPort(raw: unknown) {
  const n = Number(raw)
  if (!Number.isFinite(n) || n <= 0) return 33355
  return Math.min(65535, Math.max(1, Math.round(n)))
}

function stepPort(delta: number) {
  store.settings.http_port = clampPort(httpPort.value + delta)
}
const httpPort = computed(() => clampPort(store.settings.http_port))

const fontSize = computed(() => {
  const n = Number(store.settings.font_size)
  if (!n) return 100
  return Math.min(200, Math.max(50, n))
})

function colorValue(key: string, fallback: string) {
  const value = String(store.settings[key] || '').trim()
  return value || fallback
}

function highlightLabelValue(colorKey: string) {
  return String(store.settings.highlight_labels?.[colorKey] || '')
}

function setHighlightLabel(colorKey: string, val: string) {
  if (!store.settings.highlight_labels || typeof store.settings.highlight_labels !== 'object') {
    store.settings.highlight_labels = {}
  }
  const clean = val.trim()
  if (clean) store.settings.highlight_labels[colorKey] = clean
  else delete store.settings.highlight_labels[colorKey]
}

function setSyncScroll(val: boolean) {
  store.syncScrollEnabled = !!val
  store.settings.sync = store.syncScrollEnabled
  setupSyncScrollForActiveTabs()
}

function restore() {
  if (!snapshot) return
  const next = JSON.parse(JSON.stringify(snapshot)) as Record<string, any>
  for (const key of Object.keys(store.settings)) {
    if (!(key in next)) delete store.settings[key]
  }
  Object.assign(store.settings, next)
  store.syncScrollEnabled = store.settings?.sync !== false
  setupSyncScrollForActiveTabs()
  store.applyTheme()
}

watch(
  () => store.settingsDialogOpen,
  (open) => {
    if (open) snapshot = JSON.parse(JSON.stringify(store.settings))
  },
)

watch(
  () => [
    store.settings.font_size,
    store.settings.line_height,
    store.settings.max_reading_width,
    store.settings.primary_color,
    store.settings.secondary_color,
    store.settings.negative_color,
    store.settings.dark_mode,
    store.settings.bigger_interlinear,
  ],
  () => {
    if (store.settingsDialogOpen) store.applyTheme()
  },
)

function cancel() {
  store.settingsDialogOpen = false
}

function onHide() {
  if (saving) {
    saving = false
    return
  }
  restore()
}

async function saveAndClose() {
  saving = true
  try {
    store.settings.verses_limit = clampVerseLimit(store.settings.verses_limit)
    store.settings.http_port = clampPort(store.settings.http_port)
    store.settings.ollama_server = String(store.settings.ollama_server || '').trim()
    store.settings.developer_data_token = String(store.settings.developer_data_token || '').trim()
    store.settings.remote_agent_url = String(store.settings.remote_agent_url || '').trim()
    store.settings.remote_agent_token = String(store.settings.remote_agent_token || '').trim()
    store.settings.google_client_id = String(store.settings.google_client_id || '').trim()
    store.settings.google_client_secret = String(store.settings.google_client_secret || '').trim()
    store.settings.lxx_pair_min_conf = clampLxxConf(store.settings.lxx_pair_min_conf)
    await store.saveSettings()
    snapshot = JSON.parse(JSON.stringify(store.settings))
    store.settingsDialogOpen = false
    $q.notify({ message: store.t('Saved!'), type: 'positive', timeout: 1500 })
  } catch {
    saving = false
    $q.notify({ message: store.t('Could not save settings'), type: 'negative' })
  }
}
</script>

<style scoped>
.bm-settings-card {
  width: min(1180px, calc(100vw - 40px));
  max-width: min(1180px, calc(100vw - 40px));
  max-height: calc(100vh - 40px);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.bm-settings-columns {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.15fr);
  gap: 8px 40px;
  align-items: start;
}
.bm-settings-col {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
}
.bm-settings-head,
.bm-settings-actions,
.bm-settings-links {
  flex: 0 0 auto;
}
.bm-settings-actions {
  flex-wrap: wrap;
  row-gap: 4px;
}
.bm-settings-head {
  padding: 16px 24px;
}
.bm-settings-body {
  flex: 1 1 auto;
  min-height: 0;
  overflow: auto;
  padding: 20px 24px 12px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.bm-grid {
  display: grid;
  grid-template-columns: repeat(12, minmax(0, 1fr));
  gap: 16px 20px;
  min-width: 0;
}
.bm-span-12 { grid-column: span 12; min-width: 0; }
.bm-span-6 { grid-column: span 6; min-width: 0; }
.bm-span-4 { grid-column: span 4; min-width: 0; }
.bm-toggles :deep(.q-toggle) { white-space: nowrap; }
.bm-inline {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
}
.bm-settings-links {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 8px;
  padding: 4px 16px 0;
}
.bm-swatch {
  width: 16px;
  height: 16px;
  border-radius: 50%;
  border: 1px solid rgba(128, 128, 128, 0.5);
}
.bm-verse-limit :deep(input[type='number']) {
  appearance: textfield;
  -moz-appearance: textfield;
}
.bm-verse-limit :deep(input[type='number']::-webkit-outer-spin-button),
.bm-verse-limit :deep(input[type='number']::-webkit-inner-spin-button) {
  -webkit-appearance: none;
  margin: 0;
}
.bm-limit-step {
  margin-right: -4px;
}
.bm-limit-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 24px;
  padding: 0;
  border: 0;
  border-radius: 4px;
  background: transparent;
  color: #5c5340;
  cursor: pointer;
}
.bm-limit-btn .q-icon {
  font-size: 30px;
}
.bm-limit-btn:hover {
  background: rgba(140, 120, 60, 0.16);
}
.bm-lxx-conf .bm-limit-btn {
  width: 28px;
  height: 16px;
  color: var(--q-primary);
}
.bm-lxx-conf .bm-limit-btn .q-icon {
  font-size: 22px;
}
.bm-port {
  width: 168px;
}
.bm-shortcuts-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px 18px;
}
.bm-shortcut-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}
.bm-shortcut-label {
  font-size: 13px;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.bm-shortcut-input {
  width: 96px;
  flex-shrink: 0;
}
.bm-shortcut-input :deep(input) {
  text-align: center;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  cursor: pointer;
}
@media (max-width: 1020px) {
  .bm-shortcuts-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media (max-width: 860px) {
  .bm-settings-columns { grid-template-columns: 1fr; }
  .bm-shortcuts-grid { grid-template-columns: 1fr; }
  .bm-span-6,
  .bm-span-4 { grid-column: span 12; }
}
</style>

<style>
.q-dialog.bm-settings-dialog .q-dialog__inner--minimized > .bm-settings-card {
  max-width: min(1180px, calc(100vw - 40px));
}
body.body--dark .bm-limit-btn {
  color: #f3e6b8;
}
body.body--dark .bm-limit-btn:hover {
  background: rgba(243, 230, 184, 0.16);
}
</style>
