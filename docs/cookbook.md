# Cookbook

End-to-end recipes for deterministic unit tests, Laravel for Go factories and seeders, bounded unique draws, and custom formatters.

## 1. Deterministic test fixtures with a fixed clock

**Goal:** produce identical dates and values across every CI run regardless of wall-clock time or machine timezone.

**Setup:** import `github.com/bowerbird-si/laravel-go-faker` and standard library `time`.

```go
package fixtures_test

import (
	"testing"
	"time"

	"github.com/bowerbird-si/laravel-go-faker"
)

func TestDeterministicReport(t *testing.T) {
	fixedNow := time.Date(2025, 1, 15, 12, 0, 0, 0, time.UTC)

	g, err := faker.New(
		faker.WithLocale("nl_NL"),
		faker.WithSeed(42),
		faker.WithClock(func() time.Time { return fixedNow }),
		faker.WithTimezone(time.UTC),
	)
	if err != nil {
		t.Fatalf("new generator: %v", err)
	}

	city := g.City()
	createdAt := g.DateTimeThisYear()
	if city == "" || createdAt.After(fixedNow) {
		t.Fatalf("unexpected fixture values: city=%q createdAt=%v", city, createdAt)
	}
}
```

**How it works and pitfalls:** `DateTime` methods such as `DateTimeThisYear`, `DateTimeThisMonth`, and `DateTime` default to `time.Now`. Pin both `WithSeed` and `WithClock` whenever tests assert timestamps or dates.

## 2. Laravel for Go factories with states and sequences

**Goal:** generate domain structs with `go.laravel.com/factory` while preserving deterministic FakerPHP sequences across factory states.

**Setup:** import `go.laravel.com/factory`, `github.com/bowerbird-si/laravel-go-faker`, and `github.com/bowerbird-si/laravel-go-faker/laravelfaker`.

```go
package factories_test

import (
	"context"
	"fmt"

	"go.laravel.com/factory"

	"github.com/bowerbird-si/laravel-go-faker"
	"github.com/bowerbird-si/laravel-go-faker/laravelfaker"
)

type Post struct {
	Title     string
	Slug      string
	Published bool
}

func makePosts() []Post {
	base := laravelfaker.NewFactory(func(gen *faker.Generator, _ *factory.Faker) Post {
		return Post{
			Title: gen.SentenceWith(3, false),
			Slug:  gen.SlugWith(2, false),
		}
	})

	published := base.State(laravelfaker.State(func(p *Post, gen *faker.Generator, _ *factory.Faker) {
		p.Published = true
		p.Title = fmt.Sprintf("[%s] %s", gen.Word(), p.Title)
	}))

	ctx := factory.WithFaker(context.Background(), &factory.Faker{Seed: 42})
	return published.MakeMany(ctx, 3)
}
```

**How it works and pitfalls:** `laravelfaker.NewFactory` binds one `*faker.Generator` per `*factory.Faker` instance using weak references and `runtime.AddCleanup`, so the base factory and every `laravelfaker.State` advance the same seeded stream without leaking memory when the factory finishes.

## 3. Deterministic Laravel seeders with test-clock integration

**Goal:** seed deterministic records in tests and sync Faker's clock with `laraveltest.Client.TravelTo`.

**Setup:** register `laravelfaker.New` in `laravel.Options.Packages` and run your seeder through `laravelfaker.Seeder`.

```go
package seeders_test

import (
	"context"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	"github.com/bowerbird-si/laravel-go-faker"
	"github.com/bowerbird-si/laravel-go-faker/laravelfaker"
)

func TestDemoSeeder(t *testing.T) {
	var titles []string

	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{laravelfaker.New()},
		Seeders: map[string]laravel.Seeder{
			"demo": laravelfaker.Seeder("demo", func(ctx context.Context, gen *faker.Generator) error {
				for range 3 {
					titles = append(titles, gen.SentenceWith(4, false))
				}
				return nil
			}),
		},
	})

	client.TravelTo(time.Date(2025, 6, 1, 9, 0, 0, 0, time.UTC))
	ctx := laravelfaker.SeedForTest(client.App.Context(t.Context()), 42)
	if err := client.App.Seed(ctx, "demo"); err != nil {
		t.Fatalf("seed failed: %v", err)
	}
	if len(titles) != 3 {
		t.Fatalf("expected 3 titles, got %d", len(titles))
	}
}
```

**How it works and pitfalls:** `laravelfaker.NewForContext` automatically reads `date.Now()` from `go.laravel.com/date`, so `client.TravelTo` controls Faker's clock without extra wiring. `laravelfaker.SeedForTest` attaches a fixed seed for the current test context without mutating global state.

## 4. Unique and validated values with bounded retries

**Goal:** draw non-repeating or predicate-filtered values without risking an infinite loop when the domain is exhausted.

**Setup:** import `errors` and `github.com/bowerbird-si/laravel-go-faker`.

```go
package unique_test

import (
	"errors"
	"fmt"

	"github.com/bowerbird-si/laravel-go-faker"
)

func drawUniqueDigits() ([]int, bool, error) {
	g, err := faker.New(faker.WithSeed(42))
	if err != nil {
		return nil, false, err
	}
	u := g.Unique(faker.WithUniqueMaxRetries(100))

	out := make([]int, 0, 10)
	for range 10 {
		d, err := u.RandomDigit()
		if err != nil {
			return nil, false, err
		}
		out = append(out, d)
	}

	_, err = u.RandomDigit()
	return out, errors.Is(err, faker.ErrOverflow), nil
}

func drawEvenDigit() (int, error) {
	g, err := faker.New(faker.WithSeed(77))
	if err != nil {
		return 0, err
	}
	return faker.ValidCall(
		func(d int) bool { return d%2 == 0 },
		faker.DefaultMaxRetries,
		func() (int, error) { return g.RandomDigit(), nil },
	)
}

var _ = fmt.Sprint
```

**How it works and pitfalls:** calling `u.RandomDigit()` an 11th time returns `faker.ErrOverflow` after 100 attempts instead of looping forever. Call `u.Reset()` (or pass `faker.WithUniqueReset()`) to clear seen values when starting a new batch.

## 5. Custom formatters and template parsing

**Goal:** register domain-specific formatters on a `Generator` and expand them inside `Parse` templates.

**Setup:** import `github.com/bowerbird-si/laravel-go-faker`.

```go
package custom_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-faker"
)

func generateSKU() (string, error) {
	g, err := faker.New(faker.WithSeed(42))
	if err != nil {
		return "", err
	}
	g.AddFormatter("sku", func(gen *faker.Generator) (string, error) {
		return gen.Bothify("SKU-???-####")
	})

	out, err := g.Parse("Item {{sku}}")
	if err != nil {
		return "", err
	}
	return fmt.Sprint(out), nil
}
```

**How it works and pitfalls:** `Parse` expands `{{ token }}` placeholders up to `MaxParseDepth` (`16`) levels and rejects templates longer than `DefaultMaxPatternLength` (`4096`) with `faker.ErrInputTooLarge`. Unknown tokens return `faker.ErrUnknownFormatter`.
