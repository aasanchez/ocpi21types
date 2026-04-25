package ocpi21types

// PowerType is the type of electrical power supply at a connector.
type PowerType string

const (
	// PowerTypeAC1Phase is single-phase AC power.
	PowerTypeAC1Phase PowerType = "AC_1_PHASE"

	// PowerTypeAC3Phase is three-phase AC power.
	PowerTypeAC3Phase PowerType = "AC_3_PHASE"

	// PowerTypeDC is direct current power.
	PowerTypeDC PowerType = "DC"
)
