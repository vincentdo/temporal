//go:build !fips

package auth

import "crypto/tls"

// NewEmptyTLSConfig returns a sane default TLS config for non-FIPS builds.
func NewEmptyTLSConfig() *tls.Config {
	return &tls.Config{
		MinVersion: tls.VersionTLS12,
		NextProtos: []string{
			"h2",
		},
	}
}
