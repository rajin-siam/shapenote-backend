package service

import (
	"crypto/rand"
	"encoding/hex"
)

// generateID makes a random 16-character hex string, e.g. "a1b2c3d4e5f60718"
// Good enough for MVP — no need for a fancy UUID library yet.
func generateID() string {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
