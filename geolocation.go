package ocpi21types

import (
	"fmt"
	"strconv"
)

// GeoLocation is a WGS84 coordinate pair as defined in OCPI 2.1.1.
// Latitude and Longitude are stored as strings to preserve the spec's
// required decimal precision (±d{1,2}.{5,6}).
type GeoLocation struct {
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
}

// NewGeoLocation creates a validated GeoLocation from float64 coordinates.
// lat must be in [-90, 90]; lon must be in [-180, 180].
// Both are serialised to 6 decimal places.
func NewGeoLocation(lat, lon float64) (GeoLocation, error) {
	if lat < -90 || lat > 90 {
		return GeoLocation{}, ErrInvalidLatitude
	}
	if lon < -180 || lon > 180 {
		return GeoLocation{}, ErrInvalidLongitude
	}
	return GeoLocation{
		Latitude:  strconv.FormatFloat(lat, 'f', 6, 64),
		Longitude: strconv.FormatFloat(lon, 'f', 6, 64),
	}, nil
}

// Lat parses and returns the latitude as a float64.
func (g GeoLocation) Lat() (float64, error) {
	v, err := strconv.ParseFloat(g.Latitude, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: latitude %q", ErrInvalidValue, g.Latitude)
	}
	return v, nil
}

// Lon parses and returns the longitude as a float64.
func (g GeoLocation) Lon() (float64, error) {
	v, err := strconv.ParseFloat(g.Longitude, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: longitude %q", ErrInvalidValue, g.Longitude)
	}
	return v, nil
}

// AdditionalGeoLocation is a named secondary coordinate on a location,
// for example the entrance of a parking garage.
type AdditionalGeoLocation struct {
	Latitude  string       `json:"latitude"`
	Longitude string       `json:"longitude"`
	Name      *DisplayText `json:"name,omitempty"`
}

// NewAdditionalGeoLocation creates a validated AdditionalGeoLocation.
func NewAdditionalGeoLocation(lat, lon float64, name *DisplayText) (AdditionalGeoLocation, error) {
	geo, err := NewGeoLocation(lat, lon)
	if err != nil {
		return AdditionalGeoLocation{}, err
	}
	return AdditionalGeoLocation{
		Latitude:  geo.Latitude,
		Longitude: geo.Longitude,
		Name:      name,
	}, nil
}
