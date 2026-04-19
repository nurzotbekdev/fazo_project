package helper

import (
	"math/rand"
	"strings"
	"time"
)

func GenerateCouponCode(length uint) string {
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	rand.Seed(time.Now().UnixNano())
	var sb strings.Builder

	for i := 0; i < int(length); i++ {
		sb.WriteByte(chars[rand.Intn(len(chars))])
	}

	return sb.String()
}
