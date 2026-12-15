package faker

import "slices"

// DefaultLocale is the default locale used by [New] and as the provider
// fallback locale, matching Faker\Factory::DEFAULT_LOCALE.
const DefaultLocale = "en_US"

// Gender selects gendered person names and titles.
//
// PHP equivalent: Faker\Provider\Person::GENDER_MALE / GENDER_FEMALE.
type Gender string

const (
	// GenderAny selects randomly between male and female forms.
	GenderAny Gender = ""
	// GenderMale selects male forms.
	GenderMale Gender = "male"
	// GenderFemale selects female forms.
	GenderFemale Gender = "female"
)

type departmentEntry struct {
	Number string
	Name   string
}

type bankEntry struct {
	Code string
	Name string
}

// localeData holds all provider tables and locale-specific generator hooks for
// one resolved locale (with en_US and base fallbacks already applied).
type localeData struct {
	code string

	// Person
	titleFormat       []string
	firstNameFormat   []string
	maleNameFormats   []string
	femaleNameFormats []string
	firstNameMale     []string
	firstNameFemale   []string
	lastName          []string
	titleMale         []string
	titleFemale       []string
	titleNeutral      []string
	personSuffix      []string
	personPrefix      []string
	lastNameFn        func(*Generator) string
	titleFn           func(*Generator, Gender) string
	titleMaleFn       func(*Generator) string
	titleFemaleFn     func(*Generator) string
	personSuffixFn    func(*Generator) string
	personPrefixFn    func(*Generator) string
	ssnFn             func(*Generator) string
	ninoFn            func(*Generator) string
	idNumberFn        func(*Generator) string
	rrnFn             func(*Generator, Gender) string
	nirFn             func(*Generator, Gender, bool) string

	// Address
	cityPrefix              []string
	citySuffix              []string
	streetPrefix            []string
	streetSuffix            []string
	streetSuffixShort       []string
	streetSuffixLong        []string
	buildingNumber          []string
	postcode                []string
	postcodes               []string
	state                   []string
	stateAbbr               []string
	county                  []string
	region                  []string
	province                []string
	departments             []departmentEntry
	cityNames               []string
	country                 []string
	cityFormats             []string
	streetNameFormats       []string
	streetAddressFormats    []string
	addressFormats          []string
	secondaryAddressFormats []string
	postcodeFn              func(*Generator) string
	buildingNumberFn        func(*Generator) string
	secondaryAddressFn      func(*Generator) string

	// PhoneNumber
	phoneFormats         []string
	e164Formats          []string
	mobileFormats        []string
	tollFreeFormats      []string
	tollFreeAreaCodes    []string
	formatsWithExtension []string
	areaCodeRegexes      []string
	serviceFormats       []string
	mobileCodes          []string
	areaCodeFn           func(*Generator) string
	exchangeCodeFn       func(*Generator) string
	mobileCodeFn         func(*Generator) string

	// Company
	companyFormats     []string
	companySuffix      []string
	jobTitleFormat     []string
	catchPhraseWords   [][]string
	bsWords            [][]string
	catchPhraseFormats []string
	catchPhraseNouns   []string
	catchPhraseVerbs   []string
	catchPhraseAttrs   []string
	wordsNotTwice      []string
	einPrefixes        []string
	siretNicFormats    []string
	nlProduct          []string
	nlType             []string
	nlStore            []string
	companyFn          func(*Generator) string
	catchPhraseFn      func(*Generator) string
	bsFn               func(*Generator) string
	einFn              func(*Generator) string
	companyVatFn       func(*Generator, string) (string, error)
	companyBtwFn       func(*Generator) string
	siretFn            func(*Generator, bool) string
	sirenFn            func(*Generator, bool) string

	// Internet
	freeEmailDomain []string
	tld             []string
	userNameFormats []string
	emailFormats    []string
	urlFormats      []string

	// Payment
	ibanCountry         string
	banks               []bankEntry
	bankAccountNumberFn func(*Generator, string, string, int) (string, error)
	bankRoutingNumberFn func(*Generator) string
	paymentVatFn        func(*Generator, bool) string

	// Color
	safeColorNames []string
	allColorNames  []string

	// Text
	baseText                string
	textSeparator           string
	textStartsWithUppercase bool
}

var localeRegistry = map[string]func() *localeData{}

func registerLocale(code string, builder func() *localeData) {
	localeRegistry[code] = builder
}

// SupportedLocales returns the sorted list of locale codes built into this
// package.
func SupportedLocales() []string {
	keys := make([]string, 0, len(localeRegistry))
	for k := range localeRegistry {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func resolveLocale(code string) (*localeData, bool) {
	builder, ok := localeRegistry[code]
	if !ok {
		return nil, false
	}
	return builder(), true
}

func newBaseLocaleData(code string) *localeData {
	return &localeData{
		code: code,

		// Base Person defaults (Faker\Provider\Person)
		titleFormat:       []string{"{{titleMale}}", "{{titleFemale}}"},
		firstNameFormat:   []string{"{{firstNameMale}}", "{{firstNameFemale}}"},
		maleNameFormats:   []string{"{{firstNameMale}} {{lastName}}"},
		femaleNameFormats: []string{"{{firstNameFemale}} {{lastName}}"},
		firstNameMale:     []string{"John"},
		firstNameFemale:   []string{"Jane"},
		lastName:          []string{"Doe"},
		titleMale:         []string{"Mr.", "Dr.", "Prof."},
		titleFemale:       []string{"Mrs.", "Ms.", "Miss", "Dr.", "Prof."},

		// Base Address defaults (Faker\Provider\Address)
		citySuffix:           []string{"Ville"},
		streetSuffix:         []string{"Street"},
		cityFormats:          []string{"{{firstName}}{{citySuffix}}"},
		streetNameFormats:    []string{"{{lastName}} {{streetSuffix}}"},
		streetAddressFormats: []string{"{{buildingNumber}} {{streetName}}"},
		addressFormats:       []string{"{{streetAddress}} {{postcode}} {{city}}"},
		buildingNumber:       []string{"%#"},
		postcode:             []string{"#####"},

		// Base PhoneNumber defaults (Faker\Provider\PhoneNumber)
		phoneFormats: []string{"###-###-###"},
		e164Formats:  baseE164Formats,

		// Base Company defaults (Faker\Provider\Company)
		companyFormats: []string{"{{lastName}} {{companySuffix}}"},
		companySuffix:  []string{"Ltd"},
		jobTitleFormat: []string{"{{word}}"},

		// Base Internet defaults (Faker\Provider\Internet)
		freeEmailDomain: []string{"gmail.com", "yahoo.com", "hotmail.com"},
		tld:             []string{"com", "com", "com", "com", "com", "com", "biz", "info", "net", "org"},
		userNameFormats: []string{
			"{{lastName}}.{{firstName}}",
			"{{firstName}}.{{lastName}}",
			"{{firstName}}##",
			"?{{lastName}}",
		},
		emailFormats: []string{
			"{{userName}}@{{domainName}}",
			"{{userName}}@{{freeEmailDomain}}",
		},
		urlFormats: []string{
			"http://www.{{domainName}}/",
			"http://{{domainName}}/",
			"http://www.{{domainName}}/{{slug}}",
			"http://www.{{domainName}}/{{slug}}",
			"https://www.{{domainName}}/{{slug}}",
			"http://www.{{domainName}}/{{slug}}.html",
			"http://{{domainName}}/{{slug}}",
			"http://{{domainName}}/{{slug}}",
			"http://{{domainName}}/{{slug}}.html",
			"https://{{domainName}}/{{slug}}.html",
		},

		// Base Color defaults (Faker\Provider\Color)
		safeColorNames: baseSafeColorNames,
		allColorNames:  baseAllColorNames,

		// Base Text defaults (Faker\Provider\Text)
		textSeparator:           " ",
		textStartsWithUppercase: true,
	}
}
