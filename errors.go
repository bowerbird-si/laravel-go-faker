package faker

import "errors"

// Sentinel errors returned by faker operations. Callers can match them with
// [errors.Is].
var (
	// ErrUnknownLocale is returned when a locale is not supported by this package.
	ErrUnknownLocale = errors.New("faker: unknown locale")

	// ErrUnknownFormatter is returned when a formatter name in Parse or Format is not registered.
	ErrUnknownFormatter = errors.New("faker: unknown formatter")

	// ErrOverflow is returned when Unique, Valid, or RealTextBetween exceeds its retry limit.
	ErrOverflow = errors.New("faker: maximum retries exceeded")

	// ErrInvalidArgument is returned when a caller passes an out-of-range or invalid argument.
	ErrInvalidArgument = errors.New("faker: invalid argument")

	// ErrInputTooLarge is returned when a pattern or size input exceeds security bounds.
	ErrInputTooLarge = errors.New("faker: input exceeds safety limit")

	// ErrNetworkDisabled is returned by image download operations because this package never performs network access.
	ErrNetworkDisabled = errors.New("faker: network access is disabled")
)
