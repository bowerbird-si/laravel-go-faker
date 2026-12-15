# Getting started

Install laravel-go-faker, run a deterministic generator with the stdlib-only root package, and wire the laravelfaker package into a Laravel for Go application.

## Prerequisites

- Go 1.27 or newer.
- Optional: `go.laravel.com` v0.3.0 if you import `github.com/bowerbird-si/laravel-go-faker/laravelfaker`.

## Install

```sh
go get github.com/bowerbird-si/laravel-go-faker
```

Importing the root package (`github.com/bowerbird-si/laravel-go-faker`) pulls only the Go standard library.

## Minimal seeded example

Create a generator with `faker.New`, pass `faker.WithLocale` and `faker.WithSeed`, and call provider methods directly. The same seed produces the same sequence as `fakerphp/faker` v1.24.1 on PHP:

```go
package faker_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-faker"
)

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

`faker.New` returns an error wrapped with `faker.ErrUnknownLocale` if the locale is not supported. Always check the returned error when the locale comes from configuration.

## Laravel for Go setup

Register `laravelfaker.New` in `laravel.Options.Packages` so the application loads faker configuration from the environment and exposes a configured generator on the application context:

```go
seed := int64(42)
opts := laravel.Options{
	Packages: []laravel.Package{
		laravelfaker.New(func(cfg *laravelfaker.Config) {
			cfg.Locale = "en_US"
			cfg.Seed = &seed
		}),
	},
}
```

### Environment variables

When `laravelfaker.New` boots, it reads the following keys from the application environment before applying any functional option callbacks:

| Environment variable | Fallback / default | Purpose |
| --- | --- | --- |
| `FAKER_LOCALE` | `APP_FAKER_LOCALE`, then `en_US` | Default locale for generators created from the app context |
| `FAKER_SEED` | unset (random seed) | Optional 64-bit integer seed for deterministic output |
| `FAKER_TIMEZONE` | `UTC` | IANA timezone name used by `DateTime` formatters |
| `FAKER_INTL_TRANSLITERATION` | `false` | Optional extended transliteration toggle for `Internet` formatters |

Inside factories, use `laravelfaker.NewFactory` to bind a deterministic `*faker.Generator` to each `factory.Faker` stream:

```go
postFactory := laravelfaker.NewFactory(func(gen *faker.Generator, _ *factory.Faker) Post {
	return Post{
		Title: gen.SentenceWith(3, false),
		Slug:  gen.SlugWith(2, false),
	}
})
```

## Next

- Explore every provider, modifier, and locale in [Providers and locales](providers-and-locales.md).
- Copy tested recipes for seeders, factories, and custom formatters from the [Cookbook](cookbook.md).
- Moving from PHP? See [Migrating from PHP](migrating-from-php.md).
