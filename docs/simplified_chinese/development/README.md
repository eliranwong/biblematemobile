# 开发指南

**BibleMate AI Desktop** 使用 **Go（Wails v2）** 作为原生后端，并以 **Vue 3 + Quasar + Pinia + TypeScript** 构建前端界面。

## 本节指南

- [系统架构](architecture.md) — Wails v2 运行时、媒体服务器与资源中间件、纯 Go SQLite 与导出器、单实例锁定、深度链接与自动更新机制
- [项目结构](project_structure.md) — Go 后端包（`main.go`、`app.go`、`internal/*`）与 Vue/Quasar 前端（`frontend/src/*`）完整目录说明
- [数据访问、绑定与扩展](data_and_api.md) — SQLite 连接池、Wails 绑定 `App` 方法、查询引擎（`internal/api/`）、添加研经工具与多语言翻译包
- [构建、测试与签名](building_and_testing.md) — `wails dev`、跨平台正式构建、Go 与前端测试运行，以及 macOS 代码签名与公证
