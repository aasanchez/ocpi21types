package ocpi21types

// ConnectorFormat defines the physical format of a charging connector.
type ConnectorFormat string

const (
	// ConnectorFormatSocket is a socket where the cable is not permanently attached.
	// The EV driver must bring their own cable.
	ConnectorFormatSocket ConnectorFormat = "SOCKET"

	// ConnectorFormatCable is a connector with a permanently attached cable.
	ConnectorFormatCable ConnectorFormat = "CABLE"
)
