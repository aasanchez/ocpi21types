package ocpi21types

// OcpiResponse is the standard OCPI 2.1.1 response envelope.
// Every OCPI response body is wrapped in this structure.
//
// T is the type of the data payload. Use a pointer type (*T) or slice
// when the data field may be absent in error responses.
type OcpiResponse[T any] struct {
	// Data contains the response payload. Nil for error responses.
	Data *T `json:"data"`

	// StatusCode is the OCPI status code.
	StatusCode OcpiStatus `json:"status_code"`

	// StatusMessage is a human-readable description of the status.
	StatusMessage string `json:"status_message,omitempty"`

	// Timestamp is the UTC time at which this response was generated.
	Timestamp DateTime `json:"timestamp"`
}

// NewOcpiResponse creates a successful OCPI response wrapping data.
func NewOcpiResponse[T any](data T) OcpiResponse[T] {
	return OcpiResponse[T]{
		Data:          &data,
		StatusCode:    StatusOK,
		StatusMessage: StatusOK.Message(),
		Timestamp:     Now(),
	}
}

// NewOcpiErrorResponse creates an error OCPI response with no data payload.
func NewOcpiErrorResponse[T any](status OcpiStatus) OcpiResponse[T] {
	return OcpiResponse[T]{
		Data:          nil,
		StatusCode:    status,
		StatusMessage: status.Message(),
		Timestamp:     Now(),
	}
}
