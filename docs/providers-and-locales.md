# Providers and locales

Reference for the deterministic MT19937 RNG, generator options, modifiers, core providers, and the seven supported locales in laravel-go-faker.

## Deterministic PRNG

Each `Generator` owns an independent `*faker.MT19937` instance that reproduces PHP's `MT_RAND_MT19937` implementation:

- `NewMT19937(seed)` initializes the 624-word state with PHP's exact seeding recurrence (`uint32(seed)`).
- `NextInt31()` matches PHP's zero-argument `mt_rand()` (`NextUint32() >> 1`).
- `Range(min, max)` matches PHP's `mt_rand(min, max)` unbiased rejection scaling for both 32-bit spans (`max - min <= 0xFFFFFFFF`) and 64-bit spans (combining two 32-bit draws, low word first).
- Calling `g.Seed(seed)` resets the generator's PRNG state so subsequent calls replay the exact sequence.

`Generator` instances are not safe for concurrent use from multiple goroutines without external synchronization. Create one generator per goroutine, test, or factory stream.

## Generator options

Pass options to `faker.New(opts...)`:

| Option | Default | Effect |
| --- | --- | --- |
| `WithLocale(locale)` | `en_US` | Selects the locale data and corpus; returns `ErrUnknownLocale` if unsupported |
| `WithSeed(seed)` | random | Seeds the MT19937 engine deterministically |
| `WithClock(fn)` | `time.Now` | Overrides the clock used by `DateTime` and age-based formatters |
| `WithTimezone(loc)` | `time.UTC` | Sets the default timezone for `DateTime` formatters |
| `WithMaxPatternLength(n)` | `4096` | Caps input length for `Numerify`, `Lexify`, `Bothify`, `Asciify`, `Regexify`, and `Parse` |
| `WithMaxRegexOutputLength(n)` | `16384` | Caps output length for `Regexify` |
| `WithIntlTransliteration(enabled)` | `false` | Toggles extended transliteration in `Internet` formatters (`false` matches PHP without `ext-intl`) |

## Modifiers

### Unique

`g.Unique(opts...)` tracks previously returned values per formatter key and retries until a new value appears or the retry budget runs out:

- Default retry cap: `DefaultMaxRetries` (`10000`).
- Override with `WithUniqueMaxRetries(n)` (bounded by `MaxAllowedRetries`, `1000000`).
- Reset seen values with `WithUniqueReset()` or `u.Reset()`.
- Use typed helpers (`u.RandomDigit()`, `u.Word()`, `u.Name()`, `u.UUID()`, `u.Format(...)`) or the generic `faker.UniqueCall(u, key, fn)`.
- Exhausting the retry cap returns `ErrOverflow`.

### Optional

`g.Optional(opts...)` decides whether to invoke a formatter or return a caller-supplied default value:

- Default probability weight: `0.5` (`WithWeight(w)` accepts `[0.0, 1.0]`).
- Use `faker.OptionalCall(opt, defaultVal, fn)` for any Go type or `opt.Format(name, defaultVal)` for named string formatters.

### Valid

`g.Valid(predicate, opts...)` retries until `predicate(value)` returns `true`, or returns `ErrOverflow` after the retry cap:

- Default retry cap: `DefaultMaxRetries` (`10000`); override with `WithValidMaxRetries(n)`.
- Use `v.Format(name)`, `v.Call(fn)`, or the generic `faker.ValidCall(predicate, maxRetries, fn)`.

## Core providers

| Provider | Key methods |
| --- | --- |
| **Base** | `RandomDigit`, `RandomDigitNotNull`, `RandomDigitNotZero`, `RandomDigitNot`, `NumberBetween`, `RandomNumber`, `RandomNumberWith`, `RandomFloat`, `RandomFloatWith`, `Passthrough`, `RandomLetter`, `RandomASCII`, `RandomElement`, `RandomElements`, `RandomKey`, `ShuffleSlice`, `ShuffleString`, `Numerify`, `Lexify`, `Bothify`, `Asciify`, `Regexify`, `ToLower`, `ToUpper` |
| **Lorem** | `Word`, `Words`, `Sentence`, `SentenceWith`, `Sentences`, `Paragraph`, `ParagraphWith`, `Paragraphs`, `Text`, `TextWith` |
| **Person** | `Name`, `FirstName`, `FirstNameMale`, `FirstNameFemale`, `LastName`, `Title`, `TitleMale`, `TitleFemale`, `Suffix` |
| **Address** | `City`, `CityPrefix`, `CitySuffix`, `StreetName`, `StreetAddress`, `StreetSuffix`, `BuildingNumber`, `SecondaryAddress`, `Postcode`, `State`, `StateAbbr`, `Address`, `Country`, `Latitude`, `Longitude`, `LocalCoordinates` |
| **PhoneNumber** | `PhoneNumber`, `E164PhoneNumber`, `IMEI`, `MobileNumber`, `TollFreePhoneNumber`, `TollFreeAreaCode`, `PhoneNumberWithExtension`, `AreaCode`, `ExchangeCode`, `ServiceNumber` |
| **Company** | `Company`, `CompanySuffix`, `JobTitle`, `CatchPhrase`, `BS`, `EIN`, `VAT`, `VATFormatted`, `VATWithType`, `BTW`, `SIREN`, `SIRET` |
| **Internet** | `Email`, `SafeEmail`, `FreeEmail`, `CompanyEmail`, `FreeEmailDomain`, `SafeEmailDomain`, `UserName`, `Password`, `DomainName`, `DomainWord`, `TLD`, `URL`, `Slug`, `SlugWith`, `IPv4`, `IPv6`, `LocalIPv4`, `MACAddress` |
| **DateTime** | `UnixTime`, `DateTime`, `DateTimeAD`, `ISO8601`, `Date`, `Time`, `DateTimeBetween`, `DateTimeInInterval`, `DateTimeThisCentury`, `DateTimeThisDecade`, `DateTimeThisYear`, `DateTimeThisMonth`, `AMPM`, `DayOfMonth`, `DayOfWeek`, `Month`, `MonthName`, `Year`, `Century`, `Timezone` |
| **Payment** | `CreditCardType`, `CreditCardNumber`, `CreditCardNumberFormatted`, `CreditCardExpirationDate`, `CreditCardExpirationDateString`, `CreditCardDetails`, `IBAN`, `SWIFT`, `BankAccountNumber`, `BankRoutingNumber`, `Bank` |
| **Color** | `HexColor`, `SafeHexColor`, `RGBColorAsArray`, `RGBColor`, `RGBCSSColor`, `RGBACSSColor`, `SafeColorName`, `ColorName`, `HSLColor`, `HSLColorAsArray` |
| **File** | `MIMEType`, `FileExtension`, `FilePath`, `CopyFile` |
| **UUID & Barcode** | `UUID`, `EAN13`, `EAN8`, `ISBN10`, `ISBN13` |
| **Miscellaneous & Medical** | `Boolean`, `MD5`, `SHA1`, `SHA256`, `LocaleCode`, `CountryCode`, `CountryISOAlpha3`, `LanguageCode`, `CurrencyCode`, `Emoji`, `BloodType`, `BloodRh`, `BloodGroup` |
| **Text (Markov)** | `RealText`, `RealTextBetween` |
| **UserAgent** | `UserAgent`, `Chrome`, `MSEdge`, `Firefox`, `Safari`, `Opera`, `InternetExplorer`, `WindowsPlatformToken`, `MacPlatformToken`, `LinuxPlatformToken`, `MacProcessor`, `LinuxProcessor` |
| **Biased** | `BiasedNumberBetween` (`BiasSqrt`, `BiasLinearLow`, `BiasLinearHigh`, or custom `func(float64) float64`) |
| **HtmlLorem & Image** | `RandomHTML`, `ImageURL`, `Image` (returns `ErrNetworkDisabled`) |
| **Version & Templates** | `Semver`, `Format`, `Parse`, `AddFormatter` |

## Supported locales

Use `faker.SupportedLocales()` to inspect the compiled locale list at runtime:

| Locale | Highlights and locale-specific formatters |
| --- | --- |
| `en_US` | US names, states, postcodes, `SSN`, `EIN`, `BankRoutingNumber`, English Markov corpus |
| `en_GB` | UK names, counties, postcodes, `NINO`, `VAT` (standard, branch, government, health), `MobileNumber` |
| `nl_NL` | Dutch names with `LastName` prefixes, provinces, postcodes, `BSN`, `VAT`, Dutch color names, Dutch Markov corpus |
| `nl_BE` | Flemish Belgian names, provinces, postcodes, `RRN` (male/female mod-97), `VAT`/`BTW`, Dutch Belgian Markov corpus |
| `fr_BE` | Walloon Belgian names, provinces, postcodes, `VAT`, French Belgian colors |
| `fr_FR` | French names, `Region`, `Department`, `DepartmentName`, `DepartmentNumber`, `NIR`, `SIREN`, `SIRET`, `VAT`, French Markov corpus |
| `de_DE` | German names, states, postcodes, `Bank`, `MobileNumber`, German Markov corpus |

Remaining upstream locales are tracked as `planned` in [`parity.toml`](../parity.toml). Calling `faker.New(faker.WithLocale("ja_JP"))` returns `ErrUnknownLocale` without panicking.
