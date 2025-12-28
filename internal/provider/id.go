package provider

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func newResourceID() (string, error) {
	var idBytes [16]byte

	if _, err := rand.Read(idBytes[:]); err != nil {
		return "", fmt.Errorf("read random bytes: %w", err)
	}

	return hex.EncodeToString(idBytes[:]), nil
}
