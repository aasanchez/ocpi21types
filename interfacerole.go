package ocpi21types

// InterfaceRole indicates whether a module endpoint acts as a Sender or Receiver.
// Each OCPI module defines which role each party (CPO, eMSP) takes.
type InterfaceRole string

const (
	// InterfaceRoleSender is used by the party that originates and pushes data.
	InterfaceRoleSender InterfaceRole = "SENDER"

	// InterfaceRoleReceiver is used by the party that accepts and stores data.
	InterfaceRoleReceiver InterfaceRole = "RECEIVER"
)

// Valid reports whether r is a defined InterfaceRole constant.
func (r InterfaceRole) Valid() bool {
	switch r {
	case InterfaceRoleSender, InterfaceRoleReceiver:
		return true
	}
	return false
}
