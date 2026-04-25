package ocpi21types

// CredentialsRole describes one role a party fulfils, paired with its
// business details and party identifier. A party may hold multiple roles.
type CredentialsRole struct {
	// Role is the OCPI role (CPO, EMSP, HUB, etc.).
	Role Role `json:"role"`

	// BusinessDetails provides public information about the party.
	BusinessDetails BusinessDetails `json:"business_details"`

	// PartyID is the 3-character OCPI party identifier (e.g. "EVC").
	PartyID string `json:"party_id"`

	// CountryCode is the ISO 3166-1 alpha-2 country code (e.g. "NL").
	CountryCode string `json:"country_code"`
}
