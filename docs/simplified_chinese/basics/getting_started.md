# Android 与 iOS 快速入门

**BibleMate AI Mobile** 将完整的 BibleMate AI 桌面版研经引擎带到手机与平板，**功能零缩水**：支持 100+ 圣经译本、6 种阅读模式（`AHGB`、`AHGB-Int`、`AHGB-Par`、`AHGB-Dis`、`AHGB-Lin` 与标准版）、原文词形分析、Strong's 提示、30+ 部注释书、TSKe、串珠、地图、人物关系图、有声圣经与本地 Markdown 笔记，全部可离线使用。

---

## 1. BibleMate 数据存储位置

### Android（`filesDir/biblemate` 或 `Documents/biblemate`）
- **全新安装（默认）：** 若设备上尚不存在 `Documents/biblemate`，Android 版会将数据库下载并保存在应用私有目录（`/data/user/0/ai.biblemate.mobile/files/biblemate`，即 `filesDir/biblemate`）。该目录无需额外存储权限，首次启动需联网自动下载基础库。
- **已有 `Documents/biblemate`：** 若 `/storage/emulated/0/Documents/biblemate` 已存在且可读，Android 版会直接读取其中的 `data/`、`data_custom/` 与 `notes/`。在 Android 11+ 上，若该目录存在但尚未授予 **“所有文件访问权限”**（`MANAGE_EXTERNAL_STORAGE`），应用会打开系统授权设置页面（本次启动会先回退使用 `filesDir/biblemate`）。

### iOS（“文件”App 容器）
- iOS 版会将数据库存放在 App 专属的 **Documents** 文件夹中，您可直接在 Apple 内置的 **“文件”** App（**我的 iPhone / iPad → BibleMate AI**）中管理。
- 您可以在首次启动时通过 **Library Setup** 自动下载，或将 `data/`、`data_custom/`、`notes/` 直接复制到 **我的 iPhone → BibleMate AI**。

---

## 2. 手机界面与操作方式

- **手机（`< 768px`）**：
  - 默认以 **圣经（Bible）** 全屏打开，确保阅读空间最大化。
  - 使用底部导航栏切换 **Bible（圣经）**、**Tools（工具）**、**Split（双栏）**、**AI** 与 **More（更多功能菜单）**。
  - **轻触（Tap）** 原文字词或 Strong's 编号，即可弹出**底部提示卡（Tooltip）**并同步高亮相关子句与词汇。
  - **长按**经文可打开**经文快捷菜单**（书签、高亮标记、笔记、注释、词形、引用到 AI）。
- **平板与折叠屏（`>= 768px`）**：
  - 自动切换为桌面风格的**可调式双栏分割窗口**与**多工具并排工作区**。

---

## 3. 可选：启用语义搜索（Ollama）

语义搜索使用存储在 `data/vectors/*.db` 的向量嵌入，按*语义*而非仅靠关键词对经文与研经条目进行排序。在手机版启用步骤：

1. 在局域网的电脑上（或于 Android 的 Termux 本机）安装 [Ollama](https://ollama.com/download)，并拉取多语言嵌入模型：
   ```bash
   ollama pull paraphrase-multilingual
   ```
2. 若 Ollama 运行于局域网内的其他电脑，请让 Ollama 监听局域网（例如 `OLLAMA_HOST=0.0.0.0:11434 ollama serve`）。
3. 在 BibleMate AI Mobile 打开 **设置 → 语义搜索 → Ollama 服务器**，填入 Ollama 服务器网址（例如 `http://192.168.1.10:11434`）；留空则默认使用 `http://127.0.0.1:11434`。
