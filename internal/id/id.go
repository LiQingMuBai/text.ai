// Package id produces short, URL-safe, collision resistant identifiers.
package id

import (
	"crypto/rand"
	"encoding/hex"
	"strconv"
	"time"
)

// New returns a prefixed identifier such as `conv_1f0c4a7b9d2e3f4a5b6c7d8e`.
func New(prefix string) string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand failing is effectively impossible; degrade gracefully
		// instead of panicking so the caller can still serve traffic.
		return prefix + "_" + strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return prefix + "_" + hex.EncodeToString(b[:])
}
