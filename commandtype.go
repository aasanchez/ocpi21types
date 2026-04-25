package ocpi21types

// CommandType identifies the type of OCPI command.
type CommandType string

const (
	CommandTypeReserveNow     CommandType = "RESERVE_NOW"
	CommandTypeStartSession   CommandType = "START_SESSION"
	CommandTypeStopSession    CommandType = "STOP_SESSION"
	CommandTypeUnlockConnector CommandType = "UNLOCK_CONNECTOR"
)

// CommandResponseType is the immediate acknowledgement returned by the CPO
// when a command request is received. It does not indicate the final result.
type CommandResponseType string

const (
	// CommandResponseTypeNotSupported means the command is not supported.
	CommandResponseTypeNotSupported CommandResponseType = "NOT_SUPPORTED"

	// CommandResponseTypeRejected means the command was rejected by the CPO.
	CommandResponseTypeRejected CommandResponseType = "REJECTED"

	// CommandResponseTypeAccepted means the command has been accepted and
	// will be forwarded to the charging station.
	CommandResponseTypeAccepted CommandResponseType = "ACCEPTED"

	// CommandResponseTypeTimeout means no response was received from the
	// charging station within the timeout period.
	CommandResponseTypeTimeout CommandResponseType = "TIMEOUT"
)

// CommandResultType is the final result of a command execution, sent
// asynchronously by the CPO to the eMSP's result URL.
type CommandResultType string

const (
	CommandResultTypeAccepted            CommandResultType = "ACCEPTED"
	CommandResultTypeCanceledReservation CommandResultType = "CANCELED_RESERVATION"
	CommandResultTypeEvseOccupied        CommandResultType = "EVSE_OCCUPIED"
	CommandResultTypeEvseInoperative     CommandResultType = "EVSE_INOPERATIVE"
	CommandResultTypeFailed              CommandResultType = "FAILED"
	CommandResultTypeNotSupported        CommandResultType = "NOT_SUPPORTED"
	CommandResultTypeRejected            CommandResultType = "REJECTED"
	CommandResultTypeTimeout             CommandResultType = "TIMEOUT"
	CommandResultTypeUnknownReservation  CommandResultType = "UNKNOWN_RESERVATION"
)
