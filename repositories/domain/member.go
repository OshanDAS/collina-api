package domain

import "time"

// Member is a row in `members`: an admin panel user (migration 000001).
type Member struct {
	ID           string     `db:"id"`
	Name         string     `db:"name"`
	Email        string     `db:"email"`
	PasswordHash *string    `db:"password_hash"` // nil until the invitation is accepted
	Role         string     `db:"role"`          // constant.Role*
	Status       string     `db:"status"`        // constant.MemberStatus*
	LastActiveAt *time.Time `db:"last_active_at"`
	InvitedBy    *string    `db:"invited_by"` // members.id of the inviter; nil for the seeded Super Admin
	CreatedAt    time.Time  `db:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at"`
}

func (Member) CollectionName() string { return "members" }
