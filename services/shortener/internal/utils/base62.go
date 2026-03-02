package utils

import (
	"crypto/rand"
	"math/big"
)

const base62Alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// GenerateBase62 returns a cryptographically random string of the given length
// using the base62 character set (0-9, a-z, A-Z).
func GenerateBase62(length int) (string, error) {
	if length <= 0 {
		return "", nil
	}

	max := big.NewInt(int64(len(base62Alphabet)))
	bytes := make([]byte, length)

	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		bytes[i] = base62Alphabet[n.Int64()]
	}

	return string(bytes), nil
}
