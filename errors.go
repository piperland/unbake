package unbake

import "errors"

var (
	// ErrInvalidUTF8 is returned by Repair and DetectWithOptions when the input
	// string is not valid UTF-8.
	ErrInvalidUTF8 = errors.New("unbake: input is not valid UTF-8")

	// ErrInputTooLarge is returned when the input byte length exceeds Options.MaxInputBytes.
	ErrInputTooLarge = errors.New("unbake: input exceeds maximum allowed byte length")

	// ErrOutputTooLarge is returned when a repair candidate exceeds Options.MaxOutputBytes.
	ErrOutputTooLarge = errors.New("unbake: output exceeds maximum allowed byte length")

	// ErrWorkLimitExceeded is returned when repair work exceeds Options.MaxWorkUnits.
	ErrWorkLimitExceeded = errors.New("unbake: repair work limit exceeded")

	// ErrInvalidOptions is returned when Options contains invalid configuration values.
	ErrInvalidOptions = errors.New("unbake: invalid options")
)
