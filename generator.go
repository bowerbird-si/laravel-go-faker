package faker

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Security and resource limits enforced by [Generator] to prevent unbounded
// loops or excessive memory allocation on untrusted pattern inputs.
const (
	// DefaultMaxRetries is the default retry cap for Unique and Valid modifiers,
	// matching FakerPHP's 10000 default.
	DefaultMaxRetries = 10000

	// MaxAllowedRetries is the hard upper bound on Unique/Valid retry counts.
	MaxAllowedRetries = 1_000_000

	// DefaultMaxPatternLength caps pattern lengths passed to Numerify, Lexify,
	// Bothify, Asciify, Regexify, and Parse.
	DefaultMaxPatternLength = 4096

	// DefaultMaxRegexOutputLength caps the length of strings produced by Regexify.
	DefaultMaxRegexOutputLength = 16384

	// DefaultMaxRegexQuantifier caps any single {m,n} repetition count in Regexify.
	DefaultMaxRegexQuantifier = 1024

	// MaxParseDepth caps recursive {{ token }} expansion in Parse.
	MaxParseDepth = 16

	// MaxLoremCount caps item counts in Words, Sentences, and Paragraphs.
	MaxLoremCount = 10000

	// MaxTextChars caps character limits in Text and RealText.
	MaxTextChars = 1_000_000

	// MaxHTMLDepth caps tree depth in RandomHTML.
	MaxHTMLDepth = 16

	// MaxHTMLWidth caps sibling width in RandomHTML.
	MaxHTMLWidth = 32
)

// Option configures a [Generator] created with [New].
type Option func(*generatorConfig)

type generatorConfig struct {
	locale            string
	hasSeed           bool
	seed              int64
	clock             func() time.Time
	timezone          *time.Location
	timezoneName      string
	maxPatternLen     int
	maxRegexOutputLen int
	maxRegexQuant     int
	useIntlTranslit   bool
}

// WithLocale sets the generator's locale (default [DefaultLocale], "en_US").
// Passing an unsupported locale causes [New] to return [ErrUnknownLocale].
func WithLocale(locale string) Option {
	return func(c *generatorConfig) {
		c.locale = locale
	}
}

// WithSeed initializes the generator's [MT19937] RNG with seed for
// deterministic output matching PHP's $faker->seed($seed).
func WithSeed(seed int64) Option {
	return func(c *generatorConfig) {
		c.hasSeed = true
		c.seed = seed
	}
}

// WithClock overrides the current time source used by DateTime, Payment, and
// UserAgent methods. Defaults to [time.Now].
func WithClock(clock func() time.Time) Option {
	return func(c *generatorConfig) {
		c.clock = clock
	}
}

// WithTimezone sets the generator's default timezone location for DateTime
// methods. Defaults to [time.UTC].
func WithTimezone(loc *time.Location) Option {
	return func(c *generatorConfig) {
		if loc != nil {
			c.timezone = loc
			c.timezoneName = loc.String()
		}
	}
}

// WithMaxPatternLength sets the maximum accepted pattern length for Numerify,
// Lexify, Bothify, Asciify, Regexify, and Parse. Values <= 0 are ignored.
func WithMaxPatternLength(n int) Option {
	return func(c *generatorConfig) {
		if n > 0 {
			c.maxPatternLen = n
		}
	}
}

// WithMaxRegexOutputLength sets the maximum expanded output length allowed in
// [Generator.Regexify]. Values <= 0 are ignored.
func WithMaxRegexOutputLength(n int) Option {
	return func(c *generatorConfig) {
		if n > 0 {
			c.maxRegexOutputLen = n
		}
	}
}

// WithIntlTransliteration controls whether [Generator.UserName] and
// [Generator.DomainWord] use ICU Latin-ASCII transliteration rules (matching
// PHP with ext-intl enabled) or Faker's built-in ASCII table (matching PHP
// without ext-intl, the default for deterministic cross-platform output).
func WithIntlTransliteration(enabled bool) Option {
	return func(c *generatorConfig) {
		c.useIntlTranslit = enabled
	}
}

// Generator produces deterministic fake data matching fakerphp/faker v1.24.1.
//
// A Generator is not safe for concurrent use without external synchronization;
// create one Generator per goroutine or guard access with a mutex.
//
// PHP equivalent: Faker\Generator and Faker\Factory::create.
type Generator struct {
	rng               *MT19937
	loc               *localeData
	clock             func() time.Time
	defaultTZ         *time.Location
	defaultTZName     string
	customFormatters  map[string]func(*Generator) (string, error)
	uniqueGen         *UniqueGenerator
	markovCache       map[int]*markovTable
	explodedText      []string
	maxPatternLen     int
	maxRegexOutputLen int
	maxRegexQuant     int
	useIntlTranslit   bool
	parseDepth        int
}

// New constructs a new [Generator] with the given options. By default it uses
// [DefaultLocale] ("en_US"), a cryptographically random initial MT19937 seed,
// [time.Now], and [time.UTC].
//
// PHP equivalent: Faker\Factory::create($locale).
func New(opts ...Option) (*Generator, error) {
	cfg := generatorConfig{
		locale:            DefaultLocale,
		clock:             time.Now,
		timezone:          time.UTC,
		timezoneName:      "",
		maxPatternLen:     DefaultMaxPatternLength,
		maxRegexOutputLen: DefaultMaxRegexOutputLength,
		maxRegexQuant:     DefaultMaxRegexQuantifier,
		useIntlTranslit:   false,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if cfg.locale == "" {
		cfg.locale = DefaultLocale
	}
	loc, ok := resolveLocale(cfg.locale)
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownLocale, cfg.locale)
	}
	var rng *MT19937
	if cfg.hasSeed {
		rng = NewMT19937(cfg.seed)
	} else {
		rng = NewRandomMT19937()
	}
	clock := cfg.clock
	if clock == nil {
		clock = time.Now
	}
	tz := cfg.timezone
	if tz == nil {
		tz = time.UTC
	}
	return &Generator{
		rng:               rng,
		loc:               loc,
		clock:             clock,
		defaultTZ:         tz,
		defaultTZName:     cfg.timezoneName,
		customFormatters:  map[string]func(*Generator) (string, error){},
		markovCache:       map[int]*markovTable{},
		maxPatternLen:     cfg.maxPatternLen,
		maxRegexOutputLen: cfg.maxRegexOutputLen,
		maxRegexQuant:     cfg.maxRegexQuant,
		useIntlTranslit:   cfg.useIntlTranslit,
	}, nil
}

// Seed re-seeds the generator's MT19937 PRNG with seed for reproducible output.
//
// PHP equivalent: Faker\Generator::seed($seed).
func (g *Generator) Seed(seed int64) {
	g.rng.Seed(seed)
}

// SeedRandom re-seeds the generator's MT19937 PRNG from crypto/rand.
//
// PHP equivalent: Faker\Generator::seed(null).
func (g *Generator) SeedRandom() {
	g.rng.SeedRandom()
}

// Locale returns the generator's active locale code (for example "en_US").
func (g *Generator) Locale() string {
	return g.loc.code
}

// RNG returns the generator's underlying [MT19937] PRNG.
func (g *Generator) RNG() *MT19937 {
	return g.rng
}

// now returns the current time from the generator's clock.
func (g *Generator) now() time.Time {
	if g.clock != nil {
		return g.clock()
	}
	return time.Now()
}

// AddFormatter registers a custom string formatter callable by [Generator.Format]
// and [Generator.Parse].
//
// PHP equivalent: Faker\Generator::addProvider.
func (g *Generator) AddFormatter(name string, fn func(*Generator) (string, error)) {
	if name == "" || fn == nil {
		return
	}
	g.customFormatters[name] = fn
}

var parseTokenRe = regexp.MustCompile(`\{\{\s?(\w+)\s?\}\}`)

// Parse replaces {{ tokenName }} placeholders in template with the output of
// [Generator.Format] for each token.
//
// PHP equivalent: Faker\Generator::parse.
func (g *Generator) Parse(template string) (string, error) {
	if len(template) > g.maxPatternLen {
		return "", fmt.Errorf("%w: parse template length %d exceeds limit %d", ErrInputTooLarge, len(template), g.maxPatternLen)
	}
	if g.parseDepth >= MaxParseDepth {
		return "", fmt.Errorf("%w: parse nesting depth exceeded %d", ErrInputTooLarge, MaxParseDepth)
	}
	g.parseDepth++
	defer func() { g.parseDepth-- }()

	var out strings.Builder
	out.Grow(len(template))
	last := 0
	for _, loc := range parseTokenRe.FindAllStringSubmatchIndex(template, -1) {
		out.WriteString(template[last:loc[0]])
		token := template[loc[2]:loc[3]]
		val, err := g.Format(token)
		if err != nil {
			return "", err
		}
		out.WriteString(val)
		last = loc[1]
	}
	out.WriteString(template[last:])
	return out.String(), nil
}

// Format invokes a named formatter (matching PHP's camelCase formatter names
// such as "firstName", "lastName", "city", "email", "uuid", etc.).
//
// PHP equivalent: Faker\Generator::format.
func (g *Generator) Format(name string) (string, error) {
	if fn, ok := g.customFormatters[name]; ok {
		return fn(g)
	}
	switch name {
	// Person
	case "name":
		return g.Name(), nil
	case "firstName":
		return g.FirstName(), nil
	case "firstNameMale":
		return g.FirstNameMale(), nil
	case "firstNameFemale":
		return g.FirstNameFemale(), nil
	case "lastName":
		return g.LastName(), nil
	case "title":
		return g.Title(), nil
	case "titleMale":
		return g.TitleMale(), nil
	case "titleFemale":
		return g.TitleFemale(), nil
	case "suffix":
		return g.Suffix(), nil
	case "prefix":
		return g.Prefix(), nil
	case "ssn":
		return g.SSN()
	case "nino":
		return g.NINO()
	case "idNumber":
		return g.IDNumber()
	case "rrn":
		return g.RRN()
	case "nir":
		return g.NIR()

	// Address
	case "cityPrefix":
		return g.CityPrefix(), nil
	case "citySuffix":
		return g.CitySuffix(), nil
	case "cityName":
		return g.CityName(), nil
	case "streetPrefix":
		return g.StreetPrefix(), nil
	case "streetSuffix":
		return g.StreetSuffix(), nil
	case "streetSuffixShort":
		return g.StreetSuffixShort(), nil
	case "streetSuffixLong":
		return g.StreetSuffixLong(), nil
	case "buildingNumber":
		return g.BuildingNumber(), nil
	case "secondaryAddress":
		return g.SecondaryAddress(), nil
	case "city":
		return g.City(), nil
	case "streetName":
		return g.StreetName(), nil
	case "streetAddress":
		return g.StreetAddress(), nil
	case "postcode":
		return g.Postcode(), nil
	case "state":
		return g.State(), nil
	case "stateAbbr":
		return g.StateAbbr(), nil
	case "county":
		return g.County(), nil
	case "region":
		return g.Region(), nil
	case "province":
		return g.Province(), nil
	case "departmentName":
		return g.DepartmentName(), nil
	case "departmentNumber":
		return g.DepartmentNumber(), nil
	case "address":
		return g.Address(), nil
	case "country":
		return g.Country(), nil

	// PhoneNumber
	case "phoneNumber":
		return g.PhoneNumber(), nil
	case "e164PhoneNumber":
		return g.E164PhoneNumber(), nil
	case "imei":
		return g.IMEI(), nil
	case "mobileNumber":
		return g.MobileNumber(), nil
	case "tollFreePhoneNumber":
		return g.TollFreePhoneNumber(), nil
	case "tollFreeAreaCode":
		return g.TollFreeAreaCode(), nil
	case "phoneNumberWithExtension":
		return g.PhoneNumberWithExtension(), nil
	case "areaCode":
		return g.AreaCode(), nil
	case "exchangeCode":
		return g.ExchangeCode(), nil
	case "mobileCode":
		return g.MobileCode(), nil
	case "serviceNumber":
		return g.ServiceNumber(), nil
	case "phoneNumber06":
		return g.PhoneNumber06(), nil
	case "phoneNumber06WithSeparator":
		return g.PhoneNumber06WithSeparator(), nil
	case "phoneNumber07":
		return g.PhoneNumber07(), nil
	case "phoneNumber07WithSeparator":
		return g.PhoneNumber07WithSeparator(), nil
	case "phoneNumber08":
		return g.PhoneNumber08(), nil
	case "phoneNumber08WithSeparator":
		return g.PhoneNumber08WithSeparator(), nil

	// Company
	case "company":
		return g.Company(), nil
	case "companySuffix":
		return g.CompanySuffix(), nil
	case "jobTitle":
		return g.JobTitle(), nil
	case "catchPhrase":
		return g.CatchPhrase(), nil
	case "catchPhraseNoun":
		return g.CatchPhraseNoun(), nil
	case "catchPhraseAttribute":
		return g.CatchPhraseAttribute(), nil
	case "catchPhraseVerb":
		return g.CatchPhraseVerb(), nil
	case "bs":
		return g.BS(), nil
	case "ein":
		return g.EIN()
	case "vat":
		return g.VAT()
	case "btw":
		return g.BTW()
	case "siret":
		return g.SIRET(true)
	case "siren":
		return g.SIREN(true)

	// Internet
	case "email":
		return g.Email(), nil
	case "safeEmail":
		return g.SafeEmail(), nil
	case "freeEmail":
		return g.FreeEmail(), nil
	case "companyEmail":
		return g.CompanyEmail(), nil
	case "freeEmailDomain":
		return g.FreeEmailDomain(), nil
	case "safeEmailDomain":
		return g.SafeEmailDomain(), nil
	case "userName":
		return g.UserName(), nil
	case "password":
		return g.Password()
	case "domainName":
		return g.DomainName(), nil
	case "domainWord":
		return g.DomainWord(), nil
	case "tld":
		return g.TLD(), nil
	case "url":
		return g.URL(), nil
	case "slug":
		return g.Slug(), nil
	case "ipv4":
		return g.IPv4(), nil
	case "ipv6":
		return g.IPv6(), nil
	case "localIpv4":
		return g.LocalIPv4(), nil
	case "macAddress":
		return g.MACAddress(), nil

	// Lorem
	case "word":
		return g.Word(), nil
	case "sentence":
		return g.Sentence(), nil
	case "paragraph":
		return g.Paragraph(), nil
	case "text":
		return g.Text()

	// Color
	case "hexColor":
		return g.HexColor(), nil
	case "safeHexColor":
		return g.SafeHexColor(), nil
	case "rgbColor":
		return g.RGBColor(), nil
	case "rgbCssColor":
		return g.RGBCSSColor(), nil
	case "rgbaCssColor":
		return g.RGBACSSColor(), nil
	case "safeColorName":
		return g.SafeColorName(), nil
	case "colorName":
		return g.ColorName(), nil
	case "hslColor":
		return g.HSLColor(), nil

	// File
	case "mimeType":
		return g.MimeType(), nil
	case "fileExtension":
		return g.FileExtension(), nil

	// Barcode
	case "ean13":
		return g.EAN13(), nil
	case "ean8":
		return g.EAN8(), nil
	case "isbn10":
		return g.ISBN10(), nil
	case "isbn13":
		return g.ISBN13(), nil

	// Payment
	case "creditCardType":
		return g.CreditCardType(), nil
	case "creditCardNumber":
		return g.CreditCardNumber()
	case "creditCardExpirationDateString":
		return g.CreditCardExpirationDateString(true, ""), nil
	case "iban":
		return g.IBAN()
	case "swiftBicNumber":
		return g.SwiftBICNumber(), nil
	case "bankAccountNumber":
		return g.BankAccountNumber()
	case "bankRoutingNumber":
		return g.BankRoutingNumber()
	case "bank":
		return g.Bank()

	// Misc / UUID / Medical / Version / DateTime / Text / UserAgent / Image
	case "uuid", "uuid3":
		return g.UUID(), nil
	case "md5":
		return g.MD5(), nil
	case "sha1":
		return g.SHA1(), nil
	case "sha256":
		return g.SHA256(), nil
	case "locale":
		return g.LocaleCode(), nil
	case "countryCode":
		return g.CountryCode(), nil
	case "countryISOAlpha3":
		return g.CountryISOAlpha3(), nil
	case "languageCode":
		return g.LanguageCode(), nil
	case "currencyCode":
		return g.CurrencyCode(), nil
	case "emoji":
		return g.Emoji(), nil
	case "bloodType":
		return g.BloodType(), nil
	case "bloodRh":
		return g.BloodRh(), nil
	case "bloodGroup":
		return g.BloodGroup(), nil
	case "semver":
		return g.Semver(false, false), nil
	case "century":
		return g.Century(), nil
	case "amPm":
		return g.AMPM(), nil
	case "dayOfMonth":
		return g.DayOfMonth(), nil
	case "dayOfWeek":
		return g.DayOfWeek(), nil
	case "month":
		return g.Month(), nil
	case "monthName":
		return g.MonthName(), nil
	case "year":
		return g.Year(), nil
	case "iso8601":
		return g.ISO8601(), nil
	case "date":
		return g.Date("Y-m-d"), nil
	case "time":
		return g.Time("H:i:s"), nil
	case "timezone":
		return g.Timezone()
	case "realText":
		return g.RealText()
	case "userAgent":
		return g.UserAgent(), nil
	case "chrome":
		return g.Chrome(), nil
	case "msedge":
		return g.MSEdge(), nil
	case "firefox":
		return g.Firefox(), nil
	case "safari":
		return g.Safari(), nil
	case "opera":
		return g.Opera(), nil
	case "internetExplorer":
		return g.InternetExplorer(), nil
	case "windowsPlatformToken":
		return g.WindowsPlatformToken(), nil
	case "macPlatformToken":
		return g.MacPlatformToken(), nil
	case "iosMobileToken":
		return g.IOSMobileToken(), nil
	case "linuxPlatformToken":
		return g.LinuxPlatformToken(), nil
	case "macProcessor":
		return g.MacProcessor(), nil
	case "linuxProcessor":
		return g.LinuxProcessor(), nil
	case "imageUrl":
		return g.ImageURL()
	case "randomHtml":
		return g.RandomHTML(4, 4)
	case "randomLetter":
		return g.RandomLetter(), nil
	case "randomAscii":
		return g.RandomASCII(), nil
	default:
		return "", fmt.Errorf("%w: %q", ErrUnknownFormatter, name)
	}
}

// --- Modifiers: Unique, Optional, Valid ---

// UniqueOption configures [Generator.Unique].
type UniqueOption func(*uniqueConfig)

type uniqueConfig struct {
	reset      bool
	maxRetries int
	hasRetries bool
}

// WithUniqueReset clears the previously seen unique values on the generator.
func WithUniqueReset() UniqueOption {
	return func(c *uniqueConfig) {
		c.reset = true
	}
}

// WithUniqueMaxRetries sets the maximum number of generation attempts before
// returning [ErrOverflow]. Must be in [1, MaxAllowedRetries].
func WithUniqueMaxRetries(n int) UniqueOption {
	return func(c *uniqueConfig) {
		c.maxRetries = n
		c.hasRetries = true
	}
}

// UniqueGenerator wraps a [Generator] to return values that have not yet been
// returned for a given formatter key, failing with [ErrOverflow] after
// maxRetries attempts.
//
// PHP equivalent: Faker\UniqueGenerator.
type UniqueGenerator struct {
	g          *Generator
	maxRetries int
	seen       map[string]map[string]struct{}
}

// Unique returns the generator's [UniqueGenerator]. Seen values persist across
// calls to Unique until [WithUniqueReset] is passed, matching PHP's
// $faker->unique($reset = false, $maxRetries = 10000).
//
// PHP equivalent: Faker\Generator::unique.
func (g *Generator) Unique(opts ...UniqueOption) *UniqueGenerator {
	var cfg uniqueConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if cfg.reset || g.uniqueGen == nil {
		retries := DefaultMaxRetries
		if cfg.hasRetries {
			retries = cfg.maxRetries
		}
		g.uniqueGen = &UniqueGenerator{
			g:          g,
			maxRetries: retries,
			seen:       map[string]map[string]struct{}{},
		}
		return g.uniqueGen
	}
	if cfg.hasRetries {
		g.uniqueGen.maxRetries = cfg.maxRetries
	}
	return g.uniqueGen
}

// Reset clears all recorded unique values across every formatter key.
func (u *UniqueGenerator) Reset() {
	clear(u.seen)
}

func (u *UniqueGenerator) validateRetries() error {
	if u.maxRetries <= 0 {
		return fmt.Errorf("%w: maxRetries must be positive, got %d", ErrInvalidArgument, u.maxRetries)
	}
	if u.maxRetries > MaxAllowedRetries {
		return fmt.Errorf("%w: maxRetries %d exceeds limit %d", ErrInputTooLarge, u.maxRetries, MaxAllowedRetries)
	}
	return nil
}

// UniqueCall invokes fn repeatedly until it returns a value not previously seen
// under key, or returns [ErrOverflow] after u's maxRetries limit.
func UniqueCall[T comparable](u *UniqueGenerator, key string, fn func() (T, error)) (T, error) {
	var zero T
	if err := u.validateRetries(); err != nil {
		return zero, err
	}
	bucket := u.seen[key]
	if bucket == nil {
		bucket = map[string]struct{}{}
		u.seen[key] = bucket
	}
	for i := 1; i <= u.maxRetries; i++ {
		val, err := fn()
		if err != nil {
			return zero, err
		}
		serialized := fmt.Sprintf("%T:%v", val, val)
		if _, exists := bucket[serialized]; !exists {
			bucket[serialized] = struct{}{}
			return val, nil
		}
	}
	return zero, fmt.Errorf("%w: maximum retries of %d reached without finding a unique value for %q", ErrOverflow, u.maxRetries, key)
}

// Format invokes [Generator.Format] uniquely for name.
func (u *UniqueGenerator) Format(name string) (string, error) {
	return UniqueCall(u, name, func() (string, error) { return u.g.Format(name) })
}

// RandomDigit returns a unique digit in [0, 9].
func (u *UniqueGenerator) RandomDigit() (int, error) {
	return UniqueCall(u, "randomDigit", func() (int, error) { return u.g.RandomDigit(), nil })
}

// NumberBetween returns a unique integer in [min, max].
func (u *UniqueGenerator) NumberBetween(min, max int64) (int64, error) {
	return UniqueCall(u, "numberBetween", func() (int64, error) { return u.g.NumberBetween(min, max), nil })
}

// Word returns a unique lorem ipsum word.
func (u *UniqueGenerator) Word() (string, error) {
	return UniqueCall(u, "word", func() (string, error) { return u.g.Word(), nil })
}

// Name returns a unique full name.
func (u *UniqueGenerator) Name(gender ...Gender) (string, error) {
	return UniqueCall(u, "name", func() (string, error) { return u.g.Name(gender...), nil })
}

// Email returns a unique email address.
func (u *UniqueGenerator) Email() (string, error) {
	return UniqueCall(u, "email", func() (string, error) { return u.g.Email(), nil })
}

// SafeEmail returns a unique email address at a reserved example domain.
func (u *UniqueGenerator) SafeEmail() (string, error) {
	return UniqueCall(u, "safeEmail", func() (string, error) { return u.g.SafeEmail(), nil })
}

// UserName returns a unique username.
func (u *UniqueGenerator) UserName() (string, error) {
	return UniqueCall(u, "userName", func() (string, error) { return u.g.UserName(), nil })
}

// UUID returns a unique UUID v3 string.
func (u *UniqueGenerator) UUID() (string, error) {
	return UniqueCall(u, "uuid", func() (string, error) { return u.g.UUID(), nil })
}

// OptionalOption configures [Generator.Optional].
type OptionalOption func(*optionalConfig)

type optionalConfig struct {
	weight float64
}

// WithWeight sets the probability in [0, 1] of generating a value instead of
// returning the default. Matching FakerPHP, weights > 1 are divided by 100.
func WithWeight(weight float64) OptionalOption {
	return func(c *optionalConfig) {
		c.weight = weight
	}
}

// OptionalGenerator wraps a [Generator] to produce values only with a given
// probability, matching Faker\ChanceGenerator.
//
// PHP equivalent: Faker\ChanceGenerator.
type OptionalGenerator struct {
	g      *Generator
	weight float64
}

// Optional returns an [OptionalGenerator] with default weight 0.5 (50% chance).
//
// PHP equivalent: Faker\Generator::optional.
func (g *Generator) Optional(opts ...OptionalOption) *OptionalGenerator {
	cfg := optionalConfig{weight: 0.5}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	w := cfg.weight
	if w > 1 {
		w /= 100.0
	}
	return &OptionalGenerator{g: g, weight: w}
}

// Roll draws mt_rand(1, 100) and reports whether it is <= 100*weight, matching
// Faker\ChanceGenerator::__call.
func (o *OptionalGenerator) Roll() bool {
	return float64(o.g.rng.IntRange(1, 100)) <= 100.0*o.weight
}

// OptionalCall rolls with o's weight; on success it calls fn and returns
// (value, true, err), otherwise it returns (defaultVal, false, nil).
func OptionalCall[T any](o *OptionalGenerator, defaultVal T, fn func() (T, error)) (T, bool, error) {
	if o.Roll() {
		v, err := fn()
		if err != nil {
			var zero T
			return zero, false, err
		}
		return v, true, nil
	}
	return defaultVal, false, nil
}

// Format optionally invokes [Generator.Format], returning defaultVal when skipped.
func (o *OptionalGenerator) Format(name, defaultVal string) (string, bool, error) {
	return OptionalCall(o, defaultVal, func() (string, error) { return o.g.Format(name) })
}

// ValidOption configures [Generator.Valid].
type ValidOption func(*validConfig)

type validConfig struct {
	maxRetries int
}

// WithValidMaxRetries sets the maximum number of generation attempts for
// [Generator.Valid]. Must be in [1, MaxAllowedRetries].
func WithValidMaxRetries(n int) ValidOption {
	return func(c *validConfig) {
		c.maxRetries = n
	}
}

// ValidGenerator wraps a [Generator] to retry string formatters until
// validator returns true, or fail with [ErrOverflow].
//
// PHP equivalent: Faker\ValidGenerator.
type ValidGenerator struct {
	g          *Generator
	validator  func(string) bool
	maxRetries int
}

// Valid returns a [ValidGenerator] that filters generated string values through
// validator. A nil validator accepts every value.
//
// PHP equivalent: Faker\Generator::valid.
func (g *Generator) Valid(validator func(string) bool, opts ...ValidOption) *ValidGenerator {
	cfg := validConfig{maxRetries: DefaultMaxRetries}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if validator == nil {
		validator = func(string) bool { return true }
	}
	return &ValidGenerator{
		g:          g,
		validator:  validator,
		maxRetries: cfg.maxRetries,
	}
}

// ValidCall invokes fn repeatedly until validator returns true, or returns
// [ErrOverflow] after maxRetries attempts (0 uses [DefaultMaxRetries]).
func ValidCall[T any](validator func(T) bool, maxRetries int, fn func() (T, error)) (T, error) {
	var zero T
	if maxRetries == 0 {
		maxRetries = DefaultMaxRetries
	}
	if maxRetries < 0 {
		return zero, fmt.Errorf("%w: maxRetries must be positive, got %d", ErrInvalidArgument, maxRetries)
	}
	if maxRetries > MaxAllowedRetries {
		return zero, fmt.Errorf("%w: maxRetries %d exceeds limit %d", ErrInputTooLarge, maxRetries, MaxAllowedRetries)
	}
	if validator == nil {
		validator = func(T) bool { return true }
	}
	for i := 1; i <= maxRetries; i++ {
		val, err := fn()
		if err != nil {
			return zero, err
		}
		if validator(val) {
			return val, nil
		}
	}
	return zero, fmt.Errorf("%w: maximum retries of %d reached without finding a valid value", ErrOverflow, maxRetries)
}

// Format invokes [Generator.Format] repeatedly until v's validator accepts the
// result.
func (v *ValidGenerator) Format(name string) (string, error) {
	return ValidCall(v.validator, v.maxRetries, func() (string, error) { return v.g.Format(name) })
}

// Call invokes fn repeatedly until v's validator accepts the result.
func (v *ValidGenerator) Call(fn func() (string, error)) (string, error) {
	return ValidCall(v.validator, v.maxRetries, fn)
}
