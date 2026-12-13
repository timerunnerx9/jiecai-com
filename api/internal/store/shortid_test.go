package store

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestShortIDFromUUIDLength(t *testing.T) {
	id := "abcdef12-3456-7890-abcd-ef1234567890"
	got := ShortIDFromUUID(id)
	if got != "JC-ABCDEF" {
		t.Fatalf("ShortIDFromUUID = %q, want JC-ABCDEF", got)
	}
	if got := shortIDFromUUID(id, 7); got != "JC-ABCDEF1" {
		t.Fatalf("len 7 = %q", got)
	}
	if got := shortIDFromUUID(id, 8); got != "JC-ABCDEF12" {
		t.Fatalf("len 8 = %q", got)
	}
}

func TestCreateHelpRequestRetriesShortIDOnCollision(t *testing.T) {
	s, err := OpenSQLite(filepath.Join(t.TempDir(), "shortid.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })

	now := time.Now().UTC()
	// First six hex digits collide; seventh differs.
	first := &HelpRequest{
		ID:        "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
		Story:     "first",
		Phone:     "111",
		Status:    "new",
		CreatedAt: now,
		UpdatedAt: now,
		ShortID:   "JC-AAAAAA", // force the 6-char prefix into the unique index
	}
	if _, err := s.db.Exec(s.rebind(
		`INSERT INTO help_requests (id, user_id, story, phone, email, contact_name, status, state, city, notes, created_at, updated_at, short_id)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		first.ID, "", first.Story, first.Phone, "", "", first.Status, "", "", "",
		s.timeArg(first.CreatedAt), s.timeArg(first.UpdatedAt), first.ShortID,
	); err != nil {
		t.Fatal(err)
	}

	second := &HelpRequest{
		ID:        "aaaaaa0b-bbbb-bbbb-bbbb-bbbbbbbbbbbb",
		Story:     "second",
		Phone:     "222",
		Status:    "new",
		CreatedAt: now,
		UpdatedAt: now,
	}
	if ShortIDFromUUID(second.ID) != "JC-AAAAAA" {
		t.Fatalf("setup: second default short id = %q, want JC-AAAAAA", ShortIDFromUUID(second.ID))
	}
	if err := s.CreateHelpRequest(second); err != nil {
		t.Fatalf("CreateHelpRequest: %v", err)
	}
	if second.ShortID != "JC-AAAAAA0" {
		t.Fatalf("after collision ShortID = %q, want JC-AAAAAA0 (7 hex)", second.ShortID)
	}

	got, err := s.GetHelpRequest(second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ShortID != "JC-AAAAAA0" {
		t.Fatalf("stored ShortID = %q", got.ShortID)
	}
}

func TestCreateHelpRequestExhaustsShortIDLengths(t *testing.T) {
	s, err := OpenSQLite(filepath.Join(t.TempDir(), "shortid-exhaust.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })

	now := time.Now().UTC()
	id := "deadbeef-dead-beef-dead-beefdeadbeef"
	for n := shortIDMinHex; n <= shortIDMaxHex; n++ {
		blocker := &HelpRequest{
			ID:        shortIDFromUUID(id, n) + "-blocker",
			Story:     "block",
			Phone:     "000",
			Status:    "new",
			CreatedAt: now,
			UpdatedAt: now,
			ShortID:   shortIDFromUUID(id, n),
		}
		if _, err := s.db.Exec(s.rebind(
			`INSERT INTO help_requests (id, user_id, story, phone, email, contact_name, status, state, city, notes, created_at, updated_at, short_id)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
			blocker.ID, "", blocker.Story, blocker.Phone, "", "", blocker.Status, "", "", "",
			s.timeArg(blocker.CreatedAt), s.timeArg(blocker.UpdatedAt), blocker.ShortID,
		); err != nil {
			t.Fatal(err)
		}
	}

	r := &HelpRequest{
		ID:        id,
		Story:     "target",
		Phone:     "999",
		Status:    "new",
		CreatedAt: now,
		UpdatedAt: now,
	}
	err = s.CreateHelpRequest(r)
	if err == nil {
		t.Fatal("expected short_id collision exhaustion")
	}
	if !strings.Contains(err.Error(), "short_id collision exhausted") {
		t.Fatalf("unexpected error: %v", err)
	}
}
