package laravelfaker_test

import (
	"context"
	"errors"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"

	"github.com/bowerbird-si/laravel-go-faker"
	"github.com/bowerbird-si/laravel-go-faker/laravelfaker"
)

func TestPackageRegistrationAndEnvConfig(t *testing.T) {
	t.Parallel()

	app, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{
			"APP_ENV":        "testing",
			"APP_KEY":        "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
			"FAKER_LOCALE":   "nl_NL",
			"FAKER_SEED":     "42",
			"FAKER_TIMEZONE": "Europe/Amsterdam",
		}),
		Packages: []laravel.Package{
			laravelfaker.New(),
		},
	})
	if err != nil {
		t.Fatalf("laravel.New: %v", err)
	}
	defer func() { _ = app.Close() }()

	ctx := app.Context(t.Context())
	cfg := laravelfaker.ConfigFrom(ctx)
	if cfg.Locale != "nl_NL" {
		t.Fatalf("Locale = %q, want nl_NL", cfg.Locale)
	}
	if cfg.Seed == nil || *cfg.Seed != 42 {
		t.Fatalf("Seed = %v, want 42", cfg.Seed)
	}
	if cfg.Timezone != "Europe/Amsterdam" {
		t.Fatalf("Timezone = %q, want Europe/Amsterdam", cfg.Timezone)
	}

	g1 := laravelfaker.From(ctx)
	g2 := laravelfaker.From(ctx)
	if g1.Locale() != "nl_NL" {
		t.Fatalf("From(ctx).Locale() = %q, want nl_NL", g1.Locale())
	}
	if w1, w2 := g1.Word(), g2.Word(); w1 != w2 {
		t.Fatalf("seeded From(ctx) diverged: %q vs %q", w1, w2)
	}
}

func TestPackageRejectsInvalidLocale(t *testing.T) {
	t.Parallel()

	_, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{
			"APP_ENV":      "testing",
			"APP_KEY":      "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
			"FAKER_LOCALE": "zz_INVALID",
		}),
		Packages: []laravel.Package{
			laravelfaker.New(),
		},
	})
	if err == nil || !errors.Is(err, faker.ErrUnknownLocale) {
		t.Fatalf("expected ErrUnknownLocale, got %v", err)
	}
}

func TestFactoryAndStateDeterminism(t *testing.T) {
	t.Parallel()

	type article struct {
		Title string
		Slug  string
		Tag   string
		Index int
	}

	articleFactory := laravelfaker.NewFactoryWith(
		[]faker.Option{faker.WithLocale("en_US")},
		func(gen *faker.Generator, _ *factory.Faker) article {
			return article{
				Title: gen.Sentence(4),
				Slug:  gen.Slug(3),
			}
		},
	).State(laravelfaker.State(func(gen *faker.Generator, _ *factory.Faker, a *article) {
		a.Tag = gen.SafeColorName()
	})).Sequence(laravelfaker.Sequence(func(_ *faker.Generator, _ *factory.Faker, a *article, i int) {
		a.Index = i
	}))

	ctx1 := factory.WithFaker(t.Context(), &factory.Faker{Seed: 1234})
	ctx2 := factory.WithFaker(t.Context(), &factory.Faker{Seed: 1234})

	a1 := articleFactory.Make(ctx1)
	a2 := articleFactory.Make(ctx2)
	if a1 != a2 {
		t.Fatalf("seeded factory output diverged:\n%#v\n%#v", a1, a2)
	}
	if a1.Title == "" || a1.Slug == "" || a1.Tag == "" {
		t.Fatalf("expected populated fields, got %#v", a1)
	}
}

func TestSeederAndLaravelTestClockIntegration(t *testing.T) {
	t.Parallel()

	var seededWords []string
	var seededLocale string

	opts := laravel.Options{
		Env: config.NewEnv(map[string]string{
			"APP_ENV": "testing",
			"APP_KEY": "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		}),
		Packages: []laravel.Package{
			laravelfaker.New(func(cfg *laravelfaker.Config) {
				cfg.Locale = "de_DE"
				seed := int64(42)
				cfg.Seed = &seed
			}),
		},
		Seeders: []laravel.Seeder{
			laravelfaker.Seeder("demo", func(ctx context.Context, gen *faker.Generator) error {
				seededLocale = gen.Locale()
				seededWords = append(seededWords, gen.Word(), laravelfaker.From(ctx).Word())
				return nil
			}),
		},
	}

	app, err := laravel.New(opts)
	if err != nil {
		t.Fatalf("laravel.New: %v", err)
	}
	defer func() { _ = app.Close() }()

	if err := app.Seed(app.Context(t.Context()), "demo"); err != nil {
		t.Fatalf("app.Seed: %v", err)
	}
	if seededLocale != "de_DE" {
		t.Fatalf("seeded locale = %q, want de_DE", seededLocale)
	}
	if len(seededWords) != 2 || seededWords[0] == "" || seededWords[1] == "" {
		t.Fatalf("unexpected seeded words: %v", seededWords)
	}

	client := laraveltest.New(t, opts)
	frozen := time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
	client.TravelTo(frozen)
	gen := laravelfaker.From(client.Context())
	ts := gen.UnixTime()
	if ts < 0 || ts > frozen.Unix() {
		t.Fatalf("clock-bound unixTime %d outside [0, %d]", ts, frozen.Unix())
	}
}

func TestSeedForTestDeterminism(t *testing.T) {
	t.Parallel()

	g1, err := laravelfaker.SeedForTest(t)
	if err != nil {
		t.Fatalf("SeedForTest: %v", err)
	}
	g2, err := laravelfaker.SeedForTest(t)
	if err != nil {
		t.Fatalf("SeedForTest: %v", err)
	}
	if a, b := g1.Sentence(), g2.Sentence(); a != b {
		t.Fatalf("SeedForTest not deterministic: %q vs %q", a, b)
	}
}
