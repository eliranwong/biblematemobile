# 專案結構

```text
biblematedesktop/
├── main.go                 # Wails 進入點、媒體中介軟體、選用本地 HTTP API
├── app.go                  # 暴露給 Vue 前端的 Go 綁定方法
├── app_update.go           # 應用程式內更新檢查與執行檔替換觸發
├── journey_map.go          # OSM 圖磚拼接與 PNG 地圖匯出
├── playlist.go             # 廣播 .m3u 播放清單解析器（支援 CR/LF/CRLF/Tab）
├── workspace_files.go      # ~/biblemate 工作區檔案瀏覽與編輯器輔助函式
├── wails.json              # Wails 設定（BibleMateAI 執行檔、biblemate:// 協定）
├── internal/
│   ├── ai/                 # 本地 CLI 執行器（agy, claude, grok, codex）、即時紀錄、本地查詢
│   ├── api/                # 三冒號查詢引擎（.help, .resources, 經文, 搜索, 工具）
│   ├── config/             # UserSettings、螢光筆色盤、資源自動偵測
│   ├── db/                 # SQLite 連線池、聖經／工具查詢、提示、向量、詞彙表
│   ├── deeplink/           # biblemate:// 解析器與 URL 狀態映射
│   ├── export/             # 純 Go .txt、.docx、.xlsx 匯出器
│   ├── i18n/               # 英文、繁體中文、簡體中文翻譯包
│   ├── install/            # GitHub 清單檢查、下載與解壓縮器
│   ├── mapimg/             # 地圖圖片繪製輔助函式
│   ├── notes/              # 本地 Markdown 筆記、zip 封存、Google Drive 雙向同步
│   ├── parser/             # 經文出處解析、整章 Markdown、HTML 淨化、逐詞差異
│   ├── staticdata/         # 內嵌聖經時序、人名、地點、CR 書卷資料
│   └── update/             # 版本檢查、下載與跨平台執行檔替換
└── frontend/
    └── src/
        ├── App.vue         # 主雙窗格殼層、工具列、分隔線、快捷鍵
        ├── bridge/         # Wails Go-to-TS 橋接封裝
        ├── stores/         # Pinia 狀態管理（appStore.ts）
        ├── composables/    # useBibleEvents、useOriginalHighlight、useSyncScroll、useTooltip
        ├── utils/          # toolMenu、bibleOptions、chartImage、textFold、wordDiff
        └── components/     # BibleReaderView、AiChatView、SettingsDialog、tools/、search/
```
