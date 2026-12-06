package wgkey

import (
	"encoding/hex"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// The X25519 test vector of RFC 7748, section 6.1: Alice's private key, which isn't clamped,
// and her public key. wg pubkey gives the same public key.
const (
	rfcPrivate = "dwdtCnMYpX08FsFyUbJmRd9ML4frwJkqsXf7pR25LCo="
	rfcPublic  = "hSDwCYkwp1R0i33ctD73Wg2/Og0mOBr066SpjqqbTmo="
)

func TestRFC7748(t *testing.T) {
	k, err := Parse(rfcPrivate)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := hex.EncodeToString(k[:]), "77076d0a7318a57d3c16c17251b26645df4c2f87ebc0992ab177fba51db92c2a"; got != want {
		t.Fatalf("private key = %s, want %s", got, want)
	}
	if got := k.PublicKey().String(); got != rfcPublic {
		t.Fatalf("public key = %s, want %s", got, rfcPublic)
	}
}

func TestNewPrivateKey(t *testing.T) {
	a, b := NewPrivateKey(), NewPrivateKey()
	if a == b {
		t.Fatal("two private keys are the same")
	}
	for _, k := range []Key{a, b} {
		if k[0]&7 != 0 || k[31]&128 != 0 || k[31]&64 == 0 {
			t.Fatalf("private key %x isn't clamped", k)
		}
		if _, err := Parse(k.String()); err != nil {
			t.Fatalf("Parse(String()) = %v", err)
		}
	}
}

func TestNewPresharedKey(t *testing.T) {
	if a, b := NewPresharedKey(), NewPresharedKey(); a == b {
		t.Fatal("two preshared keys are the same")
	}
}

func TestParse(t *testing.T) {
	for _, s := range []string{rfcPrivate + "\n", rfcPrivate + "\r\n", rfcPrivate + "\n\n"} {
		k, err := Parse(s)
		if err != nil {
			t.Fatalf("Parse(%q) = %v", s, err)
		}
		if k.String() != rfcPrivate {
			t.Fatalf("Parse(%q) = %s, want %s", s, k, rfcPrivate)
		}
	}

	for name, s := range map[string]string{
		"empty":                "",
		"too short":            rfcPrivate[:43],
		"too long":             rfcPrivate + "A",
		"leading space":        " " + rfcPrivate,
		"trailing space":       rfcPrivate + " ",
		"no padding":           strings.TrimSuffix(rfcPrivate, "=") + "A",
		"nonzero padding bits": rfcPrivate[:42] + "r=", // "o" ends in 00, "r" in 11.
		"URL alphabet":         strings.ReplaceAll(strings.ReplaceAll(rfcPublic, "+", "-"), "/", "_"),
		"line break inside":    rfcPrivate[:20] + "\n" + rfcPrivate[21:],
		"31 bytes":             "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA==",
	} {
		_, err := Parse(s)
		if err == nil {
			t.Errorf("%s: Parse(%q) succeeded", name, s)
			continue
		}
		if len(s) > 8 && strings.Contains(err.Error(), strings.TrimSpace(s)) {
			t.Errorf("%s: error %q contains the key", name, err)
		}
	}
}

// TestWG checks the keys against wg: the public keys of the keys generated here must be what
// wg pubkey gives, and the public keys of keys from wg genkey must be too. It's skipped when
// wg isn't installed, except in CI.
func TestWG(t *testing.T) {
	if _, err := exec.LookPath("wg"); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("wg isn't installed: CI installs wireguard-tools")
		}
		t.Skip("wg isn't installed")
	}
	wg := func(stdin string, args ...string) string {
		t.Helper()
		cmd := exec.Command("wg", args...)
		cmd.Stdin = strings.NewReader(stdin)
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("wg %s: %v", strings.Join(args, " "), err)
		}
		return strings.TrimSpace(string(out))
	}

	for range 20 {
		k := NewPrivateKey()
		if got, want := k.PublicKey().String(), wg(k.String()+"\n", "pubkey"); got != want {
			t.Fatalf("public key of %s = %s, wg pubkey gives %s", k, got, want)
		}

		s := wg("", "genkey")
		k, err := Parse(s)
		if err != nil {
			t.Fatalf("Parse(wg genkey) = %v", err)
		}
		if got, want := k.PublicKey().String(), wg(s+"\n", "pubkey"); got != want {
			t.Fatalf("public key of %s = %s, wg pubkey gives %s", s, got, want)
		}

		if _, err := Parse(wg("", "genpsk")); err != nil {
			t.Fatalf("Parse(wg genpsk) = %v", err)
		}
	}
}
