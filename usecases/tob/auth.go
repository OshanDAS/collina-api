package tob

import "time"

// ClientInfo describes who is calling, for rate limits and the sessions table.
type ClientInfo struct {
	IP        string
	UserAgent string
}

// NewSession is returned alongside a sign-in response so the transport can set the cookie.
// Token is the raw secret; it is never stored or logged.
type NewSession struct {
	Token     string
	Remember  bool
	ExpiresAt time.Time
}
