# Security

Input bounds, retry caps, offline guarantees, and the synthetic-data policy enforced by laravel-go-faker.

Report security vulnerabilities through [SECURITY.md](../SECURITY.md).

## Not cryptographically secure

`faker.MT19937` is a non-cryptographic Mersenne Twister PRNG built to reproduce PHP's `mt_srand` and `mt_rand` for tests, fixtures, and seeders. Never use `laravel-go-faker` to generate passwords, API keys, session tokens, CSRF tokens, or cryptographic nonces in production code. Use `crypto/rand` for all security-sensitive randomness.

## Input and output limits

All pattern expansion, retry loops, and tree builders enforce hard upper bounds so untrusted or malformed inputs return `faker.ErrInputTooLarge`, `faker.ErrInvalidArgument`, or `faker.ErrOverflow` instead of panicking, spinning, or exhausting memory:

| Limit | Constant | Default / hard bound | Applies to |
| --- | --- | --- | --- |
| Retry default | `DefaultMaxRetries` | `10000` | `Unique`, `Valid` |
| Retry hard cap | `MaxAllowedRetries` | `100000` | `WithUniqueMaxRetries`, `WithValidMaxRetries`, `ValidCall` |
| Pattern length | `DefaultMaxPatternLength` | `4096` bytes | `Numerify`, `Lexify`, `Bothify`, `Asciify`, `Regexify`, `Parse` |
| Regex output length | `DefaultMaxRegexOutputLength` | `16384` bytes | `Regexify` |
| Regex quantifier | `DefaultMaxRegexQuantifier` | `1000` | `{m,n}` repetitions in `Regexify` |
| Template recursion | `MaxParseDepth` | `16` levels | Recursive `{{ token }}` expansion in `Parse` |
| Lorem item count | `MaxLoremCount` | `10000` | `Words`, `Sentences`, `Paragraphs` |
| Text character cap | `MaxTextChars` | `1000000` | `Text`, `RealText`, `RealTextBetween` |
| HTML depth / width | `MaxHTMLDepth` / `MaxHTMLWidth` | `10` / `20` | `RandomHTML` |

## No network access and safe file copy

- `laravel-go-faker` imports no HTTP or network client packages and never makes outbound connections. `g.Image(targetDir)` always returns `faker.ErrNetworkDisabled`.
- `g.File(sourceDir, targetDir, fullPath)` validates that source and target directories exist, skips subdirectories, and copies only regular files using a deterministic UUID filename inside `targetDir`.

## Synthetic-data policy

Public fixtures, tests, and documentation in this repository must never store plaintext values that could belong to a real person:

- Shared conformance fixtures for personal-identifier formatters (IBAN, BBAN, SWIFT/BIC, phone numbers, IMEI, SSN, NINO, BSN, RRN, NIR, EIN, VAT, SIREN, SIRET, credit cards, emails, usernames, IP addresses, MAC addresses) store only the SHA-256 digest of the seeded output alongside regex and checksum assertions.
- Tests compare digests and checksums without logging plaintext generated identifiers on failure.
- `TestRepoContainsNoPlaintextPersonalIdentifiers` checks source, documentation and fixtures for common personal identifier formats. It reports only file path, line, column, and detector kind, never the matched value.
- Documentation and examples never include literal checksum-valid personal identifiers; show IBAN and checksum helpers by generating and validating synthetic values at runtime.

## Generation limits and file output

Random element selections accept up to 1,000,000 items. The HTML generator checks a 4 MiB budget before each subtree node. Use trusted directories for file copies. A repeated seed can select an existing filename, in which case the copy returns an error.
