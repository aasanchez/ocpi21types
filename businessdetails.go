package ocpi21types

// BusinessDetails describes a company or organisation as defined in
// OCPI 2.1.1. Used in Credentials and Location objects.
type BusinessDetails struct {
	// Name of the operator (max 100 characters).
	Name string `json:"name"`

	// Website is the URL of the operator's website.
	Website *URL `json:"website,omitempty"`

	// Logo is the operator's logo image.
	Logo *Image `json:"logo,omitempty"`
}
