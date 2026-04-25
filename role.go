package ocpi21types

// Role represents an OCPI party role as defined in OCPI 2.1.1 section 3.2.
type Role string

const (
	// RoleCPO is the Charge Point Operator role.
	RoleCPO Role = "CPO"

	// RoleEMSP is the e-Mobility Service Provider role.
	RoleEMSP Role = "EMSP"

	// RoleHUB is the Hub role, used by roaming hubs.
	RoleHUB Role = "HUB"

	// RoleNAP is the National Access Point role.
	RoleNAP Role = "NAP"

	// RoleNSP is the Navigation Service Provider role.
	RoleNSP Role = "NSP"

	// RoleOther covers roles not defined by the other constants.
	RoleOther Role = "OTHER"

	// RoleSCSP is the Smart Charging Service Provider role.
	RoleSCSP Role = "SCSP"
)

// Valid reports whether r is a defined Role constant.
func (r Role) Valid() bool {
	switch r {
	case RoleCPO, RoleEMSP, RoleHUB, RoleNAP, RoleNSP, RoleOther, RoleSCSP:
		return true
	}
	return false
}
