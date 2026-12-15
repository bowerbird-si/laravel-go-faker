package faker

import "fmt"

// Company returns a random company name formatted for the active locale.
//
// PHP equivalent: Faker\Provider\Company::company.
func (g *Generator) Company() string {
	if g.loc.companyFn != nil {
		return g.loc.companyFn(g)
	}
	format := g.pickString(g.loc.companyFormats)
	res, err := g.Parse(format)
	if err != nil {
		return format
	}
	return res
}

// CompanySuffix returns a random company legal suffix (for example "Inc" or
// "GmbH").
//
// PHP equivalent: Faker\Provider\Company::companySuffix.
func (g *Generator) CompanySuffix() string {
	return g.pickString(g.loc.companySuffix)
}

// JobTitle returns a random job title for the active locale.
//
// PHP equivalent: Faker\Provider\Company::jobTitle.
func (g *Generator) JobTitle() string {
	format := g.pickString(g.loc.jobTitleFormat)
	res, err := g.Parse(format)
	if err != nil {
		return format
	}
	return res
}

// CatchPhrase returns a random corporate catch phrase (en_US, fr_FR, fr_BE).
//
// PHP equivalent: Faker\Provider\en_US\Company::catchPhrase / fr_FR.
func (g *Generator) CatchPhrase() string {
	if g.loc.catchPhraseFn != nil {
		return g.loc.catchPhraseFn(g)
	}
	return ""
}

// CatchPhraseNoun returns a random French catch phrase noun (fr_FR, fr_BE).
//
// PHP equivalent: Faker\Provider\fr_FR\Company::catchPhraseNoun.
func (g *Generator) CatchPhraseNoun() string {
	return g.pickString(g.loc.catchPhraseNouns)
}

// CatchPhraseAttribute returns a random French catch phrase attribute (fr_FR, fr_BE).
//
// PHP equivalent: Faker\Provider\fr_FR\Company::catchPhraseAttribute.
func (g *Generator) CatchPhraseAttribute() string {
	return g.pickString(g.loc.catchPhraseAttrs)
}

// CatchPhraseVerb returns a random French catch phrase verb (fr_FR, fr_BE).
//
// PHP equivalent: Faker\Provider\fr_FR\Company::catchPhraseVerb.
func (g *Generator) CatchPhraseVerb() string {
	return g.pickString(g.loc.catchPhraseVerbs)
}

// BS returns a random business buzzword phrase (en_US).
//
// PHP equivalent: Faker\Provider\en_US\Company::bs.
func (g *Generator) BS() string {
	if g.loc.bsFn != nil {
		return g.loc.bsFn(g)
	}
	return ""
}

// EIN returns a synthetic US Employer Identification Number (en_US).
//
// PHP equivalent: Faker\Provider\en_US\Company::ein.
func (g *Generator) EIN() (string, error) {
	if g.loc.einFn == nil {
		return "", fmt.Errorf("%w: ein is not available in locale %q", ErrUnknownFormatter, g.loc.code)
	}
	return g.loc.einFn(g), nil
}

// VAT returns a synthetic VAT number for locales that support it (en_GB,
// nl_NL, nl_BE, fr_BE, fr_FR).
//
// PHP equivalent: Company::vat / Payment::vat.
func (g *Generator) VAT() (string, error) {
	if g.loc.companyVatFn != nil {
		return g.loc.companyVatFn(g, "")
	}
	if g.loc.paymentVatFn != nil {
		return g.loc.paymentVatFn(g, true), nil
	}
	return "", fmt.Errorf("%w: vat is not available in locale %q", ErrUnknownFormatter, g.loc.code)
}

// VATWithType returns a synthetic UK VAT number of the specified type
// ("standard", "branch", "government", "health", or "" for random) in en_GB.
//
// PHP equivalent: Faker\Provider\en_GB\Company::vat($type).
func (g *Generator) VATWithType(vatType string) (string, error) {
	if g.loc.companyVatFn == nil {
		return "", fmt.Errorf("%w: typed vat is not available in locale %q", ErrUnknownFormatter, g.loc.code)
	}
	return g.loc.companyVatFn(g, vatType)
}

// VATFormatted returns a synthetic VAT number with optional spacing between
// the country prefix and digits (nl_BE, fr_BE, fr_FR).
//
// PHP equivalent: Payment::vat($spacedNationalPrefix).
func (g *Generator) VATFormatted(spacedNationalPrefix bool) (string, error) {
	if g.loc.paymentVatFn == nil {
		return "", fmt.Errorf("%w: formatted vat is not available in locale %q", ErrUnknownFormatter, g.loc.code)
	}
	return g.loc.paymentVatFn(g, spacedNationalPrefix), nil
}

// BTW returns a synthetic Dutch BTW number (nl_NL).
//
// PHP equivalent: Faker\Provider\nl_NL\Company::btw.
func (g *Generator) BTW() (string, error) {
	if g.loc.companyBtwFn == nil {
		return "", fmt.Errorf("%w: btw is not available in locale %q", ErrUnknownFormatter, g.loc.code)
	}
	return g.loc.companyBtwFn(g), nil
}

// SIRET returns a synthetic French SIRET company establishment number (fr_FR, fr_BE).
//
// PHP equivalent: Faker\Provider\fr_FR\Company::siret($formatted).
func (g *Generator) SIRET(formatted bool) (string, error) {
	if g.loc.siretFn == nil {
		return "", fmt.Errorf("%w: siret is not available in locale %q", ErrUnknownFormatter, g.loc.code)
	}
	return g.loc.siretFn(g, formatted), nil
}

// SIREN returns a synthetic French SIREN company number (fr_FR, fr_BE).
//
// PHP equivalent: Faker\Provider\fr_FR\Company::siren($formatted).
func (g *Generator) SIREN(formatted bool) (string, error) {
	if g.loc.sirenFn == nil {
		return "", fmt.Errorf("%w: siren is not available in locale %q", ErrUnknownFormatter, g.loc.code)
	}
	return g.loc.sirenFn(g, formatted), nil
}
