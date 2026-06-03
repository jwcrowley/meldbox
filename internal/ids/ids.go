package ids

import (
	"crypto/rand"
	"errors"
)

const alphabet = "23456789abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ"

func New(length int) (string, error) {
	if length < 8 {
		return "", errors.New("id length must be at least 8")
	}
	out := make([]byte, length)
	random := make([]byte, length)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	for i, b := range random {
		out[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(out), nil
}
