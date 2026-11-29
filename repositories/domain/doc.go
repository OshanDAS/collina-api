// Package domain holds one struct per database table, mapped with upper/db `db:"..."` tags.
// Each struct exposes CollectionName() (the table name). Structs are added with their module
// to match db/migrations: M2 = members, sessions, auth_tokens.
package domain
