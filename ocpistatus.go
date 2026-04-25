package ocpi21types

// OcpiStatus is the numeric status code included in every OCPI response.
// 1xxx codes indicate success; 2xxx client errors; 3xxx server errors.
type OcpiStatus int

const (
	// StatusOK indicates the request was processed successfully.
	StatusOK OcpiStatus = 1000

	// StatusClientError is a generic client-side error.
	StatusClientError OcpiStatus = 2000

	// StatusInvalidParameters indicates invalid or missing parameters.
	StatusInvalidParameters OcpiStatus = 2001

	// StatusNotEnoughInformation indicates not enough information was provided.
	StatusNotEnoughInformation OcpiStatus = 2002

	// StatusUnknownLocation indicates the requested location is unknown.
	StatusUnknownLocation OcpiStatus = 2003

	// StatusUnknownToken indicates the token used is unknown.
	StatusUnknownToken OcpiStatus = 2004

	// StatusServerError is a generic server-side error.
	StatusServerError OcpiStatus = 3000

	// StatusUnableToUseClientAPI indicates the server cannot use the
	// client's API (e.g. during the Credentials handshake callback).
	StatusUnableToUseClientAPI OcpiStatus = 3001

	// StatusUnsupportedVersion indicates the requested OCPI version is
	// not supported by this server.
	StatusUnsupportedVersion OcpiStatus = 3002

	// StatusNoMatchingEndpoints indicates no matching endpoints were found
	// or expected endpoints are missing.
	StatusNoMatchingEndpoints OcpiStatus = 3003
)

// Message returns the standard human-readable description for this status code.
func (s OcpiStatus) Message() string {
	switch s {
	case StatusOK:
		return "Success"
	case StatusClientError:
		return "Client error"
	case StatusInvalidParameters:
		return "Invalid or missing parameters"
	case StatusNotEnoughInformation:
		return "Not enough information"
	case StatusUnknownLocation:
		return "Unknown location"
	case StatusUnknownToken:
		return "Unknown token"
	case StatusServerError:
		return "Server error"
	case StatusUnableToUseClientAPI:
		return "Unable to use client's API"
	case StatusUnsupportedVersion:
		return "Unsupported version"
	case StatusNoMatchingEndpoints:
		return "No matching endpoints or expected endpoints missing"
	default:
		return "Unknown status"
	}
}

// IsSuccess reports whether the status code indicates a successful response.
func (s OcpiStatus) IsSuccess() bool {
	return s >= 1000 && s < 2000
}
