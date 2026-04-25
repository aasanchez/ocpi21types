package ocpi21types

import (
	"fmt"
	"net/url"
)

// URL is a validated absolute URL as defined in OCPI 2.1.1.
// Must use http or https scheme.
type URL string

// NewURL validates and returns a URL.
// Returns ErrEmptyValue if s is empty.
// Returns ErrInvalidValue if s is not a valid absolute http/https URL.
func NewURL(s string) (URL, error) {
	if s == "" {
		return "", ErrEmptyValue
	}
	u, err := url.ParseRequestURI(s)
	if err != nil {
		return "", fmt.Errorf("%w: %q is not a valid URL", ErrInvalidValue, s)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("%w: URL scheme must be http or https, got %q", ErrInvalidValue, u.Scheme)
	}
	return URL(s), nil
}

// String returns the underlying string value.
func (u URL) String() string {
	return string(u)
}
