package store

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	_ "modernc.org/sqlite"
)

func TestIsUniqueViolation(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "plain UNIQUE string", err: errors.New("UNIQUE constraint failed"), want: false},
		{name: "wrapped UNIQUE string", err: fmt.Errorf("create: %w", errors.New("UNIQUE")), want: false},
		{
			name: "postgres SQLSTATE 23505",
			err:  &pgconn.PgError{Code: "23505", Message: "duplicate key value violates unique constraint"},
			want: true,
		},
		{
			name: "postgres wrapped 23505",
			err:  fmt.Errorf("insert: %w", &pgconn.PgError{Code: "23505", Message: "duplicate key"}),
			want: true,
		},
		{
			name: "postgres other SQLSTATE",
			err:  &pgconn.PgError{Code: "23503", Message: "foreign key"},
			want: false,
		},
		{
			name: "sqlite unique constraint",
			err:  sqliteUniqueViolation(t),
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsUniqueViolation(tt.err); got != tt.want {
				t.Fatalf("IsUniqueViolation(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

func sqliteUniqueViolation(t *testing.T) error {
	t.Helper()
	db, err := sql.Open("sqlite", "file:unique-violation-test?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`CREATE TABLE t (email TEXT NOT NULL UNIQUE)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO t (email) VALUES ('a@b.com')`); err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO t (email) VALUES ('a@b.com')`)
	if err == nil {
		t.Fatal("expected unique violation from sqlite")
	}
	return err
}
