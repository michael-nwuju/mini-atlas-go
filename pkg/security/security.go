package security

// Package security contains placeholders for TLS and basic auth.
// TODO: Implement TLS config loading and basic auth middleware.

type TLSConfig struct {
	CertFile string
	KeyFile  string
}
