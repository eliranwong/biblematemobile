# 常见问题 FAQ 与故障排除

## 安装与启动

### macOS 提示“无法打开 BibleMateAI.app，因为无法验证开发者”
若您下载的是未经公证或临时签名的构建版本，macOS Gatekeeper 可能会在首次启动时拦截。请在 Finder 中右键点击（或按住 Control 点击）`BibleMateAI.app`，选择**打开**，并在确认对话框中点击**打开**（或在终端运行 `xattr -cr /Applications/BibleMateAI.app`）。

### BibleMate AI Desktop 可以离线使用吗？
可以。只要初次下载数据库至 `~/biblemate/data/` 完成后，所有圣经阅读、原文提示、30 多部注释书、经文串珠、形态学、词典、字典、地图、笔记与纯 Go 导出均可 100% 离线运行。若启动时无法连接至 GitHub，程序会直接使用本地文件启动。

### 我已经有 BibleMate Web 或 UniqueBible 的 `~/biblemate/data/`，会重新下载吗？
不会。首次启动时，BibleMate AI Desktop 会扫描您已有的 `~/biblemate/data/` 文件并记录至 `~/biblemate/.installed_manifest.json`，不会重复下载。

---

## 搜索与 AI

### 为什么语义搜索提示 Ollama 不可用？
语义搜索需要本机运行 [Ollama](https://ollama.com/download) 并安装 `paraphrase-multilingual` 嵌入模型：
```bash
ollama pull paraphrase-multilingual
```
进行语义搜索前，请确认 Ollama 服务已在后台运行。

### 为什么 BibleMate 代理中的某个 AI CLI（`agy`、`claude`、`grok`、`codex`）显示为禁用？
BibleMate AI Desktop 只会启用系统上已安装且可执行的 CLI（搜索 `PATH`、`~/.local/bin`、`~/.grok/bin`、`/opt/homebrew/bin`、`/usr/local/bin` 与 `~/.nvm`）。请在终端安装并登录该 CLI，然后重启 BibleMate AI Desktop（或重新打开代理标签页）。下载链接与登录说明详见 [BibleMate 代理](../agents/README.md#支持的本地-cli)。

---

## 笔记与同步

### 我的笔记存储在哪里？
所有单节、整章、书卷笔记与全局笔记本均以纯 Markdown 文件存储在 `~/biblemate/notes/`。

### 若 Google Drive 同步发生冲突会怎么办？
BibleMate AI Desktop 绝不会静默覆盖冲突的编辑。若本地与云端在同步前均有修改，系统会在 `~/biblemate/notes/conflicts/` 创建冲突备份文件，让您安全地查看并合并内容。关于如何创建 Google 客户端 ID 与客户端密钥的分步指南，详见[笔记、笔记本与 Google Drive 同步](../tools/tool_notes_notepad.md#google-drive-双向同步)。

---

## 自定义资源

### 如何添加自己的 `.bible`、`.commentary` 或 `.book` 文件？
将文件放入 `~/biblemate/data_custom/` 对应的子文件夹（例如 `~/biblemate/data_custom/bibles/` 或 `~/biblemate/data_custom/commentaries/`），然后点击**设置 → 重新扫描资源**（或重启应用程序）。详见[自定义资源](../integrations/custom_resources.md)。
