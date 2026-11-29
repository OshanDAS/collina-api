package domain

import "time"

// AuthToken is a row in `auth_tokens`: an emailed invite or password-reset link (FR-AUTH-06).
// A token is usable only while UsedAt is nil and ExpiresAt is in the future.
type AuthToken struct {
	ID        string     `db:"id"`
	Purpose   string     `db:"purpose"` // constant.TokenPurpose*
	Email     string     `db:"email"`
	MemberID  *string    `db:"member_id"`
	Role      *string    `db:"role"` // role granted by an invite
	TokenHash string     `db:"token_hash"`
	ExpiresAt time.Time  `db:"expires_at"`
	UsedAt    *time.Time `db:"used_at"` // set on use, resend or revoke
	CreatedBy *string    `db:"created_by"`
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt time.Time  `db:"updated_at"`
}

func (AuthToken) CollectionName() string { return "auth_tokens" }

// IsUsable reports whether the link can still be used at time now.
func (t AuthToken) IsUsable(now time.Time) bool {
	return t.UsedAt == nil && t.ExpiresAt.After(now)
}
