package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// GenerateHash creates a SHA256 hash for cache keys
// Combines content and model to ensure different models cache separately
func GenerateHash(content, model string) string {
	data := fmt.Sprintf("%s:%s", content, model)
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

// GenerateShortHash creates a shorter hash (first 16 chars)
// Useful for display purposes or when full hash is not needed
func GenerateShortHash(content, model string) string {
	fullHash := GenerateHash(content, model)
	if len(fullHash) > 16 {
		return fullHash[:16]
	}
	return fullHash
}
