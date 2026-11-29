// Package token creates the random secrets used for session cookies and emailed links
// (invite, password reset), and hashes them for storage (TD §6, §9).
//
// The raw token is only ever given to the browser (cookie) or put in an email link.
// The database stores SHA-256(token), so a leaked database can't be used to sign in.
package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// Bytes is the token length: 32 random bytes (256 bits), impossible to guess.
const Bytes = 32

// New returns a URL-safe random token (43 characters) and its SHA-256 hex hash (64 characters).
func New() (raw string, hash string, err error) {
	b := make([]byte, Bytes)
	if _, err := rand.Read(b); err != nil {
		return "", "", fmt.Errorf("token: read random: %w", err)
	}
	raw = base64.RawURLEncoding.EncodeToString(b)
	return raw, Hash(raw), nil
}

// Hash returns the SHA-256 hex digest stored in token_hash columns.
// SHA-256 (fast) is fine here, unlike for passwords, because the input is 256 random bits.
func Hash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// LooksValid is a cheap shape check (length and alphabet) done before touching the database.
func LooksValid(raw string) bool {
	if len(raw) != base64.RawURLEncoding.EncodedLen(Bytes) {
		return false
	}
	_, err := base64.RawURLEncoding.DecodeString(raw)
	return err == nil
}
