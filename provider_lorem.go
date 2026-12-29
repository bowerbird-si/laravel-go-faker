package faker

import (
	"fmt"
	"strings"
)

// Provenance: word list translated from fakerphp/faker v1.24.1
// (src/Faker/Provider/Lorem.php), MIT License.
var loremWordList = []string{
	"alias", "consequatur", "aut", "perferendis", "sit", "voluptatem",
	"accusantium", "doloremque", "aperiam", "eaque", "ipsa", "quae", "ab",
	"illo", "inventore", "veritatis", "et", "quasi", "architecto",
	"beatae", "vitae", "dicta", "sunt", "explicabo", "aspernatur", "aut",
	"odit", "aut", "fugit", "sed", "quia", "consequuntur", "magni",
	"dolores", "eos", "qui", "ratione", "voluptatem", "sequi", "nesciunt",
	"neque", "dolorem", "ipsum", "quia", "dolor", "sit", "amet",
	"consectetur", "adipisci", "velit", "sed", "quia", "non", "numquam",
	"eius", "modi", "tempora", "incidunt", "ut", "labore", "et", "dolore",
	"magnam", "aliquam", "quaerat", "voluptatem", "ut", "enim", "ad",
	"minima", "veniam", "quis", "nostrum", "exercitationem", "ullam",
	"corporis", "nemo", "enim", "ipsam", "voluptatem", "quia", "voluptas",
	"sit", "suscipit", "laboriosam", "nisi", "ut", "aliquid", "ex", "ea",
	"commodi", "consequatur", "quis", "autem", "vel", "eum", "iure",
	"reprehenderit", "qui", "in", "ea", "voluptate", "velit", "esse",
	"quam", "nihil", "molestiae", "et", "iusto", "odio", "dignissimos",
	"ducimus", "qui", "blanditiis", "praesentium", "laudantium", "totam",
	"rem", "voluptatum", "deleniti", "atque", "corrupti", "quos",
	"dolores", "et", "quas", "molestias", "excepturi", "sint",
	"occaecati", "cupiditate", "non", "provident", "sed", "ut",
	"perspiciatis", "unde", "omnis", "iste", "natus", "error",
	"similique", "sunt", "in", "culpa", "qui", "officia", "deserunt",
	"mollitia", "animi", "id", "est", "laborum", "et", "dolorum", "fuga",
	"et", "harum", "quidem", "rerum", "facilis", "est", "et", "expedita",
	"distinctio", "nam", "libero", "tempore", "cum", "soluta", "nobis",
	"est", "eligendi", "optio", "cumque", "nihil", "impedit", "quo",
	"porro", "quisquam", "est", "qui", "minus", "id", "quod", "maxime",
	"placeat", "facere", "possimus", "omnis", "voluptas", "assumenda",
	"est", "omnis", "dolor", "repellendus", "temporibus", "autem",
	"quibusdam", "et", "aut", "consequatur", "vel", "illum", "qui",
	"dolorem", "eum", "fugiat", "quo", "voluptas", "nulla", "pariatur",
	"at", "vero", "eos", "et", "accusamus", "officiis", "debitis", "aut",
	"rerum", "necessitatibus", "saepe", "eveniet", "ut", "et",
	"voluptates", "repudiandae", "sint", "et", "molestiae", "non",
	"recusandae", "itaque", "earum", "rerum", "hic", "tenetur", "a",
	"sapiente", "delectus", "ut", "aut", "reiciendis", "voluptatibus",
	"maiores", "doloribus", "asperiores", "repellat",
}

// Word returns a random lorem ipsum word.
//
// PHP equivalent: Faker\Provider\Lorem::word.
func (g *Generator) Word() string {
	return g.pickString(loremWordList)
}

// Words returns nb random lorem ipsum words (default 3). Counts above
// [MaxLoremCount] are clamped.
//
// PHP equivalent: Faker\Provider\Lorem::words($nb, false).
func (g *Generator) Words(nb ...int) []string {
	count := 3
	if len(nb) > 0 {
		count = nb[0]
	}
	if count <= 0 {
		return []string{}
	}
	if count > MaxLoremCount {
		count = MaxLoremCount
	}
	words := make([]string, count)
	for i := range count {
		words[i] = g.Word()
	}
	return words
}

// WordsText returns nb random lorem ipsum words joined by spaces (default 3).
//
// PHP equivalent: Faker\Provider\Lorem::words($nb, true).
func (g *Generator) WordsText(nb ...int) string {
	return strings.Join(g.Words(nb...), " ")
}

// Sentence returns a random lorem ipsum sentence with around nbWords words
// (default 6, variable length enabled).
//
// PHP equivalent: Faker\Provider\Lorem::sentence($nbWords, true).
func (g *Generator) Sentence(nbWords ...int) string {
	n := 6
	if len(nbWords) > 0 {
		n = nbWords[0]
	}
	return g.SentenceWith(n, true)
}

// SentenceWith returns a random lorem ipsum sentence with nbWords words. When
// variableNbWords is true, the count varies by +/-40% with a minimum of 1.
//
// PHP equivalent: Faker\Provider\Lorem::sentence($nbWords, $variableNbWords).
func (g *Generator) SentenceWith(nbWords int, variableNbWords bool) string {
	if nbWords <= 0 {
		return ""
	}
	if variableNbWords {
		nbWords = g.randomizeNbElements(nbWords)
	}
	words := g.Words(nbWords)
	if len(words) == 0 {
		return ""
	}
	words[0] = asciiCapitalizeFirst(words[0])
	return strings.Join(words, " ") + "."
}

// Sentences returns nb random lorem ipsum sentences (default 3).
//
// PHP equivalent: Faker\Provider\Lorem::sentences($nb, false).
func (g *Generator) Sentences(nb ...int) []string {
	count := 3
	if len(nb) > 0 {
		count = nb[0]
	}
	if count <= 0 {
		return []string{}
	}
	if count > MaxLoremCount {
		count = MaxLoremCount
	}
	out := make([]string, count)
	for i := range count {
		out[i] = g.Sentence()
	}
	return out
}

// SentencesText returns nb random lorem ipsum sentences joined by spaces
// (default 3).
//
// PHP equivalent: Faker\Provider\Lorem::sentences($nb, true).
func (g *Generator) SentencesText(nb ...int) string {
	return strings.Join(g.Sentences(nb...), " ")
}

// Paragraph returns a single lorem ipsum paragraph with around nbSentences
// sentences (default 3, variable length enabled).
//
// PHP equivalent: Faker\Provider\Lorem::paragraph($nbSentences, true).
func (g *Generator) Paragraph(nbSentences ...int) string {
	n := 3
	if len(nbSentences) > 0 {
		n = nbSentences[0]
	}
	return g.ParagraphWith(n, true)
}

// ParagraphWith returns a single lorem ipsum paragraph with nbSentences
// sentences. When variableNbSentences is true, the count varies by +/-40%.
//
// PHP equivalent: Faker\Provider\Lorem::paragraph($nbSentences, $variableNbSentences).
func (g *Generator) ParagraphWith(nbSentences int, variableNbSentences bool) string {
	if nbSentences <= 0 {
		return ""
	}
	if variableNbSentences {
		nbSentences = g.randomizeNbElements(nbSentences)
	}
	return strings.Join(g.Sentences(nbSentences), " ")
}

// Paragraphs returns nb random lorem ipsum paragraphs (default 3).
//
// PHP equivalent: Faker\Provider\Lorem::paragraphs($nb, false).
func (g *Generator) Paragraphs(nb ...int) []string {
	count := 3
	if len(nb) > 0 {
		count = nb[0]
	}
	if count <= 0 {
		return []string{}
	}
	if count > MaxLoremCount {
		count = MaxLoremCount
	}
	out := make([]string, count)
	for i := range count {
		out[i] = g.Paragraph()
	}
	return out
}

// ParagraphsText returns nb random lorem ipsum paragraphs separated by blank
// lines ("\n\n", default 3).
//
// PHP equivalent: Faker\Provider\Lorem::paragraphs($nb, true).
func (g *Generator) ParagraphsText(nb ...int) string {
	return strings.Join(g.Paragraphs(nb...), "\n\n")
}

// Text generates lorem ipsum text up to maxNbChars characters (default 200,
// minimum 5, maximum [MaxTextChars]).
//
// PHP equivalent: Faker\Provider\Lorem::text.
func (g *Generator) Text(maxNbChars ...int) (string, error) {
	limit := 200
	if len(maxNbChars) > 0 {
		limit = maxNbChars[0]
	}
	if limit < 5 {
		return "", fmt.Errorf("%w: text() can only generate text of at least 5 characters", ErrInvalidArgument)
	}
	if limit > MaxTextChars {
		return "", fmt.Errorf("%w: maxNbChars %d exceeds limit %d", ErrInputTooLarge, limit, MaxTextChars)
	}

	kind := "paragraph"
	if limit < 100 {
		kind = "sentence"
	}
	if limit < 25 {
		kind = "word"
	}

	var chunks []string
	for len(chunks) == 0 {
		size := 0
		for size < limit {
			var part string
			switch kind {
			case "word":
				part = g.Word()
			case "sentence":
				part = g.Sentence()
			default:
				part = g.Paragraph()
			}
			if size > 0 {
				part = " " + part
			}
			chunks = append(chunks, part)
			size += len(part)
		}
		chunks = chunks[:len(chunks)-1]
	}
	if kind == "word" {
		chunks[0] = asciiCapitalizeFirst(chunks[0])
		chunks[len(chunks)-1] += "."
	}
	return strings.Join(chunks, ""), nil
}

func (g *Generator) randomizeNbElements(nbElements int) int {
	return int(int64(min(nbElements, MaxLoremCount))*g.rng.IntRange(60, 140)/100) + 1
}

func asciiCapitalizeFirst(s string) string {
	if s == "" {
		return s
	}
	b := s[0]
	if b >= 'a' && b <= 'z' {
		return string(b-('a'-'A')) + s[1:]
	}
	return s
}
