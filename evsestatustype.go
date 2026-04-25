package ocpi21types

// EvseStatus indicates the current operational status of an EVSE.
type EvseStatus string

const (
	// EvseStatusAvailable means the EVSE is available for a new session.
	EvseStatusAvailable EvseStatus = "AVAILABLE"

	// EvseStatusBlocked means the EVSE is not accessible (e.g. a car is parked
	// but not charging, or a physical barrier is blocking access).
	EvseStatusBlocked EvseStatus = "BLOCKED"

	// EvseStatusCharging means the EVSE is in active use.
	EvseStatusCharging EvseStatus = "CHARGING"

	// EvseStatusInoperative means the EVSE is not in operation (e.g. maintenance).
	EvseStatusInoperative EvseStatus = "INOPERATIVE"

	// EvseStatusOutOfOrder means the EVSE is broken and cannot be used.
	EvseStatusOutOfOrder EvseStatus = "OUTOFORDER"

	// EvseStatusPlanned means the EVSE is planned but not yet in operation.
	EvseStatusPlanned EvseStatus = "PLANNED"

	// EvseStatusRemoved means the EVSE has been removed.
	EvseStatusRemoved EvseStatus = "REMOVED"

	// EvseStatusReserved means the EVSE is reserved for a specific EV driver.
	EvseStatusReserved EvseStatus = "RESERVED"

	// EvseStatusUnknown means the status of the EVSE is not known.
	EvseStatusUnknown EvseStatus = "UNKNOWN"
)
