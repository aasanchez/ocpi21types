package ocpi21types

import (
	"fmt"
	"time"
)

// DateTime represents an OCPI date-time value, always stored in UTC.
// The OCPI 2.1.1 specification requires all date-times to be in UTC,
// formatted as RFC3339 (e.g. "2015-06-29T22:39:09Z").
type DateTime struct {
	t time.Time
}

// NewDateTime creates a DateTime from a time.Time value, converting to UTC.
func NewDateTime(t time.Time) DateTime {
	return DateTime{t: t.UTC()}
}

// Now returns the current UTC time as a DateTime.
func Now() DateTime {
	return DateTime{t: time.Now().UTC()}
}

// ParseDateTime parses an RFC3339 date-time string.
// Returns ErrInvalidValue if the string cannot be parsed.
func ParseDateTime(s string) (DateTime, error) {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return DateTime{}, fmt.Errorf("%w: %q is not a valid RFC3339 date-time", ErrInvalidValue, s)
	}
	return DateTime{t: t.UTC()}, nil
}

// Time returns the underlying time.Time value in UTC.
func (d DateTime) Time() time.Time {
	return d.t
}

// String returns the date-time formatted as RFC3339 in UTC.
func (d DateTime) String() string {
	return d.t.UTC().Format(time.RFC3339)
}

// IsZero reports whether d represents the zero time instant.
func (d DateTime) IsZero() bool {
	return d.t.IsZero()
}

// MarshalJSON implements json.Marshaler.
func (d DateTime) MarshalJSON() ([]byte, error) {
	return []byte(`"` + d.String() + `"`), nil
}

// UnmarshalJSON implements json.Unmarshaler.
func (d *DateTime) UnmarshalJSON(data []byte) error {
	if len(data) < 2 || data[0] != '"' || data[len(data)-1] != '"' {
		return fmt.Errorf("%w: DateTime expects a quoted RFC3339 string", ErrInvalidValue)
	}
	parsed, err := ParseDateTime(string(data[1 : len(data)-1]))
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}
