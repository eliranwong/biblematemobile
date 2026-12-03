# 笔记、笔记本与 Google Drive 同步

**BibleMate AI Mobile** 采用**本地优先（Local-First）**设计存储您的研经笔记：每则笔记皆以标准 **Markdown（`.md`）** 文件保存在设备本地（Android 为 `Documents/biblemate/notes/`；iOS 为 Apple **“文件”** App 中的 **我的 iPhone / iPad → BibleMate AI → notes/**），并支持可选的 Google Drive 双向同步与 `.zip` 备份归档。

---

## 经文笔记（`Notes`）与主题笔记（`Notepad`）

### 单节、整章与书卷笔记（`Notes`）
- **三种层级**：可在当前经文的**单节**（`<b>_<c>_<v>.md`）、**整章**（`<b>_<c>_0.md`）与**书卷**（`<b>_0_0.md`）笔记之间流畅切换。
- **经文注记**：已有保存笔记的经节与书卷会在圣经阅读区显示注记图标。
- **搜索所有笔记**：跨所有单节、整章、书卷、笔记本与主题笔记文件进行搜索，并直接跳转至对应经文。
- **实时经文链接**：预览模式中的可点击经文链接可直接在圣经区打开该段经文。

### 全局笔记本与多主题笔记（`Notepad`）
- **默认笔记本（`notepad.md`）**：常驻的通用 Markdown 草稿本（`notes/notepad.md`），适合记录灵感或粘贴来自 BibleMate 代理与圣经阅读区的引文。
- **多主题笔记（`notes/topics/*.md`）**：点击笔记本工具栏的**新增笔记**（`note_add`），即可在 `notes/topics/` 创建独立的主题 Markdown 文件（例如 `faith.md` 或 `prayer.md`）。
- **主题抽屉**：点击 **Topics** 浏览、筛选并切换 `Notepad` 与所有已保存的主题笔记。

---

## Google Drive 双向同步

可选用您自己的 Google Drive OAuth 凭据在手机与桌面设备间同步笔记。Google 需要 OAuth 2.0 **Client ID** 与 **Client Secret**，让 BibleMate AI Mobile 登录您的 Google 账号并将笔记私密保存在 Google Drive 应用文件夹（`drive.appdata`）中。

### 如何创建 Google Client ID 与 Client Secret

1. **创建 Google Cloud 项目**
   - 打开 [Google Cloud Console](https://console.cloud.google.com/) 并登录 Google 账号。
   - 点击页面上方的项目选择器，选择 **New Project**（例如命名为 `BibleMate Notes`）。
2. **启用 Google Drive API**
   - 打开 **APIs & Services → Library**，搜索 **Google Drive API** 并点击 **Enable**。
3. **设置 OAuth 同意屏幕**
   - 打开 **APIs & Services → OAuth consent screen**（或 **Google Auth Platform**），选择 **External**、填写 **App name**（例如 `BibleMate Notes`），并在 **Test users** 添加您的 Google 电子邮件。
4. **创建并复制 Client ID 与 Client Secret**
   - 打开 **APIs & Services → Credentials**（或 **Google Auth Platform → Clients**）。
   - 点击 **+ Create Credentials → OAuth client ID**，将 **Application type** 设为 **Desktop app**（或 **Web application** 并将重定向 URI 设为 `http://127.0.0.1:33355/auth`），点击 **Create** 后复制 **Client ID** 与 **Client secret**。

### 在 BibleMate AI Mobile 连接与同步

1. 在 BibleMate AI Mobile 打开**设置**，将凭据贴入 **Google 客户端 ID** 与 **Google 客户端密钥**并保存。
2. 在**笔记**或**笔记本**中点击 **Google Drive** 云端按钮，按浏览器画面登录 Google 并授予权限。
3. 随时点击 **Google Drive** 云端按钮即可立即同步；保存后、启动时与后台亦会自动同步。

---

## `.zip` 备份与导入

- **导出笔记 Zip**：将整个 `notes/` 文件夹打包为 `.zip` 归档文件以便分享或备份。
- **导入笔记归档**：从 `.zip` 备份文件还原或合并笔记。
