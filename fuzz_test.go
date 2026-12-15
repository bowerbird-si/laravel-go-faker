package faker_test

import (
	"testing"

	"github.com/bowerbird-si/laravel-go-faker"
)

func FuzzRegexify(f *testing.F) {
	f.Add(`[A-Z0-9]{2,4}`)
	f.Add(`^(foo|bar)+[0-9]?\d\w\.$`)
	f.Add(`[a-z]{999999}`)
	f.Add(`(\\|[.-])*`)

	f.Fuzz(func(t *testing.T, pattern string) {
		g, err := faker.New(faker.WithSeed(42))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = g.Regexify(pattern)
	})
}

func FuzzBothifyAndAsciify(f *testing.F) {
	f.Add(`##??**%%`)
	f.Add(`prefix-****-####`)
	f.Add(``)

	f.Fuzz(func(t *testing.T, pattern string) {
		g, err := faker.New(faker.WithSeed(42))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = g.Numerify(pattern)
		_, _ = g.Lexify(pattern)
		_, _ = g.Bothify(pattern)
		_, _ = g.Asciify(pattern)
	})
}

func FuzzParse(f *testing.F) {
	f.Add(`{{firstName}} {{lastName}}`)
	f.Add(`{{ unknownToken }}`)
	f.Add(`{{{{word}}}}`)

	f.Fuzz(func(t *testing.T, tmpl string) {
		g, err := faker.New(faker.WithSeed(42))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = g.Parse(tmpl)
	})
}
