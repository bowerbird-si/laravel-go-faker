package faker

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type markovTable struct {
	keys []string
	next map[string][]string
}

var (
	reWhitespace    = regexp.MustCompile(`[\s\p{Z}\x0B\x{0085}]+`)
	reTrailingPunct = regexp.MustCompile(`[ ,-:;\x{2013}\x{2014}]+$`)
)

// RealText generates Markov-chain text from the active locale's public-domain
// literary corpus (maxNbChars default 200, indexSize 2).
//
// PHP equivalent: Faker\Provider\Text::realText($maxNbChars, 2).
func (g *Generator) RealText(maxNbChars ...int) (string, error) {
	maxChars := 200
	if len(maxNbChars) > 0 {
		maxChars = maxNbChars[0]
	}
	return g.RealTextWith(maxChars, 2)
}

// RealTextWith generates Markov-chain text up to maxNbChars characters using
// an n-gram window of indexSize (1..5).
//
// PHP equivalent: Faker\Provider\Text::realText($maxNbChars, $indexSize).
func (g *Generator) RealTextWith(maxNbChars, indexSize int) (string, error) {
	minChars := int(math.Round(float64(maxNbChars) * 0.8))
	return g.RealTextBetween(minChars, maxNbChars, indexSize)
}

// RealTextBetween generates Markov-chain text whose character length is
// strictly greater than minNbChars and at most maxNbChars, using n-gram size
// indexSize (1..5).
//
// PHP equivalent: Faker\Provider\Text::realTextBetween.
func (g *Generator) RealTextBetween(minNbChars, maxNbChars, indexSize int) (string, error) {
	if minNbChars < 1 {
		return "", fmt.Errorf("%w: minNbChars must be at least 1", ErrInvalidArgument)
	}
	if maxNbChars < 10 {
		return "", fmt.Errorf("%w: maxNbChars must be at least 10", ErrInvalidArgument)
	}
	if maxNbChars > MaxTextChars {
		return "", fmt.Errorf("%w: maxNbChars %d exceeds limit %d", ErrInputTooLarge, maxNbChars, MaxTextChars)
	}
	if indexSize < 1 || indexSize > 5 {
		return "", fmt.Errorf("%w: indexSize must be between 1 and 5", ErrInvalidArgument)
	}
	if minNbChars >= maxNbChars {
		return "", fmt.Errorf("%w: minNbChars must be smaller than maxNbChars", ErrInvalidArgument)
	}
	if g.loc.baseText == "" {
		return "", fmt.Errorf("%w: locale %q has no realText corpus", ErrUnknownFormatter, g.loc.code)
	}

	table := g.getConsecutiveWords(indexSize)
	if len(table.keys) == 0 {
		return "", fmt.Errorf("%w: corpus too short for indexSize %d", ErrInvalidArgument, indexSize)
	}

	for iterations := 1; iterations < 100; iterations++ {
		res := g.generateMarkovText(maxNbChars, table)
		if utf8.RuneCountInString(res) > minNbChars {
			return res, nil
		}
	}
	return "", fmt.Errorf("%w: maximum retries of 100 reached without finding a valid real text", ErrOverflow)
}

func (g *Generator) generateMarkovText(maxNbChars int, table *markovTable) string {
	sep := g.loc.textSeparator
	sepLen := utf8.RuneCountInString(sep)
	var result []string
	resultLength := 0

	next := table.keys[int(g.rng.IntRange(0, int64(len(table.keys)-1)))]
	for resultLength < maxNbChars {
		candidates, ok := table.next[next]
		if !ok || len(candidates) == 0 {
			break
		}
		word := g.pickString(candidates)

		// Advance window
		cur := strings.Split(next, sep)
		cur = append(cur[1:], word)
		next = strings.Join(cur, sep)

		if resultLength == 0 && !g.validTextStart(word) {
			continue
		}
		result = append(result, word)
		resultLength += utf8.RuneCountInString(word) + sepLen
	}
	if len(result) > 0 {
		result = result[:len(result)-1]
	}
	joined := strings.Join(result, sep)
	return reTrailingPunct.ReplaceAllString(joined, "") + "."
}

func (g *Generator) validTextStart(word string) bool {
	if !g.loc.textStartsWithUppercase {
		return true
	}
	r, _ := utf8.DecodeRuneInString(word)
	return unicode.IsUpper(r)
}

func (g *Generator) getConsecutiveWords(indexSize int) *markovTable {
	if tbl, ok := g.markovCache[indexSize]; ok {
		return tbl
	}
	parts := g.getExplodedText()
	sep := g.loc.textSeparator
	tbl := &markovTable{
		next: make(map[string][]string),
	}
	if len(parts) <= indexSize {
		g.markovCache[indexSize] = tbl
		return tbl
	}
	window := make([]string, indexSize)
	copy(window, parts[:indexSize])
	for i := indexSize; i < len(parts); i++ {
		key := strings.Join(window, sep)
		if _, exists := tbl.next[key]; !exists {
			tbl.keys = append(tbl.keys, key)
		}
		w := parts[i]
		tbl.next[key] = append(tbl.next[key], w)
		copy(window, window[1:])
		window[indexSize-1] = w
	}
	g.markovCache[indexSize] = tbl
	return tbl
}

func (g *Generator) getExplodedText() []string {
	if g.explodedText == nil {
		collapsed := reWhitespace.ReplaceAllString(g.loc.baseText, " ")
		g.explodedText = strings.Split(collapsed, g.loc.textSeparator)
	}
	return g.explodedText
}
