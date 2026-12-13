package store

import (
	"path/filepath"
	"testing"
	"time"
)

func TestEmailCaseInsensitive(t *testing.T) {
	dir := t.TempDir()
	st, err := OpenSQLite(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer st.Close()

	u := &User{
		ID:           "user-1",
		Name:         "Test",
		Email:        "  Mixed.Case@Example.COM ",
		AuthProvider: "password",
		PasswordHash: "hash",
		CreatedAt:    time.Now().UTC(),
	}
	if err := st.CreateUser(u); err != nil {
		t.Fatalf("create: %v", err)
	}
	if u.Email != "mixed.case@example.com" {
		t.Fatalf("write normalize: got %q", u.Email)
	}

	got, err := st.GetUserByEmail("MIXED.CASE@example.com")
	if err != nil {
		t.Fatalf("get by mixed case: %v", err)
	}
	if got.ID != u.ID || got.Email != "mixed.case@example.com" {
		t.Fatalf("unexpected user: %+v", got)
	}

	dup := &User{
		ID:           "user-2",
		Name:         "Dup",
		Email:        "mixed.case@EXAMPLE.com",
		AuthProvider: "password",
		PasswordHash: "hash",
		CreatedAt:    time.Now().UTC(),
	}
	if err := st.CreateUser(dup); err == nil {
		t.Fatal("expected unique conflict for case-variant email")
	}
}
