package repositories

import (
	"github.com/upper/db/v4"
)

// Repository groups one repository per table, all sharing the same upper/db session.
// Repositories are added here as each module is built (M2: members, sessions, auth tokens …):
//
//	Member mysql.MemberRepository
//	...
//	DataRepository.Member = mysql.MemberRepository{Store: DataRepository.Collection((&domain.Member{}).CollectionName())}
type Repository struct {
	db.Session
}

var DataRepository *Repository

// InitRepositories binds every repository to the open session.
func InitRepositories(session db.Session) {
	DataRepository = &Repository{}
	DataRepository.Session = session
}
