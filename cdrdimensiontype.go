package ocpi21types

// CdrDimensionType identifies what is being measured in a charging dimension.
type CdrDimensionType string

const (
	// CdrDimensionTypeEnergy is the amount of energy charged (kWh).
	CdrDimensionTypeEnergy CdrDimensionType = "ENERGY"

	// CdrDimensionTypeFlat is a flat fee, no unit.
	CdrDimensionTypeFlat CdrDimensionType = "FLAT"

	// CdrDimensionTypeMaxCurrent is the maximum current over a charging period (A).
	CdrDimensionTypeMaxCurrent CdrDimensionType = "MAX_CURRENT"

	// CdrDimensionTypeMinCurrent is the minimum current over a charging period (A).
	CdrDimensionTypeMinCurrent CdrDimensionType = "MIN_CURRENT"

	// CdrDimensionTypeParkingTime is the total duration the EV was parked (hours).
	CdrDimensionTypeParkingTime CdrDimensionType = "PARKING_TIME"

	// CdrDimensionTypeTime is the total duration of the charging session (hours).
	CdrDimensionTypeTime CdrDimensionType = "TIME"
)
