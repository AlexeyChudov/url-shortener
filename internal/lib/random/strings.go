package random

import (
	"math/rand"
	"time"
)

func NewRandomString(length int64) string {
	const charset = "abcdefghijklmnopqrstuvwxyz" +
		"ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	seededRand := rand.New(rand.NewSource(time.Now().UnixNano()))
	result := make([]byte, length)
	for i := range length {
		result[i] = charset[seededRand.Intn(len(charset))]
	}
	return string(result)
}
