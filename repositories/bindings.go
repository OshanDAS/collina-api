package repositories

import (
	"errors"

	"github.com/OshanDAS/collina-api/repositories/domain"
	"github.com/OshanDAS/collina-api/repositories/mysql"
	"github.com/upper/db/v4"
)

// Repository groups one repository per table, all sharing the same upper/db session.
// Use DataRepository.Tx(func(tx db.Session) error { ... }) to run several writes in one
// transaction and pass tx to each repository call.
type Repository struct {
	db.Session

	Member        mysql.MemberRepository
	MemberSession mysql.SessionRepository // table `sessions` (named so it doesn't clash with db.Session)
	AuthToken     mysql.AuthTokenRepository
}

var DataRepository *Repository

// InitRepositories binds every repository to the open session.
func InitRepositories(session db.Session) {
	DataRepository = &Repository{Session: session}
	DataRepository.Member = mysql.NewMemberRepository(session.Collection((domain.Member{}).CollectionName()))
	DataRepository.MemberSession = mysql.NewSessionRepository(session.Collection((domain.Session{}).CollectionName()))
	DataRepository.AuthToken = mysql.NewAuthTokenRepository(session.Collection((domain.AuthToken{}).CollectionName()))
}

// IsNotFound reports whether err means "no row matched".
func IsNotFound(err error) bool {
	return errors.Is(err, db.ErrNoMoreRows)
}
