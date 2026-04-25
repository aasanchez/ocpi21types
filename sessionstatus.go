package ocpi21types

// SessionStatus indicates the current state of a charging session.
type SessionStatus string

const (
	// SessionStatusActive means the session is currently in progress.
	SessionStatusActive SessionStatus = "ACTIVE"

	// SessionStatusCompleted means the session has ended.
	SessionStatusCompleted SessionStatus = "COMPLETED"

	// SessionStatusInvalid means the session is invalid (e.g. no valid token).
	SessionStatusInvalid SessionStatus = "INVALID"

	// SessionStatusPending means the session is pending activation.
	SessionStatusPending SessionStatus = "PENDING"
)
