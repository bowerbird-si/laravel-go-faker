package faker

import "fmt"

// Coordinates holds a geographic latitude and longitude pair.
type Coordinates struct {
	Latitude  float64
	Longitude float64
}

// CityPrefix returns a random city prefix (for example "North", "Lake").
//
// PHP equivalent: Faker\Provider\en_US\Address::cityPrefix.
func (g *Generator) CityPrefix() string {
	return g.pickString(g.loc.cityPrefix)
}

// CitySuffix returns a random city suffix (for example "town", "berg").
//
// PHP equivalent: Faker\Provider\Address::citySuffix.
func (g *Generator) CitySuffix() string {
	return g.pickString(g.loc.citySuffix)
}

// CityName returns a random city name from the locale's city list (used by
// nl_NL, nl_BE, fr_BE, de_DE).
//
// PHP equivalent: Address::cityName.
func (g *Generator) CityName() string {
	return g.pickString(g.loc.cityNames)
}

// StreetPrefix returns a random street prefix (used by fr_FR and fr_BE).
//
// PHP equivalent: Faker\Provider\fr_FR\Address::streetPrefix.
func (g *Generator) StreetPrefix() string {
	return g.pickString(g.loc.streetPrefix)
}

// StreetSuffix returns a random street suffix (for example "Avenue").
//
// PHP equivalent: Faker\Provider\Address::streetSuffix.
func (g *Generator) StreetSuffix() string {
	return g.pickString(g.loc.streetSuffix)
}

// StreetSuffixShort returns a random short street suffix (used by de_DE).
//
// PHP equivalent: Faker\Provider\de_DE\Address::streetSuffixShort.
func (g *Generator) StreetSuffixShort() string {
	return g.pickString(g.loc.streetSuffixShort)
}

// StreetSuffixLong returns a random long street suffix (used by de_DE).
//
// PHP equivalent: Faker\Provider\de_DE\Address::streetSuffixLong.
func (g *Generator) StreetSuffixLong() string {
	return g.pickString(g.loc.streetSuffixLong)
}

// BuildingNumber returns a random building number string.
//
// PHP equivalent: Faker\Provider\Address::buildingNumber.
func (g *Generator) BuildingNumber() string {
	if g.loc.buildingNumberFn != nil {
		return g.loc.buildingNumberFn(g)
	}
	return g.numerifyUnchecked(g.pickString(g.loc.buildingNumber))
}

// SecondaryAddress returns a random secondary address line (such as "Suite 410").
//
// PHP equivalent: Faker\Provider\en_US\Address::secondaryAddress.
func (g *Generator) SecondaryAddress() string {
	if g.loc.secondaryAddressFn != nil {
		return g.loc.secondaryAddressFn(g)
	}
	return g.numerifyUnchecked(g.pickString(g.loc.secondaryAddressFormats))
}

// City returns a random city name formatted for the active locale.
//
// PHP equivalent: Faker\Provider\Address::city.
func (g *Generator) City() string {
	format := g.pickString(g.loc.cityFormats)
	res, err := g.Parse(format)
	if err != nil {
		return format
	}
	return res
}

// StreetName returns a random street name formatted for the active locale.
//
// PHP equivalent: Faker\Provider\Address::streetName.
func (g *Generator) StreetName() string {
	format := g.pickString(g.loc.streetNameFormats)
	res, err := g.Parse(format)
	if err != nil {
		return format
	}
	return res
}

// StreetAddress returns a random street address formatted for the active locale.
//
// PHP equivalent: Faker\Provider\Address::streetAddress.
func (g *Generator) StreetAddress() string {
	format := g.pickString(g.loc.streetAddressFormats)
	res, err := g.Parse(format)
	if err != nil {
		return format
	}
	return res
}

// Postcode returns a random postal code formatted for the active locale.
//
// PHP equivalent: Faker\Provider\Address::postcode.
func (g *Generator) Postcode() string {
	if g.loc.postcodeFn != nil {
		return g.loc.postcodeFn(g)
	}
	return ToUpper(g.bothifyUnchecked(g.pickString(g.loc.postcode)))
}

// State returns a random state or province name for the active locale.
//
// PHP equivalent: Address::state.
func (g *Generator) State() string {
	return g.pickString(g.loc.state)
}

// StateAbbr returns a random state abbreviation (en_US).
//
// PHP equivalent: Faker\Provider\en_US\Address::stateAbbr.
func (g *Generator) StateAbbr() string {
	return g.pickString(g.loc.stateAbbr)
}

// County returns a random county name (en_GB).
//
// PHP equivalent: Faker\Provider\en_GB\Address::county.
func (g *Generator) County() string {
	return g.pickString(g.loc.county)
}

// Region returns a random region name (fr_FR, fr_BE).
//
// PHP equivalent: Faker\Provider\fr_FR\Address::region.
func (g *Generator) Region() string {
	return g.pickString(g.loc.region)
}

// Province returns a random Belgian province name (fr_BE).
//
// PHP equivalent: Faker\Provider\fr_BE\Address::province.
func (g *Generator) Province() string {
	return g.pickString(g.loc.province)
}

// Department returns a random French department number and name (fr_FR, fr_BE).
//
// PHP equivalent: Faker\Provider\fr_FR\Address::department.
func (g *Generator) Department() (number, name string) {
	if len(g.loc.departments) == 0 {
		return "", ""
	}
	entry := g.loc.departments[int(g.rng.IntRange(0, int64(len(g.loc.departments)-1)))]
	return entry.Number, entry.Name
}

// DepartmentName returns a random French department name (fr_FR, fr_BE).
//
// PHP equivalent: Faker\Provider\fr_FR\Address::departmentName.
func (g *Generator) DepartmentName() string {
	_, name := g.Department()
	return name
}

// DepartmentNumber returns a random French department code (fr_FR, fr_BE).
//
// PHP equivalent: Faker\Provider\fr_FR\Address::departmentNumber.
func (g *Generator) DepartmentNumber() string {
	num, _ := g.Department()
	return num
}

// Address returns a random full postal address formatted for the active locale.
//
// PHP equivalent: Faker\Provider\Address::address.
func (g *Generator) Address() string {
	format := g.pickString(g.loc.addressFormats)
	res, err := g.Parse(format)
	if err != nil {
		return format
	}
	return res
}

// Country returns a random country name in the active locale's language.
//
// PHP equivalent: Faker\Provider\Address::country.
func (g *Generator) Country() string {
	return g.pickString(g.loc.country)
}

// Latitude returns a random latitude in signed degrees (defaults to [-90, 90])
// rounded to 6 decimal places.
//
// PHP equivalent: Faker\Provider\Address::latitude.
func (g *Generator) Latitude(minMax ...float64) (float64, error) {
	minVal, maxVal := -90.0, 90.0
	if len(minMax) >= 1 {
		minVal = minMax[0]
	}
	if len(minMax) >= 2 {
		maxVal = minMax[1]
	}
	if minVal < -90 || maxVal < -90 || minVal > 90 || maxVal > 90 {
		return 0, fmt.Errorf("%w: latitude bounds must be within [-90, 90]", ErrInvalidArgument)
	}
	return g.baseRandomFloat(6, minVal, maxVal), nil
}

// Longitude returns a random longitude in signed degrees (defaults to
// [-180, 180]) rounded to 6 decimal places.
//
// PHP equivalent: Faker\Provider\Address::longitude.
func (g *Generator) Longitude(minMax ...float64) (float64, error) {
	minVal, maxVal := -180.0, 180.0
	if len(minMax) >= 1 {
		minVal = minMax[0]
	}
	if len(minMax) >= 2 {
		maxVal = minMax[1]
	}
	if minVal < -180 || maxVal < -180 || minVal > 180 || maxVal > 180 {
		return 0, fmt.Errorf("%w: longitude bounds must be within [-180, 180]", ErrInvalidArgument)
	}
	return g.baseRandomFloat(6, minVal, maxVal), nil
}

// LocalCoordinates returns a random latitude and longitude pair.
//
// PHP equivalent: Faker\Provider\Address::localCoordinates.
func (g *Generator) LocalCoordinates() Coordinates {
	lat, _ := g.Latitude()
	lon, _ := g.Longitude()
	return Coordinates{Latitude: lat, Longitude: lon}
}
