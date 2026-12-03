# 在 iOS / iPadOS 上侧载安装 BibleMate AI

从 macOS 使用 Xcode 构建、侧载并排查 **BibleMate AI** 于 iPhone 或 iPad 的完整步骤指南。

---

## 1. 前置需求（一次性配置）

1. **Xcode**（从 Mac App Store 安装）— 安装后请先打开一次以同意许可协议并安装 iOS 平台组件。
2. **CocoaPods**：
   ```bash
   brew install cocoapods
   ```
3. **Go Mobile（`gomobile` + `gobind`）**：
   ```bash
   go install golang.org/x/mobile/cmd/gomobile@latest
   go install golang.org/x/mobile/cmd/gobind@latest
   export PATH="$(go env GOPATH)/bin:$PATH"
   gomobile init
   ```
4. **Apple ID**：在 **Xcode → Settings (`⌘,`) → Accounts** 登录您的 Apple ID。

---

## 2. 构建 Go 核心并同步 Capacitor iOS

在 `/Users/admin/dev/biblematemobile` 运行：

1. **构建 `Mobilecore.xcframework`**：
   ```bash
   ./scripts/build_go_mobile.sh ios
   ```
   *（输出至 `ios_template/Mobilecore.xcframework` — 请确认已链接到 Xcode `App` target 的 **Frameworks, Libraries, and Embedded Content**。）*
2. **构建 Vue 3 + Quasar 界面并同步至 iOS**：
   ```bash
   cd frontend
   npm run cap:sync
   ```
3. **打开 Xcode 工作区** *（务必打开 `.xcworkspace`，而非 `.xcodeproj`）*：
   ```bash
   npx cap open ios
   ```

---

## 3. 配置 Xcode 并侧载至 iPhone / iPad

1. 用 USB 连接您的 iPhone 或 iPad，并在设备上点击**信任此电脑**。
2. 在 iOS/iPadOS 设备上开启**开发者模式**（如有提示）：**设置 → 隐私与安全性 → 开发者模式 → 开启**（需重启设备）。
3. 在 Xcode 中：
   - 在左侧导航栏点击 **`App`** → **TARGETS → App**。
   - **Signing & Capabilities → Team**：选择您的 Apple ID / Team。
   - **Bundle Identifier**：保持 `ai.biblemate.mobile`（若个人免费账号需避开冲突可改用自定义标识符）。
   - **Background Modes**（在 Signing & Capabilities 下）：**仅勾选 `Audio, AirPlay, and Picture in Picture`**（用于圣经语音与广播后台播放），其余选项请勿勾选。
4. 从顶部设备菜单选择您的 iPhone/iPad，点击 **Run (`▶`)**。

*（注：Xcode 项目与 target 名称按 Capacitor 惯例为 `App`，但设备主屏幕显示的名称为 **`BibleMate AI`**，由 `ios/App/App/Info.plist` 中的 `CFBundleDisplayName` 决定。）*

---

## 4. 在设备上信任开发者证书

首次使用开发／个人免费证书安装后，点击图标会弹出 **“未受信任的开发者”** 提示：

1. 在 iPhone/iPad 上打开 **设置 → 通用 → VPN 与设备管理**。
2. 在**开发者 App** 下点击您的 Apple ID（`Apple Development: ...`）。
3. 点击**信任 "..."** 并确认**信任** *（首次验证需连接互联网）*。
4. 返回主屏幕并打开 **BibleMate AI**。

---

## 5. 在 iOS / iPadOS 通过文件管理器添加数据与自定义资源

iOS 应用采用沙盒隔离，会读取各自容器内的 `Documents/biblemate`，并通过 `UIFileSharingEnabled` 与 `LSSupportsOpeningDocumentsInPlace` 开放给**文件（Files）** App 访问：
1. 在 iPhone/iPad 打开**文件（Files）** App（或连接 Mac 后在 **访达（Finder）→ 设备 → 文件** 中打开）。
2. 前往 **我的 iPad / 我的 iPhone → BibleMate AI → `biblemate/`**。
3. 将文件放入对应子文件夹：
   - `biblemate/data/` *（主要圣经、注释书、原文字典、语音等）*
   - `biblemate/data_custom/` *（自定义 `.bible`、`.clause`、`.book`、`tagged_translations.sqlite` 等）*
   - `biblemate/notes/` *（Markdown 笔记）*
4. 重启 App（或在设置中点击**重新扫描**）即可加载新增文件；或于首次启动时使用内置的 **Library Setup** 下载默认数据库。

---

## 6. 故障排查

| 问题 | 原因 | 解决方法 |
|---|---|---|
| **启动后全黑／空白屏幕**（`⚡️ Error: The file "public" couldn't be opened.`） | Capacitor 默认 `Router` 对根 URL 调用 `URL(fileURLWithPath: "")`，在 iPadOS/iOS 上会解析成 `.app` 包路径并返回 `.../public` 而非 `.../public/index.html`。 | 确认 `frontend/ios/App/App/BibleMateViewController.swift` 已重写 `router()` 并使用 `BibleMateRouter`（本项目与 `ios_template/` 均已内置）。 |
| **`Your development team has reached the maximum number of registered iPad/iPhone devices`** | 免费 Apple ID（Personal Team）对注册设备数量有严格上限，且 Apple 不支持免费账号删除旧设备。 | 在 **Xcode → Settings → Accounts** 添加另一个 Apple ID、使用 Xcode **iPad / iPhone 模拟器**（无设备数量限制），或使用付费 Apple Developer 账号。 |
| **点击 App 时弹出 `Untrusted Developer`** | 设备尚未信任侧载的开发者证书。 | 前往 **设置 → 通用 → VPN 与设备管理 → 开发者 App** 信任该证书。 |
| **CocoaPods 或 `npx cap sync ios` 失败** | 尚未安装 `pod`，或误开了 `.xcodeproj` 而非 `.xcworkspace`。 | 运行 `brew install cocoapods`，再运行 `cd frontend && npm run cap:sync`，并务必打开 `frontend/ios/App/App.xcworkspace`。 |
| **从 Mac 查看 iOS 设备实时日志** | 排查启动或 WebView 错误。 | 运行 `xcrun devicectl list devices`，再运行 `xcrun devicectl device process launch --terminate-existing --console --device <DEVICE_UUID> ai.biblemate.mobile`。 |
