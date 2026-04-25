package ocpi21types

// Credentials holds the information exchanged during OCPI registration
// (POST/PUT /ocpi/2.1.1/credentials).
type Credentials struct {
	// Token is the OCPI credentials token that the counterparty must use
	// in the Authorization header for subsequent requests.
	Token string `json:"token"`

	// URL is the endpoint where the party's OCPI Versions list can be fetched.
	URL URL `json:"url"`

	// Roles lists all the roles the party fulfils.
	Roles []CredentialsRole `json:"roles"`
}
