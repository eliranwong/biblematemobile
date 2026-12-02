package db

import (
	"os"
	"strings"
	"testing"
)

func TestSummaryVerseList(t *testing.T) {
	got := linkSummaryVerseRefs("見 1:20, 24 和 6:9、25:19", 1)
	if !strings.Contains(got, `bcv(1,1,20)`) || !strings.Contains(got, `bcv(1,1,24)`) || !strings.Contains(got, ">24</ref>") || !strings.Contains(got, `bcv(1,6,9)`) || !strings.Contains(got, `bcv(1,25,19)`) || strings.Contains(got, `>2</ref>`) {
		t.Fatalf("verse list = %s", got)
	}
}

func TestAnalysisCodeOutline(t *testing.T) {
	got := prepareAnalysisSection("<pre><code>1.  **Eliphaz** (4:1-6)\n    *   4:1-4 – questions\n**A. Title (&lt;ref onclick=\"emitEvent('bcv', [33,1,1]); return false;\"&gt;Micah 1:1&lt;/ref&gt;)**</code></pre>")
	if strings.Contains(got, "<pre>") || strings.Contains(got, "&lt;ref") || !strings.Contains(got, "<strong>Eliphaz</strong>") || !strings.Contains(got, "<ol>") || !strings.Contains(got, "<ul>") || !strings.Contains(got, `emitEvent('bcv', [33,1,1])`) || !strings.Contains(got, ">Micah 1:1</ref>") {
		t.Fatalf("code outline = %s", got)
	}
}

func TestGenesisSummaryAndAnalysis(t *testing.T) {
	home, _ := os.UserHomeDir()
	summaryPath := home + "/biblemate/data/data/chapter_summary.data"
	analysisPath := home + "/biblemate/data/data/book_analysis.data"
	if _, err := os.Stat(summaryPath); err != nil {
		t.Skip("study summaries not installed")
	}
	summary := FetchChapterSummary(summaryPath, 1, 1)
	if strings.Contains(summary, "If you’d like") || strings.Contains(summary, "If you'd like") || strings.Contains(summary, "Would you like") {
		t.Fatal("chapter summary still includes the follow-up prompt")
	}
	if strings.HasPrefix(strings.TrimSpace(summary), "Alright") {
		t.Fatalf("Genesis summary still starts with the model intro: %.80s", summary)
	}
	gen12 := FetchChapterSummary(summaryPath, 1, 12)
	if strings.Contains(gen12, "If you’d like") || strings.Contains(gen12, "If you'd like") || strings.Contains(gen12, "✅") {
		t.Fatalf("Genesis 12 summary still ends with the offer: %.120s", gen12[max(0, len(gen12)-120):])
	}
	hosea := FetchChapterSummary(summaryPath, 28, 12)
	if strings.Contains(hosea, "If you’d like") || strings.Contains(hosea, "If you'd like") {
		t.Fatalf("Hosea 12 summary still ends with the offer: %.120s", hosea[max(0, len(hosea)-120):])
	}
	if !strings.Contains(summary, "emitEvent('bcv'") {
		t.Fatalf("summary links not rewritten: %.160s", summary)
	}
	exodus8 := FetchChapterSummary(summaryPath, 2, 8)
	if !strings.Contains(exodus8, `emitEvent('bcv', [2,8,1])`) || !strings.Contains(exodus8, ">8:1</ref>") {
		t.Fatalf("Exodus 8 summary verse was not linked: %.200s", exodus8)
	}
	john4 := FetchChapterSummary(summaryPath, 43, 4)
	if strings.TrimSpace(john4) != "" {
		t.Fatalf("John 4 summary = %.40q", john4)
	}
	john := FetchChapterSummary(summaryPath, 43, 3)
	if strings.HasPrefix(strings.TrimSpace(john), "Alright") || strings.Contains(john, "If you’d like") {
		t.Fatalf("John 3 summary was not cleaned: %.80s", john)
	}
	if !strings.Contains(john, "Overview") {
		t.Fatalf("John 3 summary lost its heading: %.80s", john)
	}
	for _, pair := range []struct{ file, lead, tail string }{
		{"chapter_summary_tc.data", "好的", "如果你願意"},
		{"chapter_summary_sc.data", "好的", "如果你愿意"},
	} {
		path := home + "/biblemate/data/data/" + pair.file
		if _, err := os.Stat(path); err != nil {
			continue
		}
		gen1 := FetchChapterSummary(path, 1, 1)
		if strings.Contains(gen1, "你要我") || strings.Contains(gen1, "你需要我") {
			t.Fatalf("%s Genesis 1 still asks to continue", pair.file)
		}
		text := FetchChapterSummary(path, 43, 3)
		if strings.HasPrefix(strings.TrimSpace(text), pair.lead) || strings.Contains(text, pair.tail) {
			t.Fatalf("%s John 3 was not cleaned: %.80s", pair.file, text)
		}
		exodus := FetchChapterSummary(path, 2, 21)
		if strings.HasPrefix(strings.TrimSpace(exodus), "以下是") || !strings.Contains(exodus, "#") {
			t.Fatalf("%s Exodus 21 still starts with the offer: %.80s", pair.file, exodus)
		}
		ex8 := FetchChapterSummary(path, 2, 8)
		if strings.Contains(ex8, "如果你願意，我可以") || strings.Contains(ex8, "如果你愿意，我可以") || strings.Contains(ex8, "✅") {
			t.Fatalf("%s Exodus 8 still ends with the offer", pair.file)
		}
		chr := FetchChapterSummary(path, 14, 8)
		if strings.Contains(chr, "如果你願意") || strings.Contains(chr, "如果你愿意") || strings.Contains(chr, "📌") {
			t.Fatalf("%s 2 Chronicles 8 still ends with the offer", pair.file)
		}
		lam := FetchChapterSummary(path, 25, 4)
		if strings.Contains(lam, "如果你願意") || strings.Contains(lam, "如果你愿意") || strings.Contains(lam, "📜") {
			t.Fatalf("%s Lamentations 4 still ends with the offer", pair.file)
		}
		deut := FetchChapterSummary(path, 5, 7)
		chosen := "被揀選的子民"
		if strings.Contains(pair.file, "_sc") {
			chosen = "被拣选的子民"
		}
		if strings.Contains(deut, "是否希望") || !strings.Contains(deut, chosen) {
			t.Fatalf("%s Deuteronomy 7 still ends with the offer: %.160s", pair.file, deut)
		}
		gen := FetchChapterSummary(path, 1, 3)
		rev, gal, rom := "《啟示錄》 12:9", "《加拉太書》 4:4", "《羅馬書》 5:12"
		if strings.Contains(pair.file, "_sc") {
			rev, gal, rom = "《启示录》 12:9", "《加拉太书》 4:4", "《罗马书》 5:12"
		}
		if !strings.Contains(gen, `emitEvent('bcv', [66,12,9])`) || !strings.Contains(gen, ">"+rev+"</ref>") || !strings.Contains(gen, `emitEvent('bcv', [48,4,4])`) || !strings.Contains(gen, ">"+gal+"</ref>") || !strings.Contains(gen, `emitEvent('bcv', [45,5,12])`) || !strings.Contains(gen, ">"+rom+"</ref>") {
			t.Fatalf("%s Genesis 3 book titles were not linked: %.240s", pair.file, gen)
		}
		days := FetchChapterSummary(path, 1, 1)
		if !strings.Contains(days, `emitEvent('bcv', [1,1,1])`) || !strings.Contains(days, ">1:1-5</ref>") || !strings.Contains(days, `emitEvent('bcv', [1,1,6])`) || !strings.Contains(days, ">1:6-8</ref>") {
			t.Fatalf("%s creation days were not linked: %.220s", pair.file, days)
		}
	}
	parts := FetchBookAnalysis(analysisPath, 1)
	if len(parts) != 10 {
		t.Fatalf("Genesis analysis sections = %d", len(parts))
	}
	tcAnalysis := home + "/biblemate/data/data/book_analysis_tc.data"
	if _, err := os.Stat(tcAnalysis); err == nil {
		matthew := FetchBookAnalysis(tcAnalysis, 40)
		if len(matthew) != 10 || strings.Contains(matthew[0], "Sure!") || !strings.Contains(matthew[0], "導論") || !strings.Contains(matthew[1], "綱要") {
			t.Fatalf("Matthew TC analysis = %d %.100s", len(matthew), matthew[0])
		}
		genesisTC := FetchBookAnalysis(tcAnalysis, 1)
		if len(genesisTC) != 10 || !strings.Contains(genesisTC[0], "創世記") {
			t.Fatalf("Genesis TC analysis = %d %.80s", len(genesisTC), genesisTC[0])
		}
	}
	if !strings.Contains(parts[0], "Genesis") || strings.Contains(parts[0], "*   ") || !strings.Contains(parts[0], "<li>") {
		t.Fatalf("overview list = %.180s", parts[0])
	}
	if !strings.Contains(parts[0], "<li>The generations of the heavens and the earth") {
		t.Fatal("Genesis toledot list was not numbered")
	}
	if !strings.Contains(parts[0], `emitEvent('bcv', [1,2,4])`) || !strings.Contains(parts[0], ">2:4</ref>") || !strings.Contains(parts[0], `emitEvent('bcv', [1,5,1])`) || !strings.Contains(parts[0], ">5:1</ref>") {
		t.Fatalf("Genesis toledot verses were not linked: %.220s", parts[0])
	}
	ruth := FetchBookAnalysis(analysisPath, 8)[1]
	if strings.Contains(ruth, "*   ") || !strings.Contains(ruth, "<li><em>Context:</em>") {
		t.Fatalf("Ruth outline list = %.180s", ruth)
	}
	exodus := FetchBookAnalysis(analysisPath, 2)
	if len(exodus) != 10 || strings.Contains(exodus[1], "Here is a detailed outline") || !strings.Contains(exodus[1], "Oppression") {
		t.Fatalf("Exodus outline = %.160s", exodus[1])
	}
	genesisOutline := FetchBookAnalysis(analysisPath, 1)[1]
	if strings.Contains(genesisOutline, "Here is a detailed outline") || !strings.Contains(genesisOutline, "Primeval History") {
		t.Fatalf("Genesis outline kept the offer: %.160s", genesisOutline)
	}
	numbers := FetchBookAnalysis(analysisPath, 4)[1]
	if strings.Contains(numbers, "Biblical Scholar") || !strings.Contains(numbers, "Wilderness") {
		t.Fatalf("Numbers outline kept the persona: %.160s", numbers)
	}
	psalms := FetchBookAnalysis(analysisPath, 19)[2]
	if strings.Contains(psalms, "Let's trace") || !strings.Contains(psalms, "Book I") {
		t.Fatalf("Psalms flow kept the offer: %.160s", psalms)
	}
	letters := prepareAnalysisSection("1. First\n    a. God's Command (1:1-4)\n    b. Promise (1:5)\n    i. Provinces Return (2:1)\n    ii. Descendants (2:3)")
	if !strings.Contains(letters, `class="bm-ol-a"`) || !strings.Contains(letters, `class="bm-ol-i"`) || !strings.Contains(letters, ">God's Command (1:1-4)</li>") || !strings.Contains(letters, ">Provinces Return (2:1)</li>") || strings.Contains(letters, "a. God's") {
		t.Fatalf("lettered outline = %s", letters)
	}
	job := FetchBookAnalysis(analysisPath, 18)
	if len(job) == 0 || strings.Contains(job[0], "<pre>") || strings.Contains(job[0], "**Eliphaz") || !strings.Contains(job[0], "<strong>Eliphaz") || !strings.Contains(job[0], "<li>") {
		t.Fatalf("Job outline stayed a code block: %.180s", job[0])
	}
	titus := FetchBookAnalysis(analysisPath, 56)
	if len(titus) != 10 || strings.TrimSpace(titus[0]) != "" {
		t.Fatalf("Titus empty overview = %q len %d", titus[0], len(titus))
	}
	tcPath := home + "/biblemate/data/data/book_analysis_tc.data"
	samuel := FetchBookAnalysis(tcPath, 9)
	if len(samuel) > 0 && (strings.Contains(samuel[0], "<pre>") || !strings.Contains(samuel[0], "<strong>") || !strings.Contains(samuel[0], "哈拿")) {
		t.Fatalf("Chinese Samuel outline = %.180s", samuel[0])
	}
	if _, err := os.Stat(tcPath); err == nil {
		outline := FetchBookAnalysis(tcPath, 1)
		if strings.Contains(outline[1], "好的，這是一份") || !strings.Contains(outline[1], "創世記詳細大綱") {
			t.Fatalf("Chinese outline = %.120s", outline[1])
		}
		themes := outline[2]
		if !strings.Contains(themes, `emitEvent('bcv', [1,1,26])`) || !strings.Contains(themes, ">1:26-27</ref>") || !strings.Contains(themes, `emitEvent('bcv', [1,1,1])`) || !strings.Contains(themes, ">1:1</ref>") {
			t.Fatalf("Chinese analysis verses were not linked: %.220s", themes)
		}
	}
}
