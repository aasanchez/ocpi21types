package ocpi21types

import "fmt"

// DisplayText is a human-readable string with a language tag,
// as defined in OCPI 2.1.1.
//
// Language must be an ISO 639-1 two-letter language code (e.g. "en", "nl").
// Text must not be empty and must not exceed 512 characters.
type DisplayText struct {
	Language string `json:"language"`
	Text     string `json:"text"`
}

// NewDisplayText creates a validated DisplayText.
// Returns ErrInvalidValue if language is not exactly 2 characters.
// Returns ErrEmptyValue if text is empty.
// Returns ErrStringTooLong if text exceeds 512 characters.
func NewDisplayText(language, text string) (DisplayText, error) {
	if len(language) != 2 {
		return DisplayText{}, fmt.Errorf("%w: language must be a 2-character ISO 639-1 code", ErrInvalidValue)
	}
	if text == "" {
		return DisplayText{}, ErrEmptyValue
	}
	if len(text) > 512 {
		return DisplayText{}, ErrStringTooLong
	}
	return DisplayText{Language: language, Text: text}, nil
}
