// Package domain holds one struct per database table, mapped with upper/db `db:"..."` tags.
// Each struct exposes CollectionName() (the table name). Structs are added with their module
// (members/sessions/auth_tokens in M2, catalogue tables in M3, …) to match db/migrations.
package domain
