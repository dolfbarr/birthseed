package chronicle

import (
	"fmt"
	"html"
	"strings"
)

// ExportHTML renders a standalone semantic HTML5 memoir document with escaped user strings.
func ExportHTML(book LifeBook) []byte {
	lang := normalizeLang(book.Lang)
	ru := lang == "ru"
	var b strings.Builder

	fmt.Fprintf(&b, "<!DOCTYPE html>\n<html lang=%q>\n<head>\n<meta charset=\"utf-8\">\n<title>%s</title>\n",
		lang, html.EscapeString(book.Title))
	b.WriteString(`<style>
body{font-family:Georgia,serif;max-width:46rem;margin:3rem auto;padding:0 1.25rem;line-height:1.65;color:#1e2226;background:#faf8f3}
header{border-bottom:1px solid #d5cfc2;padding-bottom:1rem;margin-bottom:2rem}
h1{font-size:2rem;margin:0 0 .35rem}
.subtitle{color:#5a626a;font-style:italic;margin:0}
nav{background:#f2eee4;padding:1rem 1.25rem;border-radius:6px;margin-bottom:2rem}
h2{margin-top:2.25rem;border-bottom:1px solid #e3ddd0;padding-bottom:.25rem}
p.bridge{color:#5c646c;font-style:italic}
footer.epilogue{margin-top:2.5rem;padding-top:1.25rem;border-top:1px solid #d5cfc2}
</style>
</head>
<body>
<header>
`)
	fmt.Fprintf(&b, "<h1>%s</h1>\n", html.EscapeString(book.Title))
	if book.Subtitle != "" {
		fmt.Fprintf(&b, "<p class=\"subtitle\">%s</p>\n", html.EscapeString(book.Subtitle))
	}
	b.WriteString("</header>\n")

	if len(book.Chapters) > 0 {
		tocTitle := pickText(ru, "Contents", "Содержание")
		fmt.Fprintf(&b, "<nav aria-label=%q><strong>%s</strong><ol>\n", tocTitle, html.EscapeString(tocTitle))
		for _, ch := range book.Chapters {
			fmt.Fprintf(&b, "<li><a href=\"#chapter-%d\">%s (%d–%d)</a></li>\n",
				ch.Number, html.EscapeString(ch.Title), ch.StartYear, ch.EndYear)
		}
		b.WriteString("</ol></nav>\n")
	}

	b.WriteString("<main>\n")
	for _, ch := range book.Chapters {
		roman := html.EscapeString(toRoman(ch.Number))
		genBadge := ""
		if ch.Generation > 0 {
			label := fmt.Sprintf("Gen %d", ch.Generation)
			if ru {
				label = fmt.Sprintf("Пок. %d", ch.Generation)
			}
			if ch.ActorName != "" {
				label += " · " + ch.ActorName
			}
			genBadge = fmt.Sprintf(" <span class=\"gen\">[%s]</span>", html.EscapeString(label))
		}
		if ru {
			fmt.Fprintf(&b, "<section id=\"chapter-%d\">\n<h2>Глава %s — %s%s (%d–%d · %d–%d лет)</h2>\n",
				ch.Number, roman, html.EscapeString(ch.Title), genBadge, ch.StartYear, ch.EndYear, ch.StartAge, ch.EndAge)
		} else {
			fmt.Fprintf(&b, "<section id=\"chapter-%d\">\n<h2>Chapter %s — %s%s (%d–%d · Ages %d–%d)</h2>\n",
				ch.Number, roman, html.EscapeString(ch.Title), genBadge, ch.StartYear, ch.EndYear, ch.StartAge, ch.EndAge)
		}
		if len(ch.Highlights) > 0 {
			b.WriteString("<dl class=\"highlights\">\n")
			for _, h := range ch.Highlights {
				fmt.Fprintf(&b, "<dt>%s</dt><dd>%s</dd>\n", html.EscapeString(h.Label), html.EscapeString(h.Value))
			}
			b.WriteString("</dl>\n")
		}
		for _, p := range ch.Paragraphs {
			cls := ""
			if p.IsBridge {
				cls = ` class="bridge"`
			}
			fmt.Fprintf(&b, "<p%s>%s</p>\n", cls, html.EscapeString(p.Text))
		}
		b.WriteString("</section>\n")
	}
	b.WriteString("</main>\n")

	if book.Epilogue != "" {
		epHeading := pickText(ru, "Epilogue", "Эпилог")
		fmt.Fprintf(&b, "<footer class=\"epilogue\"><h2>%s</h2><p>%s</p></footer>\n",
			html.EscapeString(epHeading), html.EscapeString(book.Epilogue))
	}
	b.WriteString("</body>\n</html>\n")
	return []byte(b.String())
}
