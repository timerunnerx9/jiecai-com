package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"jiecai.com/api/internal/auth"
	"jiecai.com/api/internal/help"
	"jiecai.com/api/internal/store"
	"jiecai.com/api/internal/volunteer"
)

func newLanguagesTestServer(t *testing.T) (*server, http.Handler) {
	t.Helper()
	t.Setenv("JIECAI_JWT_SECRET", "test-secret-languages")
	t.Setenv("JIECAI_ADMIN_EMAILS", "admin@example.com")
	t.Setenv("DATABASE_URL", "")

	dir := t.TempDir()
	st, err := store.OpenSQLite(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	s := &server{
		auth:      auth.NewService(st),
		help:      help.NewService(st),
		volunteer: volunteer.NewService(st),
		store:     st,
		admins:    loadAdminEmails(),
	}
	return s, s.routes()
}

func TestVolunteerLanguagesSignupAndPatch(t *testing.T) {
	_, h := newLanguagesTestServer(t)

	register := func(name, email, password string) string {
		t.Helper()
		body, _ := json.Marshal(map[string]string{
			"name":     name,
			"email":    email,
			"password": password,
		})
		req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("register %s: status %d body %s", email, rec.Code, rec.Body.String())
		}
		var out struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out.Token
	}

	token := register("Lang Tester", "lang@example.com", "password123")

	body := map[string]any{
		"fullName":              "Lang Tester",
		"phone":                 "+15550001111",
		"state":                 "CA",
		"volunteerLanguages":    []string{"zh", "en"},
		"volunteerDialects":     []string{"mandarin", "other"},
		"dialectOther":          "  吴语 ",
		"acceptConfidentiality": true,
	}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/volunteer/signup", bytes.NewReader(raw))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("signup status %d body %s", rec.Code, rec.Body.String())
	}
	var created store.Volunteer
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(created.VolunteerLanguages) != 2 || created.DialectOther != "吴语" {
		t.Fatalf("created: %#v", created)
	}
	if created.Languages == "" ||
		!strings.Contains(created.Languages, "中文/Chinese") ||
		!strings.Contains(created.Languages, "英语/English") ||
		!strings.Contains(created.Languages, "吴语") {
		t.Fatalf("display languages: %q", created.Languages)
	}

	// Reject missing dialect when zh selected.
	bad := map[string]any{
		"volunteerLanguages": []string{"zh"},
		"volunteerDialects":  []string{},
	}
	raw, _ = json.Marshal(bad)
	req = httptest.NewRequest(http.MethodPatch, "/api/volunteer/me", bytes.NewReader(raw))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing dialect, got %d %s", rec.Code, rec.Body.String())
	}

	// Patch to English-only clears dialects.
	okPatch := map[string]any{
		"volunteerLanguages": []string{"en"},
		"volunteerDialects":  []string{"mandarin"},
		"dialectOther":       "ignored",
	}
	raw, _ = json.Marshal(okPatch)
	req = httptest.NewRequest(http.MethodPatch, "/api/volunteer/me", bytes.NewReader(raw))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch status %d body %s", rec.Code, rec.Body.String())
	}
	var updated store.Volunteer
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode patch: %v", err)
	}
	if len(updated.VolunteerLanguages) != 1 || updated.VolunteerLanguages[0] != "en" {
		t.Fatalf("langs: %#v", updated.VolunteerLanguages)
	}
	if len(updated.VolunteerDialects) != 0 || updated.DialectOther != "" {
		t.Fatalf("dialects should clear: %#v", updated)
	}

	adminTok := register("Admin", "admin@example.com", "password123")
	req = httptest.NewRequest(http.MethodGet, "/api/admin/volunteers", nil)
	req.Header.Set("Authorization", "Bearer "+adminTok)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin list %d %s", rec.Code, rec.Body.String())
	}
	var list struct {
		Items []store.Volunteer `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(list.Items) != 1 {
		t.Fatalf("want 1 volunteer, got %d", len(list.Items))
	}

	meReq := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	meReq.Header.Set("Authorization", "Bearer "+adminTok)
	meRec := httptest.NewRecorder()
	h.ServeHTTP(meRec, meReq)
	if meRec.Code != http.StatusOK {
		t.Fatalf("/me %d", meRec.Code)
	}
	var me struct {
		User struct {
			IsAdmin bool `json:"isAdmin"`
		} `json:"user"`
	}
	if err := json.Unmarshal(meRec.Body.Bytes(), &me); err != nil {
		t.Fatal(err)
	}
	if !me.User.IsAdmin {
		t.Fatal("admin@example.com should be isAdmin")
	}
}
