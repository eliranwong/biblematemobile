# 開發指南

**BibleMate AI Desktop** 使用 **Go（Wails v2）** 作為原生後端，並以 **Vue 3 + Quasar + Pinia + TypeScript** 建構前端介面。

## 本節指南

- [系統架構](architecture.md) — Wails v2 執行時期、媒體伺服器與資產中介軟體、純 Go SQLite 與匯出器、單實例鎖定、深層連結與自動更新機制
- [專案結構](project_structure.md) — Go 後端套件（`main.go`、`app.go`、`internal/*`）與 Vue/Quasar 前端（`frontend/src/*`）完整目錄說明
- [資料存取、綁定與擴充](data_and_api.md) — SQLite 連線池、Wails 綁定 `App` 方法、查詢引擎（`internal/api/`）、新增研經工具與多語系翻譯包
- [建置、測試與簽署](building_and_testing.md) — `wails dev`、跨平台正式建置、Go 與前端測試執行，以及 macOS 程式碼簽署與公證
