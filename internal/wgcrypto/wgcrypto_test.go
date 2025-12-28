package wgcrypto

import (
	"encoding/base64"
	"testing"
)

func TestGenerateKeyPairBase64(t *testing.T) {
	t.Parallel()

	privateKeyB64, publicKeyB64, err := GenerateKeyPairBase64()
	if err != nil {
		t.Fatalf("GenerateKeyPairBase64() error = %v", err)
	}

	privateKey, err := base64.StdEncoding.DecodeString(privateKeyB64)
	if err != nil {
		t.Fatalf("decode private key: %v", err)
	}

	if got, want := len(privateKey), privateKeySize; got != want {
		t.Fatalf("private key length = %d, want %d", got, want)
	}

	publicKey, err := base64.StdEncoding.DecodeString(publicKeyB64)
	if err != nil {
		t.Fatalf("decode public key: %v", err)
	}

	if got, want := len(publicKey), privateKeySize; got != want {
		t.Fatalf("public key length = %d, want %d", got, want)
	}

	derivedPublicKeyB64, err := PublicKeyBase64(privateKeyB64)
	if err != nil {
		t.Fatalf("PublicKeyBase64() error = %v", err)
	}

	if derivedPublicKeyB64 != publicKeyB64 {
		t.Fatalf("derived public key mismatch: got %q want %q", derivedPublicKeyB64, publicKeyB64)
	}
}

func TestGeneratePresharedKeyBase64(t *testing.T) {
	t.Parallel()

	pskB64, err := GeneratePresharedKeyBase64()
	if err != nil {
		t.Fatalf("GeneratePresharedKeyBase64() error = %v", err)
	}

	psk, err := base64.StdEncoding.DecodeString(pskB64)
	if err != nil {
		t.Fatalf("decode preshared key: %v", err)
	}

	if got, want := len(psk), presharedKeySize; got != want {
		t.Fatalf("preshared key length = %d, want %d", got, want)
	}
}
