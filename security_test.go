package faker_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-faker"
)

func TestSecurityBoundsAndNoPanics(t *testing.T) {
	t.Parallel()

	// Unknown locale returns ErrUnknownLocale without panicking.
	if _, err := faker.New(faker.WithLocale("xx_INVALID")); !errors.Is(err, faker.ErrUnknownLocale) {
		t.Fatalf("expected ErrUnknownLocale, got %v", err)
	}

	g, err := faker.New(faker.WithSeed(7))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	// Unknown formatter returns ErrUnknownFormatter.
	if _, err := g.Format("doesNotExist"); !errors.Is(err, faker.ErrUnknownFormatter) {
		t.Fatalf("expected ErrUnknownFormatter, got %v", err)
	}

	// Pattern length bounds on Numerify/Lexify/Bothify/Asciify/Regexify/Parse.
	huge := strings.Repeat("#", faker.DefaultMaxPatternLength+1)
	if _, err := g.Numerify(huge); !errors.Is(err, faker.ErrInputTooLarge) {
		t.Fatalf("Numerify huge: got %v, want ErrInputTooLarge", err)
	}
	if _, err := g.Lexify(huge); !errors.Is(err, faker.ErrInputTooLarge) {
		t.Fatalf("Lexify huge: got %v, want ErrInputTooLarge", err)
	}
	if _, err := g.Bothify(huge); !errors.Is(err, faker.ErrInputTooLarge) {
		t.Fatalf("Bothify huge: got %v, want ErrInputTooLarge", err)
	}
	if _, err := g.Asciify(huge); !errors.Is(err, faker.ErrInputTooLarge) {
		t.Fatalf("Asciify huge: got %v, want ErrInputTooLarge", err)
	}
	if _, err := g.Regexify(huge); !errors.Is(err, faker.ErrInputTooLarge) {
		t.Fatalf("Regexify huge: got %v, want ErrInputTooLarge", err)
	}
	if _, err := g.Parse(huge); !errors.Is(err, faker.ErrInputTooLarge) {
		t.Fatalf("Parse huge: got %v, want ErrInputTooLarge", err)
	}

	// Regex quantifier explosion rejected cleanly.
	if _, err := g.Regexify(`[A-Z]{9999999}`); !errors.Is(err, faker.ErrInputTooLarge) {
		t.Fatalf("Regexify huge quantifier: got %v, want ErrInputTooLarge", err)
	}
	if _, err := g.Regexify(`(abcdefghij){1000}(abcdefghij){1000}`); !errors.Is(err, faker.ErrInputTooLarge) {
		t.Fatalf("Regexify output overflow: got %v, want ErrInputTooLarge", err)
	}

	// Recursive Parse cycle rejected cleanly.
	g.AddFormatter("selfCycle", func(gen *faker.Generator) (string, error) {
		return gen.Parse("{{selfCycle}}")
	})
	if _, err := g.Parse("{{selfCycle}}"); !errors.Is(err, faker.ErrInputTooLarge) {
		t.Fatalf("Parse cycle: got %v, want ErrInputTooLarge", err)
	}

	// Bounded Unique retries (negative / zero / too large).
	if _, err := g.Unique(faker.WithUniqueReset(), faker.WithUniqueMaxRetries(0)).RandomDigit(); !errors.Is(err, faker.ErrInvalidArgument) {
		t.Fatalf("Unique 0 retries: got %v, want ErrInvalidArgument", err)
	}
	if _, err := g.Unique(faker.WithUniqueReset(), faker.WithUniqueMaxRetries(faker.MaxAllowedRetries+1)).RandomDigit(); !errors.Is(err, faker.ErrInputTooLarge) {
		t.Fatalf("Unique excessive retries: got %v, want ErrInputTooLarge", err)
	}

	// Bounded RandomHTML depth/width.
	if _, err := g.RandomHTML(faker.MaxHTMLDepth+1, 2); !errors.Is(err, faker.ErrInputTooLarge) {
		t.Fatalf("RandomHTML huge depth: got %v, want ErrInputTooLarge", err)
	}
	if _, err := g.RandomHTML(2, faker.MaxHTMLWidth+1); !errors.Is(err, faker.ErrInputTooLarge) {
		t.Fatalf("RandomHTML huge width: got %v, want ErrInputTooLarge", err)
	}

	// Bounded BiasedNumberBetween with rejecting predicate.
	if _, err := g.BiasedNumberBetween(0, 10, func(float64) float64 { return -1 }); !errors.Is(err, faker.ErrOverflow) {
		t.Fatalf("BiasedNumberBetween always-false: got %v, want ErrOverflow", err)
	}
}

func TestProviderBoundaryValues(t *testing.T) {
	g, err := faker.New(faker.WithSeed(7))
	if err != nil {
		t.Fatal(err)
	}
	largest := int(^uint(0) >> 1)
	if _, err := faker.RandomElements(g, []int{1}, largest, true); !errors.Is(err, faker.ErrInputTooLarge) {
		t.Fatal(err)
	}
	if _, err := g.RealTextBetween(1, largest, 2); !errors.Is(err, faker.ErrInputTooLarge) {
		t.Fatal(err)
	}
	if len(g.Words(largest)) != faker.MaxLoremCount {
		t.Fatal("word count")
	}
	for _, n := range []int{1024, 2048, 4096} {
		template := strings.Repeat("{", n)
		if got, err := g.Parse(template); err != nil || got != template {
			t.Fatal("unclosed template")
		}
	}
	if v, err := g.BiasedNumberBetween(-1<<63, 1<<63-1, nil); err != nil || v == -1<<63 {
		t.Fatal("full integer range")
	}
}
