package ocpi21types

// WhitelistType indicates under which circumstances a token may be used
// without consulting the eMSP (i.e. via the local whitelist).
type WhitelistType string

const (
	// WhitelistTypeAlways means the token is always whitelisted and may be
	// used without consulting the eMSP.
	WhitelistTypeAlways WhitelistType = "ALWAYS"

	// WhitelistTypeAllowed means the CPO is allowed to whitelist the token,
	// but must consult the eMSP when online.
	WhitelistTypeAllowed WhitelistType = "ALLOWED"

	// WhitelistTypeAllowedOffline means the CPO may whitelist the token only
	// when it cannot reach the eMSP.
	WhitelistTypeAllowedOffline WhitelistType = "ALLOWED_OFFLINE"

	// WhitelistTypeNever means the token must never be whitelisted; the CPO
	// must always consult the eMSP before allowing use.
	WhitelistTypeNever WhitelistType = "NEVER"
)
