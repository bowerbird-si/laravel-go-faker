package faker_test

import (
	"errors"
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

func ExampleGenerator_Unique() {
	g, err := faker.New(faker.WithSeed(42))
	if err != nil {
		panic(err)
	}
	u := g.Unique(faker.WithUniqueMaxRetries(100))

	seen := make([]int, 0, 10)
	for range 10 {
		d, err := u.RandomDigit()
		if err != nil {
			panic(err)
		}
		seen = append(seen, d)
	}

	_, err = u.RandomDigit()
	fmt.Println(len(seen), errors.Is(err, faker.ErrOverflow))
	// Output: 10 true
}

func ExampleGenerator_Optional() {
	g, err := faker.New(faker.WithSeed(101))
	if err != nil {
		panic(err)
	}
	v, ok, err := faker.OptionalCall(g.Optional(faker.WithWeight(0.5)), -1, func() (int, error) {
		return g.RandomDigit(), nil
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(v, ok)
	// Output: 7 true
}

func ExampleGenerator_Valid() {
	g, err := faker.New(faker.WithSeed(77))
	if err != nil {
		panic(err)
	}
	even, err := faker.ValidCall(func(d int) bool { return d%2 == 0 }, faker.DefaultMaxRetries, func() (int, error) {
		return g.RandomDigit(), nil
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(even%2 == 0)
	// Output: true
}

func ExampleGenerator_AddFormatter() {
	g, err := faker.New(faker.WithSeed(42))
	if err != nil {
		panic(err)
	}
	g.AddFormatter("sku", func(gen *faker.Generator) (string, error) {
		return gen.Bothify("SKU-???-####")
	})

	out, err := g.Parse("Item {{sku}}")
	if err != nil {
		panic(err)
	}
	fmt.Println(len(out) == len("Item SKU-abc-1234"))
	// Output: true
}

func ExampleGenerator_IBAN() {
	g, err := faker.New(faker.WithLocale("nl_NL"), faker.WithSeed(42))
	if err != nil {
		panic(err)
	}
	iban, err := g.IBAN(faker.WithIBANCountry("NL"))
	if err != nil {
		panic(err)
	}
	fmt.Println(len(iban), faker.IBANIsValid(iban))
	// Output: 18 true
}
