package slack

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	mdFence   = regexp.MustCompile("^\\s*(```|~~~)")
	mdHeading = regexp.MustCompile(`^\s{0,3}#{1,6}\s+(.+?)\s*#*\s*$`)
	mdTask    = regexp.MustCompile(`^(\s*)[-*+]\s+\[([ xX])\]\s+`)
	mdBullet  = regexp.MustCompile(`^(\s*)[-*+]\s+`)
	mdQuote   = regexp.MustCompile(`^\s{0,3}>\s?`)
	mdRule    = regexp.MustCompile(`^\s*\|?(\s*:?-+:?\s*\|)+(\s*:?-+:?\s*)?$`)

	// What is kept as it is: code, links and addresses.
	mdKept = regexp.MustCompile("`[^`]+`" + `|!?\[([^\]]+)\]\((https?://[^)\s]+)\)|<(https?://[^>|\s]+)(?:\|([^>]+))?>|https?://[^\s<>*]+`)

	mdBold   = regexp.MustCompile(`\*\*(\S|\S.*?\S)\*\*|\b__(\S|\S.*?\S)__\b`)
	mdItalic = regexp.MustCompile(`\*([^\s*]|[^\s*][^*]*[^\s*])\*`)
	mdStrike = regexp.MustCompile(`~~(\S|\S.*?\S)~~`)

	escape = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
)

// mrkdwn is a message's Markdown as Slack writes it: bold in single
// asterisks, links in angle brackets, a heading in bold, a table as text of
// fixed width. What Slack would take for a mention or an entity is escaped.
func mrkdwn(s string) string {
	lines := strings.Split(s, "\n")
	var out []string
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		if f := mdFence.FindStringSubmatch(l); f != nil {
			// Slack would show the language as the first line of the code.
			out = append(out, "```")
			for i++; i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), f[1]); i++ {
				out = append(out, escape.Replace(lines[i]))
			}
			out = append(out, "```")
			continue
		}
		if strings.Contains(l, "|") && i+1 < len(lines) && mdRule.MatchString(lines[i+1]) {
			rows := [][]string{cells(l)}
			for i += 2; i < len(lines) && strings.Contains(lines[i], "|"); i++ {
				rows = append(rows, cells(lines[i]))
			}
			i--
			out = append(out, table(rows))
			continue
		}
		out = append(out, line(l))
	}
	return strings.Join(out, "\n")
}

func line(l string) string {
	if h := mdHeading.FindStringSubmatch(l); h != nil {
		return inline("**" + strings.NewReplacer("**", "", "__", "").Replace(h[1]) + "**")
	}
	if q := mdQuote.FindString(l); q != "" {
		return "> " + line(l[len(q):])
	}
	if t := mdTask.FindStringSubmatch(l); t != nil {
		box := "☐ "
		if t[2] != " " {
			box = "☑ "
		}
		return t[1] + box + inline(l[len(t[0]):])
	}
	if b := mdBullet.FindStringSubmatch(l); b != nil {
		return b[1] + "• " + inline(l[len(b[0]):])
	}
	return inline(l)
}

// The marks stand for what is put in last, so that no later rule reads it:
// a kept piece by its number, and bold's asterisks.
const (
	markKept = ''
	markBold = ""
)

var kept = regexp.MustCompile(string(markKept) + `(\d+);`)

func inline(s string) string {
	var pieces []string
	s = mdKept.ReplaceAllStringFunc(s, func(p string) string {
		m := mdKept.FindStringSubmatch(p)
		switch {
		case m[2] != "":
			p = link(m[2], m[1])
		case m[3] != "":
			p = link(m[3], m[4])
		default:
			p = escape.Replace(p)
		}
		pieces = append(pieces, p)
		return fmt.Sprintf("%c%d;", markKept, len(pieces)-1)
	})
	s = escape.Replace(s)
	s = wrap(mdBold, s, markBold)
	s = wrap(mdItalic, s, "_")
	s = wrap(mdStrike, s, "~")
	s = strings.ReplaceAll(s, markBold, "*")
	return kept.ReplaceAllStringFunc(s, func(m string) string {
		var n int
		if _, err := fmt.Sscanf(m[utf8.RuneLen(markKept):], "%d;", &n); err != nil || n >= len(pieces) {
			return ""
		}
		return pieces[n]
	})
}

func link(url, label string) string {
	if label == "" {
		return "<" + escape.Replace(url) + ">"
	}
	return "<" + escape.Replace(url) + "|" + escape.Replace(strings.NewReplacer("**", "", "`", "", "|", "/").Replace(label)) + ">"
}

// wrap puts what re found between marks of Slack's. Slack takes a mark
// inside a word for a character, so a space of no width parts them.
func wrap(re *regexp.Regexp, s, mark string) string {
	var b strings.Builder
	end := 0
	for _, m := range re.FindAllStringSubmatchIndex(s, -1) {
		b.WriteString(s[end:m[0]])
		if r, _ := utf8.DecodeLastRuneInString(s[:m[0]]); inWord(r) {
			b.WriteString("\u200b")
		}
		text := ""
		for g := 2; g < len(m); g += 2 {
			if m[g] >= 0 {
				text = s[m[g]:m[g+1]]
			}
		}
		b.WriteString(mark + text + mark)
		if r, _ := utf8.DecodeRuneInString(s[m[1]:]); inWord(r) {
			b.WriteString("\u200b")
		}
		end = m[1]
	}
	return b.String() + s[end:]
}

func inWord(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

func cells(row string) []string {
	row = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(row), "|"), "|")
	out := strings.Split(row, "|")
	for i, c := range out {
		out[i] = strings.NewReplacer("**", "", "`", "").Replace(strings.TrimSpace(c))
	}
	return out
}

// table is rows as text of fixed width, their columns in line.
func table(rows [][]string) string {
	var width []int
	for _, r := range rows {
		for i, c := range r {
			if i == len(width) {
				width = append(width, 0)
			}
			width[i] = max(width[i], utf8.RuneCountInString(c))
		}
	}
	out := []string{"```"}
	for _, r := range rows {
		var b strings.Builder
		for i, c := range r {
			b.WriteString(c + strings.Repeat(" ", width[i]-utf8.RuneCountInString(c)+2))
		}
		out = append(out, escape.Replace(strings.TrimRight(b.String(), " ")))
	}
	return strings.Join(append(out, "```"), "\n")
}
