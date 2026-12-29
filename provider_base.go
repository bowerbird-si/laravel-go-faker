package faker

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// RandomDigit returns a random integer between 0 and 9 inclusive.
//
// PHP equivalent: Faker\Generator::randomDigit.
func (g *Generator) RandomDigit() int {
	return int(g.rng.IntRange(0, 9))
}

// RandomDigitNotNull returns a random integer between 1 and 9 inclusive.
//
// PHP equivalent: Faker\Provider\Base::randomDigitNotNull.
func (g *Generator) RandomDigitNotNull() int {
	return int(g.rng.IntRange(1, 9))
}

// RandomDigitNotZero returns a random integer between 1 and 9 inclusive.
//
// PHP equivalent: Faker\Generator::randomDigitNotZero.
func (g *Generator) RandomDigitNotZero() int {
	return int(g.rng.IntRange(1, 9))
}

// RandomDigitNot returns a random digit between 0 and 9 that is not equal to
// except.
//
// PHP equivalent: Faker\Generator::randomDigitNot.
func (g *Generator) RandomDigitNot(except int) int {
	res := int(g.rng.IntRange(0, 8))
	if res >= except {
		res++
	}
	return res
}

// NumberBetween returns a random integer between min and max inclusive (in any
// order).
//
// PHP equivalent: Faker\Generator::numberBetween.
func (g *Generator) NumberBetween(min, max int64) int64 {
	return g.rng.IntRange(min, max)
}

// RandomNumber returns a random non-negative integer with a random number of
// digits between 1 and 9 (not strict).
//
// PHP equivalent: Faker\Generator::randomNumber(null, false).
func (g *Generator) RandomNumber() int64 {
	digits := g.RandomDigitNotZero()
	v, _ := g.RandomNumberWith(digits, false)
	return v
}

// RandomNumberWith returns a random integer with up to nbDigits digits (or
// exactly nbDigits digits when strict is true). Returns [ErrInvalidArgument]
// if nbDigits < 0 or if 10^nbDigits - 1 exceeds [MTGetRandMax].
//
// PHP equivalent: Faker\Generator::randomNumber($nbDigits, $strict).
func (g *Generator) RandomNumberWith(nbDigits int, strict bool) (int64, error) {
	if nbDigits < 0 || nbDigits > 9 {
		return 0, fmt.Errorf("%w: randomNumber supports 0..9 digits (up to mt_getrandmax), got %d", ErrInvalidArgument, nbDigits)
	}
	maxVal := int64(1)
	for range nbDigits {
		maxVal *= 10
	}
	maxVal--
	if maxVal > MTGetRandMax {
		return 0, fmt.Errorf("%w: randomNumber can only generate numbers up to mt_getrandmax", ErrInvalidArgument)
	}
	if strict {
		if nbDigits == 0 {
			return 0, fmt.Errorf("%w: strict randomNumber requires nbDigits >= 1", ErrInvalidArgument)
		}
		minVal := int64(1)
		for range nbDigits - 1 {
			minVal *= 10
		}
		return g.rng.IntRange(minVal, maxVal), nil
	}
	return g.rng.IntRange(0, maxVal), nil
}

// RandomFloat returns a random floating-point number using FakerPHP's default
// arguments (random decimal places 0..9, min 0, random max).
//
// PHP equivalent: Faker\Generator::randomFloat().
func (g *Generator) RandomFloat() float64 {
	decimals := g.RandomDigit()
	maxVal := float64(g.RandomNumber())
	return g.RandomFloatWith(decimals, 0, maxVal)
}

// RandomFloatWith returns a random floating-point number between min and max
// rounded to nbMaxDecimals decimal places, matching Faker\Core\Number::randomFloat
// (which draws via numberBetween(0, MTGetRandMax) / MTGetRandMax).
//
// PHP equivalent: Faker\Generator::randomFloat($nbMaxDecimals, $min, $max).
func (g *Generator) RandomFloatWith(nbMaxDecimals int, min, max float64) float64 {
	if min > max {
		min, max = max, min
	}
	raw := float64(g.rng.IntRange(0, MTGetRandMax)) / float64(MTGetRandMax)
	return phpRound(min+raw*(max-min), nbMaxDecimals)
}

// baseRandomFloat matches Faker\Provider\Base::randomFloat, which uses
// mt_rand() / mt_getrandmax() (NextInt31) rather than mt_rand(0, MTGetRandMax).
// Address::latitude/longitude and Color::rgbaCssColor inherit Base::randomFloat.
func (g *Generator) baseRandomFloat(nbMaxDecimals int, min, max float64) float64 {
	if min > max {
		min, max = max, min
	}
	raw := g.rng.Float64()
	return phpRound(min+raw*(max-min), nbMaxDecimals)
}

func phpRound(val float64, precision int) float64 {
	if precision <= 0 {
		return math.Round(val)
	}
	if precision > 15 {
		precision = 15
	}
	pow := math.Pow10(precision)
	return math.Round(val*pow) / pow
}

// Passthrough returns v unchanged.
//
// PHP equivalent: Faker\Provider\Base::passthrough.
func Passthrough[T any](v T) T {
	return v
}

// RandomLetter returns a random lowercase ASCII letter from 'a' to 'z'.
//
// PHP equivalent: Faker\Provider\Base::randomLetter.
func (g *Generator) RandomLetter() string {
	return string(byte(g.rng.IntRange(97, 122)))
}

// RandomASCII returns a random printable ASCII character from '!' (33) to '~' (126).
//
// PHP equivalent: Faker\Provider\Base::randomAscii.
func (g *Generator) RandomASCII() string {
	return string(byte(g.rng.IntRange(33, 126)))
}

// RandomElement returns a random element from items, or (zero, false) if items
// is empty.
//
// PHP equivalent: Faker\Provider\Base::randomElement.
func RandomElement[T any](g *Generator, items []T) (T, bool) {
	var zero T
	if len(items) == 0 {
		return zero, false
	}
	return items[int(g.rng.IntRange(0, int64(len(items)-1)))], true
}

// RandomKey returns a random key from an ordered slice of keys, or (zero, false)
// if keys is empty.
//
// PHP equivalent: Faker\Provider\Base::randomKey.
func RandomKey[K comparable](g *Generator, keys []K) (K, bool) {
	return RandomElement(g, keys)
}

func (g *Generator) pickString(items []string) string {
	if len(items) == 0 {
		return ""
	}
	return items[int(g.rng.IntRange(0, int64(len(items)-1)))]
}

// RandomElements returns a randomly ordered slice of count elements from items.
// If count < 0, a random count in [1, len(items)] is drawn (matching PHP's
// $count = null). If !allowDuplicates and count > len(items), returns
// [ErrInvalidArgument].
//
// PHP equivalent: Faker\Provider\Base::randomElements.
func RandomElements[T any](g *Generator, items []T, count int, allowDuplicates bool) ([]T, error) {
	n := len(items)
	if !allowDuplicates && count > n {
		return nil, fmt.Errorf("%w: cannot get %d elements, only %d in slice", ErrInvalidArgument, count, n)
	}
	if count < 0 {
		if n == 0 {
			return nil, nil
		}
		count = int(g.rng.IntRange(1, int64(n)))
	}
	if count == 0 {
		return []T{}, nil
	}
	if n == 0 {
		return nil, fmt.Errorf("%w: cannot pick from empty slice", ErrInvalidArgument)
	}
	if count > 1_000_000 {
		return nil, fmt.Errorf("%w: random element count exceeds 1000000", ErrInputTooLarge)
	}
	out := make([]T, 0, count)
	var seen map[int]struct{}
	if !allowDuplicates {
		seen = make(map[int]struct{}, count)
	}
	maxIdx := int64(n - 1)
	for len(out) < count {
		idx := int(g.rng.IntRange(0, maxIdx))
		if !allowDuplicates {
			if _, ok := seen[idx]; ok {
				continue
			}
			seen[idx] = struct{}{}
		}
		out = append(out, items[idx])
	}
	return out, nil
}

// ShuffleSlice returns a shuffled copy of items using FakerPHP's inside-out
// Fisher-Yates algorithm without mutating items.
//
// PHP equivalent: Faker\Provider\Base::shuffleArray.
func ShuffleSlice[T any](g *Generator, items []T) []T {
	out := make([]T, 0, len(items))
	for i, val := range items {
		var j int
		if i == 0 {
			j = 0
		} else {
			j = int(g.rng.IntRange(0, int64(i)))
		}
		if j == i {
			out = append(out, val)
		} else {
			out = append(out, out[j])
			out[j] = val
		}
	}
	return out
}

// ShuffleString returns a UTF-8 safe shuffled copy of s using FakerPHP's
// inside-out Fisher-Yates algorithm.
//
// PHP equivalent: Faker\Provider\Base::shuffleString.
func (g *Generator) ShuffleString(s string) string {
	return string(ShuffleSlice(g, []rune(s)))
}

// Numerify replaces every '#' with a random digit (0-9) and every '%' with a
// non-zero digit (1-9), matching PHP's batched 9-digit generation.
//
// PHP equivalent: Faker\Provider\Base::numerify.
func (g *Generator) Numerify(pattern string) (string, error) {
	if len(pattern) > g.maxPatternLen {
		return "", fmt.Errorf("%w: numerify pattern length %d exceeds limit %d", ErrInputTooLarge, len(pattern), g.maxPatternLen)
	}
	return g.numerifyUnchecked(pattern), nil
}

func (g *Generator) numerifyUnchecked(pattern string) string {
	buf := []byte(pattern)
	var hashPos []int
	for i, b := range buf {
		if b == '#' {
			hashPos = append(hashPos, i)
		}
	}
	if nb := len(hashPos); nb > 0 {
		// strlen((string) mt_getrandmax()) - 1 == 9
		const maxAtOnce = 9
		var digits strings.Builder
		digits.Grow(nb)
		for i := 0; i < nb; {
			size := min(nb-i, maxAtOnce)
			val, _ := g.RandomNumberWith(size, false)
			s := strconv.FormatInt(val, 10)
			for k := len(s); k < size; k++ {
				digits.WriteByte('0')
			}
			digits.WriteString(s)
			i += size
		}
		ds := digits.String()
		for i, pos := range hashPos {
			buf[pos] = ds[i]
		}
	}
	for i, b := range buf {
		if b == '%' {
			buf[i] = byte('0' + g.RandomDigitNotNull())
		}
	}
	return string(buf)
}

// Lexify replaces every '?' in pattern with a random lowercase ASCII letter.
//
// PHP equivalent: Faker\Provider\Base::lexify.
func (g *Generator) Lexify(pattern string) (string, error) {
	if len(pattern) > g.maxPatternLen {
		return "", fmt.Errorf("%w: lexify pattern length %d exceeds limit %d", ErrInputTooLarge, len(pattern), g.maxPatternLen)
	}
	return g.lexifyUnchecked(pattern), nil
}

func (g *Generator) lexifyUnchecked(pattern string) string {
	buf := []byte(pattern)
	for i, b := range buf {
		if b == '?' {
			buf[i] = byte(g.rng.IntRange(97, 122))
		}
	}
	return string(buf)
}

// Bothify replaces '*' with either '#' or '?', then runs [Generator.Numerify]
// and [Generator.Lexify].
//
// PHP equivalent: Faker\Provider\Base::bothify.
func (g *Generator) Bothify(pattern string) (string, error) {
	if len(pattern) > g.maxPatternLen {
		return "", fmt.Errorf("%w: bothify pattern length %d exceeds limit %d", ErrInputTooLarge, len(pattern), g.maxPatternLen)
	}
	return g.bothifyUnchecked(pattern), nil
}

func (g *Generator) bothifyUnchecked(pattern string) string {
	buf := []byte(pattern)
	for i, b := range buf {
		if b == '*' {
			if g.rng.IntRange(0, 1) == 1 {
				buf[i] = '#'
			} else {
				buf[i] = '?'
			}
		}
	}
	return g.lexifyUnchecked(g.numerifyUnchecked(string(buf)))
}

// Asciify replaces every '*' in pattern with a random printable ASCII character
// in [33, 126].
//
// PHP equivalent: Faker\Provider\Base::asciify.
func (g *Generator) Asciify(pattern string) (string, error) {
	if len(pattern) > g.maxPatternLen {
		return "", fmt.Errorf("%w: asciify pattern length %d exceeds limit %d", ErrInputTooLarge, len(pattern), g.maxPatternLen)
	}
	return g.asciifyUnchecked(pattern), nil
}

func (g *Generator) asciifyUnchecked(pattern string) string {
	buf := []byte(pattern)
	for i, b := range buf {
		if b == '*' {
			buf[i] = byte(g.rng.IntRange(33, 126))
		}
	}
	return string(buf)
}

// ToLower converts s to UTF-8 lowercase, matching Faker\Provider\Base::toLower.
func ToLower(s string) string {
	return strings.ToLower(s)
}

// ToUpper converts s to UTF-8 uppercase, matching Faker\Provider\Base::toUpper.
func ToUpper(s string) string {
	return strings.ToUpper(s)
}

var (
	reAnchorStart  = regexp.MustCompile(`^/?\^?`)
	reAnchorEnd    = regexp.MustCompile(`\$?/?$`)
	reSingleQuant  = regexp.MustCompile(`\{(\d+)\}`)
	reBracketQuant = regexp.MustCompile(`(\[[^\]]+\])\{(\d+),(\d+)\}`)
	reGroupQuant   = regexp.MustCompile(`(\([^\)]+\))\{(\d+),(\d+)\}`)
	reCharQuant    = regexp.MustCompile(`(\\.|.)\{(\d+),(\d+)\}`)
	reAltGroup     = regexp.MustCompile(`\((.*?)\)`)
	reCharClass    = regexp.MustCompile(`\[([^\]]+)\]`)
	reClassRange   = regexp.MustCompile(`([A-Za-z0-9_])-([A-Za-z0-9_])`)
	reWordEscape   = regexp.MustCompile(`\\w`)
	reDigitEscape  = regexp.MustCompile(`\\d`)
)

// Regexify transforms a basic regular expression into a random string matching
// the expression, reproducing Faker\Provider\Base::regexify with safety bounds
// on pattern length, quantifier size, and expanded output length.
//
// PHP equivalent: Faker\Provider\Base::regexify.
func (g *Generator) Regexify(pattern string) (string, error) {
	if len(pattern) > g.maxPatternLen {
		return "", fmt.Errorf("%w: regexify pattern length %d exceeds limit %d", ErrInputTooLarge, len(pattern), g.maxPatternLen)
	}

	s := reAnchorStart.ReplaceAllString(pattern, "")
	s = reAnchorEnd.ReplaceAllString(s, "")
	s = reSingleQuant.ReplaceAllString(s, "{$1,$1}")

	// Unescaped ? -> {0,1}
	s = replaceUnescapedChar(s, '?', "{0,1}")

	// PHP eagerly evaluates static::randomDigitNotNull() for * and + even if
	// the pattern contains neither character.
	starMax := g.RandomDigitNotNull()
	s = replaceUnescapedChar(s, '*', "{0,"+strconv.Itoa(starMax)+"}")
	plusMax := g.RandomDigitNotNull()
	s = replaceUnescapedChar(s, '+', "{1,"+strconv.Itoa(plusMax)+"}")

	var boundErr error
	expandQuant := func(re *regexp.Regexp, in string) string {
		if boundErr != nil {
			return in
		}
		var out strings.Builder
		last := 0
		for _, loc := range re.FindAllStringSubmatchIndex(in, -1) {
			out.WriteString(in[last:loc[0]])
			atom := in[loc[2]:loc[3]]
			lo, err1 := strconv.Atoi(in[loc[4]:loc[5]])
			hi, err2 := strconv.Atoi(in[loc[6]:loc[7]])
			if err1 != nil || err2 != nil || lo > g.maxRegexQuant || hi > g.maxRegexQuant {
				boundErr = fmt.Errorf("%w: regex quantifier exceeds limit %d", ErrInputTooLarge, g.maxRegexQuant)
				return ""
			}
			// PHP: Base::randomElement(range($lo, $hi))
			count := g.pickIntInRange(lo, hi)
			if out.Len()+len(atom)*count > g.maxRegexOutputLen {
				boundErr = fmt.Errorf("%w: regex expansion exceeds limit %d bytes", ErrInputTooLarge, g.maxRegexOutputLen)
				return ""
			}
			for range count {
				out.WriteString(atom)
			}
			last = loc[1]
		}
		out.WriteString(in[last:])
		if out.Len() > g.maxRegexOutputLen {
			boundErr = fmt.Errorf("%w: regex expansion exceeds limit %d bytes", ErrInputTooLarge, g.maxRegexOutputLen)
			return ""
		}
		return out.String()
	}

	s = expandQuant(reBracketQuant, s)
	s = expandQuant(reGroupQuant, s)
	s = expandQuant(reCharQuant, s)
	if boundErr != nil {
		return "", boundErr
	}

	// (this|that) -> random alternative
	s = replaceAllSubmatchFunc(reAltGroup, s, func(sub []string) string {
		inner := strings.NewReplacer("(", "", ")", "").Replace(sub[1])
		parts := strings.Split(inner, "|")
		return g.pickString(parts)
	})

	// Expand A-F inside [...]
	s = replaceAllSubmatchFunc(reCharClass, s, func(sub []string) string {
		expanded := replaceAllSubmatchFunc(reClassRange, sub[1], func(r []string) string {
			a, b := r[1][0], r[2][0]
			var bld strings.Builder
			if a <= b {
				for c := a; c <= b; c++ {
					bld.WriteByte(c)
				}
			} else {
				for c := a; ; c-- {
					bld.WriteByte(c)
					if c == b {
						break
					}
				}
			}
			return bld.String()
		})
		return "[" + expanded + "]"
	})

	// Pick one character from [...]
	s = replaceAllSubmatchFunc(reCharClass, s, func(sub []string) string {
		cleaned := stripSingleBackslashes(sub[1])
		if len(cleaned) == 0 {
			return ""
		}
		idx := int(g.rng.IntRange(0, int64(len(cleaned)-1)))
		ch := cleaned[idx : idx+1]
		if ch == "." {
			return `\.`
		}
		return ch
	})

	// Replace \w with randomLetter and \d with randomDigit
	s = reWordEscape.ReplaceAllStringFunc(s, func(string) string { return g.RandomLetter() })
	s = reDigitEscape.ReplaceAllStringFunc(s, func(string) string { return strconv.Itoa(g.RandomDigit()) })

	// Replace unescaped . with asciify('*'), doubling '\'
	s = replaceUnescapedDot(s, g)

	// Unescape remaining backslashes matching PHP
	s = strings.ReplaceAll(s, `\\`, `[:escaped_backslash:]`)
	s = strings.ReplaceAll(s, `\`, "")
	s = strings.ReplaceAll(s, `[:escaped_backslash:]`, `\`)

	if len(s) > g.maxRegexOutputLen {
		return "", fmt.Errorf("%w: regex output length %d exceeds limit %d", ErrInputTooLarge, len(s), g.maxRegexOutputLen)
	}
	return s, nil
}

func (g *Generator) pickIntInRange(a, b int) int {
	if a <= b {
		return a + int(g.rng.IntRange(0, int64(b-a)))
	}
	// PHP range($a, $b) when $a > $b counts downward [$a, $a-1, ..., $b].
	return a - int(g.rng.IntRange(0, int64(a-b)))
}

func replaceUnescapedChar(s string, target byte, repl string) string {
	var out strings.Builder
	out.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == target && (i == 0 || s[i-1] != '\\') {
			out.WriteString(repl)
		} else {
			out.WriteByte(s[i])
		}
	}
	return out.String()
}

func replaceUnescapedDot(s string, g *Generator) string {
	var out strings.Builder
	out.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '.' && (i == 0 || s[i-1] != '\\') {
			ch := g.RandomASCII()
			if ch == `\` {
				out.WriteString(`\\`)
			} else {
				out.WriteString(ch)
			}
		} else {
			out.WriteByte(s[i])
		}
	}
	return out.String()
}

// stripSingleBackslashes matches PHP's preg_replace('/\\(?!\\)/', ”, $s).
func stripSingleBackslashes(s string) string {
	var out strings.Builder
	out.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && (i+1 >= len(s) || s[i+1] != '\\') {
			continue
		}
		out.WriteByte(s[i])
	}
	return out.String()
}

func replaceAllSubmatchFunc(re *regexp.Regexp, s string, fn func([]string) string) string {
	var out strings.Builder
	last := 0
	for _, loc := range re.FindAllStringSubmatchIndex(s, -1) {
		out.WriteString(s[last:loc[0]])
		sub := make([]string, len(loc)/2)
		for i := range sub {
			if loc[2*i] >= 0 {
				sub[i] = s[loc[2*i]:loc[2*i+1]]
			}
		}
		out.WriteString(fn(sub))
		last = loc[1]
	}
	out.WriteString(s[last:])
	return out.String()
}
