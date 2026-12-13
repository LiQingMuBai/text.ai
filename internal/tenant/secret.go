package tenant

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

// The platform console keeps a reversibly encrypted copy of every company
// administrator password so the operator can hand the credentials back to a
// customer. Unlike the login hash in the company's own database, this value
// must survive a round-trip, so it is sealed with AES-256-GCM under a key the
// platform operator controls.

// credentialSecret picks the key material for the stored credential blobs. The
// dedicated platform secret wins when set; otherwise the JWT secret, which is
// already mandatory in production, is reused so the feature works out of the
// box.
func credentialSecret(cfg *config.Config) []byte {
	if cfg.PlatformSecret != "" {
		return []byte(cfg.PlatformSecret)
	}
	return cfg.JWTSecret
}

// deriveCredentialKey turns the operator-supplied secret into a fixed 32-byte
// AES key. The domain-separation prefix keeps it from colliding with any other
// use of the same secret in the process.
func deriveCredentialKey(secret []byte) []byte {
	h := sha256.New()
	h.Write([]byte("textai/credential/v1\x00"))
	h.Write(secret)
	return h.Sum(nil)
}

// encryptSecret seals plaintext with AES-256-GCM and returns base64(nonce|ct).
func encryptSecret(key []byte, plaintext string) (string, error) {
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

// decryptSecret reverses encryptSecret. An empty blob reports ErrNoCredential
// so a legacy company created before credentials were kept reads as "unknown"
// rather than as an error.
func decryptSecret(key []byte, encoded string) (string, error) {
	if encoded == "" {
		return "", ErrNoCredential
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
		return "", errors.New("tenant: credential blob is truncated")
	}
	plain, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
