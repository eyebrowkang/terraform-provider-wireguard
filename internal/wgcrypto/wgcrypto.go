package wgcrypto

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"

	"golang.org/x/crypto/curve25519"
)

const (
	privateKeySize   = 32
	presharedKeySize = 32
)

func GenerateKeyPairBase64() (privateKeyBase64 string, publicKeyBase64 string, err error) {
	privateKey, err := generatePrivateKey()
	if err != nil {
		return "", "", err
	}

	publicKey, err := publicKey(privateKey)
	if err != nil {
		return "", "", err
	}

	return base64.StdEncoding.EncodeToString(privateKey[:]), base64.StdEncoding.EncodeToString(publicKey[:]), nil
}

func GeneratePresharedKeyBase64() (string, error) {
	var key [presharedKeySize]byte

	if _, err := rand.Read(key[:]); err != nil {
		return "", fmt.Errorf("read random bytes: %w", err)
	}

	return base64.StdEncoding.EncodeToString(key[:]), nil
}

func PublicKeyBase64(privateKeyBase64 string) (string, error) {
	privateKeyBytes, err := base64.StdEncoding.DecodeString(privateKeyBase64)
	if err != nil {
		return "", fmt.Errorf("decode private key base64: %w", err)
	}

	if len(privateKeyBytes) != privateKeySize {
		return "", fmt.Errorf("private key must be %d bytes, got %d", privateKeySize, len(privateKeyBytes))
	}

	var privateKey [privateKeySize]byte
	copy(privateKey[:], privateKeyBytes)

	publicKey, err := publicKey(privateKey)
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(publicKey[:]), nil
}

func generatePrivateKey() ([privateKeySize]byte, error) {
	var key [privateKeySize]byte

	if _, err := rand.Read(key[:]); err != nil {
		return [privateKeySize]byte{}, fmt.Errorf("read random bytes: %w", err)
	}

	// Clamp for X25519 (RFC 7748).
	// This is the same transformation used by WireGuard `wg genkey`.
	key[0] &= 248
	key[31] &= 127
	key[31] |= 64

	return key, nil
}

func publicKey(privateKey [privateKeySize]byte) ([privateKeySize]byte, error) {
	pub, err := curve25519.X25519(privateKey[:], curve25519.Basepoint)
	if err != nil {
		return [privateKeySize]byte{}, fmt.Errorf("x25519: %w", err)
	}

	if len(pub) != privateKeySize {
		return [privateKeySize]byte{}, errors.New("x25519 returned unexpected length")
	}

	var publicKey [privateKeySize]byte
	copy(publicKey[:], pub)

	return publicKey, nil
}
