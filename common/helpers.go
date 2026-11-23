package common

import "github.com/OshanDAS/collina-api/constant"

// NormalizePaging clamps page/perPage to sane values and returns the SQL offset.
func NormalizePaging(page, perPage *int) (p, pp, offset int) {
	p = DerefOr(page, constant.PageOne)
	pp = DerefOr(perPage, constant.PageSize)
	if p < 1 {
		p = constant.PageOne
	}
	if pp < 1 {
		pp = constant.PageSize
	}
	if pp > constant.MaxPageSize {
		pp = constant.MaxPageSize
	}
	return p, pp, (p - 1) * pp
}
