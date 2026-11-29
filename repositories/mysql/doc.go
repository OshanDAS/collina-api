// Package mysql holds one repository per table. Each embeds baseRepository (FindOne, FindAll,
// FindCount, Create, Update, Delete) and adds table-specific queries. Every method takes a
// `tx db.Session` and falls back to the store's own session when tx is nil.
package mysql
