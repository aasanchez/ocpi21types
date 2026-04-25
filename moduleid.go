package ocpi21types

// ModuleID identifies an OCPI 2.1.1 module by its spec-defined string identifier.
type ModuleID string

const (
	ModuleIDCredentials ModuleID = "credentials"
	ModuleIDLocations   ModuleID = "locations"
	ModuleIDSessions    ModuleID = "sessions"
	ModuleIDCDRs        ModuleID = "cdrs"
	ModuleIDTariffs     ModuleID = "tariffs"
	ModuleIDTokens      ModuleID = "tokens"
	ModuleIDCommands    ModuleID = "commands"
)

// Valid reports whether m is a defined ModuleID constant.
func (m ModuleID) Valid() bool {
	switch m {
	case ModuleIDCredentials, ModuleIDLocations, ModuleIDSessions,
		ModuleIDCDRs, ModuleIDTariffs, ModuleIDTokens, ModuleIDCommands:
		return true
	}
	return false
}
