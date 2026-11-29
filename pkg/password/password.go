// Package password hashes and verifies member passwords with Argon2id (NFR-05) and checks the
// strength rules from FR-AUTH-05.
//
// Hashes are stored in the standard PHC string format, so the parameters travel with the hash
// and can be raised later without breaking existing passwords:
//
//	$argon2id$v=19$m=65536,t=3,p=2$<salt base64>$<hash base64>
package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"golang.org/x/crypto/argon2"
)

// Argon2id parameters. 64 MiB / 3 passes / 2 lanes takes roughly 50–100 ms on the server,
// which is slow for an attacker guessing offline but fine for a handful of logins.
const (
	memoryKiB  = 64 * 1024
	iterations = 3
	threads    = 2
	saltLen    = 16
	keyLen     = 32
)

// Length limits. The maximum stops a huge password from being used to burn server CPU.
const (
	MinLength = 8
	MaxLength = 128
)

var b64 = base64.RawStdEncoding

// ErrInvalidHash is returned when a stored hash is not in the expected format.
var ErrInvalidHash = errors.New("password: invalid hash format")

// Hash returns the Argon2id PHC string for plain.
func Hash(plain string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("password: read salt: %w", err)
	}
	key := argon2.IDKey([]byte(plain), salt, iterations, memoryKiB, threads, keyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, memoryKiB, iterations, threads, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// Verify reports whether plain matches the stored hash. The comparison is constant-time.
func Verify(plain, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	// "", "argon2id", "v=19", "m=..,t=..,p=..", salt, hash
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, ErrInvalidHash
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, ErrInvalidHash
	}
	var m uint32
	var t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false, ErrInvalidHash
	}
	salt, err := b64.DecodeString(parts[4])
	if err != nil {
		return false, ErrInvalidHash
	}
	want, err := b64.DecodeString(parts[5])
	if err != nil {
		return false, ErrInvalidHash
	}
	got := argon2.IDKey([]byte(plain), salt, t, m, p, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

// dummyHash is verified against when an email doesn't exist, so a login for an unknown email
// takes as long as one for a real email (no user enumeration by timing).
var dummyHash, _ = Hash("collina-dummy-password-for-timing")

// VerifyDummy burns the same time as a real Verify and always returns false.
func VerifyDummy(plain string) {
	_, _ = Verify(plain, dummyHash)
}

// CheckStrength returns a UK-English message describing what's missing, or "" when the password
// meets FR-AUTH-05: at least 8 characters, upper- and lowercase letters, a number and a symbol.
func CheckStrength(plain string) string {
	length := len([]rune(plain))
	if length < MinLength {
		return fmt.Sprintf("Use at least %d characters", MinLength)
	}
	if length > MaxLength {
		return fmt.Sprintf("Use at most %d characters", MaxLength)
	}
	var upper, lower, digit, symbol bool
	for _, r := range plain {
		switch {
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsLower(r):
			lower = true
		case unicode.IsDigit(r):
			digit = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r) || r == ' ':
			symbol = true
		}
	}
	missing := []string{}
	if !upper {
		missing = append(missing, "an uppercase letter")
	}
	if !lower {
		missing = append(missing, "a lowercase letter")
	}
	if !digit {
		missing = append(missing, "a number")
	}
	if !symbol {
		missing = append(missing, "a symbol")
	}
	if len(missing) == 0 {
		return ""
	}
	return "Add " + joinWithAnd(missing)
}

func joinWithAnd(items []string) string {
	if len(items) == 1 {
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}
