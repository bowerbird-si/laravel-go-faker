# laravel-go-faker

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-faker/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-faker/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-faker) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-faker/) [![PHP parity: core](https://img.shields.io/badge/parity-core%20%C2%B7%20383%20fixtures-green?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`fakerphp/faker`](https://github.com/FakerPHP/Faker): seeded, deterministic fake-data generator with core providers, locales, and Laravel factory helpers. Community package, not affiliated with Laravel.

The test suite checks seeded output against 383 PHP fixtures from `fakerphp/faker` v1.24.1. See [Differences from PHP](#differences-from-php) for exceptions.

**Status:** 0.1.0 (alpha).

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-faker@v0.1.0
```

```go
package faker_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-faker"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	g, err := faker.New(faker.WithLocale("en_US"), faker.WithSeed(42))
	if err != nil {
		panic(err)
	}
	fmt.Println(g.ColorName())
	fmt.Println(g.City())
	fmt.Println(g.SentenceWith(6, true))
	// Output:
	// SlateGray
	// Schroedermouth
	// Deleniti velit est vel necessitatibus.
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [fakerphp/faker](https://github.com/FakerPHP/Faker) 1.24.1 (commit `e0ee18eb1e6d`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| core | 116 | 44 | 4 | 68 | 383 | 2026-12-30 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-faker/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- **Dutch text.** The `nl_NL` Markov text provider uses the `nl_BE` corpus. Other Dutch providers keep their own locale data.
- **No network image downloads (`image.image`):** `g.Image(targetDir)` returns `faker.ErrNetworkDisabled` instead of fetching a remote image over HTTP. Use `g.ImageURL(...)` to generate placeholder URLs offline.
- **Built-in ASCII transliteration by default (`internet.transliterate_intl`):** `Internet` formatters default to Faker's built-in ASCII table (matching PHP without `ext-intl`) so seeded output stays deterministic across ICU versions. Enable extended transliteration with `faker.WithIntlTransliteration(true)`.
- **No PHP ORM entity populators (`orm.adapters`):** PHP ORM populators (Doctrine, Propel, CakePHP, Mandango, Spot) do not apply to Laravel for Go. Use `laravelfaker.NewFactory`, `laravelfaker.State`, `laravelfaker.Sequence`, and `laravelfaker.Seeder` instead.

## Installation and configuration

See the [guide](https://github.com/bowerbird-si/laravel-go-faker/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-faker` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
40 tests · 383 PHP fixtures · 3 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-faker`](https://github.com/bowerbird-si/laravel-rust-faker): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [fakerphp/faker](https://github.com/FakerPHP/Faker). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
