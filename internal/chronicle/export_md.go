package chronicle

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// SafeBiographyFilename constructs a deterministic filesystem-safe biography filename strictly <= 120 UTF-8 bytes.
// Multi-byte UTF-8 names (e.g. Cyrillic, CJK, accented runes) are truncated strictly along rune boundaries.
func SafeBiographyFilename(fullName string, seed uint64, lang, ext string) string {
	lang = normalizeLang(lang)
	ext = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(ext)), ".")
	if ext == "" {
		ext = "md"
	}

	var slugBuf strings.Builder
	lastUnderscore := true
	for _, r := range strings.TrimSpace(fullName) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			slugBuf.WriteRune(unicode.ToLower(r))
			lastUnderscore = false
			continue
		}
		if !lastUnderscore {
			slugBuf.WriteByte('_')
			lastUnderscore = true
		}
	}
	slug := strings.Trim(slugBuf.String(), "_")
	if slug == "" {
		slug = "character"
	}

	suffix := fmt.Sprintf("_seed%d_%s.%s", seed, lang, ext)
	const maxBytes = 120
	budget := maxBytes - len(suffix)
	if budget < 4 {
		budget = 4
	}
	var prefix strings.Builder
	for _, r := range slug {
		rl := utf8.RuneLen(r)
		if rl < 0 || prefix.Len()+rl > budget {
			break
		}
		prefix.WriteRune(r)
	}
	cleanPrefix := strings.TrimRight(prefix.String(), "_")
	if cleanPrefix == "" {
		cleanPrefix = "bio"
	}
	return cleanPrefix + suffix
}

// ExportMarkdown formats a synthesized LifeBook into a reader-friendly Markdown memoir.
func ExportMarkdown(book LifeBook) []byte {
	ru := normalizeLang(book.Lang) == "ru"
	var b strings.Builder

	b.WriteString("# " + book.Title + "\n\n")
	if book.Subtitle != "" {
		b.WriteString("> " + book.Subtitle + "\n\n")
	}

	if len(book.Chapters) > 0 {
		if ru {
			b.WriteString("## Содержание\n\n")
		} else {
			b.WriteString("## Contents\n\n")
		}
		for _, ch := range book.Chapters {
			fmt.Fprintf(&b, "%d. %s (%d–%d)\n", ch.Number, ch.Title, ch.StartYear, ch.EndYear)
		}
		b.WriteString("\n---\n\n")
	}

	for _, ch := range book.Chapters {
		roman := toRoman(ch.Number)
		genTag := ""
		if ch.Generation > 0 {
			if ru {
				genTag = fmt.Sprintf(" [Пок. %d", ch.Generation)
				if ch.ActorName != "" {
					genTag += " · " + ch.ActorName
				}
				genTag += "]"
			} else {
				genTag = fmt.Sprintf(" [Gen %d", ch.Generation)
				if ch.ActorName != "" {
					genTag += " · " + ch.ActorName
				}
				genTag += "]"
			}
		}
		if ru {
			fmt.Fprintf(&b, "## Глава %s — %s%s (%d–%d · %d–%d лет)\n\n",
				roman, ch.Title, genTag, ch.StartYear, ch.EndYear, ch.StartAge, ch.EndAge)
		} else {
			fmt.Fprintf(&b, "## Chapter %s — %s%s (%d–%d · Ages %d–%d)\n\n",
				roman, ch.Title, genTag, ch.StartYear, ch.EndYear, ch.StartAge, ch.EndAge)
		}
		if len(ch.Highlights) > 0 {
			parts := make([]string, 0, len(ch.Highlights))
			for _, h := range ch.Highlights {
				parts = append(parts, fmt.Sprintf("**%s:** %s", h.Label, h.Value))
			}
			b.WriteString("> " + strings.Join(parts, " · ") + "\n\n")
		}
		for _, p := range ch.Paragraphs {
			b.WriteString(p.Text + "\n\n")
		}
	}

	if book.Epilogue != "" {
		if ru {
			b.WriteString("---\n\n## Эпилог\n\n")
		} else {
			b.WriteString("---\n\n## Epilogue\n\n")
		}
		b.WriteString(book.Epilogue + "\n")
	}

	return []byte(b.String())
}

func toRoman(n int) string {
	if n <= 0 {
		return "I"
	}
	vals := []struct {
		v int
		s string
	}{
		{1000, "M"},
		{900, "CM"},
		{500, "D"},
		{400, "CD"},
		{100, "C"},
		{90, "XC"},
		{50, "L"},
		{40, "XL"},
		{10, "X"},
		{9, "IX"},
		{5, "V"},
		{4, "IV"},
		{1, "I"},
	}
	var out strings.Builder
	rem := n
	for _, row := range vals {
		for rem >= row.v {
			out.WriteString(row.s)
			rem -= row.v
		}
	}
	return out.String()
}
