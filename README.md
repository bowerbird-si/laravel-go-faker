# laravel-go-faker

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-faker/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-faker/actions/workflows/ci.yml) [![status: pre-release](https://img.shields.io/badge/status-pre--release-orange?style=flat)](#status-and-licence) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://github.com/bowerbird-si/laravel-go-faker/blob/main/docs/index.md) [![PHP parity: core](https://img.shields.io/badge/parity-core%20%C2%B7%20383%20fixtures-green?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE)
<!-- /kit:badges -->

Go port of [`fakerphp/faker`](https://github.com/FakerPHP/Faker): seeded, deterministic fake-data generator with core providers, locales, and Laravel factory helpers. Community package, not affiliated with Laravel.

It produces the same seeded output as `fakerphp/faker` v1.24.1 on Laravel for Go, and is tested against shared fixtures that PHP itself generates.

**Status:** in development, not released yet.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-faker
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
| core | 116 | 45 | 3 | 68 | 383 | 2026-12-15 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-faker/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- **No network image downloads (`image.image`):** `g.Image()` returns `faker.ErrNetworkDisabled` instead of fetching a remote image over HTTP. Use `g.ImageURL(...)` to generate placeholder URLs offline.
- **Built-in ASCII transliteration by default (`internet.transliterate_intl`):** `Internet` formatters default to Faker's built-in ASCII table (matching PHP without `ext-intl`) so seeded output stays deterministic across ICU versions. Enable extended transliteration with `faker.WithIntlTransliteration(true)`.
- **No PHP ORM entity populators (`orm.adapters`):** PHP ORM populators (Doctrine, Propel, CakePHP, Mandango, Spot) do not apply to Laravel for Go. Use `laravelfaker.NewFactory`, `laravelfaker.State`, `laravelfaker.Sequence`, and `laravelfaker.Seeder` instead.

## Installation and configuration

See the [guide](https://github.com/bowerbird-si/laravel-go-faker/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-faker` | `go.laravel.com` v0.3.0 | v0.3.0 | v0.3.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
38 tests · 383 PHP fixtures · 3 fuzz targets (counted by `kit readme`)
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
