package security

import (
	"crypto/rand"
	"crypto/rsa"
	"testing"
)

func TestCookieCipherEncryptDecrypt(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	cc, err := NewCookieCipherFromIssuer(&TokenIssuer{privateKey: key})
	if err != nil {
		t.Fatalf("NewCookieCipherFromIssuer: %v", err)
	}

	secret := "8a2f1d6c-1234-4567-89ab-0123456789ef"
	tok, err := cc.Encrypt(secret)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if tok == secret {
		t.Fatalf("token should be encrypted")
	}
	got, err := cc.Decrypt(tok)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if got != secret {
		t.Fatalf("got %q, want %q", got, secret)
	}

	// Tampered token must fail authentication (flip a byte in the middle)
	mid := len(tok) / 2
	rep := byte('A')
	if tok[mid] == 'A' {
		rep = 'B'
	}
	tampered := tok[:mid] + string(rep) + tok[mid+1:]
	if _, err := cc.Decrypt(tampered); err == nil {
		t.Fatalf("expected error on tampered ciphertext")
	}
}
