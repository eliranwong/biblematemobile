package parser

import (
	"html"
	"strings"
	"unicode"
)

type diffTok struct {
	text string
	gap  bool
}

func isHan(r rune) bool {
	return (r >= 0x3400 && r <= 0x9FFF) || (r >= 0xF900 && r <= 0xFAFF)
}

// diffTokens splits on spaces, then splits each Chinese character out of a word.
// An English word stays whole. gap is the space that stood before that token.
func diffTokens(s string) []diffTok {
	var out []diffTok
	pendingGap := false
	started := false
	var buf []rune
	han := false
	emit := func() {
		if len(buf) == 0 {
			return
		}
		if han {
			for i, r := range buf {
				out = append(out, diffTok{text: string(r), gap: pendingGap && i == 0})
			}
		} else {
			out = append(out, diffTok{text: string(buf), gap: pendingGap})
		}
		pendingGap = false
		started = true
		buf = nil
	}
	for _, r := range s {
		if unicode.IsSpace(r) {
			if len(buf) > 0 {
				emit()
			}
			if started {
				pendingGap = true
			}
			continue
		}
		this := isHan(r)
		if len(buf) > 0 && this != han {
			emit()
		}
		han = this
		buf = append(buf, r)
	}
	emit()
	return out
}

func writeDiffTok(b *strings.Builder, t diffTok, started bool) bool {
	if started && t.gap {
		b.WriteByte(' ')
	}
	b.WriteString(html.EscapeString(t.text))
	return true
}

// WordDiffHTML marks the words in other that are not in the same place as base.
// A deleted word leaves no mark. Added and replaced words are highlighted together.
// A Chinese verse is compared character by character, so 愛 and 爱 are marked and the rest of the line is not.
func WordDiffHTML(base, other string) string {
	bw := diffTokens(base)
	ow := diffTokens(other)
	if len(ow) == 0 {
		return ""
	}
	if len(bw)*len(ow) > 20000 {
		return html.EscapeString(strings.TrimSpace(other))
	}
	n, m := len(bw), len(ow)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if bw[i].text == ow[j].text {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	var b strings.Builder
	var changed []diffTok
	flush := func() {
		if len(changed) == 0 {
			return
		}
		if b.Len() > 0 && changed[0].gap {
			b.WriteByte(' ')
			changed[0].gap = false
		}
		b.WriteString(`<span class="bm-word-diff">`)
		started := false
		for _, t := range changed {
			started = writeDiffTok(&b, t, started)
		}
		b.WriteString(`</span>`)
		changed = nil
	}
	i, j := 0, 0
	for i < n && j < m {
		if bw[i].text == ow[j].text {
			flush()
			if b.Len() > 0 && ow[j].gap {
				b.WriteByte(' ')
			}
			b.WriteString(html.EscapeString(ow[j].text))
			i++
			j++
			continue
		}
		if dp[i+1][j] >= dp[i][j+1] {
			i++
			continue
		}
		changed = append(changed, ow[j])
		j++
	}
	for j < m {
		changed = append(changed, ow[j])
		j++
	}
	flush()
	return b.String()
}
