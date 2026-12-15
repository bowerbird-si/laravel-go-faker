package laravelfaker

import (
	"context"
	"hash/fnv"
	"runtime"
	"sync"
	"time"
	"weak"

	laravel "go.laravel.com"
	"go.laravel.com/factory"

	"github.com/bowerbird-si/laravel-go-faker"
)

// factoryGenerators binds one deterministic [*faker.Generator] per
// [*factory.Faker] instance so definitions, states, sequences, and Unique()
// calls within a factory batch or test share a single seeded stream. Keys use
// weak pointers with cleanup callbacks so finished fakers are garbage
// collected without retaining entries.
var factoryGenerators sync.Map

type syncedGenerator struct {
	mu  sync.Mutex
	gen *faker.Generator
}

func generatorForFactory(base *factory.Faker, opts []faker.Option) *syncedGenerator {
	if base == nil {
		gen, err := faker.New(opts...)
		if err != nil {
			gen, _ = faker.New()
		}
		return &syncedGenerator{gen: gen}
	}

	key := weak.Make(base)
	if existing, ok := factoryGenerators.Load(key); ok {
		return existing.(*syncedGenerator)
	}

	var allOpts []faker.Option
	if base.Seed != 0 {
		allOpts = append(allOpts, faker.WithSeed(int64(base.Seed)))
	}
	if base.Clock != nil {
		allOpts = append(allOpts, faker.WithClock(base.Clock))
	} else {
		allOpts = append(allOpts, faker.WithClock(func() time.Time { return base.Now() }))
	}
	allOpts = append(allOpts, opts...)

	gen, err := faker.New(allOpts...)
	if err != nil {
		gen, _ = faker.New()
	}
	sg := &syncedGenerator{gen: gen}
	actual, loaded := factoryGenerators.LoadOrStore(key, sg)
	if !loaded {
		runtime.AddCleanup(base, func(k weak.Pointer[factory.Faker]) {
			factoryGenerators.Delete(k)
		}, key)
	}
	return actual.(*syncedGenerator)
}

// NewFactory creates a Laravel for Go [*factory.Factory] whose definition
// receives a deterministic [*faker.Generator] backed by PHP's MT19937 PRNG
// alongside the framework's [*factory.Faker] (for password hashing and clock).
//
// When run under laraveltest or db:seed, the generator inherits the test's
// seed and application clock automatically.
func NewFactory[M any](definition func(gen *faker.Generator, base *factory.Faker) M) *factory.Factory[M] {
	return NewFactoryWith(nil, definition)
}

// NewFactoryWith creates a [*factory.Factory] like [NewFactory] with custom
// [faker.Option] overrides (for example [faker.WithLocale] or [faker.WithSeed]).
func NewFactoryWith[M any](opts []faker.Option, definition func(gen *faker.Generator, base *factory.Faker) M) *factory.Factory[M] {
	return factory.New(func(base *factory.Faker) M {
		sg := generatorForFactory(base, opts)
		sg.mu.Lock()
		defer sg.mu.Unlock()
		return definition(sg.gen, base)
	})
}

// State adapts a [faker.Generator]-powered state callback for use with
// [factory.Factory.State], sharing the same deterministic generator stream as
// [NewFactory].
func State[M any](fn func(gen *faker.Generator, base *factory.Faker, m *M)) func(*factory.Faker, *M) {
	return func(base *factory.Faker, m *M) {
		sg := generatorForFactory(base, nil)
		sg.mu.Lock()
		defer sg.mu.Unlock()
		fn(sg.gen, base, m)
	}
}

// Sequence adapts a [faker.Generator]-powered sequence callback for use with
// [factory.Factory.Sequence], sharing the same deterministic generator stream
// as [NewFactory].
func Sequence[M any](fn func(gen *faker.Generator, base *factory.Faker, m *M, i int)) func(*factory.Faker, *M, int) {
	return func(base *factory.Faker, m *M, i int) {
		sg := generatorForFactory(base, nil)
		sg.mu.Lock()
		defer sg.mu.Unlock()
		fn(sg.gen, base, m, i)
	}
}

// SeederOption configures [Seeder].
type SeederOption func(*seederConfig)

type seederConfig struct {
	withoutEvents bool
	opts          []faker.Option
}

// WithSeederWithoutEvents sets [laravel.Seeder.WithoutEvents] on the returned
// seeder.
func WithSeederWithoutEvents() SeederOption {
	return func(c *seederConfig) {
		c.withoutEvents = true
	}
}

// WithSeederOptions appends [faker.Option] values (such as [faker.WithLocale]
// or [faker.WithSeed]) used when constructing the seeder's generator.
func WithSeederOptions(opts ...faker.Option) SeederOption {
	return func(c *seederConfig) {
		c.opts = append(c.opts, opts...)
	}
}

// Seeder builds a [laravel.Seeder] that constructs (or reuses from ctx) a
// configured [*faker.Generator], attaches it to ctx via [WithGenerator], and
// invokes run. Nested seeders called through [laravel.CallSeeder] share the
// same generator through ctx.
func Seeder(name string, run func(ctx context.Context, gen *faker.Generator) error, opts ...SeederOption) laravel.Seeder {
	var cfg seederConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return laravel.Seeder{
		Name:          name,
		WithoutEvents: cfg.withoutEvents,
		Run: func(ctx context.Context) error {
			gen, ok := ctx.Value(generatorKey{}).(*faker.Generator)
			if !ok || gen == nil {
				var err error
				gen, err = NewForContext(ctx, cfg.opts...)
				if err != nil {
					return err
				}
				ctx = WithGenerator(ctx, gen)
			}
			return run(ctx, gen)
		},
	}
}

// SeedForTest returns a [*faker.Generator] deterministically seeded from
// t.Name() using FNV-1a 64-bit hashing, matching laraveltest's per-test
// factory seeding.
func SeedForTest(t interface{ Name() string }, opts ...faker.Option) (*faker.Generator, error) {
	h := fnv.New64a()
	_, _ = h.Write([]byte(t.Name()))
	allOpts := make([]faker.Option, 0, len(opts)+1)
	allOpts = append(allOpts, faker.WithSeed(int64(h.Sum64())))
	allOpts = append(allOpts, opts...)
	return faker.New(allOpts...)
}
