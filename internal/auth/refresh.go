package auth

import (
	"crypto/rand"
	"encoding/hex"
)

// MakeRefreshToken returns a random 256-bit hex-encoded string.
func MakeRefreshToken() string {
	data := make([]byte, 32)
	rand.Read(data)
	return hex.EncodeToString(data)
}