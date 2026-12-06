// Package wgkey generates and reads WireGuard keys as wg does: 32 bytes in standard Base64
// with padding, 44 characters.
package wgkey

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
)

// Size is the size of a key in bytes.
const Size = 32

// encodedSize is the size of a key in Base64.
const encodedSize = 44

var encoding = base64.StdEncoding.Strict()

// Key is a private, public or preshared key.
type Key [Size]byte

// String returns the key in Base64, as wg writes it.
func (k Key) String() string {
	return encoding.EncodeToString(k[:])
}

// NewPrivateKey returns a new private key, clamped for X25519 as wg genkey clamps it.
func NewPrivateKey() Key {
	k := NewPresharedKey()
	k[0] &= 248
	k[31] = k[31]&127 | 64
	return k
}

// NewPresharedKey returns a new preshared key: 32 random bytes.
func NewPresharedKey() Key {
	var k Key
	// It never returns an error.
	_, _ = rand.Read(k[:])
	return k
}

// PublicKey returns the public key of the private key k. X25519 clamps k, so k doesn't
// have to be clamped, as in wg pubkey.
func (k Key) PublicKey() Key {
	priv, err := ecdh.X25519().NewPrivateKey(k[:])
	if err != nil {
		// NewPrivateKey only fails for a key that isn't 32 bytes.
		panic(err)
	}
	return Key(priv.PublicKey().Bytes())
}

// Parse reads a key as wg reads it: Base64 whose padding bits are zero, decoding to exactly
// 32 bytes. Trailing line breaks are ignored, as in a key file. The errors don't contain
// the key.
func Parse(s string) (Key, error) {
	var k Key
	s = strings.TrimRight(s, "\r\n")
	if len(s) != encodedSize {
		return k, fmt.Errorf("a key is %d characters of Base64, got %d characters", encodedSize, len(s))
	}
	// 44 characters decode to at most 33 bytes; line breaks inside are skipped.
	var b [Size + 1]byte
	n, err := encoding.Decode(b[:], []byte(s))
	if err != nil {
		return k, fmt.Errorf("invalid Base64: %w", err)
	}
	if n != Size {
		return k, fmt.Errorf("a key is %d bytes, got %d bytes", Size, n)
	}
	copy(k[:], b[:Size])
	return k, nil
}
