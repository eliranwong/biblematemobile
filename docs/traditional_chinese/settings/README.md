# 設定參考

您可從頂部工具列的**齒輪圖示**或**左側抽屜**開啟**設定**。所有持久化偏好均儲存在本機 `~/biblemate/biblematedesktop.json`。

在設定對話框中修改外觀選項（字型大小、主題色彩、深色模式）可即時預覽；點擊**儲存**後寫入設定，若點擊**取消**或直接關閉對話框則會恢復原設定。

---

## 設定面板各項說明

### 1. 外觀（Appearance）

| 選項 | 設定鍵 | 預設值 | 說明 |
|---|---|---|---|
| **語言** | `ui_language` | `"eng"` | 介面語言：**English**（`"eng"`）、**繁體中文**（`"tc"`）或**简体中文**（`"sc"`）。切換後會同步更新選單、工具列、工具名稱、書卷名稱、對話框及本地化預設註釋書。 |
| **字型大小（%）** | `font_size` | `100` | 全域文字縮放滑桿，範圍 `50%`–`200%`（步進 `5%`）。 |
| **主色（Primary）** | `primary_color` | `"#827e67"` | 主主題色（支援十六進位色碼輸入或調色盤選取）。 |
| **輔助色（Secondary）** | `secondary_color` | `"#b8b158"` | 輔助反白與強調主題色。 |
| **強調／負色（Negative）** | `negative_color` | `"#ff384f"` | 警告與負色強調色。 |
| **深色模式** | `dark_mode` | `true` | 以深色顯示視窗，並自動調整傳統註釋書的 HTML 配色以保持清晰可讀。*（註：頂部工具列現已改為全螢幕按鈕，深淺色模式請在此切換。）* |
| **聖經網格** | `simple_bible_menu` | `false` | 使用書卷 → 篇章 → 節三步驟網格選單，適合行動裝置螢幕。 |
| **主區對比** | `compare_chapter_in_bible_area` | `false` | 在聖經區域而非工具區域開啟**整章對照**。 |
| **懸停提示** | `hover_tooltip` | `true` | 滑鼠停留在字詞上時顯示簡短的原文／Strong's 編號說明。 |
| **反向逐詞對照** | `reverse_interlinear` | `false` | 在譯本裡，於每個已標記的 `wh`、`wl` 或 `w` 詞後，以上標顯示形態學資料裡的 `FormattedWord`。在 **AHGB**、**ARLXX** 和 **ARLXX-a** 裡，以同樣方式顯示英文釋義：AHGB 用 `morphology.sqlite` 的 `Translation`，ARLXX 與 ARLXX-a 用 `morphologyLXX.sqlite` 的 `RefinedTranslation`。釋義是空白的詞保持原樣。`~/biblemate/data/original/` 裡的其他版本維持不變。若同時開啟**對應用詞**，譯本上的順序是譯文、這個詞形、然後對應詞。 |
| **較大逐詞對照** | `bigger_interlinear` | `false` | 反向逐詞對照的詞、AHGB／ARLXX／ARLXX-a 的英文釋義，以及對應詞，都與它們所跟隨的詞同樣大小，各跟在一個空格之後，不再是上標。在這三個讀本裡，釋義與希伯來文或希臘文單詞同樣大小。 |
| **AHGB 聖經** | `show_ahgb_bibles` | `true` | 在左側選單顯示 AHGB、AHGB-Int、AHGB-Par、AHGB-Dis 和 AHGB-Lin。 |
| **ARLXX 聖經** | `show_arlxx_bibles` | `false` | 在左側選單顯示 ARLXX、ARLXX-Int 和 ARLXX-Par。 |
| **ARLXX-a 聖經** | `show_arlxx_a_bibles` | `false` | 在左側選單顯示 ARLXX-a、ARLXX-Int-a 和 ARLXX-Par-a。 |
| **筆記標記** | `notes` | `true` | 在已有儲存筆記的經節旁顯示標記。 |
| **顯示分頁** | `show_tabs` | `true` | 顯示聖經區與工具區的分頁列；關閉可呈現極簡的單頁檢視。 |
| **繼續播放** | `keep_audio_playing` | `false` | 切換工具區分頁時，讓**聖經語音**與**聖經廣播**（包含**多工具工作區**內的播放）繼續播放，直到開始另一段錄音。 |
| **專注按鈕** | `show_focus_button` | `false` *（桌面）* / `true` *（行動）* | 顯示或隱藏可拖曳的浮動**專注模式（Focus Mode）**按鈕（僅控制按鈕顯示，不直接切換專注模式）。 |
| **全螢幕** | *（視窗狀態）* | `false` | 使視窗填滿螢幕，再選一次即可退出全螢幕。也可直接點擊頂部工具列的**全螢幕**按鈕切換。 |

**七十士譯本**在設定裡自成一個標題，放在上述開關之後。它使用希伯來文與七十士譯本的對照表。

| 選項 | 鍵 | 預設 | 說明 |
|---|---|---|---|
| **七十士譯本對應** | `lxx_pair_min_conf` | `50` | 一個希伯來文單詞和它的七十士譯本對應詞必須多接近，才會被視為一對。範圍是 `30`–`97`。數字愈高，只保留愈接近的配對。空白，或 `0` 與更小的數字，會存成 `50`。高亮、單詞提示、寫在單詞旁邊的詞，以及單節對照，都使用這個數字。 |
| **對應用詞** | `lxx_show_mapped_words` | `false` | 開啟後，每個希伯來文單詞旁邊會顯示它所翻譯的七十士譯本用詞，每個七十士譯本單詞旁邊會顯示希伯來文。沒有對應的詞，例如創世記 1:1 的 אֵת 和希臘文 ὁ，會以虛線底線標出。 |

---

### 2. 語義搜索（Semantic Searches）

控制依語義相似度（Ollama 向量搜索）排序時保留的最接近文章或經節數量：

| 選項 | 設定鍵 | 預設值 | 範圍 | 說明 |
|---|---|---|---|---|
| **相似文章** | `top_similar_entries` | `5` | `3`–`30` | 語義參考搜索中傳回的最接近文章數量上限。 |
| **相似經文** | `top_similar_verses` | `20` | `5`–`100` | 語義經文搜索中傳回的最接近經節數量上限。 |

---

### 3. BibleMate 智慧助手（BibleMate Agents）

- **說明**：智慧助手透過本機已登入的 **Antigravity**、**Claude Code**、**Grok Build** 或 **Codex** 命令列運行，不使用 API 金鑰。可在智慧助手面板中選擇命令列、人格與技能。
- **智慧助手說明**：點擊開啟對應語言版本的 [BibleMate 代理](../agents/README.md) 文件。

---

### 4. 雲端筆記同步（Cloud Notes Sync）

筆記可透過您自己的 Google Cloud OAuth 用戶端與 Google 雲端硬碟進行雙向同步：

| 選項 | 設定鍵 | 預設值 | 說明 |
|---|---|---|---|
| **筆記同步說明** | *（連結按鈕）* | — | 開啟對應語言的[筆記、筆記本與同步](../tools/tool_notes_notepad.md)指南，查看 Google Cloud OAuth 詳細設定步驟。 |
| **Google 用戶端 ID** | `google_client_id` | `""` | Google Cloud OAuth 用戶端 ID（預設隱藏顯示，可點擊眼睛圖示切換明文）。 |
| **Google 用戶端密鑰** | `google_client_secret` | `""` | Google Cloud OAuth 用戶端密鑰（預設隱藏顯示，可點擊眼睛圖示切換明文）。 |

---

### 5. 聖經與研經資源（Bible & Study Resources）

| 選項 | 設定鍵 | 預設值 | 說明 |
|---|---|---|---|
| **主聖經譯本** | `primary_bible` | `"NET"` | 主聖經窗格與預設查詢使用的聖經譯本。 |
| **副聖經譯本** | `secondary_bible` | `"KJV"` | 預設輔助聖經譯本。 |
| **單節對照** | `verse_comparison_mode`, `verse_comparison_bibles` | `"default"`, `[]` | 可選**預設**或**自訂**；選擇自訂時可複選用於單節對照的**對照譯本**。 |
| **整章對照** | `chapter_comparison_mode`, `chapter_comparison_bibles` | `"default"`, `[]` | 可選**預設**或**自訂**；選擇自訂時可複選用於整章對照的**對照譯本**。 |
| **常用註釋書** | `favorite_commentaries` | `[]` | 最多釘選 **3** 部註釋書到註釋收藏列；留空則預設顯示 **AI**、**Cambridge** 與 **the Biblical Illustrator**。 |
| **希伯來文詞典** | `hebrew_lexicon` | `"TBESH"` | 預設希伯來文詞典模組。 |
| **希臘文詞典** | `greek_lexicon` | `"TBESG"` | 預設希臘文詞典模組。 |
| **AHGB-Par 舊約譯本 1** | `opb_ot_trans1` | `"KJV"` | **AHGB-Par**（原文平行聖經）第一套舊約分句譯本。 |
| **AHGB-Par 舊約譯本 2** | `opb_ot_trans2` | `"NET"` | **AHGB-Par** 第二套舊約分句譯本。 |
| **AHGB-Par 新約譯本 1** | `opb_nt_trans1` | `"KJV"` | **AHGB-Par** 第一套新約分句譯本。 |
| **AHGB-Par 新約譯本 2** | `opb_nt_trans2` | `"NET"` | **AHGB-Par** 第二套新約分句譯本。 |
| **AHGB-Dis 舊約譯本** | `odb_ot_trans` | `"NET"` | **AHGB-Dis**（原文話語分析聖經）使用的舊約譯本。 |
| **AHGB-Dis 新約譯本** | `odb_nt_trans` | `"NET"` | **AHGB-Dis** 使用的新約譯本。 |
| **ARLXX-Par 譯文 1** | `arlxx_par_trans1` | `"ABT-LXX-L"` | **ARLXX-Par** 的第一套分句譯文，選自 `~/biblemate/data/clauses_lxx`。 |
| **ARLXX-Par 譯文 2** | `arlxx_par_trans2` | `"ABT-LXX"` | **ARLXX-Par** 的第二套分句譯文。 |
| **ARLXX-Par-a 譯文 1** | `arlxx_par_a_trans1` | `"ABT-LXX-L-a"` | **ARLXX-Par-a** 的第一套分句譯文。 |
| **ARLXX-Par-a 譯文 2** | `arlxx_par_a_trans2` | `"ABT-LXX-a"` | **ARLXX-Par-a** 的第二套分句譯文。 |

---

### 6. 資料與本地 HTTP API（Data & Local HTTP API）

| 選項 | 設定鍵 | 預設值 | 說明 |
|---|---|---|---|
| **經文顯示上限** | `verses_limit` | `2000` | 單次最多顯示的經節數（`1`–`50000`，附帶微調上下箭頭按鈕）。 |
| **啟動時檢查資料更新** | `check_library_on_launch` | `true` | 啟動應用程式時自動檢查 GitHub 上的聖經與參考資料更新。 |
| **啟動時檢查程式更新** | `check_app_on_launch` | `true` | 啟動應用程式時自動檢查 GitHub 上的桌面端新版本。 |
| **檢查資料更新** | *（操作按鈕）* | — | 立即檢查並下載可用的資料庫更新（若已設定有效的**開發者資料權杖**，會同時檢查 `data` 與 `data_custom`）。 |
| **檢查程式更新** | *（操作按鈕）* | — | 立即檢查是否有較新的已發布桌面版本。 |
| **更多聖經語音** | *（操作按鈕）* | — | 開啟**更多語音**對話框下載其他譯本語音（`NET`、`AHGB`、`BHS5` 與 `OGNT` 會自動安裝）。預設僅下載缺少或已更新的檔案；開啟**覆蓋**可覆蓋現有檔案。若已設定有效的**開發者資料權杖**，還會列出私有語音集。 |
| **覆蓋** | `replace_audio` | `false` | 位於**更多語音**旁的開關。開啟時，下載語音會就地覆蓋現有語音檔案；關閉（預設）時，僅下載缺少或已更新的檔案。**刪除**開啟時會隱藏此開關。 |
| **刪除** | *（暫時開關）* | 關閉 | 位於**覆蓋**旁的開關。開啟後，**更多語音**會變為**已安裝語音**，僅列出已安裝的語音集（含大小）；選擇後會顯示將釋放的空間並請求確認，確認後刪除。若沒有已安裝語音，會提示並自動關閉開關；刪除最後一個語音集後也會自動關閉。可離線使用，並涵蓋私有語音集。 |
| **開發者資料權杖** | `developer_data_token` | `""` | 供開發者使用的選用唯讀 GitHub Fine-grained PAT（`Contents: Read-only`），用於下載實驗性資料集（`data_custom`）與私有語音倉庫。失焦時自動驗證權限；驗證通過後，**啟動時檢查資料更新**、**檢查資料更新**與**更多語音**會自動包含自訂資源。 |
| **啟用本地 HTTP API（需重新啟動）** | `enable_local_http_api` | `false` | 啟動時開啟 `127.0.0.1` 本地 REST API 服務（修改後需重新啟動應用程式生效）。 |
| **埠號** | `http_port` | `33355` | 本地 HTTP API 監聽埠號。 |

---

### 7. 對話框底部操作列

- **重新掃描資料**：重新掃描 `~/biblemate/data` 與 `~/biblemate/data_custom`，辨識新增的聖經、註釋、參考書、語音或廣播。
- **恢復所有預設設定**：確認後將所有偏好恢復為出廠預設值。**書籤、閱讀歷史、經文螢光標記、已儲存的筆記、讀經進度、Google Drive OAuth 憑證與自訂多工具預設均會保留。**
- **原始碼**：在瀏覽器開啟 GitHub 儲存庫（`eliranwong/biblematedesktop`）。
- **文件**：開啟線上文件目錄。
- **取消／儲存**：放棄未儲存修改，或將設定儲存至 `~/biblemate/biblematedesktop.json`。

---

## 其他 `biblematedesktop.json` 設定鍵

以下工作區、工具與狀態偏好由各自面板直接管理或自動儲存於 `~/biblemate/biblematedesktop.json`：

| 設定鍵 | 預設值 | 說明 |
|---|---|---|
| `favorite_commentary` | `"AIC"` | 主註釋書模組 |
| `favorite_encyclopedia` | `"ISB"` | 預設百科全書 |
| `favorite_lexicon` | `"Morphology"` | 預設詞典分頁 |
| `default_tool` | `"Agents"` | 全新啟動時預設開啟的工具 |
| `compare_chapter_verse_by_verse` | `false` | 整章對照中採用逐節對比或並排檢視 |
| `compare_chapter_diff` | `false` | 啟用整章對照用詞差異反白 |
| `search_mode` | `1` | `1`=字面、`2`=正則表達式、`3`=語義 |
| `search_case_sensitivity` | `false` | 字面搜索是否區分大小寫 |
| `layout` | `2` | `1`=只顯示聖經區、`2`=聖經區 + 工具區、`3`=只顯示工具區 |
| `layout_swap_button` | `true` | 顯示浮動佈局切換按鈕 |
| `bible_select_button` | `true` | 顯示浮動跳轉／聖經選擇按鈕 |
| `multitool_cols` | `2` | 多工具工作區欄數（1–5） |
| `multitool_height_scale` | `1.0` | 多工具窗格高度縮放比例（`0.5`–`2.5`） |
| `multitool_custom_presets` | `{}` | 已儲存的自訂多工具佈局 |
| `auto_scroll` | `true` | 同步捲動 |
| `loop_audio` / `loop_podcast` | `true` / `true` | 循環播放語音或廣播 |
| `media_rate` | `1` | 播放速度：`0.5×`、`0.75×`、`1×`、`1.25×`、`1.5×`、`1.75×`、`2×` |
| `workspace_backend` | `"agy"` | BibleMate 代理預設命令列（`agy`、`claude`、`grok`、`codex`） |
| `google_redirect_uri` | `""` | 可選的 Google Drive OAuth 重新導向 URI |
