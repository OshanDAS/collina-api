// Package keys holds typed context keys shared across layers.
package keys

type contextKey string

const (
	// Member is the signed-in admin member (set by the session authenticator, M2).
	Member contextKey = "member"
	// ClientIP is the visitor IP used for rate limits and audit (set by middleware).
	ClientIP contextKey = "clientIP"
)
