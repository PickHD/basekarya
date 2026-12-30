package utils

import (
	"crypto/rand"
	"math/big"
)

// GenerateRandomNumber returns unpredictable digits that are safe to use as a one-time code.
func GenerateRandomNumber(length int) string {
	const charset = "0123456789"
	result := make([]byte, length)
	for i := range result {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset)))) // never fails, see rand.Read
		result[i] = charset[n.Int64()]
	}
	return string(result)
}
