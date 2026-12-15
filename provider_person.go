package faker

import "fmt"

// Name returns a random full person name for the optional gender (default
// [GenderAny]).
//
// PHP equivalent: Faker\Provider\Person::name.
func (g *Generator) Name(gender ...Gender) string {
	gen := GenderAny
	if len(gender) > 0 {
		gen = gender[0]
	}
	var format string
	switch gen {
	case GenderMale:
		format = g.pickString(g.loc.maleNameFormats)
	case GenderFemale:
		format = g.pickString(g.loc.femaleNameFormats)
	default:
		combined := make([]string, 0, len(g.loc.maleNameFormats)+len(g.loc.femaleNameFormats))
		combined = append(combined, g.loc.maleNameFormats...)
		combined = append(combined, g.loc.femaleNameFormats...)
		format = g.pickString(combined)
	}
	res, err := g.Parse(format)
	if err != nil {
		return format
	}
	return res
}

// FirstName returns a random first name for the optional gender (default
// [GenderAny]).
//
// PHP equivalent: Faker\Provider\Person::firstName.
func (g *Generator) FirstName(gender ...Gender) string {
	gen := GenderAny
	if len(gender) > 0 {
		gen = gender[0]
	}
	switch gen {
	case GenderMale:
		return g.FirstNameMale()
	case GenderFemale:
		return g.FirstNameFemale()
	default:
		format := g.pickString(g.loc.firstNameFormat)
		res, err := g.Parse(format)
		if err != nil {
			return format
		}
		return res
	}
}

// FirstNameMale returns a random male first name.
//
// PHP equivalent: Faker\Provider\Person::firstNameMale.
func (g *Generator) FirstNameMale() string {
	return g.pickString(g.loc.firstNameMale)
}

// FirstNameFemale returns a random female first name.
//
// PHP equivalent: Faker\Provider\Person::firstNameFemale.
func (g *Generator) FirstNameFemale() string {
	return g.pickString(g.loc.firstNameFemale)
}

// LastName returns a random family name.
//
// PHP equivalent: Faker\Provider\Person::lastName.
func (g *Generator) LastName() string {
	if g.loc.lastNameFn != nil {
		return g.loc.lastNameFn(g)
	}
	return g.pickString(g.loc.lastName)
}

// Title returns a random honorific title for the optional gender (default
// [GenderAny]).
//
// PHP equivalent: Faker\Provider\Person::title.
func (g *Generator) Title(gender ...Gender) string {
	gen := GenderAny
	if len(gender) > 0 {
		gen = gender[0]
	}
	if g.loc.titleFn != nil {
		return g.loc.titleFn(g, gen)
	}
	switch gen {
	case GenderMale:
		return g.TitleMale()
	case GenderFemale:
		return g.TitleFemale()
	default:
		format := g.pickString(g.loc.titleFormat)
		res, err := g.Parse(format)
		if err != nil {
			return format
		}
		return res
	}
}

// TitleMale returns a random male honorific title.
//
// PHP equivalent: Faker\Provider\Person::titleMale.
func (g *Generator) TitleMale() string {
	if g.loc.titleMaleFn != nil {
		return g.loc.titleMaleFn(g)
	}
	return g.pickString(g.loc.titleMale)
}

// TitleFemale returns a random female honorific title.
//
// PHP equivalent: Faker\Provider\Person::titleFemale.
func (g *Generator) TitleFemale() string {
	if g.loc.titleFemaleFn != nil {
		return g.loc.titleFemaleFn(g)
	}
	return g.pickString(g.loc.titleFemale)
}

// Suffix returns a random name suffix (such as "Jr." or "PhD") when supported
// by the active locale.
//
// PHP equivalent: Faker\Provider\en_US\Person::suffix / nl_NL / de_DE.
func (g *Generator) Suffix() string {
	if g.loc.personSuffixFn != nil {
		return g.loc.personSuffixFn(g)
	}
	return g.pickString(g.loc.personSuffix)
}

// Prefix returns a random name prefix (such as "van" in nl_NL or "M." in fr_FR)
// when supported by the active locale.
//
// PHP equivalent: Faker\Provider\nl_NL\Person::prefix / fr_FR.
func (g *Generator) Prefix() string {
	if g.loc.personPrefixFn != nil {
		return g.loc.personPrefixFn(g)
	}
	return g.pickString(g.loc.personPrefix)
}

// SSN generates a synthetic US Social Security Number format when the active
// locale provides it (en_US). Returns [ErrUnknownFormatter] on other locales.
//
// PHP equivalent: Faker\Provider\en_US\Person::ssn.
func (g *Generator) SSN() (string, error) {
	if g.loc.ssnFn == nil {
		return "", fmt.Errorf("%w: ssn is not available in locale %q", ErrUnknownFormatter, g.loc.code)
	}
	return g.loc.ssnFn(g), nil
}

// NINO generates a synthetic UK National Insurance Number format when the
// active locale provides it (en_GB).
//
// PHP equivalent: Faker\Provider\en_GB\Person::nino.
func (g *Generator) NINO() (string, error) {
	if g.loc.ninoFn == nil {
		return "", fmt.Errorf("%w: nino is not available in locale %q", ErrUnknownFormatter, g.loc.code)
	}
	return g.loc.ninoFn(g), nil
}

// IDNumber generates a synthetic Dutch BSN (11-proof) identifier when the
// active locale provides it (nl_NL).
//
// PHP equivalent: Faker\Provider\nl_NL\Person::idNumber.
func (g *Generator) IDNumber() (string, error) {
	if g.loc.idNumberFn == nil {
		return "", fmt.Errorf("%w: idNumber is not available in locale %q", ErrUnknownFormatter, g.loc.code)
	}
	return g.loc.idNumberFn(g), nil
}

// RRN generates a synthetic Belgian national register number when the active
// locale provides it (nl_BE).
//
// PHP equivalent: Faker\Provider\nl_BE\Person::rrn.
func (g *Generator) RRN(gender ...Gender) (string, error) {
	if g.loc.rrnFn == nil {
		return "", fmt.Errorf("%w: rrn is not available in locale %q", ErrUnknownFormatter, g.loc.code)
	}
	gen := GenderAny
	if len(gender) > 0 {
		gen = gender[0]
	}
	return g.loc.rrnFn(g, gen), nil
}

// NIR generates a synthetic French INSEE/NIR number when the active locale
// provides it (fr_FR).
//
// PHP equivalent: Faker\Provider\fr_FR\Person::nir.
func (g *Generator) NIR(gender ...Gender) (string, error) {
	return g.NIRFormatted(false, gender...)
}

// NIRFormatted generates a synthetic French INSEE/NIR number with optional
// spacing when formatted is true (fr_FR).
//
// PHP equivalent: Faker\Provider\fr_FR\Person::nir($gender, $formatted).
func (g *Generator) NIRFormatted(formatted bool, gender ...Gender) (string, error) {
	if g.loc.nirFn == nil {
		return "", fmt.Errorf("%w: nir is not available in locale %q", ErrUnknownFormatter, g.loc.code)
	}
	gen := GenderAny
	if len(gender) > 0 {
		gen = gender[0]
	}
	return g.loc.nirFn(g, gen, formatted), nil
}
