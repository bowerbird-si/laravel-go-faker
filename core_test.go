package faker_test

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bowerbird-si/laravel-go-faker"
)

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// TestCoreProvidersMatchPHPOracleHashes verifies byte-for-byte determinism
// against PHP 8.5 / fakerphp/faker v1.24.1 using SHA-256 digests only (never
// storing plaintext personal identifiers in repository files).
func TestCoreProvidersMatchPHPOracleHashes(t *testing.T) {
	t.Parallel()

	fixedNow := time.Unix(1700000000, 0).UTC()
	fixedClock := func() time.Time { return fixedNow }

	cases := []struct {
		name string
		want string
		fn   func(*faker.Generator) (string, error)
	}{
		{"randomDigit", "d4735e3a265e16eee03f59718b9b5d03019c07d8b6c51f90da3a666eec13ab35", func(g *faker.Generator) (string, error) { return strconv.Itoa(g.RandomDigit()), nil }},
		{"randomDigitNotNull", "7902699be42c8a8e46fbbb4501726517e86b22c56a189f7625a6da49081b2451", func(g *faker.Generator) (string, error) { return strconv.Itoa(g.RandomDigitNotNull()), nil }},
		{"randomDigitNotZero", "7902699be42c8a8e46fbbb4501726517e86b22c56a189f7625a6da49081b2451", func(g *faker.Generator) (string, error) { return strconv.Itoa(g.RandomDigitNotZero()), nil }},
		{"randomDigitNot_5", "7902699be42c8a8e46fbbb4501726517e86b22c56a189f7625a6da49081b2451", func(g *faker.Generator) (string, error) { return strconv.Itoa(g.RandomDigitNot(5)), nil }},
		{"numberBetween", "7ed00270e394c3e190d18a977f5d0e1ed889bdc03a637e8fe35f00946841b0bf", func(g *faker.Generator) (string, error) { return strconv.FormatInt(g.NumberBetween(-50, 50), 10), nil }},
		{"randomNumber", "1938263a39c0e342635e34a9c0de0a6cd946dc2dde76c37854b4fe6f71659d13", func(g *faker.Generator) (string, error) { return strconv.FormatInt(g.RandomNumber(), 10), nil }},
		{"randomNumber_5_strict", "1a904413b13b5d3e4641abad4e5a22c12ce635aa5294a4d11b2def78f8da6a5b", func(g *faker.Generator) (string, error) {
			v, err := g.RandomNumberWith(5, true)
			return strconv.FormatInt(v, 10), err
		}},
		{"randomFloat_2_0_10", "cfad698a4c2bf6cc95a945e56bb3ba98132ea87a27b6325d868fa66da8d39aca", func(g *faker.Generator) (string, error) {
			return strconv.FormatFloat(g.RandomFloatWith(2, 0, 10), 'f', -1, 64), nil
		}},
		{"randomLetter", "043a718774c572bd8a25adbeb1bfcd5c0256ae11cecf9f9c3f925d0e52beaf89", func(g *faker.Generator) (string, error) { return g.RandomLetter(), nil }},
		{"randomAscii", "559aead08264d5795d3909718cdd05abd49572e84fe55590eef31a88a08fdffd", func(g *faker.Generator) (string, error) { return g.RandomASCII(), nil }},
		{"numerify", "4df8690e6bb2804771233ca5143b91eb34ad12f72020ceb73cc8aa2d0688583a", func(g *faker.Generator) (string, error) { return g.Numerify("INV-####-%%%%-############") }},
		{"lexify", "0a712e22f0098c9ab4cd19775645cd86ca10ef2975b65c415a4630a0ed9973c7", func(g *faker.Generator) (string, error) { return g.Lexify("id-????-??") }},
		{"bothify", "25e82bd5308ce0c2cd43e8e5513e27e51cd1629eec6f22cbea3d5ca2035d660d", func(g *faker.Generator) (string, error) { return g.Bothify("**-##-??-**") }},
		{"asciify", "2165088d6a1f624302114e6c403fe70ca63564c0992cfcf1769edef2b7bc20fa", func(g *faker.Generator) (string, error) { return g.Asciify("pw-********") }},
		{"regexify_simple", "ee2869fa2947cd9f6ae7ac4f00bf21da413697bb4a56af87640f139de9f2e113", func(g *faker.Generator) (string, error) { return g.Regexify(`[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,4}`) }},
		{"shuffleString", "13557a67400836975821ef2806f33f13511aa828cdc3260a40a3cc7b21ca8993", func(g *faker.Generator) (string, error) { return g.ShuffleString("hello, world!"), nil }},
		{"word", "a56145270ce6b3bebd1dd012b73948677dd618d496488bc608a3cb43ce3547dd", func(g *faker.Generator) (string, error) { return g.Word(), nil }},
		{"words_5", "f73cc5bd2061f1d34872f515fa8a44a67de579c2527a26d1cbb4870ddde9bf79", func(g *faker.Generator) (string, error) { return g.WordsText(5), nil }},
		{"sentence", "7b89db20ec74b7aae5996e5d80ed1c26b484551752275b14fc20dc85828d2d9f", func(g *faker.Generator) (string, error) { return g.Sentence(), nil }},
		{"sentence_fixed", "a8eb89468fd4ca1046bc3d619c29ec836b8213796182fcbad3fa6290961e9dca", func(g *faker.Generator) (string, error) { return g.SentenceWith(6, false), nil }},
		{"paragraph", "3e11d2c2f3f37976ec82c1278a7ddcda95a7fae25531402a05e4d0045da36633", func(g *faker.Generator) (string, error) { return g.Paragraph(), nil }},
		{"paragraphs_2", "6716524756c423917af82795346c0c71ab10d77097bd277ea036d10c12554ed0", func(g *faker.Generator) (string, error) { return g.ParagraphsText(2), nil }},
		{"text_200", "3e11d2c2f3f37976ec82c1278a7ddcda95a7fae25531402a05e4d0045da36633", func(g *faker.Generator) (string, error) { return g.Text(200) }},
		{"text_20", "4c3d0ce974b807e9c3ee07929e64839808bd5578713b36c9bab037e60e712b9a", func(g *faker.Generator) (string, error) { return g.Text(20) }},
		{"name", "a4df523ff308188ebca2e6ad2ce9257ca3ee569746f3ca6248d1f3cb9663e6da", func(g *faker.Generator) (string, error) { return g.Name(), nil }},
		{"name_male", "3e9796dde93e4305414bd17c82eb5168c32ed4f498984e164d3d73d2e8784038", func(g *faker.Generator) (string, error) { return g.Name(faker.GenderMale), nil }},
		{"name_female", "a4df523ff308188ebca2e6ad2ce9257ca3ee569746f3ca6248d1f3cb9663e6da", func(g *faker.Generator) (string, error) { return g.Name(faker.GenderFemale), nil }},
		{"firstName", "18f285592896ec8ead1b69d90ee4080300ba8dc31665a6ad97550c8f81b15502", func(g *faker.Generator) (string, error) { return g.FirstName(), nil }},
		{"lastName", "81a7947799399dab85eb4fc801fbbc27b7227f29480ca04e68302714a44d4987", func(g *faker.Generator) (string, error) { return g.LastName(), nil }},
		{"title", "3f72be4aa269999989b715512d1e2db82d919d574d9b6a55a905e518084bd223", func(g *faker.Generator) (string, error) { return g.Title(), nil }},
		{"suffix", "de5a6f78116eca62d7fc5ce159d23ae6b889b365a1739ad2cf36f925a140d0cc", func(g *faker.Generator) (string, error) { return g.Suffix(), nil }},
		{"ssn", "eed7f61a233f6ddce6038a575b85321c7119b1098ae3728816fd81ddfb6cdfd3", func(g *faker.Generator) (string, error) { return g.SSN() }},
		{"city", "a5351af5c381d5e433d4655475a0dd550148bba8b3ec2c19bd7b50e2121d9953", func(g *faker.Generator) (string, error) { return g.City(), nil }},
		{"streetName", "d5fad26dab51edbd60fb77276989d6f6d600ae42abdef8f8cdb103e83ea57557", func(g *faker.Generator) (string, error) { return g.StreetName(), nil }},
		{"streetAddress", "bb277d9bd42e01fa168c74b3afe8b3014388ac3f458bb67a3aaf34b5c3a5eb9e", func(g *faker.Generator) (string, error) { return g.StreetAddress(), nil }},
		{"postcode", "3e3504eb5beaf7dcc7b0a1117e622383362b9b421548e853c17f69ec003599d1", func(g *faker.Generator) (string, error) { return g.Postcode(), nil }},
		{"address", "f1801ee245f50a0bf9ace3eafaf5f557731bdffae96f23485792ad30e6d0f015", func(g *faker.Generator) (string, error) { return g.Address(), nil }},
		{"country", "1e5215e346fc2b83ee704ab9e66f6552e9523bc0ffa1b8b6488a5fcc91060767", func(g *faker.Generator) (string, error) { return g.Country(), nil }},
		{"state", "d673fd63d4093bd541d72ba76d2b6073882980434fb845e426d9377fdde1fc45", func(g *faker.Generator) (string, error) { return g.State(), nil }},
		{"stateAbbr", "901a6dbb9f97c74007595dc1901290775e1529ae3f8d9a5640bbe91c4bf41c93", func(g *faker.Generator) (string, error) { return g.StateAbbr(), nil }},
		{"secondaryAddress", "6d08ffbd388292d424cc266c6739010ddacee77775951af5aefc49c97e39f2b1", func(g *faker.Generator) (string, error) { return g.SecondaryAddress(), nil }},
		{"latitude", "c742531045c01df906b1122fea871136b1db04b4e09fd643b2cc83710832042b", func(g *faker.Generator) (string, error) {
			v, err := g.Latitude()
			return strconv.FormatFloat(v, 'f', -1, 64), err
		}},
		{"longitude", "1930c9d053f54272e0cd3850dac17fe670a645832c1972f391769e8fa912dc9e", func(g *faker.Generator) (string, error) {
			v, err := g.Longitude()
			return strconv.FormatFloat(v, 'f', -1, 64), err
		}},
		{"phoneNumber", "9fc1e8d8effd11f9a7c096f0be7e516041c7a5054af9e4969f8a393b1ab33fbb", func(g *faker.Generator) (string, error) { return g.PhoneNumber(), nil }},
		{"e164PhoneNumber", "ea9e100d2656b01fc1d1b7521a9a2b3f62517d1c546542f61841435c919cc830", func(g *faker.Generator) (string, error) { return g.E164PhoneNumber(), nil }},
		{"tollFreePhoneNumber", "8d966b686bea8ba19a4e5db11fe297132a89638f240893b19de5438691e3577d", func(g *faker.Generator) (string, error) { return g.TollFreePhoneNumber(), nil }},
		{"phoneNumberWithExtension", "8b297e13afa9534d9e6a0ed15f862db124943cbac4e0b511e6316558ac6047b2", func(g *faker.Generator) (string, error) { return g.PhoneNumberWithExtension(), nil }},
		{"areaCode", "ee9d527a0a6108477fc5c98cf2a00f65d38c8e8508c4d17c1c11b2441c78a2ec", func(g *faker.Generator) (string, error) { return g.AreaCode(), nil }},
		{"exchangeCode", "a73ab888363736220eb589458721088241ee10059b1f5898a13fe9c2e14fcd8c", func(g *faker.Generator) (string, error) { return g.ExchangeCode(), nil }},
		{"imei", "749d86db2a51c78d4ea53308a74d3dee2e7feac3fa3457b9f4613127a6581cb5", func(g *faker.Generator) (string, error) { return g.IMEI(), nil }},
		{"company", "2c765c6f79422b4bfa82bb7af43fa2b27c4f9a2fc5e1a0936bcc4dbd785f8aa3", func(g *faker.Generator) (string, error) { return g.Company(), nil }},
		{"companySuffix", "740a3867f815f7471ff7aedcd6b5928b6c62ffb747458ae591bc05317ea299df", func(g *faker.Generator) (string, error) { return g.CompanySuffix(), nil }},
		{"jobTitle", "a4a7fffb926f9cd97dd111044627baab33393da0b83e2de4a377ec53e426d607", func(g *faker.Generator) (string, error) { return g.JobTitle(), nil }},
		{"catchPhrase", "6338fd18e362ebac419b70985339441500538403f941e31d158bc390d5a9950f", func(g *faker.Generator) (string, error) { return g.CatchPhrase(), nil }},
		{"bs", "8d145d9bd6a6ad4780a8d41bf8cc46cadcce86c01a5d1cdc3d4ec5d34da787a6", func(g *faker.Generator) (string, error) { return g.BS(), nil }},
		{"ein", "9fa247955ac26a17962221845f728a6bb73652fdced906cb525ba3388d91023b", func(g *faker.Generator) (string, error) { return g.EIN() }},
		{"email", "7daa6d763a42ecf8b17676dcabc73ebe2e6ce15d05342cb538684ec09ded9938", func(g *faker.Generator) (string, error) { return g.Email(), nil }},
		{"safeEmail", "e24b526f1273f18550956854e4583864965cb7b9e5129338f21b211fb340ebd9", func(g *faker.Generator) (string, error) { return g.SafeEmail(), nil }},
		{"freeEmail", "a49be1dc8d2c22cc6e710c66ac8250f5f918b24227fc36fb0ac37f9a939d90f6", func(g *faker.Generator) (string, error) { return g.FreeEmail(), nil }},
		{"companyEmail", "57a710b422a1ead83507c8fc378718fe94b1a3aad15738bacd09ea9e74193fc3", func(g *faker.Generator) (string, error) { return g.CompanyEmail(), nil }},
		{"userName", "820cab9a847c26aca0d3861c43e774225ffb0d489c498e9a7bf8ab63ddc6d17d", func(g *faker.Generator) (string, error) { return g.UserName(), nil }},
		{"password", "d2a00836133847d6ba14bf14c9ad313e0b5b89b3ebbc7afac35fbf05fbcc956d", func(g *faker.Generator) (string, error) { return g.Password() }},
		{"domainName", "9284da4bc25b73627544eec97030978a71a16358ac6669a8b419b8f4e46dd0bb", func(g *faker.Generator) (string, error) { return g.DomainName(), nil }},
		{"url", "44471e791c40f4c5436c5e4986ab54ebff6a95ede48b3e48914c7cd45d544cd4", func(g *faker.Generator) (string, error) { return g.URL(), nil }},
		{"slug", "d12fad7d61855b5c9826d948f7b1c1f176225bc4d2482178b85fdc2f9a43dfe7", func(g *faker.Generator) (string, error) { return g.Slug(), nil }},
		{"ipv4", "5719b9237019f5d2d5917571354f29963d3b85510de4f01d103412e54e9de42a", func(g *faker.Generator) (string, error) { return g.IPv4(), nil }},
		{"ipv6", "e7381895a9cb22ee8c20bb07f567b586a875a38d5cab6faeaf8d7143a18dbe39", func(g *faker.Generator) (string, error) { return g.IPv6(), nil }},
		{"localIpv4", "64b5ff247071bcda58ab8f6063083267566ef375402f83f7cd043d4ff184e346", func(g *faker.Generator) (string, error) { return g.LocalIPv4(), nil }},
		{"macAddress", "4347491d0843798829f47b29e3f89445c076a2d3aadb8db0116a0ce237873dde", func(g *faker.Generator) (string, error) { return g.MACAddress(), nil }},
		{"unixTime", "904b651bdea6d0c72196f3c8a239caa848da9747e56f5a8d2559e35244ed80af", func(g *faker.Generator) (string, error) { return strconv.FormatInt(g.UnixTime(fixedNow), 10), nil }},
		{"iso8601", "b24c2b0977aa44d05d5828a2f8c173117dd0e180bd3c1f69c7e1223bd580f198", func(g *faker.Generator) (string, error) { return g.ISO8601(fixedNow), nil }},
		{"date", "8f7951da4c5084ab0a7b8f93008f62d5bb534822de54c43c1f3d86519d7f51f3", func(g *faker.Generator) (string, error) { return g.Date("Y-m-d", fixedNow), nil }},
		{"time", "c0c2f667e47fa43f07b47d51d6f1aaf5141d5cca279cdeaa746d132f5a6ba218", func(g *faker.Generator) (string, error) { return g.Time("H:i:s", fixedNow), nil }},
		{"dateTimeAD", "5295a97ecca06a02057173b53eda556731f740a07f32ed4711c4ab347125dc73", func(g *faker.Generator) (string, error) {
			return g.DateTimeAD(fixedNow).Format("2006-01-02 15:04:05"), nil
		}},
		{"century", "fa39a7be5a69ca50404ba06e1b4139bd4c6c1ed63d0b82f5618172b1d7d8cd5b", func(g *faker.Generator) (string, error) { return g.Century(), nil }},
		{"timezone", "a2d15c87291f18f2550796c98728e24493d9f60011acb92611729b991acf0bf7", func(g *faker.Generator) (string, error) { return g.Timezone() }},
		{"timezone_US", "4d8533a4cf39e8dd31e24b2a055d6628f1e2457ab45b68999d83d0d6e9a70600", func(g *faker.Generator) (string, error) { return g.Timezone("US") }},
		{"creditCardType", "07d1df59206ae1888ade8a5957387d7c496e2a4685cca1c5a55482b23b7eb0d1", func(g *faker.Generator) (string, error) { return g.CreditCardType(), nil }},
		{"creditCardNumber", "6156d460cfab3faf44bedca7b8db3e2ae6fddcb536603f4114dabb1caf4dd1b2", func(g *faker.Generator) (string, error) { return g.CreditCardNumber() }},
		{"creditCardNumber_fmt", "64af6e5a3a4f56976ae5490cd8c984b94fac49b10b11bbce53b0955a08ef8c0d", func(g *faker.Generator) (string, error) {
			return g.CreditCardNumber(faker.WithCardType("Visa"), faker.WithCardFormatted("-"))
		}},
		{"iban", "731d7e4e0068faf593aa3f0c9d1057d0b9994461be4178b0b7b065d7b6c0bb5a", func(g *faker.Generator) (string, error) { return g.IBAN() }},
		{"iban_NL", "ab46fe5c71896464b6407f3fa8a5a34ee50baa3336d58d21178696f44cf95358", func(g *faker.Generator) (string, error) { return g.IBAN(faker.WithIBANCountry("NL")) }},
		{"swiftBicNumber", "2fc2f3aeae7dc6d3e4d9ad88ab618f15a2a0ec060be1aebfb2b4fc7e43ccc0b0", func(g *faker.Generator) (string, error) { return g.SwiftBICNumber(), nil }},
		{"bankAccountNumber", "1f6f6eec287adf418c8edb7ad3bae3deb90a024485d6686410feaf5bca9f4d44", func(g *faker.Generator) (string, error) { return g.BankAccountNumber() }},
		{"bankRoutingNumber", "b0fae978e2d89857c120c9a604c0769c66fe26a510aa93164cdacfcd372025ef", func(g *faker.Generator) (string, error) { return g.BankRoutingNumber() }},
		{"hexColor", "9cd43cc65e82eb9d609a86b25bcb1dcf23719d3873aa4da29ff6fab06f7ab92f", func(g *faker.Generator) (string, error) { return g.HexColor(), nil }},
		{"safeHexColor", "cf1d3fc25ca0edd3db82786678d2e16aa5c64357e26a8ea843cbd717ccb1cb62", func(g *faker.Generator) (string, error) { return g.SafeHexColor(), nil }},
		{"rgbColor", "cdbf59334d6bcee1b0f2fe8f2b9e8cc22368fe9f55637e334c0de39cbcabc94b", func(g *faker.Generator) (string, error) { return g.RGBColor(), nil }},
		{"rgbCssColor", "8c3e12cbacec6b25ff1c2dcd1cca665860eaf76f8eb17f0e0abfa7fd0b72aee8", func(g *faker.Generator) (string, error) { return g.RGBCSSColor(), nil }},
		{"rgbaCssColor", "a94cfd34e0a09fc009649263b8fe0fb3e37e778d3fc695f843fc99178aa7b6b9", func(g *faker.Generator) (string, error) { return g.RGBACSSColor(), nil }},
		{"safeColorName", "d2240c1e9f7e118c29c999b0b63c46a498377c75fef46c0d211b3bdeaded3910", func(g *faker.Generator) (string, error) { return g.SafeColorName(), nil }},
		{"colorName", "6dd8a8b4c45b0e1d1d50dea662860cc1255435cb6321a3c805c48b6f85a4e355", func(g *faker.Generator) (string, error) { return g.ColorName(), nil }},
		{"hslColor", "7690c51739615e65092c9a61363eff9a21b662486e6290af5cd4debf8d64acaf", func(g *faker.Generator) (string, error) { return g.HSLColor(), nil }},
		{"mimeType", "a55910d0d17ae5a93ba1362249b6cd2246629d62f7f5f737f8ce03f120821b7b", func(g *faker.Generator) (string, error) { return g.MimeType(), nil }},
		{"fileExtension", "eca0e4b1b25ec8369c4d57c71048462ed0269c41f02a96b6f44f47bf46384b98", func(g *faker.Generator) (string, error) { return g.FileExtension(), nil }},
		{"uuid", "01bfba74d7e302dd04a902d7d8be5b6542a15b4978cd3dad4b565ca6ad0639c7", func(g *faker.Generator) (string, error) { return g.UUID(), nil }},
		{"ean13", "d4325a0b22abe91f093f5ccc7ed1c17f5e3f53aede8024ae081635dfe696184e", func(g *faker.Generator) (string, error) { return g.EAN13(), nil }},
		{"ean8", "43ad8066277af60cb75fc2e2a7a71fd5cc6b2fe8c2c82a364a8c7cff6dca9a84", func(g *faker.Generator) (string, error) { return g.EAN8(), nil }},
		{"isbn10", "9331add4f9ea1f9e80f9728655fbec7a7b4884c6abd56331ad661b1940f36446", func(g *faker.Generator) (string, error) { return g.ISBN10(), nil }},
		{"isbn13", "6e20d1c7328b7a67fd7d402606b935945624efeaa0de517546f4ae7b9f773b71", func(g *faker.Generator) (string, error) { return g.ISBN13(), nil }},
		{"boolean", "b5bea41b6c623f7c09f1bf24dcae58ebab3c0cdd90ad966bc43a45b44867e12b", func(g *faker.Generator) (string, error) { return strconv.FormatBool(g.Boolean()), nil }},
		{"md5", "0360b0da24bdf499003e2558a6ec6fdc318632c1fd845acafc7bee41cc5d56b0", func(g *faker.Generator) (string, error) { return g.MD5(), nil }},
		{"sha1", "943b6cfcfd069b540b9c5c42d2c8d5da6f15eba5f31dd9d309899702682f57e0", func(g *faker.Generator) (string, error) { return g.SHA1(), nil }},
		{"sha256", "778c6c6dfbc88e03a429c691c80aec812536fb14d317f98d31b1de1cd550abe1", func(g *faker.Generator) (string, error) { return g.SHA256(), nil }},
		{"locale", "74c45c0df951c240dc34d60684e6f62afaedffa6dcf51145b99b215612bff3fa", func(g *faker.Generator) (string, error) { return g.LocaleCode(), nil }},
		{"countryCode", "2f98da7420cfb4e1517ba040511af23cf529711f4cb8a6746a453105e442a28d", func(g *faker.Generator) (string, error) { return g.CountryCode(), nil }},
		{"countryISOAlpha3", "2ff39921f84e24153dec33fcc7cb269edfe25c324e7ca35d6f691d744546694f", func(g *faker.Generator) (string, error) { return g.CountryISOAlpha3(), nil }},
		{"languageCode", "02b9fee20b66a5d1fe467835495b12d65754db28c5433f04305211b37e567c23", func(g *faker.Generator) (string, error) { return g.LanguageCode(), nil }},
		{"currencyCode", "3e91a019d31b402add1f68e96d0ae40689d7005bcd4689ebcac587a0b472705f", func(g *faker.Generator) (string, error) { return g.CurrencyCode(), nil }},
		{"emoji", "85bf43cc1acaf8b91d0a1a42a71b5bc6df062481bb6890f50f7d7b98dd4da285", func(g *faker.Generator) (string, error) { return g.Emoji(), nil }},
		{"bloodGroup", "74d21bff3d44b6a85557f8dd88255dd3b97090cb7d8de9d4e81e0b85b95b30d2", func(g *faker.Generator) (string, error) { return g.BloodGroup(), nil }},
		{"semver_full", "ae4ae1b9be8ccadae73ab0c98175e8474caf734af6b85ca2bd6cc0388d719026", func(g *faker.Generator) (string, error) { return g.Semver(true, true), nil }},
		{"realText", "01bfb58fc2f23514fabc901b0017b3f7e654514379046cac277a71f7db7849c9", func(g *faker.Generator) (string, error) { return g.RealTextWith(200, 2) }},
		{"chrome", "6b819dfc9aabc754d330af012591543cf00be6e91c9a07816ec243828cd58b23", func(g *faker.Generator) (string, error) { return g.Chrome(), nil }},
		{"msedge", "b1ce34bdd81b5c6173e8efdd04593ab05a42185bdf2ea26dd74fa6d8ff3caa83", func(g *faker.Generator) (string, error) { return g.MSEdge(), nil }},
		{"safari", "eeedd1257f45990ac17eeb50c8832bbe0b6f81691f9f77dfcfe08787390b4ade", func(g *faker.Generator) (string, error) { return g.Safari(), nil }},
		{"opera", "5b3b71e89d34d6c252fc9060cce566960f1b96fe2291c4210ea76f88ad638bb5", func(g *faker.Generator) (string, error) { return g.Opera(), nil }},
		{"internetExplorer", "7021fb02600ea7d7cd3d2a90d3c21160f16940efa52b49e5b4ddf192c3fba3cd", func(g *faker.Generator) (string, error) { return g.InternetExplorer(), nil }},
		{"biasedNumberBetween", "7b1a278f5abe8e9da907fc9c29dfd432d60dc76e17b0fabab659d2a508bc65c4", func(g *faker.Generator) (string, error) {
			v, err := g.BiasedNumberBetween(0, 100, nil)
			return strconv.FormatInt(v, 10), err
		}},
		{"randomHtml_3_3", "d5667673ebe02e3c5a5df6249fefcb0f792fd87cd68e7ee8af27056a1c4e6885", func(g *faker.Generator) (string, error) { return g.RandomHTML(3, 3) }},
		{"imageUrl", "0aec2c25821ae9b859c58b40fcd13964a80f7f266367dee6d1ad7b8c83369369", func(g *faker.Generator) (string, error) { return g.ImageURL() }},
		{"imageUrl_custom", "ab7dcea54547e2deeffcf5f222e3cf696e4922784657805491ffb58ed36fe494", func(g *faker.Generator) (string, error) {
			return g.ImageURL(
				faker.WithImageSize(320, 240),
				faker.WithImageCategory("cats"),
				faker.WithImageWord("hello"),
				faker.WithImageRandomize(true),
				faker.WithImageGray(true),
				faker.WithImageFormat("jpg"),
			)
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g, err := faker.New(faker.WithSeed(42), faker.WithClock(fixedClock))
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			got, err := tc.fn(g)
			if err != nil {
				t.Fatalf("%s returned error: %v", tc.name, err)
			}
			gotHash := sha256Hex(got)
			if gotHash != tc.want {
				t.Errorf("%s hash mismatch:\ngot  %s\nwant %s", tc.name, gotHash, tc.want)
			}
		})
	}
}

func TestModifiersUniqueOptionalValid(t *testing.T) {
	t.Parallel()

	g, err := faker.New(faker.WithSeed(42))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	// Unique: all 10 digits without duplicates, then overflow on 11th.
	seen := map[int]bool{}
	u := g.Unique()
	for range 10 {
		d, err := u.RandomDigit()
		if err != nil {
			t.Fatalf("unexpected error drawing unique digit: %v", err)
		}
		if seen[d] {
			t.Fatalf("duplicate unique digit %d", d)
		}
		seen[d] = true
	}
	if _, err := u.RandomDigit(); !errors.Is(err, faker.ErrOverflow) {
		t.Fatalf("expected ErrOverflow on 11th unique digit, got %v", err)
	}

	// Reset allows drawing again.
	uReset := g.Unique(faker.WithUniqueReset())
	if _, err := uReset.RandomDigit(); err != nil {
		t.Fatalf("expected digit after reset, got %v", err)
	}

	// Optional: weight 0 always returns default, weight 1 always generates.
	opt0 := g.Optional(faker.WithWeight(0))
	for range 20 {
		val, ok, err := opt0.Format("word", "fallback")
		if err != nil || ok || val != "fallback" {
			t.Fatalf("weight 0: got (%q, %v, %v)", val, ok, err)
		}
	}
	opt1 := g.Optional(faker.WithWeight(1))
	for range 20 {
		val, ok, err := opt1.Format("word", "fallback")
		if err != nil || !ok || val == "" {
			t.Fatalf("weight 1: got (%q, %v, %v)", val, ok, err)
		}
	}

	// Valid: accepts only even digits.
	g.Seed(42)
	for range 10 {
		v, err := faker.ValidCall(func(n int) bool { return n%2 == 0 }, 100, func() (int, error) {
			return g.RandomDigit(), nil
		})
		if err != nil || v%2 != 0 {
			t.Fatalf("ValidCall even digit: got (%d, %v)", v, err)
		}
	}

	// Valid: impossible predicate returns ErrOverflow cleanly.
	_, err = g.Valid(func(string) bool { return false }, faker.WithValidMaxRetries(25)).Format("word")
	if !errors.Is(err, faker.ErrOverflow) {
		t.Fatalf("expected ErrOverflow for impossible validator, got %v", err)
	}
}

func TestCalculatorsAndChecksums(t *testing.T) {
	t.Parallel()

	g, err := faker.New(faker.WithSeed(99))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	cc, err := g.CreditCardNumber()
	if err != nil || !faker.LuhnIsValid(cc) {
		t.Fatalf("generated credit card failed Luhn: err=%v", err)
	}
	if !faker.LuhnIsValid(g.IMEI()) {
		t.Fatalf("generated IMEI failed Luhn")
	}
	iban, err := g.IBAN()
	if err != nil || !faker.IBANIsValid(iban) {
		t.Fatalf("generated IBAN failed mod97: err=%v", err)
	}
	if !faker.EANIsValid(g.EAN13()) {
		t.Fatalf("generated EAN13 failed checksum")
	}
	if !faker.EANIsValid(g.EAN8()) {
		t.Fatalf("generated EAN8 failed checksum")
	}
	if !faker.ISBN10IsValid(g.ISBN10()) {
		t.Fatalf("generated ISBN10 failed checksum")
	}
	if !faker.EANIsValid(g.ISBN13()) {
		t.Fatalf("generated ISBN13 failed checksum")
	}
}

func TestFileCopyAndImageNoNetwork(t *testing.T) {
	t.Parallel()

	g, err := faker.New(faker.WithSeed(42))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if _, err := g.Image(t.TempDir()); !errors.Is(err, faker.ErrNetworkDisabled) {
		t.Fatalf("expected ErrNetworkDisabled from Image, got %v", err)
	}

	srcDir := t.TempDir()
	dstDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(srcDir, "sample.txt"), []byte("hello"), 0o600); err != nil {
		t.Fatalf("write fixture file: %v", err)
	}
	copied, err := g.File(srcDir, dstDir, true)
	if err != nil {
		t.Fatalf("File copy: %v", err)
	}
	if !strings.HasPrefix(copied, dstDir) || !strings.HasSuffix(copied, ".txt") {
		t.Fatalf("unexpected copied path: %q", copied)
	}
	g.Seed(42)
	if _, err := g.File(srcDir, dstDir, true); !errors.Is(err, os.ErrExist) {
		t.Fatalf("repeated copy: %v", err)
	}
	data, err := os.ReadFile(copied)
	if err != nil || string(data) != "hello" {
		t.Fatalf("copied content mismatch: %q, err=%v", string(data), err)
	}
}

func TestParseAndCustomFormatter(t *testing.T) {
	t.Parallel()

	g, err := faker.New(faker.WithSeed(42))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	g.AddFormatter("customTag", func(*faker.Generator) (string, error) {
		return "TAG-01", nil
	})
	out, err := g.Parse("item-{{ customTag }}-{{ word }}")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !strings.HasPrefix(out, "item-TAG-01-") {
		t.Fatalf("unexpected Parse output: %q", out)
	}
}
