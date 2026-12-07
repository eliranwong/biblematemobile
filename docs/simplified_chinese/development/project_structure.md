# 项目结构

```text
biblematedesktop/
├── main.go                 # Wails 入口、媒体中间件、可选本地 HTTP API
├── app.go                  # 暴露给 Vue 前端的 Go 绑定方法
├── app_update.go           # 应用内更新检查与可执行文件替换触发
├── journey_map.go          # OSM 瓦片拼接与 PNG 地图导出
├── playlist.go             # 广播 .m3u 播放列表解析器（支持 CR/LF/CRLF/Tab）
├── workspace_files.go      # ~/biblemate 工作区文件浏览与编辑器辅助函数
├── wails.json              # Wails 配置（BibleMateAI 可执行文件、biblemate:// 协议）
├── internal/
│   ├── ai/                 # 本地 CLI 运行器（agy, claude, grok, codex）、实时日志、本地查询
│   ├── api/                # 三冒号查询引擎（.help, .resources, 经文, 搜索, 工具）
│   ├── config/             # UserSettings、高亮调色板、资源自动发现
│   ├── db/                 # SQLite 连接池、圣经／工具查询、提示、向量、词汇表
│   ├── deeplink/           # biblemate:// 解析器与 URL 状态映射
│   ├── export/             # 纯 Go .txt、.docx、.xlsx 导出器
│   ├── i18n/               # 英文、繁体中文、简体中文翻译包
│   ├── install/            # GitHub 清单检查、下载与解压器
│   ├── mapimg/             # 地图图片绘制辅助函数
│   ├── notes/              # 本地 Markdown 笔记、zip 归档、Google Drive 双向同步
│   ├── parser/             # 经文出处解析、整章 Markdown、HTML 净化、逐词差异
│   ├── staticdata/         # 内嵌圣经时序、人名、地点、CR 书卷数据
│   └── update/             # 版本检查、下载与跨平台可执行文件替换
└── frontend/
    └── src/
        ├── App.vue         # 主双窗格壳层、工具栏、分隔线、快捷键
        ├── bridge/         # Wails Go-to-TS 桥接封装
        ├── stores/         # Pinia 状态管理（appStore.ts）
        ├── composables/    # useBibleEvents、useOriginalHighlight、useSyncScroll、useTooltip
        ├── utils/          # toolMenu、bibleOptions、chartImage、textFold、wordDiff
        └── components/     # BibleReaderView、AiChatView、SettingsDialog、tools/、search/
```
