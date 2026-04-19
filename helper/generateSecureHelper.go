package helper

import (
	"encoding/hex"
	"math/rand"
)

func GenerateSecureToken(length int) string {
	b := make([]byte, length)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
