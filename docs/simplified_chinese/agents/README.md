# BibleMate 代理（移动版）

**BibleMate 代理**让您在 Android 与 iOS 上使用完整的 AI 研经工作区，而且**不需要额外申请 API 密钥**。

---

## 手机上的两种运作方式

### 1. 即时离线 `/` 查询（随时可用，不需服务器）
输入以下 `/` 开头的指令，会直接查询手机本地的 SQLite 数据库，即使在飞行模式下也能秒回：

| 指令 | 示例 | 功能 |
|---|---|---|
| `/bible` | `/bible NET John 3:16` | 查询指定译本经文 |
| `/commentary` | `/commentary AIC John 3:16` | 查询注释书内容 |
| `/lexicon` | `/lexicon BDB H430` | 查询原文词典 |
| `/search` | `/search NET love` | 搜索圣经经文 |
| `/summary` | `/summary John 3` | 读取章节摘要 |
| `/analysis` | `/analysis John` | 读取书卷分析 |
| `/testimony` | `/testimony faith` | 列出或搜索本地见证笔记 |

---

### 2. 通过远程代理服务器使用完整 AI CLI
由于 Android 与 iOS 系统的沙盒安全限制，手机 App 无法直接在手机本机运行桌面版 CLI 工具（`agy`、`claude`、`grok`、`codex`）。

因此，**BibleMate Mobile** 可通过网络加密连接到您架设在 **Mac、Linux 电脑或 Google Cloud 虚拟机** 上的 **远程代理服务器**：
- 完整支持 **Antigravity (`agy`)**、**Claude Code (`claude`)**、**Grok Build (`grok`)** 与 **Codex (`codex`)**。
- 实时流式显示 **思考过程（Thinking）**、**工具执行（Tool Execution）**、**系统日志** 与 **可点击经文链接的回复**。
- 直接使用服务器上 `~/biblemate/` 内的 **Persona（角色）**、**Skill（技能）** 与 **Saved studies**。

👉 **请按详细步骤教程设置：** [远程代理服务器设置指南](remote_agent_server.md)
