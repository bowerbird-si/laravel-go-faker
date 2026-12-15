package laravelfaker_test

import (
	"context"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/factory"

	"github.com/bowerbird-si/laravel-go-faker"
	"github.com/bowerbird-si/laravel-go-faker/laravelfaker"
)

func ExampleNewFactory() {
	type Post struct {
		Title string
		Slug  string
	}

	postFactory := laravelfaker.NewFactory(func(gen *faker.Generator, _ *factory.Faker) Post {
		return Post{
			Title: gen.SentenceWith(3, false),
			Slug:  gen.SlugWith(2, false),
		}
	})

	ctx := factory.WithFaker(context.Background(), &factory.Faker{Seed: 42})
	post := postFactory.Make(ctx)
	fmt.Println(post.Title)
	fmt.Println(post.Slug)
	// Output:
	// Id sed voluptatum.
	// dolorem-commodi
}

func ExampleNew() {
	seed := int64(42)
	_ = laravel.Options{
		Packages: []laravel.Package{
			laravelfaker.New(func(cfg *laravelfaker.Config) {
				cfg.Locale = "en_US"
				cfg.Seed = &seed
			}),
		},
	}
}
