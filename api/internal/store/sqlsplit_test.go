package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSplitSQLKeepsSemicolonInsideComment(t *testing.T) {
	body, err := migrationFS.ReadFile("migrations/001_init.sql")
	if err != nil {
		t.Fatal(err)
	}
	stmts := splitSQL(string(body))
	if len(stmts) != 17 {
		t.Fatalf("001_init.sql: got %d statements, want 17", len(stmts))
	}
	var notes string
	for _, stmt := range stmts {
		if strings.Contains(stmt, "CREATE TABLE IF NOT EXISTS help_requests") {
			notes = stmt
			break
		}
	}
	if notes == "" {
		t.Fatal("help_requests statement missing")
	}
	if !strings.Contains(notes, "legacy; prefer request_notes") {
		t.Fatal("semicolon inside the line comment was treated as a statement break")
	}
	if strings.Contains(notes, "CREATE TABLE IF NOT EXISTS request_notes") {
		t.Fatal("help_requests statement swallowed the next statement")
	}
}

func TestSplitEmbeddedMigrations(t *testing.T) {
	entries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("no embedded migrations")
	}
	for _, e := range entries {
		body, err := migrationFS.ReadFile("migrations/" + e.Name())
		if err != nil {
			t.Fatal(err)
		}
		stmts := splitSQL(string(body))
		if len(stmts) == 0 {
			t.Fatalf("%s produced no statements", e.Name())
		}
		for _, stmt := range stmts {
			if strings.TrimSpace(stmt) == "" {
				t.Fatalf("%s has an empty statement", e.Name())
			}
		}
	}
	feature, err := migrationFS.ReadFile("migrations/002_feature_requests.sql")
	if err != nil {
		t.Fatal(err)
	}
	if got := len(splitSQL(string(feature))); got != 2 {
		t.Fatalf("002_feature_requests.sql: got %d statements, want 2", got)
	}
}

func TestSplitSQLQuotes(t *testing.T) {
	stmts := splitSQL("SELECT 'a;b'; SELECT 2;")
	if len(stmts) != 2 || stmts[0] != "SELECT 'a;b'" || stmts[1] != "SELECT 2" {
		t.Fatalf("got %#v", stmts)
	}
}

func TestSQLitePingAfterMigrate(t *testing.T) {
	s, err := OpenSQLite(filepath.Join(t.TempDir(), "jiecai.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if s.Driver() != driverSQLite {
		t.Fatalf("driver %s", s.Driver())
	}
	if err := s.Ping(); err != nil {
		t.Fatal(err)
	}
}

func TestOpenPostgresEmptyDatabase(t *testing.T) {
	url := strings.TrimSpace(os.Getenv("JIECAI_TEST_DATABASE_URL"))
	if url == "" {
		t.Skip("JIECAI_TEST_DATABASE_URL not set")
	}
	s, err := OpenPostgres(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if s.Driver() != driverPostgres {
		t.Fatalf("driver %s", s.Driver())
	}
	if err := s.Ping(); err != nil {
		t.Fatal(err)
	}
	var applied int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&applied); err != nil {
		t.Fatal(err)
	}
	if applied < 2 {
		t.Fatalf("schema_migrations rows = %d, want at least 2", applied)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	again, err := OpenPostgres(url)
	if err != nil {
		t.Fatalf("second boot: %v", err)
	}
	t.Cleanup(func() { _ = again.Close() })
	if err := again.Ping(); err != nil {
		t.Fatalf("second boot ping: %v", err)
	}
}
