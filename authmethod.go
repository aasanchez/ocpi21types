package ocpi21types

// AuthMethod indicates how a charging session or CDR was authorized.
type AuthMethod string

const (
	// AuthMethodAuthRequest means authorization was obtained via an auth request
	// to the eMSP.
	AuthMethodAuthRequest AuthMethod = "AUTH_REQUEST"

	// AuthMethodWhitelist means authorization was granted via the local
	// whitelist without consulting the eMSP.
	AuthMethodWhitelist AuthMethod = "WHITELIST"
)
