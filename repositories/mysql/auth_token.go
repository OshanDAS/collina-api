package mysql

import (
	"time"

	"github.com/OshanDAS/collina-api/repositories/domain"
	"github.com/upper/db/v4"
)

// AuthTokenRepository reads and writes `auth_tokens`.
type AuthTokenRepository struct {
	baseRepository[domain.AuthToken]
}

func NewAuthTokenRepository(store db.Collection) AuthTokenRepository {
	return AuthTokenRepository{baseRepository[domain.AuthToken]{Store: store}}
}

// FindByHash returns the token row for a link, used or not (the caller checks IsUsable).
func (r AuthTokenRepository) FindByHash(hash string, tx db.Session) (*domain.AuthToken, error) {
	return r.FindOne(db.Cond{"token_hash": hash}, tx)
}

// RevokeOpen marks every unused link for email and purpose as used, so only the newest link
// works after a resend (FR-TEAM-04).
func (r AuthTokenRepository) RevokeOpen(email, purpose string, now time.Time, tx db.Session) error {
	return r.Update(
		db.Cond{"email": email, "purpose": purpose, "used_at": db.IsNull()},
		map[string]interface{}{"used_at": now},
		tx,
	)
}

// MarkUsed consumes a single link. It only succeeds on a row that is still unused, so two
// requests racing with the same link can't both use it.
func (r AuthTokenRepository) MarkUsed(id string, now time.Time, tx db.Session) (bool, error) {
	sess := tx
	if sess == nil {
		sess = r.Store.Session()
	}
	res, err := sess.SQL().Exec("UPDATE auth_tokens SET used_at = ? WHERE id = ? AND used_at IS NULL", now, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}
