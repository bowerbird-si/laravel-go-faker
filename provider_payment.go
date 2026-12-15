package faker

import (
	"fmt"
	"strings"
	"time"
)

// CreditCard holds the fields returned by [Generator.CreditCardDetails].
type CreditCard struct {
	Type           string
	Number         string
	Name           string
	ExpirationDate string
}

// Provenance: card vendors, BIN masks, and IBAN formats translated from
// fakerphp/faker v1.24.1 (src/Faker/Provider/Payment.php), MIT License.
var cardVendors = []string{
	"Visa", "Visa", "Visa", "Visa", "Visa",
	"MasterCard", "MasterCard", "MasterCard", "MasterCard", "MasterCard",
	"American Express", "Discover Card", "Visa Retired", "JCB",
}

var cardParams = map[string][]string{
	"Visa": {
		"4539###########",
		"4556###########",
		"4916###########",
		"4532###########",
		"4929###########",
		"40240071#######",
		"4485###########",
		"4716###########",
		"4##############",
	},
	"Visa Retired": {
		"4539########",
		"4556########",
		"4916########",
		"4532########",
		"4929########",
		"40240071####",
		"4485########",
		"4716########",
		"4###########",
	},
	"MasterCard": {
		"2221###########",
		"23#############",
		"24#############",
		"25#############",
		"26#############",
		"2720###########",
		"51#############",
		"52#############",
		"53#############",
		"54#############",
		"55#############",
	},
	"American Express": {
		"34############",
		"37############",
	},
	"Discover Card": {
		"6011###########",
	},
	"JCB": {
		"3528###########",
		"3589###########",
	},
}

type ibanGroup struct {
	class byte
	count int
}

type ibanCountryFormat struct {
	code   string
	groups []ibanGroup
}

// Ordered exactly as in Faker\Provider\Payment::$ibanFormats so randomKey matches PHP.
var ibanFormatsOrdered = []ibanCountryFormat{
	{"AD", []ibanGroup{{'n', 4}, {'n', 4}, {'c', 12}}},
	{"AE", []ibanGroup{{'n', 3}, {'n', 16}}},
	{"AL", []ibanGroup{{'n', 8}, {'c', 16}}},
	{"AT", []ibanGroup{{'n', 5}, {'n', 11}}},
	{"AZ", []ibanGroup{{'a', 4}, {'c', 20}}},
	{"BA", []ibanGroup{{'n', 3}, {'n', 3}, {'n', 8}, {'n', 2}}},
	{"BE", []ibanGroup{{'n', 3}, {'n', 7}, {'n', 2}}},
	{"BG", []ibanGroup{{'a', 4}, {'n', 4}, {'n', 2}, {'c', 8}}},
	{"BH", []ibanGroup{{'a', 4}, {'c', 14}}},
	{"BR", []ibanGroup{{'n', 8}, {'n', 5}, {'n', 10}, {'a', 1}, {'c', 1}}},
	{"CH", []ibanGroup{{'n', 5}, {'c', 12}}},
	{"CR", []ibanGroup{{'n', 4}, {'n', 14}}},
	{"CY", []ibanGroup{{'n', 3}, {'n', 5}, {'c', 16}}},
	{"CZ", []ibanGroup{{'n', 4}, {'n', 6}, {'n', 10}}},
	{"DE", []ibanGroup{{'n', 8}, {'n', 10}}},
	{"DK", []ibanGroup{{'n', 4}, {'n', 9}, {'n', 1}}},
	{"DO", []ibanGroup{{'c', 4}, {'n', 20}}},
	{"EE", []ibanGroup{{'n', 2}, {'n', 2}, {'n', 11}, {'n', 1}}},
	{"EG", []ibanGroup{{'n', 4}, {'n', 4}, {'n', 17}}},
	{"ES", []ibanGroup{{'n', 4}, {'n', 4}, {'n', 1}, {'n', 1}, {'n', 10}}},
	{"FI", []ibanGroup{{'n', 6}, {'n', 7}, {'n', 1}}},
	{"FR", []ibanGroup{{'n', 5}, {'n', 5}, {'c', 11}, {'n', 2}}},
	{"GB", []ibanGroup{{'a', 4}, {'n', 6}, {'n', 8}}},
	{"GE", []ibanGroup{{'a', 2}, {'n', 16}}},
	{"GI", []ibanGroup{{'a', 4}, {'c', 15}}},
	{"GR", []ibanGroup{{'n', 3}, {'n', 4}, {'c', 16}}},
	{"GT", []ibanGroup{{'c', 4}, {'c', 20}}},
	{"HR", []ibanGroup{{'n', 7}, {'n', 10}}},
	{"HU", []ibanGroup{{'n', 3}, {'n', 4}, {'n', 1}, {'n', 15}, {'n', 1}}},
	{"IE", []ibanGroup{{'a', 4}, {'n', 6}, {'n', 8}}},
	{"IL", []ibanGroup{{'n', 3}, {'n', 3}, {'n', 13}}},
	{"IS", []ibanGroup{{'n', 4}, {'n', 2}, {'n', 6}, {'n', 10}}},
	{"IT", []ibanGroup{{'a', 1}, {'n', 5}, {'n', 5}, {'c', 12}}},
	{"KW", []ibanGroup{{'a', 4}, {'n', 22}}},
	{"KZ", []ibanGroup{{'n', 3}, {'c', 13}}},
	{"LB", []ibanGroup{{'n', 4}, {'c', 20}}},
	{"LI", []ibanGroup{{'n', 5}, {'c', 12}}},
	{"LT", []ibanGroup{{'n', 5}, {'n', 11}}},
	{"LU", []ibanGroup{{'n', 3}, {'c', 13}}},
	{"LV", []ibanGroup{{'a', 4}, {'c', 13}}},
	{"MC", []ibanGroup{{'n', 5}, {'n', 5}, {'c', 11}, {'n', 2}}},
	{"MD", []ibanGroup{{'c', 2}, {'c', 18}}},
	{"ME", []ibanGroup{{'n', 3}, {'n', 13}, {'n', 2}}},
	{"MK", []ibanGroup{{'n', 3}, {'c', 10}, {'n', 2}}},
	{"MR", []ibanGroup{{'n', 5}, {'n', 5}, {'n', 11}, {'n', 2}}},
	{"MT", []ibanGroup{{'a', 4}, {'n', 5}, {'c', 18}}},
	{"MU", []ibanGroup{{'a', 4}, {'n', 2}, {'n', 2}, {'n', 12}, {'n', 3}, {'a', 3}}},
	{"NL", []ibanGroup{{'a', 4}, {'n', 10}}},
	{"NO", []ibanGroup{{'n', 4}, {'n', 6}, {'n', 1}}},
	{"PK", []ibanGroup{{'a', 4}, {'c', 16}}},
	{"PL", []ibanGroup{{'n', 8}, {'n', 16}}},
	{"PS", []ibanGroup{{'a', 4}, {'c', 21}}},
	{"PT", []ibanGroup{{'n', 4}, {'n', 4}, {'n', 11}, {'n', 2}}},
	{"RO", []ibanGroup{{'a', 4}, {'c', 16}}},
	{"RS", []ibanGroup{{'n', 3}, {'n', 13}, {'n', 2}}},
	{"SA", []ibanGroup{{'n', 2}, {'c', 18}}},
	{"SE", []ibanGroup{{'n', 3}, {'n', 16}, {'n', 1}}},
	{"SI", []ibanGroup{{'n', 5}, {'n', 8}, {'n', 2}}},
	{"SK", []ibanGroup{{'n', 4}, {'n', 6}, {'n', 10}}},
	{"SM", []ibanGroup{{'a', 1}, {'n', 5}, {'n', 5}, {'c', 12}}},
	{"TN", []ibanGroup{{'n', 2}, {'n', 3}, {'n', 13}, {'n', 2}}},
	{"TR", []ibanGroup{{'n', 5}, {'n', 1}, {'c', 16}}},
	{"VG", []ibanGroup{{'a', 4}, {'n', 16}}},
}

var ibanFormatsByCode = func() map[string][]ibanGroup {
	m := make(map[string][]ibanGroup, len(ibanFormatsOrdered))
	for _, entry := range ibanFormatsOrdered {
		m[entry.code] = entry.groups
	}
	return m
}()

// CreditCardOption configures [Generator.CreditCardNumber].
type CreditCardOption func(*creditCardConfig)

type creditCardConfig struct {
	cardType  string
	formatted bool
	separator string
}

// WithCardType restricts [Generator.CreditCardNumber] to a specific vendor
// ("Visa", "MasterCard", "American Express", "Discover Card", "Visa Retired", or "JCB").
func WithCardType(cardType string) CreditCardOption {
	return func(c *creditCardConfig) {
		c.cardType = cardType
	}
}

// WithCardFormatted inserts separator every 4 digits (default "-" when separator is empty).
func WithCardFormatted(separator string) CreditCardOption {
	return func(c *creditCardConfig) {
		c.formatted = true
		if separator == "" {
			separator = "-"
		}
		c.separator = separator
	}
}

// CreditCardType returns a random credit card vendor name.
//
// PHP equivalent: Faker\Provider\Payment::creditCardType.
func (g *Generator) CreditCardType() string {
	return g.pickString(cardVendors)
}

// CreditCardNumber generates a synthetic Luhn-valid credit card number.
//
// PHP equivalent: Faker\Provider\Payment::creditCardNumber.
func (g *Generator) CreditCardNumber(opts ...CreditCardOption) (string, error) {
	cfg := creditCardConfig{separator: "-"}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	cardType := cfg.cardType
	if cardType == "" {
		cardType = g.CreditCardType()
	}
	masks, ok := cardParams[cardType]
	if !ok {
		return "", fmt.Errorf("%w: unknown credit card type %q", ErrInvalidArgument, cardType)
	}
	mask := g.pickString(masks)
	num := g.numerifyUnchecked(mask)
	check, err := LuhnComputeCheckDigit(num)
	if err != nil {
		return "", err
	}
	num += check
	if cfg.formatted && len(num) >= 12 {
		num = num[0:4] + cfg.separator + num[4:8] + cfg.separator + num[8:12] + cfg.separator + num[12:]
	}
	return num, nil
}

// CreditCardExpirationDate returns a random expiration date within the next 36
// months (when valid is true or omitted) or within +/-36 months (when false).
//
// PHP equivalent: Faker\Provider\Payment::creditCardExpirationDate.
func (g *Generator) CreditCardExpirationDate(valid ...bool) time.Time {
	isValid := true
	if len(valid) > 0 {
		isValid = valid[0]
	}
	now := g.now()
	end := now.AddDate(0, 36, 0)
	start := now
	if !isValid {
		start = now.AddDate(0, -36, 0)
	}
	t, _ := g.DateTimeBetween(start, end)
	return t
}

// CreditCardExpirationDateString formats [Generator.CreditCardExpirationDate]
// using phpFormat (defaults to "m/y").
//
// PHP equivalent: Faker\Provider\Payment::creditCardExpirationDateString.
func (g *Generator) CreditCardExpirationDateString(valid bool, phpFormat string) string {
	if phpFormat == "" {
		phpFormat = "m/y"
	}
	return formatPHPDate(g.CreditCardExpirationDate(valid), phpFormat)
}

// CreditCardDetails returns a [CreditCard] populated with vendor, number,
// holder name, and formatted expiration date.
//
// PHP equivalent: Faker\Provider\Payment::creditCardDetails.
func (g *Generator) CreditCardDetails(valid ...bool) CreditCard {
	isValid := true
	if len(valid) > 0 {
		isValid = valid[0]
	}
	cardType := g.CreditCardType()
	num, _ := g.CreditCardNumber(WithCardType(cardType))
	return CreditCard{
		Type:           cardType,
		Number:         num,
		Name:           g.Name(),
		ExpirationDate: g.CreditCardExpirationDateString(isValid, "m/y"),
	}
}

// IBANOption configures [Generator.IBAN].
type IBANOption func(*ibanConfig)

type ibanConfig struct {
	countryCode string
	prefix      string
	hasLength   bool
	length      int
}

// WithIBANCountry sets the ISO 3166-1 alpha-2 country code for [Generator.IBAN].
func WithIBANCountry(code string) IBANOption {
	return func(c *ibanConfig) {
		c.countryCode = code
	}
}

// WithIBANPrefix sets a bank/account prefix for [Generator.IBAN].
func WithIBANPrefix(prefix string) IBANOption {
	return func(c *ibanConfig) {
		c.prefix = prefix
	}
}

// WithIBANLength overrides the BBAN length (excluding country code and 2 check
// digits) for [Generator.IBAN].
func WithIBANLength(length int) IBANOption {
	return func(c *ibanConfig) {
		c.hasLength = true
		c.length = length
	}
}

// IBAN generates a synthetic ISO 13616 check-digit-valid International Bank
// Account Number.
//
// PHP equivalent: Faker\Provider\Payment::iban.
func (g *Generator) IBAN(opts ...IBANOption) (string, error) {
	var cfg ibanConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	countryCode := cfg.countryCode
	if countryCode == "" {
		idx := int(g.rng.IntRange(0, int64(len(ibanFormatsOrdered)-1)))
		countryCode = ibanFormatsOrdered[idx].code
	} else {
		countryCode = strings.ToUpper(countryCode)
		if len(countryCode) != 2 || countryCode[0] < 'A' || countryCode[0] > 'Z' || countryCode[1] < 'A' || countryCode[1] > 'Z' {
			return "", fmt.Errorf("%w: IBAN country code must be 2 ASCII letters, got %q", ErrInvalidArgument, countryCode)
		}
	}

	groups, known := ibanFormatsByCode[countryCode]
	length := cfg.length
	if !cfg.hasLength {
		if !known {
			length = 24
		} else {
			length = 0
			for _, grp := range groups {
				length += grp.count
			}
		}
	}
	if length < 0 || length > 64 {
		return "", fmt.Errorf("%w: IBAN BBAN length %d out of range [0, 64]", ErrInvalidArgument, length)
	}
	if !known {
		groups = []ibanGroup{{'n', length}}
	}

	var expanded strings.Builder
	for _, grp := range groups {
		for range grp.count {
			expanded.WriteByte(grp.class)
		}
	}
	expStr := expanded.String()
	prefix := strings.ToUpper(cfg.prefix)
	if len(prefix) < len(expStr) {
		expStr = expStr[len(prefix):]
	} else {
		expStr = ""
	}

	var result strings.Builder
	result.WriteString(prefix)
	for i := range len(expStr) {
		switch expStr[i] {
		case 'a':
			result.WriteString(strings.ToUpper(g.RandomLetter()))
		case 'n':
			result.WriteByte(byte('0' + g.RandomDigit()))
		default: // 'c'
			if g.Boolean() {
				result.WriteByte(byte('0' + g.RandomDigit()))
			} else {
				result.WriteString(strings.ToUpper(g.RandomLetter()))
			}
		}
	}
	bban := result.String()
	checksum, err := IBANChecksum(countryCode + "00" + bban)
	if err != nil {
		return "", err
	}
	return countryCode + checksum + bban, nil
}

// SwiftBICNumber generates a synthetic ISO 9362 SWIFT/BIC identifier.
//
// PHP equivalent: Faker\Provider\Payment::swiftBicNumber.
func (g *Generator) SwiftBICNumber() string {
	out, err := g.Regexify(`^([A-Z]){4}([A-Z]){2}([0-9A-Z]){2}([0-9A-Z]{3})?$`)
	if err != nil {
		return ""
	}
	return out
}

// BankAccountNumber generates a synthetic bank account number (or IBAN for
// European locales) formatted for the active locale.
//
// PHP equivalent: Payment::bankAccountNumber.
func (g *Generator) BankAccountNumber(opts ...IBANOption) (string, error) {
	if g.loc.bankAccountNumberFn != nil {
		var cfg ibanConfig
		for _, opt := range opts {
			if opt != nil {
				opt(&cfg)
			}
		}
		length := -1
		if cfg.hasLength {
			length = cfg.length
		}
		return g.loc.bankAccountNumberFn(g, cfg.prefix, cfg.countryCode, length)
	}
	return "", fmt.Errorf("%w: bankAccountNumber is not available in locale %q", ErrUnknownFormatter, g.loc.code)
}

// BankRoutingNumber generates a synthetic ABA bank routing number with valid
// checksum (en_US).
//
// PHP equivalent: Faker\Provider\en_US\Payment::bankRoutingNumber.
func (g *Generator) BankRoutingNumber() (string, error) {
	if g.loc.bankRoutingNumberFn == nil {
		return "", fmt.Errorf("%w: bankRoutingNumber is not available in locale %q", ErrUnknownFormatter, g.loc.code)
	}
	return g.loc.bankRoutingNumberFn(g), nil
}

// Bank returns a random bank name (de_DE).
//
// PHP equivalent: Faker\Provider\de_DE\Payment::bank.
func (g *Generator) Bank() (string, error) {
	if len(g.loc.banks) == 0 {
		return "", fmt.Errorf("%w: bank is not available in locale %q", ErrUnknownFormatter, g.loc.code)
	}
	entry := g.loc.banks[int(g.rng.IntRange(0, int64(len(g.loc.banks)-1)))]
	return entry.Name, nil
}
