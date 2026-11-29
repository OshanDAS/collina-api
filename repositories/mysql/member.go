package mysql

import (
	"github.com/OshanDAS/collina-api/constant"
	"github.com/OshanDAS/collina-api/repositories/domain"
	"github.com/upper/db/v4"
)

// MemberRepository reads and writes `members`.
type MemberRepository struct {
	baseRepository[domain.Member]
}

func NewMemberRepository(store db.Collection) MemberRepository {
	return MemberRepository{baseRepository[domain.Member]{Store: store}}
}

// FindByID returns the member with id.
func (r MemberRepository) FindByID(id string, tx db.Session) (*domain.Member, error) {
	return r.FindOne(db.Cond{"id": id}, tx)
}

// FindByEmail returns the member with email (case-insensitive through the column collation).
func (r MemberRepository) FindByEmail(email string, tx db.Session) (*domain.Member, error) {
	return r.FindOne(db.Cond{"email": email}, tx)
}

// CountActiveSuperAdmins supports the "last Super Admin" rule (FR-TEAM-06).
func (r MemberRepository) CountActiveSuperAdmins(tx db.Session) (uint64, error) {
	return r.FindCount(db.Cond{"role": constant.RoleSuperAdmin, "status": constant.MemberStatusActive}, tx)
}

// FindFirstSuperAdmin returns the oldest active Super Admin (used as the inviter for CLI invites).
func (r MemberRepository) FindFirstSuperAdmin(tx db.Session) (*domain.Member, error) {
	var m domain.Member
	err := r.getCollection(tx).
		Find(db.Cond{"role": constant.RoleSuperAdmin, "status": constant.MemberStatusActive}).
		OrderBy("created_at").
		One(&m)
	if err != nil {
		return nil, err
	}
	return &m, nil
}
