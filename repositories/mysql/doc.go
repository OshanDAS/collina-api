// Package mysql holds one repository per table (FindOne, FindAll, FindCount, Create,
// UpdateOne, DeleteOne, plus table-specific queries). Methods that join a transaction take a
// `tx db.Session` and fall back to the store's own session when tx is nil (getSession).
package mysql
