# Development Guide

**BibleMate AI Desktop** is built with **Go (Wails v2)** for the native backend and **Vue 3 + Quasar + Pinia + TypeScript** for the frontend.

## Guides in This Section

- [Architecture](architecture.md) — Wails v2 runtime, media server & asset middleware, pure-Go SQLite & exporters, single-instance lock, deep links, and auto-updater
- [Project Structure](project_structure.md) — Complete map of Go backend packages (`main.go`, `app.go`, `internal/*`) and Vue/Quasar frontend (`frontend/src/*`)
- [Data Access, Bindings & Extending](data_and_api.md) — SQLite pool, Wails-bound `App` methods, query engine (`internal/api/`), adding a new tool, and i18n bundles
- [Building, Testing & Signing](building_and_testing.md) — `wails dev`, cross-platform production builds, Go & frontend test suites, and macOS code signing & notarization
