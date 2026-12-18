package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"io"
)

var ErrInvalidEncryptedCookie = errors.New("invalid encrypted cookie")

// CookieCipher provides AES-256-GCM authenticated encryption for cookies.
type CookieCipher struct {
	aead cipher.AEAD
}

// NewCookieCipherFromIssuer derives a dedicated 32-byte AES-256 key from JWT_PRIVATE_KEY.
func NewCookieCipherFromIssuer(issuer *TokenIssuer) (*CookieCipher, error) {
	if issuer == nil || issuer.privateKey == nil {
		return nil, errors.New("token issuer private key is required")
	}
	der := x509.MarshalPKCS1PrivateKey(issuer.privateKey)
	h := sha256.New()
	_, _ = h.Write([]byte("schemeapp.guest-cart.v1:"))
	_, _ = h.Write(der)
	key := h.Sum(nil) // 32 bytes for AES-256
	return NewCookieCipher(key)
}

// NewCookieCipher constructs a CookieCipher from a 32-byte key.
func NewCookieCipher(key []byte) (*CookieCipher, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &CookieCipher{aead: aead}, nil
}

func (c *CookieCipher) Encrypt(plaintext string) (string, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := c.aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.RawURLEncoding.EncodeToString(sealed), nil
}

func (c *CookieCipher) Decrypt(token string) (string, error) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return "", ErrInvalidEncryptedCookie
	}
	ns := c.aead.NonceSize()
	if len(raw) < ns {
		return "", ErrInvalidEncryptedCookie
	}
	nonce, ciphertext := raw[:ns], raw[ns:]
	plain, err := c.aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", ErrInvalidEncryptedCookie
	}
	return string(plain), nil
}
