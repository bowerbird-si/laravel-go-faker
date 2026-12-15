# Troubleshooting

Diagnose sentinel errors, clock drift, retry exhaustion, and locale or transliteration mismatches in laravel-go-faker.

## `faker.ErrUnknownLocale`

- **Symptom:** `faker.New(faker.WithLocale(...))` or `laravelfaker.New` returns an error matching `errors.Is(err, faker.ErrUnknownLocale)`.
- **Cause:** the locale string is misspelled, uses a hyphen instead of an underscore (for example `nl-NL`), or is one of the upstream locales marked `planned` in [`parity.toml`](../parity.toml).
- **Fix:** pass one of the seven supported locales (`en_US`, `en_GB`, `nl_NL`, `nl_BE`, `fr_BE`, `fr_FR`, `de_DE`) or check `faker.SupportedLocales()` before creating the generator.

## `faker.ErrOverflow`

- **Symptom:** `Unique`, `Valid`, or `RealTextBetween` fails with `errors.Is(err, faker.ErrOverflow)`.
- **Cause:** the generator exhausted its retry budget (`DefaultMaxRetries = 10000`, or a custom cap) without finding an unseen or valid value. Common triggers include drawing more than 10 unique `RandomDigit()` values or writing a `Valid` predicate that can never succeed.
- **Fix:** widen the output domain, call `u.Reset()` between independent batches, raise the cap with `WithUniqueMaxRetries(n)` / `WithValidMaxRetries(n)` (up to `MaxAllowedRetries`), or verify the predicate accepts values the formatter can actually produce.

## `faker.ErrInputTooLarge`

- **Symptom:** `Numerify`, `Lexify`, `Bothify`, `Asciify`, `Regexify`, `Parse`, `Words`, `Sentences`, `Paragraphs`, `Text`, `RealText`, or `RandomHTML` returns `errors.Is(err, faker.ErrInputTooLarge)`.
- **Cause:** an input pattern, repetition quantifier, count, or HTML depth/width exceeded the safety limit documented in [Security](security.md#input-and-output-limits).
- **Fix:** shorten the input pattern or reduce the requested count. For trusted large templates or regex patterns, raise the per-generator limits with `WithMaxPatternLength(n)` or `WithMaxRegexOutputLength(n)`.

## `faker.ErrNetworkDisabled`

- **Symptom:** calling `g.Image()` returns `faker.ErrNetworkDisabled`.
- **Cause:** `laravel-go-faker` never opens network connections, unlike PHP's `Image::image()`.
- **Fix:** use `g.ImageURL(faker.ImageURLOptions{...})` to build a deterministic placeholder URL offline, or write local test bytes directly.

## `faker.ErrUnknownFormatter`

- **Symptom:** `g.Format(name)` or `g.Parse("{{name}}")` returns `errors.Is(err, faker.ErrUnknownFormatter)`.
- **Cause:** `name` is not a built-in formatter for the generator's locale and has not been registered with `g.AddFormatter`.
- **Fix:** check the formatter spelling (PHP camelCase names such as `firstName`, `city`, `word`) or register a custom formatter via `g.AddFormatter(name, fn)`.

## Seeded output differs from PHP

- **Symptom:** a seeded call returns a different value than local PHP `fakerphp/faker`.
- **Cause:** one of three things usually differs:
  1. **Clock:** `DateTime` methods depend on the current time. Pin `faker.WithClock(...)` in Go and the matching timestamp in PHP.
  2. **`ext-intl` transliteration:** PHP with `ext-intl` enabled uses ICU for `userName`/`email` on accented names; Go defaults to PHP without `ext-intl` (`WithIntlTransliteration(false)`).
  3. **MT19937 mode or PHP version:** PHP 7.0 used `MT_RAND_PHP`; PHP 7.1+ defaults to `MT_RAND_MT19937`, which `laravel-go-faker` implements.
- **Fix:** compare against PHP 8.3+ in `MT_RAND_MT19937` mode with a fixed clock and matching `WithIntlTransliteration` setting.

## `go test` fails on 32-bit `laravelfaker`

- **Symptom:** `GOARCH=386 go test ./...` fails to compile `go.laravel.com/pagination`.
- **Cause:** `go.laravel.com` v0.3.0 requires 64-bit `int` in its pagination package.
- **Fix:** run 32-bit tests against the stdlib-only root package (`GOARCH=386 go test .`), which passes on 32-bit platforms.
