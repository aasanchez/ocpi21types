package ocpi21types

// VersionNumber represents an OCPI protocol version string.
type VersionNumber string

const (
	VersionNumber2_0   VersionNumber = "2.0"
	VersionNumber2_1   VersionNumber = "2.1"
	VersionNumber2_1_1 VersionNumber = "2.1.1"
	VersionNumber2_2   VersionNumber = "2.2"
	VersionNumber2_2_1 VersionNumber = "2.2.1"
)

// Version pairs a version number with the URL of its detail endpoint,
// as returned by the OCPI Versions endpoint.
type Version struct {
	Version VersionNumber `json:"version"`
	URL     URL           `json:"url"`
}
