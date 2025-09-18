//go:build fips

package schema

import (
	"crypto/sha256"
	"encoding/hex"
)

func manifestHash(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}
