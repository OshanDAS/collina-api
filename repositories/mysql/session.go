package mysql

import (
	"time"

	"github.com/OshanDAS/collina-api/repositories/domain"
	"github.com/upper/db/v4"
)

// SessionRepository reads and writes `sessions`.
type SessionRepository struct {
	baseRepository[domain.Session]
}

func NewSessionRepository(store db.Collection) SessionRepository {
	return SessionRepository{baseRepository[domain.Session]{Store: store}}
}

// FindByTokenHash looks up the session for a cookie (hits uq_sessions_token_hash on every request).
func (r SessionRepository) FindByTokenHash(hash string, tx db.Session) (*domain.Session, error) {
	return r.FindOne(db.Cond{"token_hash": hash}, tx)
}

// DeleteByMember signs a member out everywhere, except the session exceptID when it isn't "".
func (r SessionRepository) DeleteByMember(memberID, exceptID string, tx db.Session) error {
	cond := db.Cond{"member_id": memberID}
	if exceptID != "" {
		cond["id"] = db.NotEq(exceptID)
	}
	return r.Delete(cond, tx)
}

// DeleteExpired removes sessions that ended before now (cleanup).
func (r SessionRepository) DeleteExpired(now time.Time, tx db.Session) error {
	return r.Delete(db.Cond{"expires_at": db.Before(now)}, tx)
}
