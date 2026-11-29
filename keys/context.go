// Package keys holds typed context keys shared across layers.
package keys

type contextKey string

const (
	// Member is the signed-in admin member (*domain.Member), set by the session authenticator.
	Member contextKey = "member"
	// Session is the current session row (*domain.Session), set by the session authenticator.
	Session contextKey = "session"
	// ClientIP is the visitor IP used for rate limits and audit (set by middleware).
	ClientIP contextKey = "clientIP"
)
