package mysql

import (
	"github.com/upper/db/v4"
)

// baseRepository holds the CRUD methods every table repository shares. Table repositories
// embed it and add their own queries.
//
// Every method takes tx: pass the session from DataRepository.Tx(...) to run inside a
// transaction, or nil to use the normal connection.
type baseRepository[T any] struct {
	Store db.Collection
}

// getCollection returns the table bound to tx when inside a transaction, or the store's own.
func (r baseRepository[T]) getCollection(tx db.Session) db.Collection {
	if tx != nil {
		return tx.Collection(r.Store.Name())
	}
	return r.Store
}

// FindOne returns the first row matching cond, or db.ErrNoMoreRows (see repositories.IsNotFound).
func (r baseRepository[T]) FindOne(cond db.Cond, tx db.Session) (*T, error) {
	var item T
	if err := r.getCollection(tx).Find(cond).One(&item); err != nil {
		return nil, err
	}
	return &item, nil
}

// FindAll returns every row matching cond, ordered by orderBy (e.g. "-created_at" = newest first).
func (r baseRepository[T]) FindAll(cond db.Cond, tx db.Session, orderBy ...interface{}) ([]T, error) {
	items := []T{}
	res := r.getCollection(tx).Find(cond)
	if len(orderBy) > 0 {
		res = res.OrderBy(orderBy...)
	}
	if err := res.All(&items); err != nil {
		return nil, err
	}
	return items, nil
}

// FindCount counts rows matching cond.
func (r baseRepository[T]) FindCount(cond db.Cond, tx db.Session) (uint64, error) {
	return r.getCollection(tx).Find(cond).Count()
}

// Create inserts item. IDs and timestamps are set by the caller (UUIDs are made in Go).
func (r baseRepository[T]) Create(item *T, tx db.Session) error {
	_, err := r.getCollection(tx).Insert(item)
	return err
}

// Update sets fields (column → value) on every row matching cond.
func (r baseRepository[T]) Update(cond db.Cond, fields map[string]interface{}, tx db.Session) error {
	return r.getCollection(tx).Find(cond).Update(fields)
}

// Delete removes every row matching cond.
func (r baseRepository[T]) Delete(cond db.Cond, tx db.Session) error {
	return r.getCollection(tx).Find(cond).Delete()
}
