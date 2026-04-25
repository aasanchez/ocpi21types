package ocpi21types

import "errors"

var (
	// ErrEmptyValue is returned when a required value is empty.
	ErrEmptyValue = errors.New("value must not be empty")

	// ErrInvalidValue is returned when a value fails validation.
	ErrInvalidValue = errors.New("invalid value")

	// ErrStringTooLong is returned when a string exceeds its maximum length.
	ErrStringTooLong = errors.New("string exceeds maximum length")

	// ErrInvalidLatitude is returned when a latitude value is out of range [-90, 90].
	ErrInvalidLatitude = errors.New("latitude must be between -90 and 90")

	// ErrInvalidLongitude is returned when a longitude value is out of range [-180, 180].
	ErrInvalidLongitude = errors.New("longitude must be between -180 and 180")
)
