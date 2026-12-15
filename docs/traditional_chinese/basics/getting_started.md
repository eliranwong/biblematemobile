# Android 與 iOS 快速入門

**BibleMate AI Mobile** 將完整的 BibleMate AI 桌面版研經引擎帶到手機與平板，**功能零縮水**：支援 100+ 聖經譯本、6 種閱讀模式（`AHGB`、`AHGB-Int`、`AHGB-Par`、`AHGB-Dis`、`AHGB-Lin` 與標準版）、原文詞形分析、Strong's 提示、30+ 部註釋書、TSKe、串珠、地圖、人物關係圖、有聲聖經與本地 Markdown 筆記，全部可離線使用。

---

## 1. BibleMate 資料儲存位置

### Android（`filesDir/biblemate` 或 `Documents/biblemate`）
- **全新安裝（預設）：** 若裝置上尚不存在 `Documents/biblemate`，Android 版會將資料庫下載並儲存於應用程式私有目錄（`/data/user/0/ai.biblemate.mobile/files/biblemate`，即 `filesDir/biblemate`）。此目錄無須額外儲存權限，首次啟動須連網自動下載基礎資料庫。
- **已有 `Documents/biblemate`：** 若 `/storage/emulated/0/Documents/biblemate` 已存在且可讀取，Android 版會直接讀取其中的 `data/`、`data_custom/` 與 `notes/`。在 Android 11+ 上，若該目錄存在但尚未授予 **「所有檔案存取權」**（`MANAGE_EXTERNAL_STORAGE`），應用程式會開啟系統授權設定頁面（本次啟動會先退回使用 `filesDir/biblemate`）。

### iOS（「檔案」App 容器）
- iOS 版會將資料庫存放在 App 專屬的 **Documents** 資料夾中，您可直接在 Apple 內建的 **「檔案」** App（**我的 iPhone / iPad → BibleMate AI**）中管理。
- 您可以在首次啟動時透過 **Library Setup** 自動下載，或將 `data/`、`data_custom/`、`notes/` 直接複製到 **我的 iPhone → BibleMate AI**。

---

## 2. 手機介面與操作方式

- **手機（`< 768px`）**：
  - 預設以 **聖經（Bible）** 全螢幕開啟，確保閱讀空間最大化。
  - 使用底部導覽列切換 **Bible（聖經）**、**Tools（工具）**、**Split（雙欄）**、**AI** 與 **More（更多功能選單）**。
  - **輕觸（Tap）** 原文字詞或 Strong's 編號，即可彈出**底部提示卡（Tooltip）**並同步高亮相關子句與詞彙。
  - **長按**經文可開啟**經文快捷選單**（書籤、螢光標記、筆記、註釋、詞形、引用到 AI）。
- **平板與摺疊機（`>= 768px`）**：
  - 自動切換為桌面風格的**可調式雙欄分割視窗**與**多工具並排工作區**。

---

## 3. 選用：啟用語義搜索（Ollama）

語義搜索使用儲存在 `data/vectors/*.db` 的向量嵌入，依*語義*而非僅靠關鍵字排序經文與研經條目。在手機版啟用步驟：

1. 在區域網路的電腦上（或於 Android 的 Termux 本機）安裝 [Ollama](https://ollama.com/download)，並下載多語言嵌入模型：
   ```bash
   ollama pull paraphrase-multilingual
   ```
2. 若 Ollama 運行於區網內的其他電腦，請讓 Ollama 監聽區網（例如 `OLLAMA_HOST=0.0.0.0:11434 ollama serve`）。
3. 在 BibleMate AI Mobile 開啟 **設定 → 語義搜索 → Ollama 伺服器**，填入 Ollama 伺服器網址（例如 `http://192.168.1.10:11434`）；留空則預設使用 `http://127.0.0.1:11434`。
