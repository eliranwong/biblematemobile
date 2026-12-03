# 将 Android 应用发布到 Google Play 商店

本文档分步说明如何为 **BibleMate AI**（`ai.biblemate.mobile`）完成打包签名、配置并发布到 **Google Play 商店**。

> **前置条件：** 请先完成[编译、依赖环境与测试](building_and_testing.md)中的 Android 环境配置，确保可以正常编译 `biblemate.aar`、Vue/Quasar 前端以及 Android Gradle 项目。

---

## 1. 注册 Google Play 开发者账号

1. 前往 [Google Play Console](https://play.google.com/console)，使用将持有该应用的 Google 账号登录。
2. 完成开发者注册并支付一次性 **25 美元** 注册费。
3. 完成身份验证（若以组织/企业身份发布，需完成组织及 D-U-N-S 编码验证）。

---

## 2. 生成上传密钥库（仅需一次）

Google Play 使用 **Play 应用签名（Play App Signing）**，由 Google 托管最终分发密钥，您只需使用**上传密钥（Upload Key）**对 `.aab` 进行签名上传。

生成发布版上传密钥库（请将该文件保存在 git 仓库**之外**，或确保 `frontend/android/.gitignore` 已忽略 `*.jks` / `*.keystore`）：

```bash
mkdir -p ~/.android-keystores
keytool -genkeypair -v \
  -keystore ~/.android-keystores/biblemate-upload.jks \
  -alias biblemate-upload \
  -keyalg RSA \
  -keysize 2048 \
  -validity 10000
```

请妥善备份 `~/.android-keystores/biblemate-upload.jks` 及密码至安全的密码管理器。若遗失，将需要联系 Google Play Console 支持申请重置上传密钥。

---

## 3. 在 Gradle 中配置发布签名

创建 `frontend/android/keystore.properties`（切勿提交到 git）：

```properties
storeFile=/Users/<your-user>/.android-keystores/biblemate-upload.jks
storePassword=YOUR_KEYSTORE_PASSWORD
keyAlias=biblemate-upload
keyPassword=YOUR_KEY_PASSWORD
```

将 `keystore.properties` 以及 `*.jks` / `*.keystore` 添加到 `frontend/android/.gitignore`：

```gitignore
keystore.properties
*.jks
*.keystore
```

在 `frontend/android/app/build.gradle` 中加载 `keystore.properties` 并为 `buildTypes.release` 配置 `signingConfigs.release`：

```groovy
def keystorePropertiesFile = rootProject.file("keystore.properties")
def keystoreProperties = new Properties()
if (keystorePropertiesFile.exists()) {
    keystoreProperties.load(new FileInputStream(keystorePropertiesFile))
}

android {
    ...
    signingConfigs {
        release {
            if (keystorePropertiesFile.exists()) {
                storeFile file(keystoreProperties['storeFile'])
                storePassword keystoreProperties['storePassword']
                keyAlias keystoreProperties['keyAlias']
                keyPassword keystoreProperties['keyPassword']
            }
        }
    }
    buildTypes {
        release {
            signingConfig signingConfigs.release
            minifyEnabled false
            proguardFiles getDefaultProguardFile('proguard-android.txt'), 'proguard-rules.pro'
        }
    }
}
```

---

## 4. 更新版本号并检查清单/配置

每次上传新版本前：

1. **在 `frontend/android/app/build.gradle` 中递增 `versionCode` 并更新 `versionName`**：
   ```groovy
   defaultConfig {
       applicationId "ai.biblemate.mobile"
       minSdkVersion rootProject.ext.minSdkVersion
       targetSdkVersion rootProject.ext.targetSdkVersion
       versionCode 1        // 必须严格大于 Play 商店中已上传的版本号
       versionName "1.0"    // 展示给用户的版本名称
   }
   ```
2. **确认 SDK 版本**：检查 `frontend/android/variables.gradle`（`minSdkVersion = 26`、`compileSdkVersion = 36`、`targetSdkVersion = 36`）是否符合 Google Play 当前的目标 API 级别要求。
3. **检查受限权限**：查看 `frontend/android/app/src/main/AndroidManifest.xml`：
   - 当前声明了 `MANAGE_EXTERNAL_STORAGE`。Google Play 对该权限审查严格，除非您在 Play Console 提交有效的**所有文件访问权限**声明，否则审核将被拒绝（若仅使用 `@capacitor/filesystem` 访问应用专属目录，建议移除该权限）。
   - `frontend/capacitor.config.ts` 中设置了 `androidScheme: 'http'` 与 `cleartext: true`。若 Play Console 或安全扫描提示明文流量警告，请确认发布版是否可改为 `https` 或说明其仅用于本地通信。

---

## 5. 编译签名的 Android App Bundle（`.aab`）

Google Play 要求新应用使用 **Android App Bundle（`.aab`）** 格式而非 APK。

### 5.1 编译 16 KB 页大小对齐的 Go 核心 AAR
Google Play 要求在 Android 15+ 设备上运行的原生库满足 16 KB ELF 页大小对齐。编译脚本已内置 `-Wl,-z,max-page-size=16384`：

```bash
./scripts/build_go_mobile.sh android
```

该命令会生成 `frontend/android/app/libs/biblemate.aar`。

### 5.2 编译前端并同步 Capacitor
```bash
cd frontend
npm install
npm run build
npx cap sync android
```

### 5.3 生成发布版 `.aab`
```bash
cd frontend/android
./gradlew bundleRelease
```

签名后的 `.aab` 文件位于：
```text
frontend/android/app/build/outputs/bundle/release/app-release.aab
```

### 5.4（可选）本地验证 `.aab`
可使用 `bundletool`（`brew install bundletool`）在真机上测试安装 `.aab`：

```bash
bundletool build-apks \
  --bundle=frontend/android/app/build/outputs/bundle/release/app-release.aab \
  --output=app-release.apks \
  --ks="$HOME/.android-keystores/biblemate-upload.jks" \
  --ks-key-alias=biblemate-upload

bundletool install-apks --apks=app-release.apks
```

---

## 6. 在 Google Play Console 创建并设置应用

1. 打开 [Google Play Console](https://play.google.com/console) → **所有应用** → **创建应用**。
2. 填写基本信息：
   - **应用名称：** `BibleMate AI`
   - **默认语言**
   - **应用或游戏：** 应用
   - **免费或付费：** 免费（或付费）
   - 同意《开发者计划政策》及美国出口法律。
3. 在**设置应用**（信息中心 / 政策清单）中完成所有必填项：
   - **隐私权政策：** 填写已托管的隐私政策网址。
   - **应用访问权限：** 说明是否需要登录或 API 密钥（如需要，请提供测试账号或说明）。
   - **广告：** 声明应用是否包含广告。
   - **内容分级：** 完成 IARC 问卷。
   - **目标受众群体：** 选择适用年龄段。
   - **新闻应用 / COVID-19 / 金融功能 / 健康：** 按实际情况声明（通常选“否”）。
   - **数据安全：** 声明收集/共享的用户数据类型（例如本地圣经笔记与可选的 AI API 请求）及传输加密情况。
   - **政府应用：** 选择“否”。

---

## 7. 准备商店商品详情

前往**吸引用户** → **商店展示** → **主要商品详情**，准备以下内容：

- **应用名称：** `BibleMate AI`（最多 30 个字符）
- **简短说明**（最多 80 个字符）
- **完整说明**（最多 4,000 个字符）
- **应用图标：** `512 × 512` 像素 PNG（32 位，无透明通道）
- **置顶大图：** `1024 × 500` 像素 PNG 或 JPEG
- **手机屏幕截图：** 至少 2 张（16:9 或 9:16，最小边 320 px，最大边 3840 px）
- **平板电脑屏幕截图**（7 英寸与 10 英寸，建议提供）
- **应用类别**（如 *图书与工具书*）及**联系信息**（支持邮箱、可选网站）

---

## 8. 通过内部测试 / 封闭测试轨道进行测试（推荐）

在正式发布到生产环境之前（注：新注册的个人开发者账号**必须**先通过封闭式测试并满足测试人数与天数要求，才能解锁正式版发布权限）：

1. 在 Play Console 中前往**测试** → **内部测试**（或**封闭式测试**）。
2. 点击**创建新版本**。
3. 若提示启用 **Play 应用签名**，接受默认设置即可（由 Google 托管应用签名密钥）。
4. 上传 `frontend/android/app/build/outputs/bundle/release/app-release.aab`。
5. 填写**版本名称**（如 `1.0 (1)`）和**版本说明**。
6. 通过邮箱列表添加测试人员并分享加入链接。
7. 点击**下一步** → **保存** → **开始向内部/封闭测试用户发布**。

---

## 9. 发布到正式版（生产环境）

1. 测试通过且所有政策/商店详情项目均显示绿色对勾后，前往**发布** → **正式版**。
2. 点击**创建新版本**（或从测试轨道**升级版本**，以确保直接发布已验证的 `.aab`）。
3. 在**正式版** → **国家/地区**中选择要分发的国家或地区。
4. 检查并处理所有警告或错误提示（例如缺失的声明或受限权限）。
5. 点击**下一步** → **开始向正式版用户发布**（建议首次采用分阶段发布，例如先发布 `10%` 或 `20%`，稳定后再提高至 `100%`）。
6. 等待 Google Play 审核（首次发布通常需要数小时至数天）。

---

## 10. 后续版本更新清单

每次发布更新时：
1. 在 `frontend/android/app/build.gradle` 中递增 `versionCode`（至少 `+1`）并更新 `versionName`。
2. 重新编译 Go 核心（`./scripts/build_go_mobile.sh android`）、前端（`npm run build && npx cap sync android`）以及 `.aab`（`./gradlew bundleRelease`）。
3. 将新的 `app-release.aab` 上传至 Google Play Console 的**测试**或**正式版**轨道并发布。
