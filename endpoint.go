package ocpi21types

// Endpoint describes a single OCPI module endpoint returned by the
// version detail response (/ocpi/2.1.1/).
type Endpoint struct {
	Identifier ModuleID      `json:"identifier"`
	Role       InterfaceRole `json:"role"`
	URL        URL           `json:"url"`
}
