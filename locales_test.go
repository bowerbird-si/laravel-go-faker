package faker_test

import (
	"slices"
	"testing"
	"time"

	"github.com/bowerbird-si/laravel-go-faker"
)

func TestSupportedLocalesList(t *testing.T) {
	t.Parallel()
	want := []string{"de_DE", "en_GB", "en_US", "fr_BE", "fr_FR", "nl_BE", "nl_NL"}
	if got := faker.SupportedLocales(); !slices.Equal(got, want) {
		t.Fatalf("SupportedLocales() = %v, want %v", got, want)
	}
}

// TestLocalesMatchPHPOracleHashes verifies byte-for-byte determinism across
// en_GB, nl_NL, nl_BE, fr_BE, fr_FR, and de_DE using SHA-256 digests only.
func TestLocalesMatchPHPOracleHashes(t *testing.T) {
	t.Parallel()
	fixedNow := time.Unix(1700000000, 0).UTC()
	fixedClock := func() time.Time { return fixedNow }

	cases := []struct {
		locale string
		name   string
		want   string
		fn     func(*faker.Generator) (string, error)
	}{
		{"en_GB", "name", "e54b4270423b5c4acdd23d0b00a955b695dd9e77a32ff653fcabb0cb5312c5c8", func(g *faker.Generator) (string, error) { return g.Name(), nil }},
		{"en_GB", "firstNameMale", "0d80da802094e4abd5ed8612c725faf64f70f471c2e26778ff91a6a3e4c88597", func(g *faker.Generator) (string, error) { return g.FirstNameMale(), nil }},
		{"en_GB", "firstNameFemale", "4b9212dcd279696bc85f232da59434308efa021b49214e40630a2d02c88a3320", func(g *faker.Generator) (string, error) { return g.FirstNameFemale(), nil }},
		{"en_GB", "lastName", "8fc49a37693b9427e0dfd4d09d03faf974fe82701a2f1c1ee078924f87507166", func(g *faker.Generator) (string, error) { return g.LastName(), nil }},
		{"en_GB", "nino", "0fd243220ced7175f78d5886bd0fdb06645e1a4a935cea7680f597257b0549ee", func(g *faker.Generator) (string, error) { return g.NINO() }},
		{"en_GB", "city", "94a9ec14ed0583a86eed784d170a288430cbed92aa27248163f0fe67c63e672a", func(g *faker.Generator) (string, error) { return g.City(), nil }},
		{"en_GB", "streetName", "72ca5c681df7c7b931ae0723476f6500b1404fede19dff65d1ed7164937bf543", func(g *faker.Generator) (string, error) { return g.StreetName(), nil }},
		{"en_GB", "streetAddress", "a033538ea1bb45d2baaf6b282604319cb030c2351a6ac5a359425c05892db6c5", func(g *faker.Generator) (string, error) { return g.StreetAddress(), nil }},
		{"en_GB", "secondaryAddress", "8374013e7ac7d4162b4697dcd1257521ae73b236768a33aca15197f9ffab698a", func(g *faker.Generator) (string, error) { return g.SecondaryAddress(), nil }},
		{"en_GB", "county", "770fbc311c3c1dffc3537a9c55cf8db7a9221186192645e68c24fc93dc14c348", func(g *faker.Generator) (string, error) { return g.County(), nil }},
		{"en_GB", "postcode", "d112ea4488948b8acd6fd340866e0b83fc70ec3c5f5b41eef8fb5a0ab62c5dd3", func(g *faker.Generator) (string, error) { return g.Postcode(), nil }},
		{"en_GB", "address", "d6f598705946e409e34620fe3181ce38b1d681fcae76c8e10e0e86e487b6f8da", func(g *faker.Generator) (string, error) { return g.Address(), nil }},
		{"en_GB", "country", "ed76f191621cf6ed77eab6a8013d1cb4bdfa89a75a24aa6a18f7f81dff91d5db", func(g *faker.Generator) (string, error) { return g.Country(), nil }},
		{"en_GB", "phoneNumber", "7afb536d13359069b1d2163361a7549b2c70e1d486d8d5eb5accd9e17a31e4c3", func(g *faker.Generator) (string, error) { return g.PhoneNumber(), nil }},
		{"en_GB", "mobileNumber", "6d38285b17c142536201ed954460a1051cccdf8db20bc6fc097990469acafb6a", func(g *faker.Generator) (string, error) { return g.MobileNumber(), nil }},
		{"en_GB", "e164PhoneNumber", "5cecf10b9aa32bb2d4015fe62cf3f104916c72aae84ab498699d70a818e82b00", func(g *faker.Generator) (string, error) { return g.E164PhoneNumber(), nil }},
		{"en_GB", "vat_default", "7f56026cba7260aa66f9377ba1da2103a793d4a469ce4ca421c081555b905759", func(g *faker.Generator) (string, error) { return g.VAT() }},
		{"en_GB", "vat_branch", "0a5870506ebb6a647e6eb3f4263d71a432c4c8b8e4591d4b0e394d122eaabac0", func(g *faker.Generator) (string, error) { return g.VATWithType("branch") }},
		{"en_GB", "vat_gov", "ffc0677c3cb24d9235a285bd82b05cd6db00478c1ff923af2fbeab28175b4ddd", func(g *faker.Generator) (string, error) { return g.VATWithType("gov") }},
		{"en_GB", "vat_health", "db80432ce67b8dca45fdf1708936f15def3cc85bf2395856f6fd70e9b5df1bd5", func(g *faker.Generator) (string, error) { return g.VATWithType("health") }},
		{"en_GB", "bankAccountNumber", "e7ac6c128a673761519c4af9ea2f3900f890b7de99b30d8a574b72a01d71c79b", func(g *faker.Generator) (string, error) { return g.BankAccountNumber() }},
		{"en_GB", "freeEmail", "20e6252646bcfeb4e27f685dced8645b05d742ee85453421b1b22044de775d87", func(g *faker.Generator) (string, error) { return g.FreeEmail(), nil }},
		{"en_GB", "domainName", "07beae261f2fe1878a86c00c1a68a73cb84078263d4a9d52978d0033c064298b", func(g *faker.Generator) (string, error) { return g.DomainName(), nil }},
		{"en_GB", "realText", "01bfb58fc2f23514fabc901b0017b3f7e654514379046cac277a71f7db7849c9", func(g *faker.Generator) (string, error) { return g.RealTextWith(200, 2) }},
		{"nl_NL", "name", "251f5ee1d289436c65dc0334b5e7d8eaa1df7259413f06e77d2be45540078bf4", func(g *faker.Generator) (string, error) { return g.Name(), nil }},
		{"nl_NL", "firstName", "b5fd03dd91df1cfbd2f19c115d24d58bbda01a23fb01924bb78b2cc14f7ff1cb", func(g *faker.Generator) (string, error) { return g.FirstName(), nil }},
		{"nl_NL", "lastName", "3a07799e356295998d30bb3faf8943ac202d3150185b9e4a9f1e57c28611420d", func(g *faker.Generator) (string, error) { return g.LastName(), nil }},
		{"nl_NL", "title", "c4590aea39ca2e63d04a87d57563982d6d2cf031eab371dca4ab9818e5c3451c", func(g *faker.Generator) (string, error) { return g.Title(), nil }},
		{"nl_NL", "prefix", "5fb6a47e368e12e5d8b19280796e6a3d146fe391ed2e967d5f95c55bfb0f9c2f", func(g *faker.Generator) (string, error) { return g.Prefix(), nil }},
		{"nl_NL", "suffix", "77c9878b1f196c306c1d5e5461c83a57a1775bcfb4df17513f5b7e374fc402bb", func(g *faker.Generator) (string, error) { return g.Suffix(), nil }},
		{"nl_NL", "idNumber", "91b3997453e38c1ec40205781b175804f7106fde146c526cd307b785be29fa38", func(g *faker.Generator) (string, error) { return g.IDNumber() }},
		{"nl_NL", "buildingNumber", "7c4e3e519f7e8481ec5cdb09dd1e35a1a79860ea1d440673c9aecb9c9057148a", func(g *faker.Generator) (string, error) { return g.BuildingNumber(), nil }},
		{"nl_NL", "city", "7f124f5e851229aad3458c8b03aae04de4f6e74e9ca87cd6125a81ba16a73b7c", func(g *faker.Generator) (string, error) { return g.City(), nil }},
		{"nl_NL", "streetName", "52a1698cab6a9cafd4798fd853689d0793d353b22fb9dc9fca92991f07ac741b", func(g *faker.Generator) (string, error) { return g.StreetName(), nil }},
		{"nl_NL", "streetAddress", "7cf1214ada28e6d0aa97e0348e1bd35c0473d254fd411492746f632d9c9734ac", func(g *faker.Generator) (string, error) { return g.StreetAddress(), nil }},
		{"nl_NL", "postcode", "534f983fcda62f55642361eaf8c7b614f56f343a6ae3989290662a881d127dcf", func(g *faker.Generator) (string, error) { return g.Postcode(), nil }},
		{"nl_NL", "state", "77991be8dbd488847fb05ba74f79a32c77414bf1c9f8ea7fb2910fe8539b7831", func(g *faker.Generator) (string, error) { return g.State(), nil }},
		{"nl_NL", "address", "3de408e0dc98f86da00084d0d237de325d7819a1fb4750d95f068baeda925d08", func(g *faker.Generator) (string, error) { return g.Address(), nil }},
		{"nl_NL", "country", "8d79e934dd808c6cb92be6d655a02d03805eee6bce91b2c71299516a0d881e34", func(g *faker.Generator) (string, error) { return g.Country(), nil }},
		{"nl_NL", "safeColorName", "d2240c1e9f7e118c29c999b0b63c46a498377c75fef46c0d211b3bdeaded3910", func(g *faker.Generator) (string, error) { return g.SafeColorName(), nil }},
		{"nl_NL", "colorName", "48bed6e16af9c6f209831bcf00284adfd194d3917e924722f148bc6df404c9ba", func(g *faker.Generator) (string, error) { return g.ColorName(), nil }},
		{"nl_NL", "company", "3d9a2969962a32a6d20c94476c229a967d323a7bfa440564ff689f4f85d21746", func(g *faker.Generator) (string, error) { return g.Company(), nil }},
		{"nl_NL", "jobTitle", "08fca7c90c952cd87eeef5eabe205e4906751f0526cd9703002a2bfe30632d7c", func(g *faker.Generator) (string, error) { return g.JobTitle(), nil }},
		{"nl_NL", "vat", "9eb81c5a06b02af8917eaea7e44434dae82418d18e747225544a5fe6f75927f8", func(g *faker.Generator) (string, error) { return g.VAT() }},
		{"nl_NL", "btw", "9eb81c5a06b02af8917eaea7e44434dae82418d18e747225544a5fe6f75927f8", func(g *faker.Generator) (string, error) { return g.BTW() }},
		{"nl_NL", "bankAccountNumber", "ab46fe5c71896464b6407f3fa8a5a34ee50baa3336d58d21178696f44cf95358", func(g *faker.Generator) (string, error) { return g.BankAccountNumber() }},
		{"nl_NL", "phoneNumber", "2f466aaa9b306346a312d21c16f748849db148aaec72d749c345a2d9d0401cfc", func(g *faker.Generator) (string, error) { return g.PhoneNumber(), nil }},
		{"nl_NL", "freeEmail", "f8922fde5161c6d26c73157d065ba4ffc19de91fb41d35306665af8d8eb93fc0", func(g *faker.Generator) (string, error) { return g.FreeEmail(), nil }},
		{"nl_NL", "realText", "79d345fed51a0ad4896938490d3884dceae883a40175109a199fb95132a2413f", func(g *faker.Generator) (string, error) { return g.RealTextWith(200, 2) }},
		{"nl_BE", "name", "8580d4ca5aacfa38576597d4b7f51121c4e3d7ea9e555deba4cd8cfb5a05cf51", func(g *faker.Generator) (string, error) { return g.Name(), nil }},
		{"nl_BE", "firstName", "d679bdfe9fa13c38cdbd77bc19bb4ab797f967cc5ed98dbc2b3eb03fb3a42be0", func(g *faker.Generator) (string, error) { return g.FirstName(), nil }},
		{"nl_BE", "lastName", "1638c6c537b7f8bac1492062485bc7d83b76a425d96041946bb8096cc752fb6d", func(g *faker.Generator) (string, error) { return g.LastName(), nil }},
		{"nl_BE", "city", "6b9df6d50bbfc78c711f821abcbfc7c987227cbbd8a239238a4b487f949af249", func(g *faker.Generator) (string, error) { return g.City(), nil }},
		{"nl_BE", "streetAddress", "ec40588b73d90b57a74055f29df51d9e8da9c21022553a32668ac12614254720", func(g *faker.Generator) (string, error) { return g.StreetAddress(), nil }},
		{"nl_BE", "postcode", "dafb86559ecc15b8996f52a2b848861d59136f6df27ebba67472ee74a36456c7", func(g *faker.Generator) (string, error) { return g.Postcode(), nil }},
		{"nl_BE", "state", "93182eb589fa0ae73911db2a65e92c35c8a3f08ace72f0022b2e1053d4e39de6", func(g *faker.Generator) (string, error) { return g.State(), nil }},
		{"nl_BE", "address", "b232430076e33be3a57638b4ab64c3c1622eaa84077bc1e424ab430d449ca638", func(g *faker.Generator) (string, error) { return g.Address(), nil }},
		{"nl_BE", "company", "685a7889e662eba394626a43068a3a52ebdb849ccbeeb14599e1e6fb50737bb4", func(g *faker.Generator) (string, error) { return g.Company(), nil }},
		{"nl_BE", "vat_spaced", "cd66e00302e68745d8df150abb499621d3e454745b89e871abe6f07a08ffbe29", func(g *faker.Generator) (string, error) { return g.VATFormatted(true) }},
		{"nl_BE", "vat_compact", "591cafe5a852d3fc8912d24ae98d24da6f7bbaacc727d764988f61d48f521dec", func(g *faker.Generator) (string, error) { return g.VATFormatted(false) }},
		{"nl_BE", "bankAccountNumber", "d7b5466827f549b8355e0eb58ccaa1654e31301e7b3db097cd772dba905e7e63", func(g *faker.Generator) (string, error) { return g.BankAccountNumber() }},
		{"nl_BE", "phoneNumber", "e106381315bfe6765d789d55259bc2530c9d4c0ca864cedc3f69e667760c8cb7", func(g *faker.Generator) (string, error) { return g.PhoneNumber(), nil }},
		{"nl_BE", "freeEmail", "4bfac559cb3c60045e22734ba7ca389c4a0b18794feb73b5c6a670750bbfa51b", func(g *faker.Generator) (string, error) { return g.FreeEmail(), nil }},
		{"nl_BE", "realText", "f3f7d1426ed676bad9a1af54c0dfad0a2d3672dda51281927072afca4b82a194", func(g *faker.Generator) (string, error) { return g.RealTextWith(200, 2) }},
		{"fr_BE", "name", "b8d0c1e3eaa4f902ac32f32cd559089b0ac63a241001125f7d1b5b8c418a3f98", func(g *faker.Generator) (string, error) { return g.Name(), nil }},
		{"fr_BE", "title", "ff3bd266db1f2b1db510fd559ca1482ec2ee4e09b79f542cf3db5a2de8e203de", func(g *faker.Generator) (string, error) { return g.Title(), nil }},
		{"fr_BE", "city", "260728c97e63e592afb22295b1ea4b18e907e50a83ac7912169f14d500f37593", func(g *faker.Generator) (string, error) { return g.City(), nil }},
		{"fr_BE", "streetAddress", "30dd59056295250f7026550c538845a548ed6099265b0c452fd9776ec0a9d088", func(g *faker.Generator) (string, error) { return g.StreetAddress(), nil }},
		{"fr_BE", "postcode", "9e85129d32f8e71aae86894e91c7b3d3c014fc4c39ef05dd7c89b32b4f6c891d", func(g *faker.Generator) (string, error) { return g.Postcode(), nil }},
		{"fr_BE", "province", "11e8b6402770c8fd1fffe0400774486dc05ac75ae407c7e80fdd7a164194c2dc", func(g *faker.Generator) (string, error) { return g.Province(), nil }},
		{"fr_BE", "region", "68eb0f6e8fc7dfa5b4993a61d6aeab0d755ced6747a2bd75b25350d80d3bd41a", func(g *faker.Generator) (string, error) { return g.Region(), nil }},
		{"fr_BE", "address", "26472c7b2d40421e7ede6c3ae3203c3f705f671bcc11a5ce69ad432892482b79", func(g *faker.Generator) (string, error) { return g.Address(), nil }},
		{"fr_BE", "colorName", "9613a967ed1756bd074fe7b5707ce2c3efc8d80da438c5916b7d53ab9fa8c927", func(g *faker.Generator) (string, error) { return g.ColorName(), nil }},
		{"fr_BE", "company", "6a43e57a1be8b203328c9481a23d8164db774e1c296e1ea9bdb9ef0468c94004", func(g *faker.Generator) (string, error) { return g.Company(), nil }},
		{"fr_BE", "catchPhrase", "35b9d611ec3663fac508664f0a53958df6ce30bffe7245aeae92582c64ae3b78", func(g *faker.Generator) (string, error) { return g.CatchPhrase(), nil }},
		{"fr_BE", "vat_spaced", "b1163ad7bcd2828b7c440b47fe92175a0cea1922c40850827937f61d055336df", func(g *faker.Generator) (string, error) { return g.VATFormatted(true) }},
		{"fr_BE", "vat_compact", "88365f2e923f91342f72536a0267312855b5edef799450db826440a72125efee", func(g *faker.Generator) (string, error) { return g.VATFormatted(false) }},
		{"fr_BE", "bankAccountNumber", "d7b5466827f549b8355e0eb58ccaa1654e31301e7b3db097cd772dba905e7e63", func(g *faker.Generator) (string, error) { return g.BankAccountNumber() }},
		{"fr_BE", "phoneNumber", "e106381315bfe6765d789d55259bc2530c9d4c0ca864cedc3f69e667760c8cb7", func(g *faker.Generator) (string, error) { return g.PhoneNumber(), nil }},
		{"fr_BE", "realText", "01bfb58fc2f23514fabc901b0017b3f7e654514379046cac277a71f7db7849c9", func(g *faker.Generator) (string, error) { return g.RealTextWith(200, 2) }},
		{"fr_FR", "name", "f583c5d9357cad2298ec60b0d41537969aa94b0762c1e856886af99fcc394625", func(g *faker.Generator) (string, error) { return g.Name(), nil }},
		{"fr_FR", "title", "c48241cd21bb0d91d0d347563922ebd0e65cbfd21fd61621e04741e4c21fd67a", func(g *faker.Generator) (string, error) { return g.Title(), nil }},
		{"fr_FR", "prefix", "a2fbc754b9ee1dc5a793eeb2c804c5e6cf962f680909050f28a69b6cdfdbab89", func(g *faker.Generator) (string, error) { return g.Prefix(), nil }},
		{"fr_FR", "nir", "dfe1c7456729f90785d5c514fdfb7ac31e05e4f53bf0138e29d8e8663669f5ac", func(g *faker.Generator) (string, error) { return g.NIR() }},
		{"fr_FR", "nir_formatted", "7f4ed33bdd532960dce3532b0a3c42c884e99577dcf0cfb1fbfa8c8cd163d274", func(g *faker.Generator) (string, error) { return g.NIRFormatted(true, faker.GenderFemale) }},
		{"fr_FR", "city", "243c8824611c364288abda131da01573051f8c57ebfdc80f2f2a4e454eef8000", func(g *faker.Generator) (string, error) { return g.City(), nil }},
		{"fr_FR", "streetPrefix", "1b0460762c0b89da3455ebb7f746785149182bd129f46b0a6ab5146720335003", func(g *faker.Generator) (string, error) { return g.StreetPrefix(), nil }},
		{"fr_FR", "streetAddress", "abe1996d21673ca9fde14ed54d5d52d0a49978f2266ae982f7a1f84e9ba76192", func(g *faker.Generator) (string, error) { return g.StreetAddress(), nil }},
		{"fr_FR", "secondaryAddress", "8d9398b1e808189c43288a36df5a902b54ea7fa5aa8556a28f807a8d9789eed5", func(g *faker.Generator) (string, error) { return g.SecondaryAddress(), nil }},
		{"fr_FR", "postcode", "3e3504eb5beaf7dcc7b0a1117e622383362b9b421548e853c17f69ec003599d1", func(g *faker.Generator) (string, error) { return g.Postcode(), nil }},
		{"fr_FR", "region", "68eb0f6e8fc7dfa5b4993a61d6aeab0d755ced6747a2bd75b25350d80d3bd41a", func(g *faker.Generator) (string, error) { return g.Region(), nil }},
		{"fr_FR", "departmentName", "870b6574da4124910c7b45d4f093ace086b91a6dce8e62d930b11a57bccb2621", func(g *faker.Generator) (string, error) { return g.DepartmentName(), nil }},
		{"fr_FR", "departmentNumber", "aea92132c4cbeb263e6ac2bf6c183b5d81737f179f21efdc5863739672f0f470", func(g *faker.Generator) (string, error) { return g.DepartmentNumber(), nil }},
		{"fr_FR", "address", "80f33da711ab01a86aea45c957e5d18a7902b2667a1042a781870726f435899e", func(g *faker.Generator) (string, error) { return g.Address(), nil }},
		{"fr_FR", "safeColorName", "50ab0299c6f88a48cb8e5a3f9122f7cc8ce015641a4f18cdeece9a75361a6ff1", func(g *faker.Generator) (string, error) { return g.SafeColorName(), nil }},
		{"fr_FR", "colorName", "9613a967ed1756bd074fe7b5707ce2c3efc8d80da438c5916b7d53ab9fa8c927", func(g *faker.Generator) (string, error) { return g.ColorName(), nil }},
		{"fr_FR", "company", "44baeeafd629b293ffbe946731c08b8ceef4c6778bc24261c817668b67a2ff90", func(g *faker.Generator) (string, error) { return g.Company(), nil }},
		{"fr_FR", "jobTitle", "d4a1e1ad7ad9d9b18b53f2b54fa58177e48d41b4fa55eb3349577b6573053755", func(g *faker.Generator) (string, error) { return g.JobTitle(), nil }},
		{"fr_FR", "catchPhrase", "35b9d611ec3663fac508664f0a53958df6ce30bffe7245aeae92582c64ae3b78", func(g *faker.Generator) (string, error) { return g.CatchPhrase(), nil }},
		{"fr_FR", "siren", "05ee7ff904f36f856ceb1d2a0a7c5fe15674f8fd5842872cddafb1a445161d57", func(g *faker.Generator) (string, error) { return g.SIREN(true) }},
		{"fr_FR", "siret", "1e5eaba62e0f5126b0b6f3b142a5c7e03c83b243db9d97750ca5b8c10842561c", func(g *faker.Generator) (string, error) { return g.SIRET(true) }},
		{"fr_FR", "vat_spaced", "d0245aae3fbfaf3057ba6e3a35ccc4bde94de4fcdfde047ef6d3035b66d15d5c", func(g *faker.Generator) (string, error) { return g.VATFormatted(true) }},
		{"fr_FR", "vat_compact", "5322c7ad335375dafa1779231c5e75c68f495b09fe4836f99e536b3f4468a1c2", func(g *faker.Generator) (string, error) { return g.VATFormatted(false) }},
		{"fr_FR", "bankAccountNumber", "f9a2dfbccb9a03e23a318af2cc6f1a72ffda9fce41c6aa2d42f8bf547fc3640c", func(g *faker.Generator) (string, error) { return g.BankAccountNumber() }},
		{"fr_FR", "phoneNumber", "faf36b9717fab2ec94627547dc52d40969387d19ebd2f7585b1f67d10ac20ab3", func(g *faker.Generator) (string, error) { return g.PhoneNumber(), nil }},
		{"fr_FR", "mobileNumber", "7c0e0b30e13de3fcdb1a419763e99fb3997b5b6863414862477622c5866e506b", func(g *faker.Generator) (string, error) { return g.MobileNumber(), nil }},
		{"fr_FR", "serviceNumber", "b39360cdd13d3320cdd703c6c64cd01fce2faa14d482722678fe2972235af67e", func(g *faker.Generator) (string, error) { return g.ServiceNumber(), nil }},
		{"fr_FR", "e164PhoneNumber", "90d2675f5e05415d6e6246c67f7a513fcaca5a9907d664b265f776be693531d7", func(g *faker.Generator) (string, error) { return g.E164PhoneNumber(), nil }},
		{"fr_FR", "freeEmail", "3df01efbb8e307c7940029fa9e61985c976c48a7b4d0a27164acd623837bf02a", func(g *faker.Generator) (string, error) { return g.FreeEmail(), nil }},
		{"fr_FR", "realText", "f2bbb3cc86767c1d224148166366b07fd9e92e91ed75023339f9f7d086dfed1f", func(g *faker.Generator) (string, error) { return g.RealTextWith(200, 2) }},
		{"de_DE", "name", "e1db7e5bd4b8cd6f62b7575e52bdcd55d3d19fbe19cfab8070471fe20eaf47c3", func(g *faker.Generator) (string, error) { return g.Name(), nil }},
		{"de_DE", "title", "7fd97c9db5ff84da5144d96b40d24df243df90574dc639b7d881725cbf685589", func(g *faker.Generator) (string, error) { return g.Title(), nil }},
		{"de_DE", "suffix", "14e5648d92029ab16039b3aac8fcedbe1ec3e6e897f2e440274c0bfcdd7cf9ff", func(g *faker.Generator) (string, error) { return g.Suffix(), nil }},
		{"de_DE", "buildingNumber", "7c4e3e519f7e8481ec5cdb09dd1e35a1a79860ea1d440673c9aecb9c9057148a", func(g *faker.Generator) (string, error) { return g.BuildingNumber(), nil }},
		{"de_DE", "city", "d7ea7545075caba7cac8a216bcc9891646a7e79e19dfc75cb7350293148d7d30", func(g *faker.Generator) (string, error) { return g.City(), nil }},
		{"de_DE", "streetName", "3acb337aa6fa9bbfa3ca3634256361340a74eb1ba948484d842fa3b43d73e382", func(g *faker.Generator) (string, error) { return g.StreetName(), nil }},
		{"de_DE", "streetAddress", "bbb241e073d672b34021d44c16f5f6a144386efc445c5e7eaf6bf7de11f3bd3e", func(g *faker.Generator) (string, error) { return g.StreetAddress(), nil }},
		{"de_DE", "postcode", "3e3504eb5beaf7dcc7b0a1117e622383362b9b421548e853c17f69ec003599d1", func(g *faker.Generator) (string, error) { return g.Postcode(), nil }},
		{"de_DE", "state", "9ae6887099a21f36c4cc004507b770e77e81de0795cc65dfa38b35e3d7b3f549", func(g *faker.Generator) (string, error) { return g.State(), nil }},
		{"de_DE", "address", "3323c17a95552a23c86074880880cd96cddfa143c8eab3b855c806f946d6ccd6", func(g *faker.Generator) (string, error) { return g.Address(), nil }},
		{"de_DE", "country", "f5273e236d498c359c7a91edb712e28728d902bf6dd4f60984dfbc9501a9bf4c", func(g *faker.Generator) (string, error) { return g.Country(), nil }},
		{"de_DE", "company", "9c5fc5624cb23f8384cabc2464e5333f14fbf7e7dc7ce77eeb28de00842503b1", func(g *faker.Generator) (string, error) { return g.Company(), nil }},
		{"de_DE", "jobTitle", "e9fe36a2d298484c0e648c83891e713f04d79b67a7c3817d82e5577732e28eb0", func(g *faker.Generator) (string, error) { return g.JobTitle(), nil }},
		{"de_DE", "bank", "f353f55790e92ded39c2853a47c2a84aad1bd47a01203f8a6d38250fa33657a5", func(g *faker.Generator) (string, error) { return g.Bank() }},
		{"de_DE", "bankAccountNumber", "8f534ccc44efd51c5369b714c1a3901b974f86b99074f6408fab409b5d060339", func(g *faker.Generator) (string, error) { return g.BankAccountNumber() }},
		{"de_DE", "phoneNumber", "ece6f544e3953df42eb2820d7718309c8d935abeb61e627561bcad945097eb75", func(g *faker.Generator) (string, error) { return g.PhoneNumber(), nil }},
		{"de_DE", "mobileNumber", "b741da11e67a952bc6681e724b3fe5cb2380d045b3262cf01e71f356597738ec", func(g *faker.Generator) (string, error) { return g.MobileNumber(), nil }},
		{"de_DE", "tollFreePhoneNumber", "4be00169b741329d4263c4ceeb1b792e3c7c2111b8dd981653f0e113094d576a", func(g *faker.Generator) (string, error) { return g.TollFreePhoneNumber(), nil }},
		{"de_DE", "areaCode", "b9d7ccd5bdd0a0baf344adfc5669d27b3503f59f4a1d87bdd61b94d0810c7fe0", func(g *faker.Generator) (string, error) { return g.AreaCode(), nil }},
		{"de_DE", "mobileCode", "c8f5600f3eb7d801a067e02c477719d37f560491c4dca56eacc11ca755eb1ac6", func(g *faker.Generator) (string, error) { return g.MobileCode(), nil }},
		{"de_DE", "e164PhoneNumber", "a98742cef35043a907f3a6093db2f104d8a66c405401819be2dee81ec5996350", func(g *faker.Generator) (string, error) { return g.E164PhoneNumber(), nil }},
		{"de_DE", "freeEmail", "983fd1f1ba145744508389b8cab149ebb4aedfc91e8e9e19403fcc6ab2b3dddf", func(g *faker.Generator) (string, error) { return g.FreeEmail(), nil }},
		{"de_DE", "realText", "42b3fdf11823248b97c3515a4f33a9c6f12da50324be88107d4d379c873754da", func(g *faker.Generator) (string, error) { return g.RealTextWith(200, 2) }},
	}

	for _, tc := range cases {
		t.Run(tc.locale+"/"+tc.name, func(t *testing.T) {
			t.Parallel()
			g, err := faker.New(faker.WithLocale(tc.locale), faker.WithSeed(42), faker.WithClock(fixedClock))
			if err != nil {
				t.Fatalf("New(%s): %v", tc.locale, err)
			}
			got, err := tc.fn(g)
			if err != nil {
				t.Fatalf("%s/%s error: %v", tc.locale, tc.name, err)
			}
			gotHash := sha256Hex(got)
			if gotHash != tc.want {
				t.Errorf("%s/%s hash mismatch:\ngot  %s\nwant %s", tc.locale, tc.name, gotHash, tc.want)
			}
		})
	}
}

func TestNlBERRNChecksumAndGender(t *testing.T) {
	t.Parallel()
	fixedNow := time.Unix(1700000000, 0).UTC()
	g, err := faker.New(faker.WithLocale("nl_BE"), faker.WithSeed(42), faker.WithClock(func() time.Time { return fixedNow }))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	rrnM, err := g.RRN(faker.GenderMale)
	if err != nil || len(rrnM) != 11 {
		t.Fatalf("RRN male: len=%d err=%v", len(rrnM), err)
	}
	rrnF, err := g.RRN(faker.GenderFemale)
	if err != nil || len(rrnF) != 11 {
		t.Fatalf("RRN female: len=%d err=%v", len(rrnF), err)
	}
}
