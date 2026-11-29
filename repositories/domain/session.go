package domain

import "time"

// Session is a row in `sessions`: one signed-in browser (TD §6).
type Session struct {
	ID         string     `db:"id"`
	MemberID   string     `db:"member_id"`
	TokenHash  string     `db:"token_hash"` // SHA-256 hex of the cookie token
	IP         *string    `db:"ip"`
	UserAgent  *string    `db:"user_agent"`
	Remember   bool       `db:"remember"`
	ExpiresAt  time.Time  `db:"expires_at"`
	LastSeenAt *time.Time `db:"last_seen_at"`
	CreatedAt  time.Time  `db:"created_at"`
	UpdatedAt  time.Time  `db:"updated_at"`
}

func (Session) CollectionName() string { return "sessions" }
