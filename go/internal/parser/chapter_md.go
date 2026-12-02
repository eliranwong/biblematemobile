package parser

import (
	"html"
	"regexp"
	"strings"
)

var (
	chapterScriptRe     = regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script>`)
	chapterStyleRe      = regexp.MustCompile(`(?is)<style\b[^>]*>.*?</style>`)
	chapterVidRe        = regexp.MustCompile(`(?is)<vid\b[^>]*>(.*?)</vid>`)
	chapterHRe          = regexp.MustCompile(`(?is)<h[1-6]\b[^>]*>(.*?)</h[1-6]>`)
	chapterSectionRe    = regexp.MustCompile(`(?is)<u>\s*<b>(.*?)</b>\s*</u>`)
	chapterBoldRe       = regexp.MustCompile(`(?is)<(?:b|strong)\b[^>]*>(.*?)</(?:b|strong)>`)
	chapterItalicRe     = regexp.MustCompile(`(?is)<(?:i|em)\b[^>]*>(.*?)</(?:i|em)>`)
	chapterMultiBrRe    = regexp.MustCompile(`(?i)(?:<br\s*/?>\s*){2,}`)
	chapterBrRe         = regexp.MustCompile(`(?i)<br\s*/?>`)
	chapterBlockCloseRe = regexp.MustCompile(`(?i)</(?:p|div|blockquote|li|tr)>`)
	chapterPRe          = regexp.MustCompile(`(?i)<p\b[^>]*>`)
	chapterTagRe        = regexp.MustCompile(`<[^<>]+?>`)
	chapterSpaceRe      = regexp.MustCompile(`[ \t]+`)
	chapterBlankRe      = regexp.MustCompile(`\n{3,}`)
)

func chapterPlain(s string) string {
	s = chapterTagRe.ReplaceAllString(s, "")
	return strings.TrimSpace(html.UnescapeString(s))
}

// ChapterHTMLToMarkdown turns a Bible-table chapter into Markdown.
// Headings stay headings, verse numbers stay marked, and paragraph breaks stay breaks.
func ChapterHTMLToMarkdown(chapterHTML string) string {
	if strings.TrimSpace(chapterHTML) == "" {
		return ""
	}
	md := chapterScriptRe.ReplaceAllString(chapterHTML, "")
	md = chapterStyleRe.ReplaceAllString(md, "")
	md = chapterVidRe.ReplaceAllStringFunc(md, func(m string) string {
		sub := chapterVidRe.FindStringSubmatch(m)
		if len(sub) < 2 {
			return ""
		}
		return "**" + chapterPlain(sub[1]) + "**"
	})
	md = chapterHRe.ReplaceAllStringFunc(md, func(m string) string {
		sub := chapterHRe.FindStringSubmatch(m)
		if len(sub) < 2 {
			return ""
		}
		return "\n\n## " + chapterPlain(sub[1]) + "\n\n"
	})
	md = chapterSectionRe.ReplaceAllStringFunc(md, func(m string) string {
		sub := chapterSectionRe.FindStringSubmatch(m)
		if len(sub) < 2 {
			return ""
		}
		return "\n\n### " + chapterPlain(sub[1]) + "\n\n"
	})
	md = chapterBoldRe.ReplaceAllStringFunc(md, func(m string) string {
		sub := chapterBoldRe.FindStringSubmatch(m)
		if len(sub) < 2 {
			return ""
		}
		return "**" + chapterPlain(sub[1]) + "**"
	})
	md = chapterItalicRe.ReplaceAllStringFunc(md, func(m string) string {
		sub := chapterItalicRe.FindStringSubmatch(m)
		if len(sub) < 2 {
			return ""
		}
		return "*" + chapterPlain(sub[1]) + "*"
	})
	md = chapterMultiBrRe.ReplaceAllString(md, "\n\n")
	md = chapterBrRe.ReplaceAllString(md, "\n")
	md = chapterBlockCloseRe.ReplaceAllString(md, "\n\n")
	md = chapterPRe.ReplaceAllString(md, "\n\n")
	md = chapterTagRe.ReplaceAllString(md, "")
	md = html.UnescapeString(md)
	lines := strings.Split(md, "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(chapterSpaceRe.ReplaceAllString(lines[i], " "))
	}
	md = strings.Join(lines, "\n")
	md = chapterBlankRe.ReplaceAllString(md, "\n\n")
	return strings.TrimSpace(md)
}
