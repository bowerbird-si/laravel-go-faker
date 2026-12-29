package faker

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
)

// --- Miscellaneous ---

// Provenance: emoji, ISO language, country, locale, and currency tables
// translated from fakerphp/faker v1.24.1 (src/Faker/Provider/Miscellaneous.php),
// MIT License.
var miscEmojis = []string{
	"\U0001F600", "\U0001F601", "\U0001F602", "\U0001F603",
	"\U0001F604", "\U0001F605", "\U0001F606", "\U0001F607",
	"\U0001F608", "\U0001F609", "\U0001F60A", "\U0001F60B",
	"\U0001F60C", "\U0001F60D", "\U0001F60E", "\U0001F60F",
	"\U0001F610", "\U0001F611", "\U0001F612", "\U0001F613",
	"\U0001F614", "\U0001F615", "\U0001F616", "\U0001F617",
	"\U0001F618", "\U0001F619", "\U0001F61A", "\U0001F61B",
	"\U0001F61C", "\U0001F61D", "\U0001F61E", "\U0001F61F",
	"\U0001F620", "\U0001F621", "\U0001F622", "\U0001F623",
	"\U0001F624", "\U0001F625", "\U0001F626", "\U0001F627",
	"\U0001F628", "\U0001F629", "\U0001F62A", "\U0001F62B",
	"\U0001F62C", "\U0001F62D", "\U0001F62E", "\U0001F62F",
	"\U0001F630", "\U0001F631", "\U0001F632", "\U0001F633",
	"\U0001F634", "\U0001F635", "\U0001F636", "\U0001F637",
}

var miscLanguageCodes = []string{
	"aa", "ab", "ae", "af", "ak", "am", "an", "ar", "as", "av",
	"ay", "az", "ba", "be", "bg", "bh", "bi", "bm", "bn", "bo",
	"br", "bs", "ca", "ce", "ch", "co", "cr", "cs", "cu", "cv",
	"cy", "da", "de", "dv", "dz", "ee", "el", "en", "eo", "es",
	"et", "eu", "fa", "ff", "fi", "fj", "fo", "fr", "fy", "ga",
	"gd", "gl", "gn", "gu", "gv", "ha", "he", "hi", "ho", "hr",
	"ht", "hu", "hy", "hz", "ia", "id", "ie", "ig", "ii", "ik",
	"io", "is", "it", "iu", "ja", "jv", "ka", "kg", "ki", "kj",
	"kk", "kl", "km", "kn", "ko", "kr", "ks", "ku", "kv", "kw",
	"ky", "la", "lb", "lg", "li", "ln", "lo", "lt", "lu", "lv",
	"mg", "mh", "mi", "mk", "ml", "mn", "mr", "ms", "mt", "my",
	"na", "nb", "nd", "ne", "ng", "nl", "nn", "no", "nr", "nv",
	"ny", "oc", "oj", "om", "or", "os", "pa", "pi", "pl", "ps",
	"pt", "qu", "rm", "rn", "ro", "ru", "rw", "sa", "sc", "sd",
	"se", "sg", "si", "sk", "sl", "sm", "sn", "so", "sq", "sr",
	"ss", "st", "su", "sv", "sw", "ta", "te", "tg", "th", "ti",
	"tk", "tl", "tn", "to", "tr", "ts", "tt", "tw", "ty", "ug",
	"uk", "ur", "uz", "ve", "vi", "vo", "wa", "wo", "xh", "yi",
	"yo", "za", "zh", "zu",
}

var miscCountryCodes = []string{
	"AD", "AE", "AF", "AG", "AI", "AL", "AM", "AO", "AQ", "AR",
	"AS", "AT", "AU", "AW", "AX", "AZ", "BA", "BB", "BD", "BE",
	"BF", "BG", "BH", "BI", "BJ", "BL", "BM", "BN", "BO", "BQ",
	"BR", "BS", "BT", "BW", "BY", "BZ", "CA", "CC", "CD", "CF",
	"CG", "CH", "CI", "CK", "CL", "CM", "CN", "CO", "CR", "CU",
	"CV", "CW", "CX", "CY", "CZ", "DE", "DJ", "DK", "DM", "DO",
	"DZ", "EC", "EE", "EG", "EH", "ER", "ES", "ET", "FI", "FJ",
	"FK", "FM", "FO", "FR", "GA", "GB", "GD", "GE", "GF", "GG",
	"GH", "GI", "GL", "GM", "GN", "GP", "GQ", "GR", "GS", "GT",
	"GU", "GW", "GY", "HK", "HN", "HR", "HT", "HU", "ID", "IE",
	"IL", "IM", "IN", "IO", "IQ", "IR", "IS", "IT", "JE", "JM",
	"JO", "JP", "KE", "KG", "KH", "KI", "KM", "KN", "KP", "KR",
	"KW", "KY", "KZ", "LA", "LB", "LC", "LI", "LK", "LR", "LS",
	"LT", "LU", "LV", "LY", "MA", "MC", "MD", "ME", "MF", "MG",
	"MH", "MK", "ML", "MM", "MN", "MO", "MP", "MQ", "MR", "MS",
	"MT", "MU", "MV", "MW", "MX", "MY", "MZ", "NA", "NC", "NE",
	"NF", "NG", "NI", "NL", "NO", "NP", "NR", "NU", "NZ", "OM",
	"PA", "PE", "PF", "PG", "PH", "PK", "PL", "PM", "PN", "PR",
	"PS", "PT", "PW", "PY", "QA", "RE", "RO", "RS", "RU", "RW",
	"SA", "SB", "SC", "SD", "SE", "SG", "SH", "SI", "SJ", "SK",
	"SL", "SM", "SN", "SO", "SR", "SS", "ST", "SV", "SX", "SY",
	"SZ", "TC", "TD", "TF", "TG", "TH", "TJ", "TK", "TL", "TM",
	"TN", "TO", "TR", "TT", "TV", "TW", "TZ", "UA", "UG", "UM",
	"US", "UY", "UZ", "VA", "VC", "VE", "VG", "VI", "VN", "VU",
	"WF", "WS", "YE", "YT", "ZA", "ZM", "ZW",
}

var miscCountryISOAlpha3 = []string{
	"ABW", "AFG", "AGO", "AIA", "ALA", "ALB", "AND", "ARE", "ARG", "ARM",
	"ASM", "ATA", "ATF", "ATG", "AUS", "AUT", "AZE", "BDI", "BEL", "BEN",
	"BES", "BFA", "BGD", "BGR", "BHR", "BHS", "BIH", "BLM", "BLR", "BLZ",
	"BMU", "BOL", "BRA", "BRB", "BRN", "BTN", "BVT", "BWA", "CAF", "CAN",
	"CCK", "CHE", "CHL", "CHN", "CIV", "CMR", "COD", "COG", "COK", "COL",
	"COM", "CPV", "CRI", "CUB", "CUW", "CXR", "CYM", "CYP", "CZE", "DEU",
	"DJI", "DMA", "DNK", "DOM", "DZA", "ECU", "EGY", "ERI", "ESH", "ESP",
	"EST", "ETH", "FIN", "FJI", "FLK", "FRA", "FRO", "FSM", "GAB", "GBR",
	"GEO", "GGY", "GHA", "GIB", "GIN", "GLP", "GMB", "GNB", "GNQ", "GRC",
	"GRD", "GRL", "GTM", "GUF", "GUM", "GUY", "HKG", "HMD", "HND", "HRV",
	"HTI", "HUN", "IDN", "IMN", "IND", "IOT", "IRL", "IRN", "IRQ", "ISL",
	"ISR", "ITA", "JAM", "JEY", "JOR", "JPN", "KAZ", "KEN", "KGZ", "KHM",
	"KIR", "KNA", "KOR", "KWT", "LAO", "LBN", "LBR", "LBY", "LCA", "LIE",
	"LKA", "LSO", "LTU", "LUX", "LVA", "MAC", "MAF", "MAR", "MCO", "MDA",
	"MDG", "MDV", "MEX", "MHL", "MKD", "MLI", "MLT", "MMR", "MNE", "MNG",
	"MNP", "MOZ", "MRT", "MSR", "MTQ", "MUS", "MWI", "MYS", "MYT", "NAM",
	"NCL", "NER", "NFK", "NGA", "NIC", "NIU", "NLD", "NOR", "NPL", "NRU",
	"NZL", "OMN", "PAK", "PAN", "PCN", "PER", "PHL", "PLW", "PNG", "POL",
	"PRI", "PRK", "PRT", "PRY", "PSE", "PYF", "QAT", "REU", "ROU", "RUS",
	"RWA", "SAU", "SDN", "SEN", "SGP", "SGS", "SHN", "SJM", "SLB", "SLE",
	"SLV", "SMR", "SOM", "SPM", "SRB", "SSD", "STP", "SUR", "SVK", "SVN",
	"SWE", "SWZ", "SXM", "SYC", "SYR", "TCA", "TCD", "TGO", "THA", "TJK",
	"TKL", "TKM", "TLS", "TON", "TTO", "TUN", "TUR", "TUV", "TWN", "TZA",
	"UGA", "UKR", "UMI", "URY", "USA", "UZB", "VAT", "VCT", "VEN", "VGB",
	"VIR", "VNM", "VUT", "WLF", "WSM", "YEM", "ZAF", "ZMB", "ZWE",
}

var miscLocales = []string{
	"aa_DJ", "aa_ER", "aa_ET",
	"af_NA", "af_ZA", "ak_GH",
	"am_ET", "ar_AE", "ar_BH", "ar_DZ",
	"ar_EG", "ar_IQ", "ar_JO", "ar_KW", "ar_LB",
	"ar_LY", "ar_MA", "ar_OM", "ar_QA", "ar_SA",
	"ar_SD", "ar_SY", "ar_TN", "ar_YE",
	"as_IN", "az_AZ", "be_BY",
	"bg_BG", "bn_BD", "bn_IN",
	"bo_CN", "bo_IN", "bs_BA",
	"byn_ER", "ca_ES",
	"cch_NG", "cs_CZ",
	"cy_GB", "da_DK", "de_AT",
	"de_BE", "de_CH", "de_DE", "de_LI", "de_LU",
	"dv_MV", "dz_BT",
	"ee_GH", "ee_TG", "el_CY", "el_GR",
	"en_AS", "en_AU", "en_BE", "en_BW",
	"en_BZ", "en_CA", "en_GB", "en_GU", "en_HK",
	"en_IE", "en_IN", "en_JM", "en_MH", "en_MP",
	"en_MT", "en_NA", "en_NZ", "en_PH", "en_PK",
	"en_SG", "en_TT", "en_UM", "en_US", "en_VI",
	"en_ZA", "en_ZW", "es_AR",
	"es_BO", "es_CL", "es_CO", "es_CR", "es_DO",
	"es_EC", "es_ES", "es_GT", "es_HN", "es_MX",
	"es_NI", "es_PA", "es_PE", "es_PR", "es_PY",
	"es_SV", "es_US", "es_UY", "es_VE",
	"et_EE", "eu_ES", "fa_AF",
	"fa_IR", "fi_FI", "fil_PH",
	"fo_FO", "fr_BE", "fr_CA",
	"fr_CH", "fr_FR", "fr_LU", "fr_MC", "fr_SN",
	"fur_IT", "ga_IE",
	"gaa_GH", "gez_ER", "gez_ET",
	"gl_ES", "gsw_CH", "gu_IN",
	"gv_GB", "ha_GH", "ha_NE",
	"ha_NG", "ha_SD", "haw_US",
	"he_IL", "hi_IN", "hr_HR",
	"hu_HU", "hy_AM",
	"id_ID", "ig_NG",
	"ii_CN", "is_IS",
	"it_CH", "it_IT",
	"ja_JP", "ka_GE", "kaj_NG",
	"kam_KE", "kcg_NG",
	"kfo_CI", "kk_KZ", "kl_GL",
	"km_KH", "kn_IN",
	"ko_KR", "kok_IN", "kpe_GN",
	"kpe_LR", "ku_IQ", "ku_IR", "ku_SY",
	"ku_TR", "kw_GB", "ky_KG",
	"ln_CD", "ln_CG", "lo_LA",
	"lt_LT", "lv_LV",
	"mk_MK", "ml_IN", "mn_CN",
	"mn_MN", "mr_IN",
	"ms_BN", "ms_MY", "mt_MT",
	"my_MM", "nb_NO", "nds_DE",
	"ne_IN", "ne_NP", "nl_BE",
	"nl_NL", "nn_NO",
	"nr_ZA", "nso_ZA", "ny_MW",
	"oc_FR", "om_ET", "om_KE",
	"or_IN", "pa_IN", "pa_PK",
	"pl_PL", "ps_AF",
	"pt_BR", "pt_PT", "ro_MD", "ro_RO",
	"ru_RU", "ru_UA", "rw_RW",
	"sa_IN", "se_FI", "se_NO",
	"sh_BA", "sh_CS", "sh_YU",
	"si_LK", "sid_ET", "sk_SK",
	"sl_SI", "so_DJ", "so_ET",
	"so_KE", "so_SO", "sq_AL",
	"sr_BA", "sr_CS", "sr_ME", "sr_RS", "sr_YU",
	"ss_SZ", "ss_ZA", "st_LS",
	"st_ZA", "sv_FI", "sv_SE",
	"sw_KE", "sw_TZ", "syr_SY",
	"ta_IN", "te_IN", "tg_TJ",
	"th_TH", "ti_ER", "ti_ET",
	"tig_ER", "tn_ZA",
	"to_TO", "tr_TR",
	"trv_TW", "ts_ZA", "tt_RU",
	"ug_CN", "uk_UA",
	"ur_IN", "ur_PK", "uz_AF", "uz_UZ",
	"ve_ZA", "vi_VN",
	"wal_ET", "wo_SN", "xh_ZA",
	"yo_NG", "zh_CN", "zh_HK",
	"zh_MO", "zh_SG", "zh_TW", "zu_ZA",
}

var miscCurrencyCodes = []string{
	"AED", "AFN", "ALL", "AMD", "ANG", "AOA", "ARS", "AUD", "AWG", "AZN",
	"BAM", "BBD", "BDT", "BGN", "BHD", "BIF", "BMD", "BND", "BOB", "BRL",
	"BSD", "BTN", "BWP", "BYN", "BZD", "CAD", "CDF", "CHF", "CLP", "CNY",
	"COP", "CRC", "CUC", "CUP", "CVE", "CZK", "DJF", "DKK", "DOP", "DZD",
	"EGP", "ERN", "ETB", "EUR", "FJD", "FKP", "GBP", "GEL", "GHS", "GIP",
	"GMD", "GNF", "GTQ", "GYD", "HKD", "HNL", "HTG", "HUF", "IDR", "ILS",
	"INR", "IQD", "IRR", "ISK", "JMD", "JOD", "JPY", "KES", "KGS", "KHR",
	"KMF", "KPW", "KRW", "KWD", "KYD", "KZT", "LAK", "LBP", "LKR", "LRD",
	"LSL", "LYD", "MAD", "MDL", "MGA", "MKD", "MMK", "MNT", "MOP", "MRU",
	"MUR", "MVR", "MWK", "MXN", "MYR", "MZN", "NAD", "NGN", "NIO", "NOK",
	"NPR", "NZD", "OMR", "PAB", "PEN", "PGK", "PHP", "PKR", "PLN", "PYG",
	"QAR", "RON", "RSD", "RUB", "RWF", "SAR", "SBD", "SCR", "SDG", "SEK",
	"SGD", "SHP", "SLL", "SOS", "SRD", "SSP", "STN", "SYP", "SZL", "THB",
	"TJS", "TMT", "TND", "TOP", "TRY", "TTD", "TWD", "TZS", "UAH", "UGX",
	"USD", "UYU", "UZS", "VES", "VND", "VUV", "WST", "XAF", "XCD", "XOF",
	"XPF", "YER", "ZAR", "ZMW",
}

// Boolean returns true with chanceOfGettingTrue percent probability (default 50).
//
// PHP equivalent: Faker\Provider\Miscellaneous::boolean.
func (g *Generator) Boolean(chanceOfGettingTrue ...int) bool {
	chance := 50
	if len(chanceOfGettingTrue) > 0 {
		chance = chanceOfGettingTrue[0]
	}
	return int(g.rng.IntRange(1, 100)) <= chance
}

// MD5 returns a random 32-character lowercase hexadecimal MD5 digest.
//
// PHP equivalent: Faker\Provider\Miscellaneous::md5.
func (g *Generator) MD5() string {
	s := strconv.FormatInt(g.rng.IntRange(0, MTGetRandMax), 10)
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

// SHA1 returns a random 40-character lowercase hexadecimal SHA-1 digest.
//
// PHP equivalent: Faker\Provider\Miscellaneous::sha1.
func (g *Generator) SHA1() string {
	s := strconv.FormatInt(g.rng.IntRange(0, MTGetRandMax), 10)
	sum := sha1.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

// SHA256 returns a random 64-character lowercase hexadecimal SHA-256 digest.
//
// PHP equivalent: Faker\Provider\Miscellaneous::sha256.
func (g *Generator) SHA256() string {
	s := strconv.FormatInt(g.rng.IntRange(0, MTGetRandMax), 10)
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// LocaleCode returns a random ICU locale identifier (for example "fr_FR").
//
// PHP equivalent: Faker\Provider\Miscellaneous::locale.
func (g *Generator) LocaleCode() string {
	return g.pickString(miscLocales)
}

// CountryCode returns a random ISO 3166-1 alpha-2 country code.
//
// PHP equivalent: Faker\Provider\Miscellaneous::countryCode.
func (g *Generator) CountryCode() string {
	return g.pickString(miscCountryCodes)
}

// CountryISOAlpha3 returns a random ISO 3166-1 alpha-3 country code.
//
// PHP equivalent: Faker\Provider\Miscellaneous::countryISOAlpha3.
func (g *Generator) CountryISOAlpha3() string {
	return g.pickString(miscCountryISOAlpha3)
}

// LanguageCode returns a random ISO 639-1 language code.
//
// PHP equivalent: Faker\Provider\Miscellaneous::languageCode.
func (g *Generator) LanguageCode() string {
	return g.pickString(miscLanguageCodes)
}

// CurrencyCode returns a random ISO 4217 currency code.
//
// PHP equivalent: Faker\Provider\Miscellaneous::currencyCode.
func (g *Generator) CurrencyCode() string {
	return g.pickString(miscCurrencyCodes)
}

// Emoji returns a random emoji character (U+1F600 through U+1F637).
//
// PHP equivalent: Faker\Provider\Miscellaneous::emoji.
func (g *Generator) Emoji() string {
	return g.pickString(miscEmojis)
}

// --- Barcode ---

// EAN13 returns a random valid 13-digit EAN-13 barcode.
//
// PHP equivalent: Faker\Generator::ean13.
func (g *Generator) EAN13() string {
	code := g.numerifyUnchecked("############")
	check, _ := EANChecksum(code)
	return code + strconv.Itoa(check)
}

// EAN8 returns a random valid 8-digit EAN-8 barcode.
//
// PHP equivalent: Faker\Generator::ean8.
func (g *Generator) EAN8() string {
	code := g.numerifyUnchecked("#######")
	check, _ := EANChecksum(code)
	return code + strconv.Itoa(check)
}

// ISBN10 returns a random valid 10-character ISBN-10 code.
//
// PHP equivalent: Faker\Generator::isbn10.
func (g *Generator) ISBN10() string {
	code := g.numerifyUnchecked("#########")
	check, _ := ISBN10Checksum(code)
	return code + check
}

// ISBN13 returns a random valid 13-digit ISBN-13 code starting with 978 or 979.
//
// PHP equivalent: Faker\Generator::isbn13.
func (g *Generator) ISBN13() string {
	code := "97" + strconv.FormatInt(g.rng.IntRange(8, 9), 10) + g.numerifyUnchecked("#########")
	check, _ := EANChecksum(code)
	return code + strconv.Itoa(check)
}

// --- UUID ---

// UUID returns a deterministic RFC 4122 version-3 UUID string matching
// FakerPHP's uuid() / uuid3().
//
// PHP equivalent: Faker\Provider\Uuid::uuid / Faker\Core\Uuid::uuid3.
func (g *Generator) UUID() string {
	return g.UUID3()
}

// UUID3 returns a deterministic RFC 4122 version-3 UUID string.
//
// PHP equivalent: Faker\Core\Uuid::uuid3.
func (g *Generator) UUID3() string {
	a := g.rng.IntRange(0, MTGetRandMax)
	b := g.rng.IntRange(0, MTGetRandMax)
	seed := strconv.FormatInt(a, 10) + "#" + strconv.FormatInt(b, 10)
	h := md5.Sum([]byte(seed))

	tLo := (uint32(h[0]) << 24) | (uint32(h[1]) << 16) | (uint32(h[2]) << 8) | uint32(h[3])
	tMi := (uint16(h[4]) << 8) | uint16(h[5])
	tHi := ((uint16(h[6])<<8)|uint16(h[7]))&0x0fff | (3 << 12)
	csHi := (h[8] & 0x3f) | (1 << 7)
	csLo := h[9]

	return fmt.Sprintf(
		"%08x-%04x-%04x-%02x%02x-%02x%02x%02x%02x%02x%02x",
		tLo, tMi, tHi, csHi, csLo,
		h[10], h[11], h[12], h[13], h[14], h[15],
	)
}

// --- Medical (Blood) ---

var (
	bloodTypes     = []string{"A", "AB", "B", "O"}
	bloodRhFactors = []string{"+", "-"}
)

// BloodType returns a random ABO blood type ("A", "AB", "B", or "O").
//
// PHP equivalent: Faker\Generator::bloodType.
func (g *Generator) BloodType() string {
	return g.pickString(bloodTypes)
}

// BloodRh returns a random Rhesus factor ("+" or "-").
//
// PHP equivalent: Faker\Generator::bloodRh.
func (g *Generator) BloodRh() string {
	return g.pickString(bloodRhFactors)
}

// BloodGroup returns a random ABO blood group with Rhesus factor (for example "AB+").
//
// PHP equivalent: Faker\Generator::bloodGroup.
func (g *Generator) BloodGroup() string {
	return g.BloodType() + g.BloodRh()
}

// --- Version (Semver) ---

var semverPreReleaseIdentifiers = []string{"alpha", "beta", "rc"}

// Semver returns a semantic version 2.0.0 string with optional pre-release and
// build metadata components.
//
// PHP equivalent: Faker\Generator::semver($preRelease, $build).
func (g *Generator) Semver(preRelease, build bool) string {
	major := g.rng.IntRange(0, 9)
	minor := g.rng.IntRange(0, 99)
	patch := g.rng.IntRange(0, 99)

	pre := ""
	if preRelease && g.rng.IntRange(0, 1) == 1 {
		ident := g.pickString(semverPreReleaseIdentifiers)
		if g.rng.IntRange(0, 1) == 1 {
			ident += "." + strconv.FormatInt(g.rng.IntRange(1, 99), 10)
		}
		pre = "-" + ident
	}

	bld := ""
	if build && g.rng.IntRange(0, 1) == 1 {
		if g.rng.IntRange(0, 1) == 1 {
			sum := sha1.Sum([]byte(g.lexifyUnchecked("??????")))
			bld = "+" + hex.EncodeToString(sum[:])[:7]
		} else {
			bld = "+" + g.Date("YmdHis")
		}
	}

	return fmt.Sprintf("%d.%d.%d%s%s", major, minor, patch, pre, bld)
}

// --- Biased ---

// BiasSqrt is the default square-root weighting function for [Generator.BiasedNumberBetween].
func BiasSqrt(x float64) float64 { return math.Sqrt(x) }

// BiasUnbiased gives equal probability across the entire range.
func BiasUnbiased(_ float64) float64 { return 1 }

// BiasLinearLow favors lower values linearly.
func BiasLinearLow(x float64) float64 { return 1 - x }

// BiasLinearHigh favors higher values linearly.
func BiasLinearHigh(x float64) float64 { return x }

// BiasedNumberBetween returns a biased integer between min and max inclusive
// according to distribution function fn (defaults to [BiasSqrt] when nil).
// Returns [ErrOverflow] if fn rejects every candidate across [DefaultMaxRetries]
// draws (for example a function that always returns 0).
//
// PHP equivalent: Faker\Provider\Biased::biasedNumberBetween.
func (g *Generator) BiasedNumberBetween(min, max int64, fn func(float64) float64) (int64, error) {
	if fn == nil {
		fn = math.Sqrt
	}
	if min > max {
		min, max = max, min
	}
	for range DefaultMaxRetries {
		x := g.rng.Float64()
		y := g.rng.Float64HalfOpen()
		if fn(x) >= y {
			span := float64(uint64(max)-uint64(min)) + 1
			val := math.Floor(x*span + float64(min))
			if val >= float64(max) {
				return max, nil
			}
			if val <= float64(min) {
				return min, nil
			}
			return int64(val), nil
		}
	}
	return 0, fmt.Errorf("%w: biasedNumberBetween failed to accept a value within %d retries", ErrOverflow, DefaultMaxRetries)
}

// --- Image (placeholder URLs only; never performs network access) ---

// ImageBaseURL is the placeholder image base URL matching Faker\Provider\Image::BASE_URL.
const ImageBaseURL = "https://via.placeholder.com"

// ImageURLOption configures [Generator.ImageURL].
type ImageURLOption func(*imageURLConfig)

type imageURLConfig struct {
	width     int
	height    int
	category  string
	hasCat    bool
	randomize bool
	word      string
	hasWord   bool
	gray      bool
	format    string
}

// WithImageSize sets width and height for [Generator.ImageURL].
func WithImageSize(width, height int) ImageURLOption {
	return func(c *imageURLConfig) {
		c.width = width
		c.height = height
	}
}

// WithImageCategory sets the category text parameter for [Generator.ImageURL].
func WithImageCategory(category string) ImageURLOption {
	return func(c *imageURLConfig) {
		c.category = category
		c.hasCat = true
	}
}

// WithImageWord sets the custom text word parameter for [Generator.ImageURL].
func WithImageWord(word string) ImageURLOption {
	return func(c *imageURLConfig) {
		c.word = word
		c.hasWord = true
	}
}

// WithImageRandomize controls whether [Generator.ImageURL] appends a random
// lorem word to the placeholder query string (default true).
func WithImageRandomize(randomize bool) ImageURLOption {
	return func(c *imageURLConfig) {
		c.randomize = randomize
	}
}

// WithImageGray selects a neutral gray background ("CCCCCC") instead of a
// random safe hex color.
func WithImageGray(gray bool) ImageURLOption {
	return func(c *imageURLConfig) {
		c.gray = gray
	}
}

// WithImageFormat sets the image extension ("png", "jpg", or "jpeg").
func WithImageFormat(format string) ImageURLOption {
	return func(c *imageURLConfig) {
		c.format = format
	}
}

// ImageURL builds a deterministic placeholder image URL without performing any
// network requests.
//
// PHP equivalent: Faker\Provider\Image::imageUrl.
func (g *Generator) ImageURL(opts ...ImageURLOption) (string, error) {
	cfg := imageURLConfig{
		width:     640,
		height:    480,
		randomize: true,
		format:    "png",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if cfg.width <= 0 || cfg.height <= 0 {
		return "", fmt.Errorf("%w: image dimensions must be positive", ErrInvalidArgument)
	}
	switch strings.ToLower(cfg.format) {
	case "jpg", "jpeg", "png":
	default:
		return "", fmt.Errorf("%w: invalid image format %q (allowed: jpg, jpeg, png)", ErrInvalidArgument, cfg.format)
	}

	size := fmt.Sprintf("%dx%d.%s", cfg.width, cfg.height, cfg.format)
	var parts []string
	if cfg.hasCat {
		parts = append(parts, cfg.category)
	}
	if cfg.hasWord {
		parts = append(parts, cfg.word)
	}
	if cfg.randomize {
		parts = append(parts, g.Word())
	}

	bg := "CCCCCC"
	if !cfg.gray {
		bg = strings.TrimPrefix(g.SafeHexColor(), "#")
	}

	query := ""
	if len(parts) > 0 {
		query = "?text=" + url.QueryEscape(strings.Join(parts, " "))
	}
	return fmt.Sprintf("%s/%s/%s%s", ImageBaseURL, size, bg, query), nil
}

// Image always returns [ErrNetworkDisabled] because this package never makes
// outbound network requests. Use [Generator.ImageURL] for placeholder URLs.
//
// PHP equivalent: Faker\Provider\Image::image (deliberately diverged).
func (g *Generator) Image(_ string, _ ...ImageURLOption) (string, error) {
	return "", ErrNetworkDisabled
}
