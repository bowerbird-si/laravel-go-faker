package faker

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

var safeEmailDomains = []string{"example.com", "example.org", "example.net"}

// RFC 1918 private IPv4 ranges matching Faker\Provider\Internet::$localIpBlocks.
var localIPv4Blocks = [3][2]int64{
	{167772160, 184549375},   // 10.0.0.0 - 10.255.255.255
	{2886729728, 2887778303}, // 172.16.0.0 - 172.31.255.255
	{3232235520, 3232301055}, // 192.168.0.0 - 192.168.255.255
}

// Email returns a random email address.
//
// PHP equivalent: Faker\Provider\Internet::email.
func (g *Generator) Email() string {
	format := g.pickString(g.loc.emailFormats)
	res, err := g.Parse(format)
	if err != nil {
		return format
	}
	return res
}

// SafeEmail returns a random email address at a reserved RFC 2606 example
// domain (example.com, example.org, or example.net).
//
// PHP equivalent: Faker\Provider\Internet::safeEmail.
func (g *Generator) SafeEmail() string {
	return stripWhitespace(g.UserName() + "@" + g.SafeEmailDomain())
}

// FreeEmail returns a random email address at a free email domain.
//
// PHP equivalent: Faker\Provider\Internet::freeEmail.
func (g *Generator) FreeEmail() string {
	return stripWhitespace(g.UserName() + "@" + g.FreeEmailDomain())
}

// CompanyEmail returns a random email address at a generated domain name.
//
// PHP equivalent: Faker\Provider\Internet::companyEmail.
func (g *Generator) CompanyEmail() string {
	return stripWhitespace(g.UserName() + "@" + g.DomainName())
}

// FreeEmailDomain returns a random free email domain for the active locale.
//
// PHP equivalent: Faker\Provider\Internet::freeEmailDomain.
func (g *Generator) FreeEmailDomain() string {
	return g.pickString(g.loc.freeEmailDomain)
}

// SafeEmailDomain returns one of "example.com", "example.org", or "example.net".
//
// PHP equivalent: Faker\Provider\Internet::safeEmailDomain.
func (g *Generator) SafeEmailDomain() string {
	return g.pickString(safeEmailDomains)
}

// UserName returns a random ASCII username derived from locale names.
//
// PHP equivalent: Faker\Provider\Internet::userName.
func (g *Generator) UserName() string {
	format := g.pickString(g.loc.userNameFormats)
	parsed, err := g.Parse(format)
	if err != nil {
		parsed = format
	}
	username := g.bothifyUnchecked(parsed)
	username = strings.ToLower(g.transliterate(username))
	username = strings.ReplaceAll(username, "..", ".")
	username = strings.TrimRight(username, ".")
	return username
}

// Password returns a random printable ASCII password whose length is drawn
// from [minLength, maxLength] (default 6..20).
//
// PHP equivalent: Faker\Provider\Internet::password.
func (g *Generator) Password(minMax ...int) (string, error) {
	minLen, maxLen := 6, 20
	if len(minMax) >= 1 {
		minLen = minMax[0]
	}
	if len(minMax) >= 2 {
		maxLen = minMax[1]
	}
	if minLen < 0 || maxLen < 0 {
		return "", fmt.Errorf("%w: password lengths must be non-negative", ErrInvalidArgument)
	}
	if minLen > g.maxPatternLen || maxLen > g.maxPatternLen {
		return "", fmt.Errorf("%w: password length exceeds limit %d", ErrInputTooLarge, g.maxPatternLen)
	}
	n := int(g.rng.IntRange(int64(minLen), int64(maxLen)))
	return g.asciifyUnchecked(strings.Repeat("*", n)), nil
}

// DomainName returns a random domain name ("<domainWord>.<tld>").
//
// PHP equivalent: Faker\Provider\Internet::domainName.
func (g *Generator) DomainName() string {
	return g.DomainWord() + "." + g.TLD()
}

// DomainWord returns a transliterated lowercase last name suitable as a DNS
// label.
//
// PHP equivalent: Faker\Provider\Internet::domainWord.
func (g *Generator) DomainWord() string {
	last := g.LastName()
	last = strings.ToLower(g.transliterate(last))
	return strings.TrimRight(last, ".")
}

// TLD returns a random top-level domain for the active locale.
//
// PHP equivalent: Faker\Provider\Internet::tld.
func (g *Generator) TLD() string {
	return g.pickString(g.loc.tld)
}

// URL returns a random HTTP or HTTPS URL.
//
// PHP equivalent: Faker\Provider\Internet::url.
func (g *Generator) URL() string {
	format := g.pickString(g.loc.urlFormats)
	res, err := g.Parse(format)
	if err != nil {
		return format
	}
	return res
}

// Slug returns a hyphen-separated slug of around nbWords lorem words (default
// 6, variable length enabled).
//
// PHP equivalent: Faker\Provider\Internet::slug($nbWords, true).
func (g *Generator) Slug(nbWords ...int) string {
	n := 6
	if len(nbWords) > 0 {
		n = nbWords[0]
	}
	return g.SlugWith(n, true)
}

// SlugWith returns a hyphen-separated slug of nbWords lorem words.
//
// PHP equivalent: Faker\Provider\Internet::slug($nbWords, $variableNbWords).
func (g *Generator) SlugWith(nbWords int, variableNbWords bool) string {
	if nbWords <= 0 {
		return ""
	}
	if variableNbWords {
		nbWords = g.randomizeNbElements(nbWords)
	}
	return strings.Join(g.Words(nbWords), "-")
}

// IPv4 returns a random IPv4 address.
//
// PHP equivalent: Faker\Provider\Internet::ipv4.
func (g *Generator) IPv4() string {
	var raw int64
	if g.Boolean() {
		raw = g.rng.IntRange(-2147483648, -2)
	} else {
		raw = g.rng.IntRange(16777216, 2147483647)
	}
	return longToIPv4(uint32(raw))
}

// IPv6 returns a random IPv6 address (8 colon-separated lowercase hex groups).
//
// PHP equivalent: Faker\Provider\Internet::ipv6.
func (g *Generator) IPv6() string {
	var parts [8]string
	for i := range 8 {
		parts[i] = strconv.FormatInt(g.rng.IntRange(0, 65535), 16)
	}
	return strings.Join(parts[:], ":")
}

// LocalIPv4 returns a random RFC 1918 private IPv4 address.
//
// PHP equivalent: Faker\Provider\Internet::localIpv4.
func (g *Generator) LocalIPv4() string {
	block := localIPv4Blocks[int(g.rng.IntRange(0, int64(len(localIPv4Blocks)-1)))]
	return longToIPv4(uint32(g.rng.IntRange(block[0], block[1])))
}

// MACAddress returns a random uppercase colon-delimited MAC address.
//
// PHP equivalent: Faker\Provider\Internet::macAddress.
func (g *Generator) MACAddress() string {
	var b [6]byte
	for i := range 6 {
		b[i] = byte(g.rng.IntRange(0, 0xff))
	}
	return fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X", b[0], b[1], b[2], b[3], b[4], b[5])
}

func longToIPv4(u uint32) string {
	return fmt.Sprintf("%d.%d.%d.%d", byte(u>>24), byte(u>>16), byte(u>>8), byte(u))
}

func stripWhitespace(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if !unicode.IsSpace(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (g *Generator) transliterate(s string) string {
	ascii := true
	for i := range len(s) {
		c := s[i]
		if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '.') {
			ascii = false
			break
		}
	}
	if ascii {
		return s
	}

	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if g.useIntlTranslit {
			if repl, ok := intlTranslitTable[r]; ok {
				b.WriteString(repl)
				continue
			}
		}
		if repl, ok := fallbackTranslitTable[r]; ok {
			b.WriteString(repl)
			continue
		}
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '.' {
			b.WriteRune(r)
		}
	}
	// Final filter: keep only [A-Za-z0-9_.]
	raw := b.String()
	var out strings.Builder
	out.Grow(len(raw))
	for i := range len(raw) {
		c := raw[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '.' {
			out.WriteByte(c)
		}
	}
	return out.String()
}

// intlTranslitTable captures differences where PHP ext-intl's
// "Any-Latin; Latin-ASCII; NFD; [:Nonspacing Mark:] Remove; NFC;"
// differs from Faker\Provider\Internet::toAscii.
var intlTranslitTable = map[rune]string{
	'ß': "ss",
	'ẞ': "SS",
	'æ': "ae",
	'Æ': "AE",
	'œ': "oe",
	'Œ': "OE",
	'ĳ': "ij",
	'Ĳ': "IJ",
	'þ': "th",
	'Þ': "TH",
	'ø': "o",
	'Ø': "O",
}

// Provenance: transliteration table translated from fakerphp/faker v1.24.1
// (src/Faker/Provider/Internet.php), MIT License.
var fallbackTranslitTable = map[rune]string{
	'Ĳ': "I", 'Ö': "O", 'Œ': "O", 'Ü': "U", 'ä': "a", 'æ': "a",
	'ĳ': "i", 'ö': "o", 'œ': "o", 'ü': "u", 'ß': "s", 'ſ': "s",
	'À': "A", 'Á': "A", 'Â': "A", 'Ã': "A", 'Ä': "A", 'Å': "A",
	'Æ': "A", 'Ā': "A", 'Ą': "A", 'Ă': "A", 'Ç': "C", 'Ć': "C",
	'Č': "C", 'Ĉ': "C", 'Ċ': "C", 'Ď': "D", 'Đ': "D", 'È': "E",
	'É': "E", 'Ê': "E", 'Ë': "E", 'Ē': "E", 'Ę': "E", 'Ě': "E",
	'Ĕ': "E", 'Ė': "E", 'Ĝ': "G", 'Ğ': "G", 'Ġ': "G", 'Ģ': "G",
	'Ĥ': "H", 'Ħ': "H", 'Ì': "I", 'Í': "I", 'Î': "I", 'Ï': "I",
	'Ī': "I", 'Ĩ': "I", 'Ĭ': "I", 'Į': "I", 'İ': "I", 'Ĵ': "J",
	'Ķ': "K", 'Ľ': "K", 'Ĺ': "K", 'Ļ': "K", 'Ŀ': "K", 'Ł': "L",
	'Ñ': "N", 'Ń': "N", 'Ň': "N", 'Ņ': "N", 'Ŋ': "N", 'Ò': "O",
	'Ó': "O", 'Ô': "O", 'Õ': "O", 'Ø': "O", 'Ō': "O", 'Ő': "O",
	'Ŏ': "O", 'Ŕ': "R", 'Ř': "R", 'Ŗ': "R", 'Ś': "S", 'Ş': "S",
	'Ŝ': "S", 'Ș': "S", 'Š': "S", 'Ť': "T", 'Ţ': "T", 'Ŧ': "T",
	'Ț': "T", 'Ù': "U", 'Ú': "U", 'Û': "U", 'Ū': "U", 'Ů': "U",
	'Ű': "U", 'Ŭ': "U", 'Ũ': "U", 'Ų': "U", 'Ŵ': "W", 'Ŷ': "Y",
	'Ÿ': "Y", 'Ý': "Y", 'Ź': "Z", 'Ż': "Z", 'Ž': "Z", 'à': "a",
	'á': "a", 'â': "a", 'ã': "a", 'ā': "a", 'ą': "a", 'ă': "a",
	'å': "a", 'ç': "c", 'ć': "c", 'č': "c", 'ĉ': "c", 'ċ': "c",
	'ď': "d", 'đ': "d", 'è': "e", 'é': "e", 'ê': "e", 'ë': "e",
	'ē': "e", 'ę': "e", 'ě': "e", 'ĕ': "e", 'ė': "e", 'ƒ': "f",
	'ĝ': "g", 'ğ': "g", 'ġ': "g", 'ģ': "g", 'ĥ': "h", 'ħ': "h",
	'ì': "i", 'í': "i", 'î': "i", 'ï': "i", 'ī': "i", 'ĩ': "i",
	'ĭ': "i", 'į': "i", 'ı': "i", 'ĵ': "j", 'ķ': "k", 'ĸ': "k",
	'ł': "l", 'ľ': "l", 'ĺ': "l", 'ļ': "l", 'ŀ': "l", 'ñ': "n",
	'ń': "n", 'ň': "n", 'ņ': "n", 'ŉ': "n", 'ŋ': "n", 'ò': "o",
	'ó': "o", 'ô': "o", 'õ': "o", 'ø': "o", 'ō': "o", 'ő': "o",
	'ŏ': "o", 'ŕ': "r", 'ř': "r", 'ŗ': "r", 'ś': "s", 'š': "s",
	'ť': "t", 'ù': "u", 'ú': "u", 'û': "u", 'ū': "u", 'ů': "u",
	'ű': "u", 'ŭ': "u", 'ũ': "u", 'ų': "u", 'ŵ': "w", 'ÿ': "y",
	'ý': "y", 'ŷ': "y", 'ż': "z", 'ź': "z", 'ž': "z", 'ð': "d",
	'Ð': "D", 'þ': "t", 'Þ': "T", 'ş': "s", 'ţ': "t", 'ș': "s", 'ț': "t",
}
