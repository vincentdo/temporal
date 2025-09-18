//go:build !fips

package schema

import (
	"crypto/md5"
	"encoding/hex"
)

func manifestHash(data []byte) string {
	// MD5 is acceptable for non-FIPS builds here as a non-security checksum.
	// This function is replaced under FIPS builds.
	h := md5.Sum(data)
	return hex.EncodeToString(h[:])
}
