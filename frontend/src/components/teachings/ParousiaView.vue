<template>
  <q-scroll-area class="full-height">
    <div class="q-pa-md" style="max-width: 860px; margin: 0 auto">
      <div class="row justify-end">
        <q-btn-toggle v-model="lang" dense no-caps toggle-color="primary" :options="[{ label: 'English', value: 'eng' }, { label: '中文', value: 'zh' }]" />
      </div>
      <div class="text-h5 text-primary text-weight-bold text-center q-mt-sm">{{ page.title }}</div>
      <div class="text-subtitle1 text-center">{{ page.view }}</div>
      <div class="text-caption text-center text-grey-7 q-mb-md">{{ page.frame }}</div>

      <q-expansion-item v-for="block in page.blocks" :key="block.title" default-opened icon="auto_awesome" :label="block.title" class="q-mb-sm" header-class="text-weight-bold">
        <div v-for="sec in block.sections" :key="sec.title" class="q-mb-sm">
          <div class="text-weight-bold">{{ sec.title }}</div>
          <div class="row q-gutter-xs q-mt-xs">
            <q-chip v-for="v in sec.verses" :key="v" clickable outline color="primary" icon="menu_book" @click="openRef(v)">{{ v }}</q-chip>
          </div>
        </div>
      </q-expansion-item>

      <q-timeline color="secondary" class="q-mt-md">
        <q-timeline-entry v-for="stage in page.stages" :key="stage.title" :title="stage.title" :subtitle="stage.subtitle" :icon="stage.icon" :color="stage.color">
          <q-card flat bordered>
            <q-card-section>
              <div v-for="sec in stage.sections" :key="sec.title" class="q-mb-sm">
                <div class="text-weight-medium">{{ sec.title }}</div>
                <div v-if="sec.note" class="text-caption text-grey-7">{{ sec.note }}</div>
                <div class="row q-gutter-xs q-mt-xs">
                  <q-chip v-for="v in sec.verses" :key="stage.title + v" clickable outline color="primary" icon="menu_book" @click="openRef(v)">{{ v }}</q-chip>
                </div>
              </div>
            </q-card-section>
          </q-card>
        </q-timeline-entry>
      </q-timeline>
    </div>
  </q-scroll-area>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { callGo } from '../../bridge/wails'
import { useAppStore } from '../../stores/appStore'

interface Section { title: string; note?: string; verses: string[] }
interface Page {
  title: string
  view: string
  frame: string
  blocks: { title: string; sections: Section[] }[]
  stages: { title: string; subtitle: string; icon: string; color: string; sections: Section[] }[]
}

const props = defineProps<{ tab?: { query?: string } }>()
const store = useAppStore()

function startingLang() {
  const q = (props.tab?.query || '').trim().toLowerCase()
  if (q === 'zh' || q === 'parousia_zh') return 'zh'
  if (q === 'eng') return 'eng'
  return store.settings.ui_language === 'eng' ? 'eng' : 'zh'
}

const lang = ref(startingLang())

const eng: Page = {
  title: 'Sequence of Events Surrounding the Parousia',
  view: 'Viewpoint: Premillennialism & Post-tribulation',
  frame: 'Key Scriptural Framework: 1 Cor 15:23-27, Pauline Epistles, Rev 20',
  blocks: [
    {
      title: 'The Return of Jesus (The Parousia)',
      sections: [
        { title: 'Jesus\' Prayer', verses: ['Matt 6:10', 'Luke 11:2'] },
        { title: 'New Creation', verses: ['Isa 65:17', 'Isa 66:22'] },
        { title: 'The Return', verses: ['John 14:3', '1 Cor 15:23', '1 Thess 2:19', '1 Thess 3:13', '1 Thess 4:15', '1 Thess 5:23', '2 Thess 2:1', '2 Thess 2:8', 'Jas 5:7', '2 Pet 1:16', '2 Pet 3:4', '2 Pet 3:12', '1 John 2:28'] },
      ],
    },
    {
      title: 'Witnesses Surrounding the Parousia Event',
      sections: [
        { title: 'One Thousand Years', verses: ['Rev 20:6'] },
        { title: 'God\'s Earthly Reign in the OT', verses: ['Ps 72:8-14', 'Isa 2:2-4', 'Dan 2:28-45', 'Mic 4:1-3', 'Zech 14:5-17', 'Isa 11:1-10'] },
        { title: 'Co-reigning with Humanity', verses: ['Gen 1:26-28', 'Ps 8:4-6', 'Heb 2:6-10'] },
        { title: 'Priestly Kingdom as Light to Nations (OT)', verses: ['Exod 19:6', 'Isa 42:6', 'Isa 49:6'] },
        { title: 'Royal Priesthood', verses: ['1 Pet 2:9', 'Rev 1:6', 'Rev 5:10', 'Exod 19:5-6', 'Gen 1:26-28', 'Matt 19:28', 'Luke 22:30', '2 Tim 2:12', 'Rev 20', 'Rev 20:4', 'Rev 22:5'] },
        { title: 'Adam Created to Rule', verses: ['Col 1:16', 'Ps 2', 'Ps 110'] },
        { title: 'Handed Over to the Saints', verses: ['Dan 7:27'] },
      ],
    },
  ],
  stages: [
    { title: 'Stage 1: Resurrection of Jesus', subtitle: 'The Firstfruits', icon: 'church', color: 'green', sections: [{ title: 'The Resurrection of Jesus', verses: ['1 Cor 15:23'] }] },
    { title: 'Prelude: Post-tribulation', subtitle: 'Tribulation before the Parousia', icon: 'warning', color: 'red', sections: [
      { title: 'The Great Tribulation', verses: ['John 16:33', '1 Thess 5:2-12', '2 Thess 2:9-10', 'Rev 13:10', 'Rev 14:12', 'Mark 13:19-25', 'Matt 24:21-29', 'Col 1:24', 'Rev 1:9'] },
      { title: 'Before the Second Coming', verses: ['2 Thess 2:1-12', '2 Thess 2:3', '1 Thess 4:17', '1 John 4:3', '2 John 1:7', 'Rev 13:1 - Rev 17:18', 'Rev 7:1-8, 9, 14'] },
    ] },
    { title: 'Stage 2: The Parousia', subtitle: 'Resurrection & Messianic Reign', icon: 'flight_land', color: 'primary', sections: [
      { title: 'The Sudden Arrival (Parousia)', verses: ['Phil 3:20', '1 Thess 5:1-4'] },
      { title: 'Resurrection of the Dead', verses: ['1 Cor 15:51-52', 'Phil 3:21', '1 Thess 4:13-17', '1 Thess 5:1-4', 'Rev 20:4-6'] },
      { title: 'Messianic Interregnum (Millennium)', note: 'War against angelic powers at the end', verses: ['Rom 16:20', '1 Cor 15:22-24', '1 Cor 6:3', 'Rev 20:4'] },
    ] },
    { title: 'Stage 3: The End', subtitle: 'The Final Conclusion', icon: 'public', color: 'purple', sections: [
      { title: 'General Resurrection of All', verses: ['John 5:29', 'Rev 20:4-6', 'Rev 20:13'] },
      { title: 'Final Judgment', verses: ['Rom 14:10', '2 Cor 5:10'] },
      { title: 'Transformation & Renewal of Creation', verses: ['Rom 8:19-20'] },
    ] },
  ],
}

const zh: Page = {
  title: '圍繞降臨 (Parousia) 的事件順序',
  view: '觀點：前千禧年派 & 災後被提',
  frame: '主要經文架構：哥林多前書 15:23-27、保羅書信、啟示錄 20',
  blocks: [
    {
      title: '耶穌的再來，降臨 (The Parousia)',
      sections: [
        { title: '耶穌的禱告', verses: ['太 6:10', '路 11:2'] },
        { title: '新創造', verses: ['賽 65:17', '賽 66:22'] },
        { title: '再來', verses: ['約 14:3', '林前 15:23', '帖前 2:19', '帖前 3:13', '帖前 4:15', '帖前 5:23', '帖後 2:1', '帖後 2:8', '雅 5:7', '彼後 1:16', '彼後 3:4', '彼後 3:12', '約一 2:28'] },
      ],
    },
    {
      title: '圍繞降臨事件的見證',
      sections: [
        { title: '一千年', verses: ['啟 20:6'] },
        { title: '舊約中神在地上的統治', verses: ['詩 72:8-14', '賽 2:2-4', '但 2:28-45', '彌 4:1-3', '亞 14:5-17', '賽 11:1-10'] },
        { title: '與人類共同掌權', verses: ['創 1:26-28', '詩 8:4-6', '來 2:6-10'] },
        { title: '舊約中作為列國之光的祭司國度', verses: ['出 19:6', '賽 42:6', '賽 49:6'] },
        { title: '君尊的祭司', verses: ['彼前 2:9', '啟 1:6', '啟 5:10', '出 19:5-6', '創 1:26-28', '太 19:28', '路 22:30', '提後 2:12', '啟 20', '啟 20:4', '啟 22:5'] },
        { title: '亞當被造是為了統治', verses: ['西 1:16', '詩 2', '詩 110'] },
        { title: '移交給聖徒', verses: ['但 7:27'] },
      ],
    },
  ],
  stages: [
    { title: '第一階段：耶穌的復活', subtitle: '初熟的果子', icon: 'church', color: 'green', sections: [{ title: '耶穌的復活', verses: ['林前 15:23'] }] },
    { title: '前奏：災後', subtitle: '大災難在降臨之前', icon: 'warning', color: 'red', sections: [
      { title: '大災難', verses: ['約 16:33', '帖前 5:2-12', '帖後 2:9-10', '啟 13:10', '啟 14:12', '可 13:19-25', '太 24:21-29', '西 1:24', '啟 1:9'] },
      { title: '第二次再來之前', verses: ['帖後 2:1-12', '帖後 2:3', '帖前 4:17', '約一 4:3', '約二 1:7', '啟 13:1 - 啟 17:18', '啟 7:1-8, 9, 14'] },
    ] },
    { title: '第二階段：降臨', subtitle: '信徒復活與彌賽亞統治', icon: 'flight_land', color: 'primary', sections: [
      { title: '突然的降臨', verses: ['腓 3:20', '帖前 5:1-4'] },
      { title: '已死的信徒復活', verses: ['林前 15:51-52', '腓 3:21', '帖前 4:13-17', '帖前 5:1-4', '啟 20:4-6'] },
      { title: '彌賽亞的過渡統治期', note: '末了權勢的爭戰', verses: ['羅 16:20', '林前 15:22-24', '林前 6:3', '啟 20:4'] },
    ] },
    { title: '第三階段：末期', subtitle: '最終的結局', icon: 'public', color: 'purple', sections: [
      { title: '所有人的普遍復活', verses: ['約 5:29', '啟 20:4-6', '啟 20:13'] },
      { title: '最後的審判', verses: ['羅 14:10', '林後 5:10'] },
      { title: '萬物/被造界的轉變與更新', verses: ['羅 8:19-20'] },
    ] },
  ],
}

const page = computed(() => (lang.value === 'eng' ? eng : zh))

async function openRef(text: string) {
  const hit = await callGo<{ b?: number; c?: number; v?: number }>('ResolveReference', text)
  if (hit?.b && hit.c) store.openInArea1(store.currentBible, hit.b, hit.c, hit.v || 1)
}
</script>
