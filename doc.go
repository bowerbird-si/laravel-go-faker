// Package faker is a Go port of fakerphp/faker v1.24.1: a seeded, deterministic
// fake-data generator with core providers, seven locales, and Laravel for Go
// factory and seeder helpers. Community package, not affiliated with Laravel.
//
// The root package has zero third-party dependencies and reproduces PHP's
// MT19937 PRNG (mt_srand / mt_rand in MT_RAND_MT19937 mode, including 32-bit
// and 64-bit unbiased range scaling) so seeded output matches PHP byte for byte.
//
// Supported locales are en_US, en_GB, nl_NL, nl_BE, fr_BE, fr_FR, and de_DE.
// Use subpackage [github.com/bowerbird-si/laravel-go-faker/laravelfaker] for
// Laravel for Go v0.3.0 application wiring, factories, and seeders.
//
// Upstream: https://github.com/FakerPHP/Faker
package faker
