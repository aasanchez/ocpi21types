package ocpi21types

// TokenType indicates the type of a charging authorization token.
type TokenType string

const (
	// TokenTypeOther covers token types not defined by the other constants.
	TokenTypeOther TokenType = "OTHER"

	// TokenTypeRFID is a Radio Frequency Identification card token.
	TokenTypeRFID TokenType = "RFID"
)
