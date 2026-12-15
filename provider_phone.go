package faker

// Provenance: E.164 phone formats translated from fakerphp/faker v1.24.1
// (src/Faker/Provider/PhoneNumber.php), MIT License.
var baseE164Formats = []string{
	"+1##########", "+7##########", "+20##########", "+27##########",
	"+30##########", "+31##########", "+32#########", "+33#########",
	"+34#########", "+36#########", "+39##########", "+40#########",
	"+41#########", "+43##########", "+44##########", "+45########",
	"+46##########", "+47########", "+48##########", "+49##########",
	"+51#########", "+52##########", "+53##########", "+54##########",
	"+55#########", "+56##########", "+57##########", "+58##########",
	"+60##########", "+61##########", "+62##########", "+63##########",
	"+64##########", "+65##########", "+66##########", "+81##########",
	"+82##########", "+84##########", "+86##########", "+90##########",
	"+91##########", "+92##########", "+93#########", "+94#########",
	"+95##########", "+98##########", "+211#########", "+212#########",
	"+213#########", "+216########", "+218#########", "+220#######",
	"+221#########", "+222########", "+223########", "+224#########",
	"+225##########", "+226########", "+227########", "+228########",
	"+229########", "+230########", "+231#########", "+232########",
	"+233#########", "+234##########", "+235########", "+236########",
	"+237#########", "+238#######", "+239#######", "+240#########",
	"+241########", "+242#########", "+243#########", "+244#########",
	"+245#########", "+246#######", "+247######", "+248#######",
	"+249#########", "+250#########", "+251#########", "+252#########",
	"+253########", "+254##########", "+255#########", "+256#########",
	"+257########", "+258#########", "+260#########", "+261#########",
	"+262#########", "+263##########", "+264#########", "+265#########",
	"+266########", "+267##########", "+268#########", "+269#######",
	"+290#####", "+291#######", "+297#######", "+298######",
	"+299######", "+350########", "+351#########", "+352##########",
	"+353##########", "+354#########", "+355#########", "+356########",
	"+357########", "+358##########", "+359#########", "+370########",
	"+371########", "+372##########", "+373########", "+374########",
	"+375##########", "+376#########", "+377#########", "+378##########",
	"+380##########", "+381##########", "+382#########", "+383#########",
	"+385#########", "+386########", "+387#########", "+389########",
	"+420#########", "+421#########", "+423#########", "+500#####",
	"+501#######", "+502########", "+503########", "+504########",
	"+505########", "+506########", "+507##########", "+508#########",
	"+509########", "+590#########", "+591#########", "+592#######",
	"+593##########", "+594#########", "+595##########", "+596#########",
	"+597#######", "+598##########", "+599########", "+670########",
	"+672######", "+673#######", "+674#######", "+675########",
	"+676#######", "+677#######", "+678#######", "+679#######",
	"+680#######", "+681#########", "+682#####", "+683#######",
	"+685##########", "+686########", "+687######", "+688#######",
	"+689#########", "+690#######", "+691#######", "+692#######",
	"+800########", "+808########", "+850##########", "+852#########",
	"+853########", "+855##########", "+856##########", "+870#########",
	"+878############", "+880##########", "+881#########", "+882##########",
	"+883#########", "+886##########", "+888###########", "+960##########",
	"+961########", "+962#########", "+963#########", "+964##########",
	"+965########", "+966##########", "+967#########", "+968#########",
	"+970##########", "+971##########", "+972##########", "+973########",
	"+974########", "+975########", "+976##########", "+977##########",
	"+979#########", "+992#########", "+993########", "+994#########",
	"+995#########", "+996#########", "+998#########",
}

// PhoneNumber returns a random synthetic phone number formatted for the active
// locale.
//
// PHP equivalent: Faker\Provider\PhoneNumber::phoneNumber.
func (g *Generator) PhoneNumber() string {
	format := g.pickString(g.loc.phoneFormats)
	parsed, err := g.Parse(format)
	if err != nil {
		parsed = format
	}
	return g.numerifyUnchecked(parsed)
}

// E164PhoneNumber returns a random synthetic E.164 phone number formatted for
// the active locale.
//
// PHP equivalent: Faker\Provider\PhoneNumber::e164PhoneNumber.
func (g *Generator) E164PhoneNumber() string {
	format := g.pickString(g.loc.e164Formats)
	parsed, err := g.Parse(format)
	if err != nil {
		parsed = format
	}
	return g.numerifyUnchecked(parsed)
}

// IMEI returns a random 15-digit Luhn-valid synthetic IMEI number.
//
// PHP equivalent: Faker\Provider\PhoneNumber::imei.
func (g *Generator) IMEI() string {
	base := g.numerifyUnchecked("##############")
	digit, _ := LuhnComputeCheckDigit(base)
	return base + digit
}

// MobileNumber returns a random synthetic mobile phone number (en_GB, fr_FR,
// de_DE).
//
// PHP equivalent: PhoneNumber::mobileNumber.
func (g *Generator) MobileNumber() string {
	format := g.pickString(g.loc.mobileFormats)
	parsed, err := g.Parse(format)
	if err != nil {
		parsed = format
	}
	return g.numerifyUnchecked(parsed)
}

// TollFreeAreaCode returns a random toll-free area code (en_US, de_DE).
//
// PHP equivalent: PhoneNumber::tollFreeAreaCode.
func (g *Generator) TollFreeAreaCode() string {
	return g.pickString(g.loc.tollFreeAreaCodes)
}

// TollFreePhoneNumber returns a random synthetic toll-free phone number
// (en_US, de_DE).
//
// PHP equivalent: PhoneNumber::tollFreePhoneNumber.
func (g *Generator) TollFreePhoneNumber() string {
	format := g.pickString(g.loc.tollFreeFormats)
	parsed, err := g.Parse(format)
	if err != nil {
		parsed = format
	}
	return g.numerifyUnchecked(parsed)
}

// PhoneNumberWithExtension returns a random synthetic phone number with an
// extension (en_US).
//
// PHP equivalent: Faker\Provider\en_US\PhoneNumber::phoneNumberWithExtension.
func (g *Generator) PhoneNumberWithExtension() string {
	format := g.pickString(g.loc.formatsWithExtension)
	parsed, err := g.Parse(format)
	if err != nil {
		parsed = format
	}
	return g.numerifyUnchecked(parsed)
}

// AreaCode returns a random telephone area code (en_US, de_DE).
//
// PHP equivalent: PhoneNumber::areaCode.
func (g *Generator) AreaCode() string {
	if g.loc.areaCodeFn != nil {
		return g.loc.areaCodeFn(g)
	}
	if len(g.loc.areaCodeRegexes) > 0 {
		out, err := g.Regexify(g.pickString(g.loc.areaCodeRegexes))
		if err == nil {
			return out
		}
	}
	return ""
}

// ExchangeCode returns a random NANP exchange code (en_US).
//
// PHP equivalent: Faker\Provider\en_US\PhoneNumber::exchangeCode.
func (g *Generator) ExchangeCode() string {
	if g.loc.exchangeCodeFn != nil {
		return g.loc.exchangeCodeFn(g)
	}
	return ""
}

// MobileCode returns a random mobile prefix code (de_DE).
//
// PHP equivalent: Faker\Provider\de_DE\PhoneNumber::mobileCode.
func (g *Generator) MobileCode() string {
	if g.loc.mobileCodeFn != nil {
		return g.loc.mobileCodeFn(g)
	}
	return g.pickString(g.loc.mobileCodes)
}

// ServiceNumber returns a random French 08 service number (fr_FR).
//
// PHP equivalent: Faker\Provider\fr_FR\PhoneNumber::serviceNumber.
func (g *Generator) ServiceNumber() string {
	format := g.pickString(g.loc.serviceFormats)
	parsed, err := g.Parse(format)
	if err != nil {
		parsed = format
	}
	return g.numerifyUnchecked(parsed)
}

// PhoneNumber06 returns a synthetic French 06 mobile number without separator (fr_FR).
//
// PHP equivalent: Faker\Provider\fr_FR\PhoneNumber::phoneNumber06.
func (g *Generator) PhoneNumber06() string {
	return g.frPhoneNumber06("")
}

// PhoneNumber06WithSeparator returns a synthetic French 06 mobile number with space separators (fr_FR).
//
// PHP equivalent: Faker\Provider\fr_FR\PhoneNumber::phoneNumber06WithSeparator.
func (g *Generator) PhoneNumber06WithSeparator() string {
	return g.frPhoneNumber06(" ")
}

// PhoneNumber07 returns a synthetic French 07 mobile number without separator (fr_FR).
//
// PHP equivalent: Faker\Provider\fr_FR\PhoneNumber::phoneNumber07.
func (g *Generator) PhoneNumber07() string {
	return g.frPhoneNumber07("")
}

// PhoneNumber07WithSeparator returns a synthetic French 07 mobile number with space separators (fr_FR).
//
// PHP equivalent: Faker\Provider\fr_FR\PhoneNumber::phoneNumber07WithSeparator.
func (g *Generator) PhoneNumber07WithSeparator() string {
	return g.frPhoneNumber07(" ")
}

// PhoneNumber08 returns a synthetic French 08 service number without separator (fr_FR).
//
// PHP equivalent: Faker\Provider\fr_FR\PhoneNumber::phoneNumber08.
func (g *Generator) PhoneNumber08() string {
	return g.frPhoneNumber08("")
}

// PhoneNumber08WithSeparator returns a synthetic French 08 service number with space separators (fr_FR).
//
// PHP equivalent: Faker\Provider\fr_FR\PhoneNumber::phoneNumber08WithSeparator.
func (g *Generator) PhoneNumber08WithSeparator() string {
	return g.frPhoneNumber08(" ")
}

func (g *Generator) frPhoneNumber06(sep string) string {
	prefixes := []string{
		"01", "02", "03", "04", "05", "06", "07", "08", "09", "10",
		"11", "12", "13", "14", "15", "16", "17", "18", "19", "20",
		"21", "22", "23", "24", "25", "26", "27", "28", "29", "30",
		"31", "32", "33", "34", "35", "36", "37", "38", "39", "40",
		"41", "42", "43", "44", "45", "46", "47", "48", "49", "50",
		"51", "52", "53", "54", "55", "56", "57", "58", "59", "60",
		"61", "62", "63", "64", "65", "66", "67", "68", "69", "70",
		"71", "72", "73", "74", "75", "76", "77", "78", "79", "80",
		"81", "82", "83", "84", "85", "86", "87", "88", "89", "95",
		"98", "99",
	}
	return g.numerifyUnchecked(g.pickString(prefixes) + sep + "##" + sep + "##" + sep + "##")
}

func (g *Generator) frPhoneNumber07(sep string) string {
	prefixes := []string{
		"30", "31", "32", "33", "34", "35", "36", "37", "38", "39",
		"40", "41", "42", "43", "44", "45", "46", "47", "48", "49",
		"50", "51", "52", "53", "54", "55", "56", "57", "58", "59",
		"60", "61", "62", "63", "64", "65", "66", "67", "68", "69",
		"70", "71", "72", "73", "74", "75", "76", "77", "78", "79",
		"80", "81", "82", "83", "84", "85", "86", "87", "88", "89",
	}
	return g.numerifyUnchecked(g.pickString(prefixes) + sep + "##" + sep + "##" + sep + "##")
}

func (g *Generator) frPhoneNumber08(sep string) string {
	regexes := []string{
		`0[0-5]` + sep + `\d{2}` + sep + `\d{2}` + sep + `\d{2}`,
		`06` + sep + `[0-7]\d` + sep + `\d{2}` + sep + `\d{2}`,
		`06` + sep + `8[0-8]` + sep + `\d{2}` + sep + `\d{2}`,
		`0[7-9]` + sep + `\d{2}` + sep + `\d{2}` + sep + `\d{2}`,
		`1[0-1]` + sep + `\d{2}` + sep + `\d{2}` + sep + `\d{2}`,
		`1[2-9]` + sep + `\d{2}` + sep + `\d{2}` + sep + `\d{2}`,
		`2[0-1]` + sep + `\d{2}` + sep + `\d{2}` + sep + `\d{2}`,
		`2[5-6]` + sep + `\d{2}` + sep + `\d{2}` + sep + `\d{2}`,
		`36` + sep + `\d{2}` + sep + `\d{2}` + sep + `\d{2}`,
		`6[0-8]` + sep + `\d{2}` + sep + `\d{2}` + sep + `\d{2}`,
		`9[0-3]` + sep + `\d{2}` + sep + `\d{2}` + sep + `\d{2}`,
		`9[7-9]` + sep + `\d{2}` + sep + `\d{2}` + sep + `\d{2}`,
	}
	out, err := g.Regexify(g.pickString(regexes))
	if err != nil {
		return ""
	}
	return out
}
