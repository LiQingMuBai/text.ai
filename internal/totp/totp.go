// Package totp implements the RFC 6238 time-based one-time passwords that
// Google Authenticator and compatible apps speak, together with the
// provisioning URI and QR image used to enrol a new device. A company console
// account starts on the arithmetic captcha; once it binds an authenticator the
// login form asks for a rolling code instead.
package totp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"

	qrcode "github.com/skip2/go-qrcode"
)

const (
	// Period is the rotation interval of a code, in seconds. Authenticator
	// apps assume 30 seconds.
	Period = 30
	// Digits is how many decimal digits a code carries.
	Digits = 6
	// skew is how many periods on either side of "now" are accepted, so a
	// slightly slow device clock still passes verification.
	skew = 1
)

// b32 is the unpadded upper-case base32 alphabet authenticator apps expect.
var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// Secret mints a fresh base32 secret. Twenty bytes matches the SHA-1 block
// size, which is what RFC 6238 recommends for HMAC-SHA-1.
func Secret() (string, error) {
	buf := make([]byte, 20)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate totp secret: %w", err)
	}
	return b32.EncodeToString(buf), nil
}

// Code returns the six-digit code for secret at time t.
func Code(secret string, t time.Time) (string, error) {
	key, err := decodeSecret(secret)
	if err != nil {
		return "", err
	}
	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], uint64(t.Unix()/Period))

	mac := hmac.New(sha1.New, key)
	mac.Write(counter[:])
	sum := mac.Sum(nil)

	// Dynamic truncation, RFC 4226 §5.3.
	offset := sum[len(sum)-1] & 0x0f
	value := (uint32(sum[offset])&0x7f)<<24 |
		uint32(sum[offset+1])<<16 |
		uint32(sum[offset+2])<<8 |
		uint32(sum[offset+3])
	mod := uint32(1)
	for i := 0; i < Digits; i++ {
		mod *= 10
	}
	return fmt.Sprintf("%0*d", Digits, value%mod), nil
}

// Verify reports whether code is valid for secret at time now, allowing one
// period of clock drift on either side. The comparison is constant-time so a
// wrong code cannot be narrowed down by timing.
func Verify(secret, code string, now time.Time) bool {
	code = strings.TrimSpace(code)
	if len(code) != Digits {
		return false
	}
	for delta := -skew; delta <= skew; delta++ {
		want, err := Code(secret, now.Add(time.Duration(delta)*Period*time.Second))
		if err != nil {
			return false
		}
		if subtle.ConstantTimeCompare([]byte(want), []byte(code)) == 1 {
			return true
		}
	}
	return false
}

// ValidSecret reports whether s looks like a base32 secret this package can
// use, so a client cannot store an unusable value.
func ValidSecret(s string) bool {
	_, err := decodeSecret(s)
	return err == nil
}

// URI builds the otpauth:// URI an authenticator app scans. The label reads
// "issuer:account", which is what the app shows next to the entry.
func URI(issuer, account, secret string) string {
	label := url.PathEscape(issuer) + ":" + url.PathEscape(account)
	params := url.Values{}
	params.Set("secret", secret)
	params.Set("issuer", issuer)
	params.Set("algorithm", "SHA1")
	params.Set("digits", fmt.Sprint(Digits))
	params.Set("period", fmt.Sprint(Period))
	return "otpauth://totp/" + label + "?" + params.Encode()
}

// QRDataURL renders uri as a PNG QR code returned as a data URL, ready to drop
// into an <img src>. The console has no image endpoint, so the picture travels
// inside the JSON payload.
func QRDataURL(uri string) (string, error) {
	png, err := qrcode.Encode(uri, qrcode.Medium, 256)
	if err != nil {
		return "", fmt.Errorf("encode totp qr: %w", err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(png), nil
}

// decodeSecret accepts a secret with or without spaces and in either case,
// which is how users copy it out of an authenticator app.
func decodeSecret(secret string) ([]byte, error) {
	normalized := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(secret), " ", ""))
	key, err := b32.DecodeString(normalized)
	if err != nil {
		return nil, fmt.Errorf("decode totp secret: %w", err)
	}
	return key, nil
}
