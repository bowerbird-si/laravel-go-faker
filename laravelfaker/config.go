package laravelfaker

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"

	"github.com/bowerbird-si/laravel-go-faker"
)

// Config holds Laravel for Go faker settings. [New] reads them from environment
// variables first (APP_FAKER_LOCALE / FAKER_LOCALE, FAKER_SEED, FAKER_TIMEZONE,
// FAKER_INTL_TRANSLITERATION), then runs each configure callback in order.
//
// PHP equivalent: config('app.faker_locale') and Faker\Factory::create.
type Config struct {
	// Locale selects the default Faker locale (APP_FAKER_LOCALE or FAKER_LOCALE,
	// default "en_US").
	Locale string

	// Seed optionally pins the MT19937 seed for every generator created by the
	// application (FAKER_SEED). When nil, each generator draws a random seed.
	Seed *int64

	// Timezone sets the default IANA timezone for DateTime formatters
	// (FAKER_TIMEZONE, default "UTC").
	Timezone string

	// IntlTransliteration selects ICU Latin-ASCII transliteration rules matching
	// PHP with ext-intl (FAKER_INTL_TRANSLITERATION, default false).
	IntlTransliteration bool
}

// DefaultConfig returns a [Config] with FakerPHP defaults ("en_US", random
// seed, UTC timezone, built-in ASCII transliteration).
func DefaultConfig() Config {
	return Config{
		Locale:              faker.DefaultLocale,
		Timezone:            "UTC",
		IntlTransliteration: false,
	}
}

func (c *Config) readFrom(env *config.Env) {
	if env == nil {
		return
	}
	if appLocale := strings.TrimSpace(env.String("APP_FAKER_LOCALE", "")); appLocale != "" {
		c.Locale = appLocale
	}
	if fakerLocale := strings.TrimSpace(env.String("FAKER_LOCALE", "")); fakerLocale != "" {
		c.Locale = fakerLocale
	}
	if rawSeed := strings.TrimSpace(env.String("FAKER_SEED", "")); rawSeed != "" {
		if parsed, err := strconv.ParseInt(rawSeed, 10, 64); err == nil {
			c.Seed = &parsed
		} else {
			// Surface invalid seed through Validate by recording invalid marker?
			// Better: use env.Int so app.Env().Err() reports the malformed integer.
			v := int64(env.Int("FAKER_SEED", 0))
			c.Seed = &v
		}
	}
	if tz := strings.TrimSpace(env.String("FAKER_TIMEZONE", "")); tz != "" {
		c.Timezone = tz
	}
	c.IntlTransliteration = env.Bool("FAKER_INTL_TRANSLITERATION", c.IntlTransliteration)
}

// Validate checks that Locale is supported and Timezone is a valid IANA
// timezone name.
func (c Config) Validate() error {
	locale := c.Locale
	if locale == "" {
		locale = faker.DefaultLocale
	}
	if _, err := faker.New(faker.WithLocale(locale)); err != nil {
		return fmt.Errorf("invalid locale %q: %w", c.Locale, err)
	}
	if c.Timezone != "" && c.Timezone != "UTC" {
		if _, err := time.LoadLocation(c.Timezone); err != nil {
			return fmt.Errorf("invalid timezone %q: %w", c.Timezone, err)
		}
	}
	return nil
}

func (c Config) resolvedTimezone() (*time.Location, error) {
	if c.Timezone == "" || c.Timezone == "UTC" {
		return time.UTC, nil
	}
	return time.LoadLocation(c.Timezone)
}

func (c Config) options(clock func() time.Time) ([]faker.Option, error) {
	tz, err := c.resolvedTimezone()
	if err != nil {
		return nil, err
	}
	locale := c.Locale
	if locale == "" {
		locale = faker.DefaultLocale
	}
	opts := []faker.Option{
		faker.WithLocale(locale),
		faker.WithTimezone(tz),
		faker.WithIntlTransliteration(c.IntlTransliteration),
	}
	if c.Seed != nil {
		opts = append(opts, faker.WithSeed(*c.Seed))
	}
	if clock != nil {
		opts = append(opts, faker.WithClock(clock))
	}
	return opts, nil
}
