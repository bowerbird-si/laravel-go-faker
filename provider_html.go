package faker

import (
	"fmt"
	"html"
	"strconv"
	"strings"
)

// RandomHTML generates a synthetic HTML document tree up to maxDepth and
// maxWidth (zero depth or width omits the subtree). Returns [ErrInputTooLarge] if maxDepth
// exceeds [MaxHTMLDepth] or maxWidth exceeds [MaxHTMLWidth].
//
// PHP equivalent: Faker\Provider\HtmlLorem::randomHtml.
func (g *Generator) RandomHTML(maxDepth, maxWidth int) (string, error) {
	if maxDepth < 0 || maxWidth < 0 {
		return "", fmt.Errorf("%w: maxDepth and maxWidth must be non-negative", ErrInvalidArgument)
	}
	if maxDepth > MaxHTMLDepth {
		return "", fmt.Errorf("%w: maxDepth %d exceeds limit %d", ErrInputTooLarge, maxDepth, MaxHTMLDepth)
	}
	if maxWidth > MaxHTMLWidth {
		return "", fmt.Errorf("%w: maxWidth %d exceeds limit %d", ErrInputTooLarge, maxWidth, MaxHTMLWidth)
	}

	idGen := &UniqueGenerator{
		g:          g,
		maxRetries: DefaultMaxRetries,
		seen:       map[string]map[string]struct{}{},
	}

	var b strings.Builder
	b.WriteString("<html><head>")
	// addRandomTitle
	b.WriteString("<title>")
	b.WriteString(html.EscapeString(g.Sentence(int(g.rng.IntRange(1, 10)))))
	b.WriteString("</title>")
	b.WriteString("</head><body>")

	// addLoginForm (matches FakerPHP draw order, including the unused submit word draw)
	textLabel := g.Word()
	passLabel := g.Word()
	_ = g.Word() // FakerPHP draws word() for submit input before overwriting $submit with <form>
	action := g.SafeEmailDomain()
	b.WriteString(`<form action="`)
	b.WriteString(html.EscapeString(action))
	b.WriteString(`" method="POST"><label for="username">`)
	b.WriteString(html.EscapeString(textLabel))
	b.WriteString(`</label><input type="text" id="username"><label for="password">`)
	b.WriteString(html.EscapeString(passLabel))
	b.WriteString(`</label><input type="password" id="password"></form>`)

	if err := g.writeHTMLSubTree(&b, idGen, maxDepth, maxWidth); err != nil {
		return "", err
	}

	b.WriteString("</body></html>\n")
	return b.String(), nil
}

func (g *Generator) writeHTMLSubTree(b *strings.Builder, idGen *UniqueGenerator, maxDepth, maxWidth int) error {
	maxDepth--
	if maxDepth <= 0 || maxWidth == 0 {
		return nil
	}
	siblings := int(g.rng.IntRange(1, int64(maxWidth)))
	for range siblings {
		if b.Len() >= 4_194_304 {
			return fmt.Errorf("%w: HTML subtree", ErrInputTooLarge)
		}
		if maxDepth == 1 {
			g.writeHTMLLeaf(b)
		} else {
			b.WriteString("<div")
			switch g.rng.IntRange(1, 2) {
			case 1:
				b.WriteString(` class="`)
				b.WriteString(html.EscapeString(g.Word()))
				b.WriteByte('"')
			case 2:
				idVal, err := UniqueCall(idGen, "randomNumber", func() (int64, error) {
					return g.RandomNumberWith(5, false)
				})
				if err != nil {
					return err
				}
				b.WriteString(` id="`)
				b.WriteString(strconv.FormatInt(idVal, 10))
				b.WriteByte('"')
			}
			b.WriteByte('>')
			subDepth := int(g.rng.IntRange(0, int64(maxDepth)))
			if err := g.writeHTMLSubTree(b, idGen, subDepth, maxWidth); err != nil {
				return err
			}
			b.WriteString("</div>")
		}
	}
	return nil
}

func (g *Generator) writeHTMLLeaf(b *strings.Builder) {
	switch g.rng.IntRange(1, 10) {
	case 1: // p
		b.WriteString("<p>")
		b.WriteString(html.EscapeString(g.Sentence(int(g.rng.IntRange(1, 10)))))
		b.WriteString("</p>")
	case 2: // a (note PHP draws sentence BEFORE href!)
		text := g.Sentence(int(g.rng.IntRange(1, 10)))
		href := g.SafeEmailDomain()
		b.WriteString(`<a href="`)
		b.WriteString(html.EscapeString(href))
		b.WriteString(`">`)
		b.WriteString(html.EscapeString(text))
		b.WriteString("</a>")
	case 3: // span
		b.WriteString("<span>")
		b.WriteString(html.EscapeString(g.Sentence(int(g.rng.IntRange(1, 10)))))
		b.WriteString("</span>")
	case 4: // ul
		num := int(g.rng.IntRange(1, 11))
		b.WriteString("<ul>")
		for range num {
			b.WriteString("<li>")
			b.WriteString(html.EscapeString(g.Sentence(int(g.rng.IntRange(1, 4)))))
			b.WriteString("</li>")
		}
		b.WriteString("</ul>")
	case 5: // h1..h3
		level := g.rng.IntRange(1, 3)
		text := g.Sentence(int(g.rng.IntRange(1, 10)))
		fmt.Fprintf(b, "<h%d>%s</h%d>", level, html.EscapeString(text), level)
	case 6: // b
		b.WriteString("<b>")
		b.WriteString(html.EscapeString(g.Sentence(int(g.rng.IntRange(1, 10)))))
		b.WriteString("</b>")
	case 7: // i
		b.WriteString("<i>")
		b.WriteString(html.EscapeString(g.Sentence(int(g.rng.IntRange(1, 10)))))
		b.WriteString("</i>")
	case 8: // table
		rows := int(g.rng.IntRange(1, 10))
		cols := int(g.rng.IntRange(1, 6))
		b.WriteString("<table><thead><tr>")
		for range cols {
			b.WriteString("<th>")
			b.WriteString(html.EscapeString(g.Sentence(int(g.rng.IntRange(1, 4)))))
			b.WriteString("</th>")
		}
		b.WriteString("</tr></thead><tbody>")
		for range rows {
			b.WriteString("<tr>")
			for range cols {
				b.WriteString("<td>")
				b.WriteString(html.EscapeString(g.Sentence(int(g.rng.IntRange(1, 10)))))
				b.WriteString("</td>")
			}
			b.WriteString("</tr>")
		}
		b.WriteString("</tbody></table>")
	default: // plain text
		b.WriteString(html.EscapeString(g.Sentence(int(g.rng.IntRange(1, 10)))))
	}
}
