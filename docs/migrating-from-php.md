# Migrating from PHP

Map fakerphp/faker v1.24.1 calls, modifiers, and Laravel configuration keys to laravel-go-faker, and review every deliberate difference from PHP.

## Before and after

### PHP (`fakerphp/faker`)

```php
<?php

use Faker\Factory;

$faker = Factory::create('en_US');
$faker->seed(42);

$color = $faker->colorName();
$city = $faker->city();
$sentence = $faker->sentence(6, true);
$digit = $faker->unique(false, 100)->randomDigit();
$maybe = $faker->optional(0.5, -1)->randomDigit();
```

### Go (`laravel-go-faker`)

```go
g, err := faker.New(faker.WithLocale("en_US"), faker.WithSeed(42))
if err != nil {
	return err
}

color := g.ColorName()
city := g.City()
sentence := g.SentenceWith(6, true)

digit, err := g.Unique(faker.WithUniqueMaxRetries(100)).RandomDigit()
if err != nil {
	return err
}

maybe, ok, err := faker.OptionalCall(g.Optional(faker.WithWeight(0.5)), -1, func() (int, error) {
	return g.RandomDigit(), nil
})
```

## API and configuration mapping

| PHP (`fakerphp/faker` / Laravel) | Go (`laravel-go-faker` / `laravelfaker`) |
| --- | --- |
| `Factory::create('nl_NL')` | `faker.New(faker.WithLocale("nl_NL"))` |
| `$faker->seed(42)` | `g.Seed(42)` or `faker.WithSeed(42)` |
| `$faker->unique($reset, $maxRetries)` | `g.Unique(faker.WithUniqueReset(), faker.WithUniqueMaxRetries(n))` |
| `$faker->optional($weight, $default)` | `faker.OptionalCall(g.Optional(faker.WithWeight(w)), defaultVal, fn)` |
| `$faker->valid($pred, $maxRetries)` | `faker.ValidCall(pred, maxRetries, fn)` or `g.Valid(pred, opts...)` |
| `$faker->format('word')` | `g.Format("word")` |
| `$faker->parse('{{word}} {{city}}')` | `g.Parse("{{word}} {{city}}")` |
| `$faker->randomElement($arr)` | `faker.RandomElement(g, slice)` |
| `$faker->randomElements($arr, $n, $dup)` | `faker.RandomElements(g, slice, n, dup)` |
| `$faker->shuffleArray($arr)` | `faker.ShuffleSlice(g, slice)` |
| `$faker->randomFloat($dec, $min, $max)` | `g.RandomFloatWith(dec, min, max)` |
| `$faker->sentence($nb, $var)` | `g.SentenceWith(nb, var)` |
| `$faker->dateTimeBetween($start, $end)` | `g.DateTimeBetween(startTime, endTime)` |
| `$faker->imageUrl(...)` | `g.ImageURL(faker.WithImageSize(640, 480))` |
| `config('app.faker_locale')` / `APP_FAKER_LOCALE` | `FAKER_LOCALE` (falls back to `APP_FAKER_LOCALE`, default `en_US`) |
| `fake()` in Laravel factories | `laravelfaker.NewFactory(...)` / `laravelfaker.From(ctx)` |
| `fake()->seed(...)` in seeders | `laravelfaker.Seeder(name, fn)` / `laravelfaker.SeedForTest(t, faker.WithSeed(seed))` |

## Deliberate differences from PHP

Every `diverged` ability in [`parity.toml`](../parity.toml) is listed below:

1. **No network image downloads (`image.image`):** PHP's `Image::image()` fetches a placeholder image over HTTP and writes it to disk. `laravel-go-faker` performs no network calls; `g.Image(targetDir)` always returns `faker.ErrNetworkDisabled`. Use `g.ImageURL(...)` for deterministic placeholder URLs, or generate local bytes in your test helper.
2. **Built-in ASCII transliteration by default (`internet.transliterate_intl`):** PHP's `Internet::transliterate()` switches to ICU's `Transliterator` whenever `ext-intl` is loaded, which changes output across ICU releases. `laravel-go-faker` defaults to Faker's built-in ASCII transliteration table (matching PHP without `ext-intl`) so output stays deterministic across machines. Pass `faker.WithIntlTransliteration(true)` or set `FAKER_INTL_TRANSLITERATION=true` if you need extended Latin transliteration.
3. **No PHP ORM entity populators (`orm.adapters`):** `Faker\ORM\Doctrine`, `Propel`, `CakePHP`, `Mandango`, and `Spot` do not apply to Laravel for Go. Use `laravelfaker.NewFactory`, `laravelfaker.State`, `laravelfaker.Sequence`, and `laravelfaker.Seeder` instead.

## Migration traps

- **Optional parameters:** PHP relies on nullable default arguments (`sentence(6, true)`). Go splits zero-argument defaults (`Sentence()`) from explicit-argument variants (`SentenceWith(6, true)`) so call sites stay explicit without pointer boilerplate.
- **Explicit errors instead of exceptions:** PHP throws `\OverflowException` or `\InvalidArgumentException`. Go returns errors that match sentinel values (`errors.Is(err, faker.ErrOverflow)`, `errors.Is(err, faker.ErrInvalidArgument)`).
- **Locale-specific methods on unsupported locales:** calling a locale-specific formatter such as `g.BSN()` on an `en_US` generator returns `ErrUnknownFormatter` (or falls back where upstream Faker falls back to `en_US`), rather than invoking `__call` dynamically.
- **PHP array key types:** PHP's `fr_FR` `Address::departmentNumber()` returns `int` for numeric codes and `string` for `"2A"`/`"2B"`. Go always returns `string`.
- **Single-goroutine ownership:** like a PHP `$faker` instance, a `*faker.Generator` mutates its internal PRNG state and is not safe to share across goroutines without a lock.

## Dutch text

The `nl_NL` text provider uses the Belgian Dutch corpus for Markov text. Expect different text from PHP for that locale. Other providers still use their own locale data.
