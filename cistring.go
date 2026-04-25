package ocpi21types

import "strings"

// CiString is a case-insensitive string as defined in the OCPI 2.1.1
// specification. Storage is case-preserving; comparisons are case-insensitive.
// Maximum length is enforced at construction time.
type CiString string

// NewCiString validates and returns a CiString with a maximum byte length.
// Returns ErrEmptyValue if s is empty, ErrStringTooLong if len(s) > maxLen.
func NewCiString(s string, maxLen int) (CiString, error) {
	if s == "" {
		return "", ErrEmptyValue
	}
	if len(s) > maxLen {
		return "", ErrStringTooLong
	}
	return CiString(s), nil
}

// String returns the underlying string value.
func (c CiString) String() string {
	return string(c)
}

// EqualFold reports whether c and other are equal under Unicode case-folding.
func (c CiString) EqualFold(other CiString) bool {
	return strings.EqualFold(string(c), string(other))
}
