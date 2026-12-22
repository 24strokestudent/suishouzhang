package util

import (
	"crypto/rand"
	"strings"
)

const alphabet = "1234567890qwertyuiopasdfghjklzxcvbnm"

func RandomString(n int) string {
	var sb strings.Builder
	var lenth = len(alphabet)

	for i := 0; i < n; i++ {
		bytes := make([]byte, 1)
		rand.Read(bytes)
		x := int(bytes[0])
		x = x % lenth
		sb.WriteByte(alphabet[x])

	}
	return sb.String()
}
