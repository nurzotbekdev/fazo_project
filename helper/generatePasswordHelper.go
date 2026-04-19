package helper

import (
	"math/rand"
	"time"
	"unicode"
)

func GenerateStrongPassword(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	rand.Seed(time.Now().UnixNano())

	for {
		password := make([]byte, length)
		for i := range password {
			password[i] = charset[rand.Intn(len(charset))]
		}
		if isValidPassword(string(password)) {
			return string(password)
		}
	}
}

func isValidPassword(password string) bool {
	var hasUpper, hasDigit bool

	for _, ch := range password {
		if unicode.IsUpper(ch) {
			hasUpper = true
		}
		if unicode.IsDigit(ch) {
			hasDigit = true
		}
	}

	return hasUpper && hasDigit
}
