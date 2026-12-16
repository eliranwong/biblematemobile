package i18n

import "testing"

func TestDrawerLabels(t *testing.T) {
	cases := map[string]string{
		"Bible Translation": "聖經譯本",
		"More Bibles":       "更多聖經",
		"Cross-references":  "經文串珠",
		"BibleMate Agents":  "BibleMate 智能助手",
		"Study Tools":       "研經工具",
	}
	for key, want := range cases {
		if got := Get("tc", key); got != want {
			t.Fatalf("tc %s = %s", key, got)
		}
		if got := Get("eng", key); got != key {
			t.Fatalf("eng %s = %s", key, got)
		}
	}
	if got := Get("sc", "More Bibles"); got != "更多圣经" {
		t.Fatalf("sc More Bibles = %s", got)
	}
	if got := Get("sc", "Bible Translation"); got != "圣经译本" {
		t.Fatalf("sc Bible Translation = %s", got)
	}
	if got := Get("tc", "Cross-references"); got != "經文串珠" {
		t.Fatalf("cross-references = %s", got)
	}
	if got := Get("tc", "Quote in Agents"); got != "引用到智能助手" {
		t.Fatalf("quote = %s", got)
	}
	if got := Get("tc", "Move tab left"); got != "標籤頁左移" {
		t.Fatalf("move left = %s", got)
	}
	if got := Get("tc", "OK"); got != "確定" || Get("sc", "OK") != "确定" || Get("eng", "OK") != "OK" {
		t.Fatalf("ok tc=%s sc=%s", Get("tc", "OK"), Get("sc", "OK"))
	}
	if got := Get("sc", "Forward"); got != "前进" {
		t.Fatalf("forward = %s", got)
	}
	if got := Get("tc", "Please select a Bible from the menu."); got != "請從選單選擇一本聖經。" {
		t.Fatalf("pick bible = %s", got)
	}
	if got := Get("sc", "Please select a tool from the menu."); got != "请从菜单选择一个工具。" {
		t.Fatalf("pick tool = %s", got)
	}
	if got := Get("tc", "Tool"); got != "工具" || Get("tc", "Bible Tabs") != "聖經標籤頁" || Get("sc", "Checking Bible data…") != "正在检查圣经资料…" {
		t.Fatalf("tab labels bible=%s tool=%s check=%s", Get("tc", "Bible Tabs"), Get("tc", "Tool"), Get("sc", "Checking Bible data…"))
	}
	settings := map[string][2]string{
		"Primary Bible":                       {"主要譯本", "主要译本"},
		"Secondary Bible":                     {"對照譯本", "对照译本"},
		"Hebrew Lexicon":                      {"希伯來文詞典", "希伯来文词典"},
		"Greek Lexicon":                       {"希臘文詞典", "希腊文词典"},
		"Hover Tooltip":                       {"懸停提示", "悬停提示"},
		"ARLXX-Par Translation 1":             {"七十士平行本譯文 1", "七十士平行本译文 1"},
		"ARLXX-Par Translation 2":             {"七十士平行本譯文 2", "七十士平行本译文 2"},
		"ARLXX-Par-a Translation 1":           {"七十士平行本異文譯文 1", "七十士平行本异文译文 1"},
		"ARLXX-Par-a Translation 2":           {"七十士平行本異文譯文 2", "七十士平行本异文译文 2"},
		"Septuagint pairing":                  {"七十士譯本對應", "七十士译本对应"},
		"Mapped words":                        {"對應用詞", "对应用词"},
		"Reverse Interlinear":                 {"反向逐詞對照", "反向逐词对照"},
		"Larger Interlinear":                  {"較大逐詞對照", "较大逐词对照"},
		"AHGB Bibles":                         {"AHGB 聖經", "AHGB 圣经"},
		"ARLXX Bibles":                        {"ARLXX 聖經", "ARLXX 圣经"},
		"ARLXX-a Bibles":                      {"ARLXX-a 聖經", "ARLXX-a 圣经"},
		"Hebrew and Septuagint":               {"希伯來文與七十士譯本", "希伯来文与七十士译本"},
		"Show Tabs":                           {"顯示分頁", "显示分页"},
		"Check for library updates at launch": {"啟動時檢查資料更新", "启动时检查资料更新"},
		"Check for app updates at launch":     {"啟動時檢查程式更新", "启动时检查程序更新"},
		"Check for app updates":               {"檢查程式更新", "检查程序更新"},
		"A newer BibleMate AI is published. Restart to install it?": {"已有較新的 BibleMate AI。要重新啟動並安裝嗎？", "已有较新的 BibleMate AI。要重新启动并安装吗？"},
		"Restart and update":                 {"重新啟動並更新", "重新启动并更新"},
		"Later":                              {"稍後", "稍后"},
		"Downloading the update…":            {"正在下載更新…", "正在下载更新…"},
		"The update could not be installed.": {"無法安裝更新。", "无法安装更新。"},
		"This is the published build.":       {"這已是發佈的版本。", "这已是发布的版本。"},
		"The published build is remembered. A newer file will be offered later.": {"已記住這個發佈版本。之後的新檔案會再詢問。", "已记住这个发布版本。之后的新文件会再询问。"},
		"This copy is not the installed app, so it is left in place.":            {"這不是已安裝的程式，所以不會被取代。", "这不是已安装的程序，所以不会被替换。"},
		"GitHub could not be reached.":                                           {"無法連線到 GitHub。", "无法连线到 GitHub。"},
		"Font Size (%)":                                                          {"字體大小（%）", "字体大小（%）"},
		"Bible Version":                                                          {"聖經譯本", "圣经译本"},
		"Previous Chapter":                                                       {"上一章", "上一章"},
		"Introduction":                                                           {"導論", "导论"},
		"Saved!":                                                                 {"已儲存", "已保存"},
		"Verse":                                                                  {"節", "节"},
		"Open":                                                                   {"開啟", "打开"},
		"Bible Reading Plan":                                                     {"一年讀經計劃", "一年读经计划"},
		"Next Unread":                                                            {"下一個未讀", "下一个未读"},
		"No readings for this day.":                                              {"這一天沒有讀經。", "这一天没有读经。"},
		"Literal":                                                                {"字面", "字面"},
		"Open in Bible":                                                          {"在聖經中開啟", "在圣经中打开"},
		"No verses in this filter.":                                              {"此篩選沒有經文。", "此筛选没有经文。"},
		"Hide distribution":                                                      {"隱藏分佈", "隐藏分布"},
		"Export Cross-References":                                                {"匯出經文串珠", "导出经文串珠"},
		"Export Commentary":                                                      {"匯出聖經註釋", "导出圣经注释"},
		"No entry found.":                                                        {"找不到資料。", "找不到资料。"},
		"Diff":                                                                   {"顯示差異", "显示差异"},
		"Choose at least one translation.":                                       {"請至少選擇一個譯本。", "请至少选择一个译本。"},
		"Notepad":                                                                {"筆記本", "笔记本"},
		"No saved notes yet.":                                                    {"尚無已存筆記。", "暂无已存笔记。"},
		"Clear the notepad?":                                                     {"要清空筆記本嗎？", "要清空笔记本吗？"},
		"Chapter Indexes":                                                        {"整章索引", "整章索引"},
		"Map these":                                                              {"在地圖上顯示這些地點", "在地图上显示这些地点"},
		"Hide common words":                                                      {"隱藏常見虛詞", "隐藏常见虚词"},
		"Bookmarks & History":                                                    {"書籤與閱讀紀錄", "书签与阅读记录"},
		"Note marks":                                                             {"經文註記", "经文注记"},
		"Favorite commentaries":                                                  {"常用註釋", "常用注释"},
		"Rescan Data":                                                            {"重新掃描資料", "重新扫描资料"},
		"Source code":                                                            {"原始碼", "源代码"},
		"Clear all preferences and restore the default settings?":  {"要清除所有偏好並恢復成預設嗎？", "要清除所有偏好并恢复成默认吗？"},
		"Bookmarks, highlights, notes, and reading progress stay.": {"書籤、螢光標記、筆記和讀經進度會保留。", "书签、荧光标记、笔记和读经进度会保留。"},
		"Settings restored":                {"已恢復預設", "已恢复默认"},
		"Chapter Journey":                  {"本章旅程", "本章旅程"},
		"Book Study":                       {"書卷研讀", "书卷研读"},
		"Chapter Study":                    {"篇章研讀", "篇章研读"},
		"Verse Deep Dive":                  {"經節精研", "经节精研"},
		"Word Study":                       {"詞語研讀", "词语研读"},
		"Topic Study":                      {"主題研讀", "主题研读"},
		"Article":                          {"文章", "文章"},
		"Location not found":               {"找不到這個地點。", "找不到这个地点。"},
		"Quote highlight":                  {"引用標示文字", "引用标示文字"},
		"Persona":                          {"人格", "人格"},
		"New conversation":                 {"新對話", "新对话"},
		"Select an entry to view details.": {"選擇一個條目以查看內容。", "选择一个条目以查看内容。"},
		"Fit width":                        {"符合寬度", "符合宽度"},
		"Copy web link":                    {"複製網頁連結", "复制网页链接"},
		"Book (note saved)":                {"書卷（已有筆記）", "书卷（已有笔记）"},
		"Forms":                            {"詞形", "词形"},
		"Bible Area":                       {"聖經區域", "圣经区域"},
		"Tool Area":                        {"工具區域", "工具区域"},
		"Link copied":                      {"已複製連結", "已复制链接"},
		"Commentary copied":                {"已複製註釋", "已复制注释"},
		"Imported":                         {"已匯入", "已导入"},
		"Add to the map":                   {"加到地圖上", "加到地图上"},
		"Clear markers":                    {"清除標記", "清除标记"},
		"Fit markers":                      {"縮放至標記", "缩放至标记"},
		"Select one more":                  {"請再選一個地點", "请再选一个地点"},
		"locations found":                  {"個地點已加到地圖", "个地点已加到地图"},
		"places on this map":               {"個地點在這張地圖上", "个地点在这张地图上"},
		"Agent Thinking Monologue":         {"智能助手思考獨白", "智能助手思考独白"},
		"Displayed verses":                 {"目前顯示的經文", "当前显示的经文"},
		"All matches":                      {"所有相符結果", "所有相符结果"},
		"Export image":                     {"匯出圖片", "导出图片"},
		"Notes synced":                     {"筆記已同步", "笔记已同步"},
		"Last sync":                        {"上次同步", "上次同步"},
		"Add google_client_id and google_client_secret in ~/biblemate/biblematedesktop.json.":                                         {"請在 ~/biblemate/biblematedesktop.json 填上 google_client_id 和 google_client_secret。", "请在 ~/biblemate/biblematedesktop.json 填上 google_client_id 和 google_client_secret。"},
		"Google sign-in is not configured in ~/biblemate/biblematedesktop.json":                                                       {"~/biblemate/biblematedesktop.json 尚未設定 Google 登入", "~/biblemate/biblematedesktop.json 尚未设置 Google 登录"},
		"Google sign-in listens on http://127.0.0.1:33355/auth. Stop biblemateweb, or anything else using port 33355, and try again.": {"Google 登入使用 http://127.0.0.1:33355/auth。請先停止 biblemateweb，或任何占用連接埠 33355 的程式，然後再試。", "Google 登录使用 http://127.0.0.1:33355/auth。请先停止 biblemateweb，或任何占用端口 33355 的程序，然后再试。"},
		"Google sign-in was not finished, so port 33355 is free again.":                                                               {"Google 登入尚未完成，連接埠 33355 已空出。", "Google 登录尚未完成，端口 33355 已空出。"},
		"Google sign-in only accepts a loopback address such as http://127.0.0.1:33355/auth.":                                         {"Google 登入只接受本機位址，例如 http://127.0.0.1:33355/auth。", "Google 登录只接受本机地址，例如 http://127.0.0.1:33355/auth。"},
		"Live execution":                              {"即時執行", "实时执行"},
		"Remove":                                      {"移除", "移除"},
		"Google did not return a sign-in code.":       {"Google 沒有傳回登入代碼。", "Google 没有返回登录代码。"},
		"Google did not return an access token":       {"Google 沒有傳回存取憑證", "Google 没有返回访问凭证"},
		"Default new tool":                            {"預設新工具", "默认新工具"},
		"Saved studies":                               {"已儲存的研讀", "已保存的研读"},
		"Persona and skill":                           {"角色與技能", "角色与技能"},
		"No files yet":                                {"還沒有檔案", "还没有文件"},
		"Use Export to save this Word file.":          {"使用匯出以儲存這份 Word 檔。", "使用导出以保存这份 Word 文件。"},
		"Journey Map":                                 {"旅程地圖", "旅程地图"},
		"Draw a journey from these places":            {"用這些地點繪製旅程", "用这些地点绘制旅程"},
		"Search for a place or a passage":             {"搜尋地點或經文", "搜索地点或经文"},
		"Add to the journey":                          {"加入旅程", "加入旅程"},
		"Add this chapter":                            {"加入本章地點", "加入本章地点"},
		"No places in that passage":                   {"這段經文沒有地點。", "这段经文没有地点。"},
		"places added to the journey":                 {"個地點已加入旅程", "个地点已加入旅程"},
		"Journey title":                               {"旅程名稱", "旅程名称"},
		"Straight-line distance":                      {"直線距離", "直线距离"},
		"Reverse the journey":                         {"反轉旅程", "反转旅程"},
		"Clear journey":                               {"清除旅程", "清除旅程"},
		"Copy itinerary":                              {"複製行程", "复制行程"},
		"Itinerary copied":                            {"已複製行程", "已复制行程"},
		"Move up":                                     {"上移", "上移"},
		"Move down":                                   {"下移", "下移"},
		"Put the places in the order of the journey.": {"請按旅程次序排列這些地點。", "请按旅程次序排列这些地点。"},
		"The picture was saved without map tiles.":    {"圖片已儲存，但沒有地圖圖磚。", "图片已保存，但没有地图图砖。"},
		"Those places are already in the journey.":    {"這些地點已在旅程中。", "这些地点已在旅程中。"},
		"Rebuild Index":                               {"重建索引", "重建索引"},
		"Index rebuilt":                               {"索引已重建", "索引已重建"},
		"Verse display limit":                         {"經文顯示上限", "经文显示上限"},
		"Maximum verses shown at one time.":           {"一次最多顯示的經節數。", "一次最多显示的经节数。"},
		"Google client ID":                            {"Google 用戶端 ID", "Google 客户端 ID"},
		"Google client secret":                        {"Google 用戶端密鑰", "Google 客户端密钥"},
		"Agents instructions":                         {"智能助手說明", "智能助手说明"},
		"Cloud Notes Sync":                            {"雲端筆記同步", "云端笔记同步"},
		"Notes sync instructions":                     {"筆記同步說明", "笔记同步说明"},
		"Notes can sync through Google Drive. The client id and secret come from a Google Cloud OAuth client.": {"筆記可經 Google 雲端硬碟同步。用戶端 ID 和密鑰來自 Google Cloud 的 OAuth 用戶端。", "笔记可经 Google 云端硬盘同步。客户端 ID 和密钥来自 Google Cloud 的 OAuth 客户端。"},
		"Keep audio playing when switching tabs":                                         {"切換標籤頁時繼續播放語音", "切换标签页时继续播放语音"},
		"Keep Audio":                                                                     {"繼續播放", "继续播放"},
		"Use dark colors for the window.":                                                {"以深色顯示視窗。", "以深色显示窗口。"},
		"Show a short note when the pointer rests on a word.":                            {"滑鼠停在字詞上時顯示簡短說明。", "鼠标停在字词上时显示简短说明。"},
		"Place a mark beside a verse that has a saved note.":                             {"在已有筆記的經節旁顯示標記。", "在已有笔记的经节旁显示标记。"},
		"Show the Bible and tool tabs.":                                                  {"顯示聖經和工具的標籤頁。", "显示圣经和工具的标签页。"},
		"Fill the screen. Choose it again to leave fullscreen.":                          {"填滿螢幕。再選一次即離開全螢幕。", "填满萤幕。再选一次即退出全萤幕。"},
		"Bible Audio and the Bible Podcast keep playing until another recording starts.": {"聖經語音和聖經廣播會繼續播放，直到開始另一段錄音。", "圣经语音和圣经广播会继续播放，直到开始另一段录音。"},
		"Bible Area Only":                                                                {"只顯示聖經區", "只显示圣经区"},
		"Bible + Tool Areas":                                                             {"聖經區 + 工具區", "圣经区 + 工具区"},
		"Tool Area Only":                                                                 {"只顯示工具區", "只显示工具区"},
		"Exit fullscreen":                                                                {"離開全螢幕", "退出全萤幕"},
	}
	for key, pair := range settings {
		if got := Get("tc", key); got != pair[0] {
			t.Fatalf("tc %s = %s", key, got)
		}
		if got := Get("sc", key); got != pair[1] {
			t.Fatalf("sc %s = %s", key, got)
		}
	}
}
