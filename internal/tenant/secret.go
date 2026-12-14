package tenant

import (
	"errors"

	"github.com/masion/textai/internal/config"
	"github.com/masion/textai/internal/secret"
)

// This file keeps the tenant package's historical names for the shared sealing
// helpers in internal/secret, which the message-database settings use too. The
// platform console keeps a reversibly encrypted copy of every company
// administrator password so the operator can hand the credentials back to a
// customer; the helpers below are what protects it.

// credentialSecret picks the key material for the stored credential blobs.
func credentialSecret(cfg *config.Config) []byte { return secret.Key(cfg) }

// deriveCredentialKey turns the operator-supplied secret into a fixed 32-byte
// AES key.
func deriveCredentialKey(keyMaterial []byte) []byte { return secret.DeriveKey(keyMaterial) }

// encryptSecret seals plaintext with AES-256-GCM and returns base64(nonce|ct).
func encryptSecret(key []byte, plaintext string) (string, error) {
	return secret.Seal(key, plaintext)
}

// decryptSecret reverses encryptSecret. An empty blob reports ErrNoCredential so
// a legacy company created before credentials were kept reads as "unknown"
// rather than as an error.
func decryptSecret(key []byte, encoded string) (string, error) {
	plain, err := secret.Open(key, encoded)
	if errors.Is(err, secret.ErrEmpty) {
		return "", ErrNoCredential
	}
	return plain, err
}
