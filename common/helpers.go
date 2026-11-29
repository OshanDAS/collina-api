package common

import (
	"net/mail"
	"strings"

	"github.com/OshanDAS/collina-api/constant"
)

// NormalizePaging clamps page/perPage to sane values and returns the SQL offset.
func NormalizePaging(page, perPage *int) (p, pp, offset int) {
	p = DerefOr(page, constant.PageOne)
	pp = DerefOr(perPage, constant.PageSize)
	if p < 1 {
		p = constant.PageOne
	}
	if pp < 1 {
		pp = constant.PageSize
	}
	if pp > constant.MaxPageSize {
		pp = constant.MaxPageSize
	}
	return p, pp, (p - 1) * pp
}

// MaskEmail hides most of the local part for screens that confirm where a link was sent
// (FR-AUTH-03): "jane@collina.lk" → "j***@collina.lk".
func MaskEmail(email string) string {
	at := strings.LastIndex(email, "@")
	if at <= 0 {
		return "***"
	}
	return email[:1] + "***" + email[at:]
}

// NormalizeEmail trims spaces and lowercases an email before it is stored or looked up.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// IsValidEmail reports whether s is a plain email address (no display name), at most 254 characters.
func IsValidEmail(s string) bool {
	if s == "" || len(s) > 254 {
		return false
	}
	addr, err := mail.ParseAddress(s)
	return err == nil && addr.Address == s && strings.Contains(s[strings.LastIndex(s, "@"):], ".")
}
