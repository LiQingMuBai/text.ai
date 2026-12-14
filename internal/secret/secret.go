// Package secret seals small values that the service must be able to read back:
// a company's administrator password on the platform console, and the password
// of a customer's own message database. Both are sealed with AES-256-GCM under
// a key the operator controls, because unlike a login hash they have to survive
// a round-trip.
package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"

	"github.com/masion/textai/internal/config"
)

// ErrEmpty is reported when a value was never stored. Callers turn it into
// whatever "nothing on file" means in their domain, so an unset secret is not
// reported as a decryption failure.
var ErrEmpty = errors.New("secret: nothing stored")

// Key picks the key material for sealed values. The dedicated platform secret
// wins when set; otherwise the JWT secret, which is already mandatory in
// production, is reused so the feature works out of the box.
func Key(cfg *config.Config) []byte {
	if cfg.PlatformSecret != "" {
		return []byte(cfg.PlatformSecret)
	}
	return cfg.JWTSecret
}

// DeriveKey turns the operator-supplied secret into a fixed 32-byte AES key. The
// domain-separation prefix keeps it from colliding with any other use of the
// same secret in the process.
func DeriveKey(secret []byte) []byte {
	h := sha256.New()
	h.Write([]byte("textai/credential/v1\x00"))
	h.Write(secret)
	return h.Sum(nil)
}

// Seal encrypts plaintext with AES-256-GCM and returns base64(nonce|ct).
func Seal(key []byte, plaintext string) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(gcm.Seal(nonce, nonce, []byte(plaintext), nil)), nil
}

// Open reverses Seal. An empty blob reports ErrEmpty so a value that was never
// stored reads as "unknown" rather than as an error.
func Open(key []byte, encoded string) (string, error) {
	if encoded == "" {
		return "", ErrEmpty
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("secret: sealed value is truncated")
	}
	plain, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
