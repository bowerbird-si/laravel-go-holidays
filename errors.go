package holidays

import (
	"errors"
	"fmt"
)

// Sentinel errors matching the exception hierarchy of azuyalabs/yasumi.
var (
	// ErrProviderNotFound indicates that no holiday provider matches the given name or ISO 3166-2 code.
	// PHP equivalent: Yasumi\Exception\ProviderNotFoundException.
	ErrProviderNotFound = errors.New("holidays: provider not found")

	// ErrInvalidYear indicates that a year falls outside [YearLowerBound, YearUpperBound].
	// PHP equivalent: Yasumi\Exception\InvalidYearException.
	ErrInvalidYear = errors.New("holidays: invalid year")

	// ErrUnknownLocale indicates that a locale is not in the list of known locales.
	// PHP equivalent: Yasumi\Exception\UnknownLocaleException.
	ErrUnknownLocale = errors.New("holidays: unknown locale")

	// ErrHolidayNotFound indicates that a holiday key is not defined for the provider and year.
	// PHP equivalent: Yasumi\Exception\HolidayNotFoundException.
	ErrHolidayNotFound = errors.New("holidays: holiday not found")

	// ErrMissingTranslation indicates that no translation exists for the requested locales.
	// PHP equivalent: Yasumi\Exception\MissingTranslationException.
	ErrMissingTranslation = errors.New("holidays: missing translation")

	// ErrInvalidArgument indicates an invalid argument such as a blank holiday key or reversed date range.
	// PHP equivalent: \InvalidArgumentException.
	ErrInvalidArgument = errors.New("holidays: invalid argument")
)

// Error is a structured error returned by package holidays.
// Use [errors.Is] against the sentinel errors (such as [ErrProviderNotFound] or
// [ErrInvalidYear]) to classify failures.
type Error struct {
	Kind    error
	Op      string
	Message string
}

// Error returns a human-readable description of the error.
func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		if e.Op != "" {
			return fmt.Sprintf("holidays: %s: %s", e.Op, e.Message)
		}
		return "holidays: " + e.Message
	}
	if e.Kind != nil {
		return e.Kind.Error()
	}
	return "holidays: error"
}

// Unwrap returns the underlying sentinel error for [errors.Is].
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Kind
}

func newError(kind error, op, format string, args ...any) error {
	return &Error{
		Kind:    kind,
		Op:      op,
		Message: fmt.Sprintf(format, args...),
	}
}
