package ocpi21types

// CdrDimension represents a single measured quantity within a charging period.
type CdrDimension struct {
	Type   CdrDimensionType `json:"type"`
	Volume float64          `json:"volume"`
}

// ChargingPeriod defines a contiguous period within a session or CDR
// during which a consistent set of dimensions was measured.
type ChargingPeriod struct {
	StartDateTime DateTime       `json:"start_date_time"`
	Dimensions    []CdrDimension `json:"dimensions"`
}
