package ocpi21types

// LocationType indicates the type of a charging location as defined in
// OCPI 2.1.1. Note: replaced by ParkingType in OCPI 2.2.
type LocationType string

const (
	LocationTypeOnStreet          LocationType = "ON_STREET"
	LocationTypeParkingGarage     LocationType = "PARKING_GARAGE"
	LocationTypeUndergroundGarage LocationType = "UNDERGROUND_GARAGE"
	LocationTypeParkingLot        LocationType = "PARKING_LOT"
	LocationTypePrivate           LocationType = "PRIVATE"
	LocationTypeOther             LocationType = "OTHER"
	LocationTypeUnknown           LocationType = "UNKNOWN"
)
