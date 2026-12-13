package store

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

var ErrNotFound = errors.New("not found")

// IsUniqueViolation reports a unique-constraint failure.
// Postgres: SQLSTATE 23505 via pgconn.PgError.
// SQLite: SQLITE_CONSTRAINT family (local/dev).
// Does not match error text for "UNIQUE" / "duplicate key".
func IsUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	var se *sqlite.Error
	if errors.As(err, &se) {
		// Primary result code is the low byte; covers UNIQUE, PRIMARY KEY, etc.
		return se.Code()&0xff == sqlite3.SQLITE_CONSTRAINT
	}
	return false
}

// isUniqueViolation is the package-local alias used by store helpers.
func isUniqueViolation(err error) bool {
	return IsUniqueViolation(err)
}
