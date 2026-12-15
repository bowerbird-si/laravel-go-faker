package laravelfaker

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"

	"github.com/bowerbird-si/laravel-go-faker"
)

type generatorKey struct{}

// Package installs deterministic Faker support into a Laravel for Go
// application. Its zero value installs defaults ("en_US", random seed, UTC).
// Register builds immutable per-application state, so one Package value can be
// shared across parallel tests.
//
// PHP equivalent: Laravel's DatabaseServiceProvider Faker binding.
type Package struct {
	configure []func(cfg *Config)
}

// New returns a [*Package]. Each configure callback runs after environment
// variables have been read:
//
//	laravel.Options{
//		Packages: []laravel.Package{
//			laravelfaker.New(func(cfg *laravelfaker.Config) {
//				cfg.Locale = "nl_NL"
//			}),
//		},
//	}
func New(configure ...func(cfg *Config)) *Package {
	return &Package{configure: slices.Clone(configure)}
}

// Register validates the faker configuration and installs the service in app.
// Returning an error on invalid locale or timezone stops the application from
// starting.
func (p *Package) Register(app *laravel.Registrar) error {
	if p == nil {
		return errors.New("laravelfaker: package is nil; construct it with New")
	}

	cfg := DefaultConfig()
	cfg.readFrom(app.Env())
	if err := app.Env().Err(); err != nil {
		return fmt.Errorf("laravelfaker: %w", err)
	}
	for _, change := range p.configure {
		if change != nil {
			change(&cfg)
		}
	}
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("laravelfaker: %w", err)
	}

	app.Services(&service{config: cfg})
	return nil
}

type service struct {
	config Config
}

func serviceFrom(ctx context.Context) (*service, bool) {
	svc, ok := tryServiceFrom(ctx)
	return svc, ok
}

func tryServiceFrom(ctx context.Context) (svc *service, ok bool) {
	defer func() {
		if recover() != nil {
			svc = nil
			ok = false
		}
	}()
	return laravel.ServicesOf[*service](ctx), true
}

// WithGenerator returns a copy of ctx carrying gen so [From] returns gen.
func WithGenerator(ctx context.Context, gen *faker.Generator) context.Context {
	return context.WithValue(ctx, generatorKey{}, gen)
}

// ConfigFrom returns a copy of the application's validated [Config]. Panics if
// ctx carries no application that registered [Package].
func ConfigFrom(ctx context.Context) Config {
	cfg := laravel.ServicesOf[*service](ctx).config
	if cfg.Seed != nil {
		v := *cfg.Seed
		cfg.Seed = &v
	}
	return cfg
}

// From returns the [*faker.Generator] attached to ctx by [WithGenerator]. If
// none is attached, it constructs a fresh generator configured from the
// application's registered [Package] (if present) and wired to the
// application's clock ([date.Now]).
func From(ctx context.Context) *faker.Generator {
	if gen, ok := ctx.Value(generatorKey{}).(*faker.Generator); ok && gen != nil {
		return gen
	}
	gen, err := NewForContext(ctx)
	if err != nil {
		// Fall back to default en_US generator rather than panicking.
		fallback, _ := faker.New()
		return fallback
	}
	return gen
}

// NewForContext constructs a new [*faker.Generator] using the application's
// registered [Config] (or [DefaultConfig] if ctx has no application scope),
// wired to the application clock when available, then applies extra opts.
func NewForContext(ctx context.Context, opts ...faker.Option) (*faker.Generator, error) {
	cfg := DefaultConfig()
	var clock func() time.Time
	if svc, ok := serviceFrom(ctx); ok {
		cfg = svc.config
		clock = func() time.Time { return date.Now(ctx) }
	}
	baseOpts, err := cfg.options(clock)
	if err != nil {
		return nil, fmt.Errorf("laravelfaker: %w", err)
	}
	allOpts := make([]faker.Option, 0, len(baseOpts)+len(opts))
	allOpts = append(allOpts, baseOpts...)
	allOpts = append(allOpts, opts...)
	return faker.New(allOpts...)
}
