# 设置参考

您可从顶部工具栏的**齿轮图标**或**左侧抽屉**打开**设置**。所有持久化偏好均保存在本机 `~/biblemate/biblematedesktop.json`。

在设置对话框中修改外观选项（字体大小、主题配色、深色模式）可实时预览；点击**保存**后写入配置，若点击**取消**或直接关闭对话框则会恢复原设置。

---

## 设置面板各项说明

### 1. 外观（Appearance）

| 选项 | 配置键 | 默认值 | 说明 |
|---|---|---|---|
| **语言** | `ui_language` | `"eng"` | 界面语言：**English**（`"eng"`）、**繁體中文**（`"tc"`）或**简体中文**（`"sc"`）。切换后会同步更新菜单、工具栏、工具名称、书卷名称、对话框及本地化默认注释书。 |
| **字体大小（%）** | `font_size` | `100` | 全局文字缩放滑块，范围 `50%`–`200%`（步进 `5%`）。 |
| **主色（Primary）** | `primary_color` | `"#827e67"` | 主主题色（支持十六进制色码输入或调色盘选取）。 |
| **辅助色（Secondary）** | `secondary_color` | `"#b8b158"` | 辅助高亮与强调主题色。 |
| **强调／负色（Negative）** | `negative_color` | `"#ff384f"` | 警告与负色强调色。 |
| **深色模式** | `dark_mode` | `true` | 以深色显示窗口，并自动调整传统注释书的 HTML 配色以保持清晰可读。*（注：顶部工具栏现已改为全屏按钮，深浅色模式请在此切换。）* |
| **圣经网格** | `simple_bible_menu` | `false` | 使用书卷 → 篇章 → 节三步骤网格菜单，适合移动设备屏幕。 |
| **主区对比** | `compare_chapter_in_bible_area` | `false` | 在圣经区域而非工具区域开启**整章对照**。 |
| **悬停提示** | `hover_tooltip` | `true` | 鼠标停留在字词上时显示简短的原文／Strong's 编号说明。 |
| **反向逐词对照** | `reverse_interlinear` | `false` | 在译本里，于每个已标记的 `wh`、`wl` 或 `w` 词后，以上标显示形态学资料里的 `FormattedWord`。在 **AHGB**、**ARLXX** 和 **ARLXX-a** 里，以同样方式显示英文释义：AHGB 用 `morphology.sqlite` 的 `Translation`，ARLXX 与 ARLXX-a 用 `morphologyLXX.sqlite` 的 `RefinedTranslation`。释义是空白的词保持原样。`~/biblemate/data/original/` 里的其他版本维持不变。若同时打开**对应用词**，译本上的顺序是译文、这个词形、然后对应词。 |
| **较大逐词对照** | `bigger_interlinear` | `false` | 反向逐词对照的词、AHGB／ARLXX／ARLXX-a 的英文释义，以及对应用词，都与它们所跟随的词同样大小，各跟在一个空格之后，不再是上标。在这三个读本里，释义与希伯来文或希腊文单词同样大小。 |
| **AHGB 圣经** | `show_ahgb_bibles` | `true` | 在左侧菜单显示 AHGB、AHGB-Int、AHGB-Par、AHGB-Dis 和 AHGB-Lin。 |
| **ARLXX 圣经** | `show_arlxx_bibles` | `false` | 在左侧菜单显示 ARLXX、ARLXX-Int 和 ARLXX-Par。 |
| **ARLXX-a 圣经** | `show_arlxx_a_bibles` | `false` | 在左侧菜单显示 ARLXX-a、ARLXX-Int-a 和 ARLXX-Par-a。 |
| **笔记标记** | `notes` | `true` | 在已有保存笔记的经节旁显示标记。 |
| **显示标签页** | `show_tabs` | `true` | 显示圣经区与工具区的标签页栏；关闭可呈现极简的单页视图。 |
| **继续播放** | `keep_audio_playing` | `false` | 切换工具区标签页时，让**圣经语音**与**圣经广播**（包含**多工具工作区**内的播放）继续播放，直到开始另一段录音。 |
| **专注按钮** | `show_focus_button` | `false` *（桌面）* / `true` *（移动）* | 显示或隐藏可拖拽的浮动**专注模式（Focus Mode）**按钮（仅控制按钮显示，不直接切换专注模式）。 |
| **全屏** | *（窗口状态）* | `false` | 使窗口填满屏幕，再选一次即可退出全屏。也可直接点击顶部工具栏的**全屏**按钮切换。 |

**七十士译本**在设置里自成一个标题，放在上述开关之后。它使用希伯来文与七十士译本的对照表。

| 选项 | 键 | 默认 | 说明 |
|---|---|---|---|
| **七十士译本对应** | `lxx_pair_min_conf` | `50` | 一个希伯来文单词和它的七十士译本对应词必须多接近，才会被视为一对。范围是 `30`–`97`。数字越高，只保留越接近的配对。空白，或 `0` 与更小的数字，会存成 `50`。高亮、单词提示、写在单词旁边的词，以及单节对照，都使用这个数字。 |
| **对应用词** | `lxx_show_mapped_words` | `false` | 打开后，每个希伯来文单词旁边会显示它所翻译的七十士译本用词，每个七十士译本单词旁边会显示希伯来文。没有对应的词，例如创世记 1:1 的 אֵת 和希腊文 ὁ，会以虚线底线标出。 |

---

### 2. 语义搜索（Semantic Searches）

控制按语义相似度（Ollama 向量搜索）排序时保留的最接近文章或经节数量：

| 选项 | 配置键 | 默认值 | 范围 | 说明 |
|---|---|---|---|---|
| **相似文章** | `top_similar_entries` | `5` | `3`–`30` | 语义参考搜索中返回的最接近文章数量上限。 |
| **相似经文** | `top_similar_verses` | `20` | `5`–`100` | 语义经文搜索中返回的最接近经节数量上限。 |

---

### 3. BibleMate 智能助手（BibleMate Agents）

- **说明**：智能助手通过本机已登录的 **Antigravity**、**Claude Code**、**Grok Build** 或 **Codex** 命令行运行，不使用 API 密钥。可在智能助手面板中选择命令行、人格与技能。
- **智能助手说明**：点击打开对应语言版本的 [BibleMate 代理](../agents/README.md) 文档。

---

### 4. 云端笔记同步（Cloud Notes Sync）

笔记可通过您自己的 Google Cloud OAuth 客户端与 Google 云端硬盘进行双向同步：

| 选项 | 配置键 | 默认值 | 说明 |
|---|---|---|---|
| **笔记同步说明** | *（链接按钮）* | — | 打开对应语言的[笔记、笔记本与同步](../tools/tool_notes_notepad.md)指南，查看 Google Cloud OAuth 详细设置步骤。 |
| **Google 客户端 ID** | `google_client_id` | `""` | Google Cloud OAuth 客户端 ID（默认隐藏显示，可点击眼睛图标切换明文）。 |
| **Google 客户端密钥** | `google_client_secret` | `""` | Google Cloud OAuth 客户端密钥（默认隐藏显示，可点击眼睛图标切换明文）。 |

---

### 5. 圣经与研经资源（Bible & Study Resources）

| 选项 | 配置键 | 默认值 | 说明 |
|---|---|---|---|
| **主圣经译本** | `primary_bible` | `"NET"` | 主圣经窗格与默认查询使用的圣经译本。 |
| **副圣经译本** | `secondary_bible` | `"KJV"` | 默认辅助圣经译本。 |
| **单节对照** | `verse_comparison_mode`, `verse_comparison_bibles` | `"default"`, `[]` | 可选**默认**或**自定义**；选择自定义时可多选用于单节对照的**对照译本**。 |
| **整章对照** | `chapter_comparison_mode`, `chapter_comparison_bibles` | `"default"`, `[]` | 可选**默认**或**自定义**；选择自定义时可多选用于整章对照的**对照译本**。 |
| **常用注释书** | `favorite_commentaries` | `[]` | 最多固定 **3** 部注释书到注释收藏栏；留空则默认显示 **AI**、**Cambridge** 与 **the Biblical Illustrator**。 |
| **希伯来文词典** | `hebrew_lexicon` | `"TBESH"` | 默认希伯来文词典模块。 |
| **希腊文词典** | `greek_lexicon` | `"TBESG"` | 默认希腊文词典模块。 |
| **AHGB-Par 旧约译本 1** | `opb_ot_trans1` | `"KJV"` | **AHGB-Par**（原文平行圣经）第一套旧约分句译本。 |
| **AHGB-Par 旧约译本 2** | `opb_ot_trans2` | `"NET"` | **AHGB-Par** 第二套旧约分句译本。 |
| **AHGB-Par 新约译本 1** | `opb_nt_trans1` | `"KJV"` | **AHGB-Par** 第一套新约分句译本。 |
| **AHGB-Par 新约译本 2** | `opb_nt_trans2` | `"NET"` | **AHGB-Par** 第二套新约分句译本。 |
| **AHGB-Dis 旧约译本** | `odb_ot_trans` | `"NET"` | **AHGB-Dis**（原文话语分析圣经）使用的旧约译本。 |
| **AHGB-Dis 新约译本** | `odb_nt_trans` | `"NET"` | **AHGB-Dis** 使用的新约译本。 |
| **ARLXX-Par 译文 1** | `arlxx_par_trans1` | `"ABT-LXX-L"` | **ARLXX-Par** 的第一套分句译文，选自 `~/biblemate/data/clauses_lxx`。 |
| **ARLXX-Par 译文 2** | `arlxx_par_trans2` | `"ABT-LXX"` | **ARLXX-Par** 的第二套分句译文。 |
| **ARLXX-Par-a 译文 1** | `arlxx_par_a_trans1` | `"ABT-LXX-L-a"` | **ARLXX-Par-a** 的第一套分句译文。 |
| **ARLXX-Par-a 译文 2** | `arlxx_par_a_trans2` | `"ABT-LXX-a"` | **ARLXX-Par-a** 的第二套分句译文。 |

---

### 6. 数据与本地 HTTP API（Data & Local HTTP API）

| 选项 | 配置键 | 默认值 | 说明 |
|---|---|---|---|
| **经文显示上限** | `verses_limit` | `2000` | 单次最多显示的经节数（`1`–`50000`，附带微调上下箭头按钮）。 |
| **启动时检查资料更新** | `check_library_on_launch` | `true` | 启动应用时自动检查 GitHub 上的圣经与参考资料更新。 |
| **启动时检查程序更新** | `check_app_on_launch` | `true` | 启动应用时自动检查 GitHub 上的桌面端新版本。 |
| **检查资料更新** | *（操作按钮）* | — | 立即检查并下载可用的资料库更新（若已设置有效的**开发者数据令牌**，会同时检查 `data` 与 `data_custom`）。 |
| **检查程序更新** | *（操作按钮）* | — | 立即检查是否有较新的已发布桌面版本。 |
| **更多圣经语音** | *（操作按钮）* | — | 打开**更多语音**对话框下载其他译本语音（`NET`、`AHGB`、`BHS5` 与 `OGNT` 会自动安装）。默认仅下载缺少或已更新的文件；开启**覆盖**可覆盖现有文件。若已配置有效的**开发者数据令牌**，还会列出私有语音集。 |
| **覆盖** | `replace_audio` | `false` | 位于**更多语音**旁的开关。开启时，下载语音会就地覆盖现有语音文件；关闭（默认）时，仅下载缺少或已更新的文件。**删除**开启时会隐藏此开关。 |
| **删除** | *（临时开关）* | 关闭 | 位于**覆盖**旁的开关。开启后，**更多语音**会变为**已安装语音**，仅列出已安装的语音集（含大小）；选择后会显示将释放的空间并请求确认，确认后删除。若没有已安装语音，会提示并自动关闭开关；删除最后一个语音集后也会自动关闭。可离线使用，并涵盖私有语音集。 |
| **开发者数据令牌** | `developer_data_token` | `""` | 供开发者使用的可选只读 GitHub Fine-grained PAT（`Contents: Read-only`），用于下载实验性数据集（`data_custom`）与私有语音仓库。失焦时自动验证权限；验证通过后，**启动时检查数据更新**、**检查数据更新**与**更多语音**会自动包含自定义资源。 |
| **启用本地 HTTP API（需重启）** | `enable_local_http_api` | `false` | 启动时开启 `127.0.0.1` 本地 REST API 服务（修改后需重启应用生效）。 |
| **端口** | `http_port` | `33355` | 本地 HTTP API 监听端口。 |

---

### 7. 对话框底部操作栏

- **重新扫描数据**：重新扫描 `~/biblemate/data` 与 `~/biblemate/data_custom`，识别新增的圣经、注释、参考书、语音或广播。
- **恢复所有默认设置**：确认后将所有偏好恢复为出厂默认值。**书签、阅读历史、经文荧光标记、已保存的笔记、读经进度、Google Drive OAuth 凭据与自定义多工具预设均会保留。**
- **源代码**：在浏览器打开 GitHub 仓库（`eliranwong/biblematedesktop`）。
- **文档**：打开在线文档目录。
- **取消／保存**：放弃未保存修改，或将设置保存至 `~/biblemate/biblematedesktop.json`。

---

## 其他 `biblematedesktop.json` 配置键

以下工作区、工具与状态偏好由各自面板直接管理或自动保存于 `~/biblemate/biblematedesktop.json`：

| 配置键 | 默认值 | 说明 |
|---|---|---|
| `favorite_commentary` | `"AIC"` | 主注释书模块 |
| `favorite_encyclopedia` | `"ISB"` | 默认百科全书 |
| `favorite_lexicon` | `"Morphology"` | 默认词典标签页 |
| `default_tool` | `"Agents"` | 全新启动时默认打开的工具 |
| `compare_chapter_verse_by_verse` | `false` | 整章对照中采用逐节对比或并排视图 |
| `compare_chapter_diff` | `false` | 启用整章对照用词差异高亮 |
| `search_mode` | `1` | `1`=字面、`2`=正则表达式、`3`=语义 |
| `search_case_sensitivity` | `false` | 字面搜索是否区分大小写 |
| `layout` | `2` | `1`=只显示圣经区、`2`=圣经区 + 工具区、`3`=只显示工具区 |
| `layout_swap_button` | `true` | 显示浮动布局切换按钮 |
| `bible_select_button` | `true` | 显示浮动跳转／圣经选择按钮 |
| `multitool_cols` | `2` | 多工具工作区栏数（1–5） |
| `multitool_height_scale` | `1.0` | 多工具窗格高度缩放比例（`0.5`–`2.5`） |
| `multitool_custom_presets` | `{}` | 已保存的自定义多工具布局 |
| `auto_scroll` | `true` | 同步滚动 |
| `loop_audio` / `loop_podcast` | `true` / `true` | 循环播放语音或广播 |
| `media_rate` | `1` | 播放速度：`0.5×`、`0.75×`、`1×`、`1.25×`、`1.5×`、`1.75×`、`2×` |
| `workspace_backend` | `"agy"` | BibleMate 代理默认命令行（`agy`、`claude`、`grok`、`codex`） |
| `google_redirect_uri` | `""` | 可选的 Google Drive OAuth 重定向 URI |
