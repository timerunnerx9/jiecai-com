package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"jiecai.com/api/internal/auth"
	"jiecai.com/api/internal/help"
	"jiecai.com/api/internal/store"
	"jiecai.com/api/internal/volunteer"
)

func newLegalTestServer(t *testing.T) (*server, http.Handler) {
	t.Helper()
	t.Setenv("JIECAI_JWT_SECRET", "test-secret-legal")
	t.Setenv("JIECAI_ADMIN_EMAILS", "admin@example.com")
	t.Setenv("DATABASE_URL", "")
	st, err := store.OpenSQLite(filepath.Join(t.TempDir(), "legal.db"))
	if err != nil {
		t.Fatal(err)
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

func registerLegal(t *testing.T, h http.Handler, name, email string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"name": name, "email": email, "password": "password123"})
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register %s: %d %s", email, rec.Code, rec.Body.String())
	}
	var out struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out.Token
}

func doJSON(t *testing.T, h http.Handler, method, path, token string, payload any) *httptest.ResponseRecorder {
	t.Helper()
	var rdr *bytes.Reader
	if payload != nil {
		raw, _ := json.Marshal(payload)
		rdr = bytes.NewReader(raw)
	} else {
		rdr = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, rdr)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCreateHelpRequiresConsent(t *testing.T) {
	_, h := newLegalTestServer(t)
	rec := doJSON(t, h, http.MethodPost, "/api/help-requests", "", map[string]any{
		"story": "yesterday near Times Square I was assaulted",
		"phone": "+15550001111",
		"state": "NY",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "同意") {
		t.Fatalf("error = %s", rec.Body.String())
	}

	rec = doJSON(t, h, http.MethodPost, "/api/help-requests", "", map[string]any{
		"story":          "yesterday near Times Square I was assaulted",
		"phone":          "+15550001111",
		"state":          "NY",
		"consentAge":     true,
		"consentContact": true,
		"consentTruth":   true,
		"submitterRole":  "self",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("created status %d body %s", rec.Code, rec.Body.String())
	}
	var req store.HelpRequest
	if err := json.Unmarshal(rec.Body.Bytes(), &req); err != nil {
		t.Fatal(err)
	}
	if req.SubmitterRole != "self" || req.ConsentAgeAt == nil || req.ConsentContactAt == nil || req.ConsentTruthAt == nil {
		t.Fatalf("consent fields missing: %+v", req)
	}
}

func TestVolunteerPIIScopedToParticipants(t *testing.T) {
	s, h := newLegalTestServer(t)
	adminTok := registerLegal(t, h, "Admin", "admin@example.com")
	volTok := registerLegal(t, h, "Vol", "vol@example.com")
	otherTok := registerLegal(t, h, "Other", "other@example.com")

	signupBody := map[string]any{
		"fullName": "Vol User", "phone": "+15550002222", "state": "NY",
		"volunteerLanguages": []string{"zh"}, "volunteerDialects": []string{"mandarin"},
		"acceptConfidentiality": true,
	}
	if rec := doJSON(t, h, http.MethodPost, "/api/volunteer/signup", volTok, signupBody); rec.Code != http.StatusCreated {
		t.Fatalf("vol signup %d %s", rec.Code, rec.Body.String())
	}
	signupBody["fullName"] = "Other User"
	if rec := doJSON(t, h, http.MethodPost, "/api/volunteer/signup", otherTok, signupBody); rec.Code != http.StatusCreated {
		t.Fatalf("other signup %d %s", rec.Code, rec.Body.String())
	}

	volID := volunteerUserID(t, s, "vol@example.com")
	otherID := volunteerUserID(t, s, "other@example.com")
	if rec := doJSON(t, h, http.MethodPost, "/api/admin/volunteers/"+volID+"/approve", adminTok, map[string]any{}); rec.Code != http.StatusOK {
		t.Fatalf("approve vol %d %s", rec.Code, rec.Body.String())
	}
	if rec := doJSON(t, h, http.MethodPost, "/api/admin/volunteers/"+otherID+"/approve", adminTok, map[string]any{}); rec.Code != http.StatusOK {
		t.Fatalf("approve other %d %s", rec.Code, rec.Body.String())
	}

	created := doJSON(t, h, http.MethodPost, "/api/help-requests", "", map[string]any{
		"story":          "I was robbed on the Q train near Canal Street last night and need help reporting to NYPD with a Chinese interpreter because I cannot explain what happened in English",
		"phone":          "+15559876543",
		"email":          "victim@example.com",
		"contactName":    "李四",
		"state":          "NY",
		"consentAge":     true,
		"consentContact": true,
		"consentTruth":   true,
		"submitterRole":  "authorized",
	})
	if created.Code != http.StatusCreated {
		t.Fatalf("create help %d %s", created.Code, created.Body.String())
	}
	var helpReq store.HelpRequest
	if err := json.Unmarshal(created.Body.Bytes(), &helpReq); err != nil {
		t.Fatal(err)
	}

	list := doJSON(t, h, http.MethodGet, "/api/help-requests", volTok, nil)
	if list.Code != http.StatusOK {
		t.Fatalf("list %d %s", list.Code, list.Body.String())
	}
	var listed store.HelpListResult
	if err := json.Unmarshal(list.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Items) != 1 || !listed.Items[0].PIIMasked {
		t.Fatalf("list should be masked: %+v", listed.Items)
	}
	if listed.Items[0].Phone != "***6543" {
		t.Fatalf("masked phone = %q", listed.Items[0].Phone)
	}
	if listed.Items[0].Email != "v***@example.com" {
		t.Fatalf("masked email = %q", listed.Items[0].Email)
	}
	if !strings.HasSuffix(listed.Items[0].Story, "…") {
		t.Fatalf("open list should summarize the story: %q", listed.Items[0].Story)
	}

	detail := doJSON(t, h, http.MethodGet, "/api/help-requests/"+helpReq.ID, volTok, nil)
	if detail.Code != http.StatusOK {
		t.Fatalf("detail %d %s", detail.Code, detail.Body.String())
	}
	var masked help.Detail
	if err := json.Unmarshal(detail.Body.Bytes(), &masked); err != nil {
		t.Fatal(err)
	}
	if !masked.PIIMasked || masked.Phone == "+15559876543" {
		t.Fatalf("unjoined detail should be masked: %+v", masked.HelpRequest)
	}

	patch := doJSON(t, h, http.MethodPatch, "/api/help-requests/"+helpReq.ID, volTok, map[string]string{"status": "contacted"})
	if patch.Code != http.StatusForbidden {
		t.Fatalf("unjoined patch %d %s", patch.Code, patch.Body.String())
	}

	join := doJSON(t, h, http.MethodPost, "/api/help-requests/"+helpReq.ID+"/join", volTok, map[string]any{})
	if join.Code != http.StatusOK {
		t.Fatalf("join %d %s", join.Code, join.Body.String())
	}
	var full help.Detail
	if err := json.Unmarshal(join.Body.Bytes(), &full); err != nil {
		t.Fatal(err)
	}
	if full.PIIMasked || full.Phone != "+15559876543" || full.Email != "victim@example.com" {
		t.Fatalf("joined should be full PII: %+v", full.HelpRequest)
	}

	n, err := s.store.CountPIIAccessLogs(helpReq.ID, volID)
	if err != nil {
		t.Fatal(err)
	}
	if n < 1 {
		t.Fatalf("expected PII access log, got %d", n)
	}

	otherDetail := doJSON(t, h, http.MethodGet, "/api/help-requests/"+helpReq.ID, otherTok, nil)
	var other help.Detail
	if err := json.Unmarshal(otherDetail.Body.Bytes(), &other); err != nil {
		t.Fatal(err)
	}
	if !other.PIIMasked {
		t.Fatal("other volunteer should still see masked detail")
	}

	adminDetail := doJSON(t, h, http.MethodGet, "/api/help-requests/"+helpReq.ID, adminTok, nil)
	if adminDetail.Code != http.StatusOK {
		t.Fatalf("admin detail %d %s", adminDetail.Code, adminDetail.Body.String())
	}
	var admin help.Detail
	if err := json.Unmarshal(adminDetail.Body.Bytes(), &admin); err != nil {
		t.Fatal(err)
	}
	if admin.PIIMasked || admin.Phone != "+15559876543" {
		t.Fatalf("admin should see full PII: %+v", admin.HelpRequest)
	}
}

func TestExistingVolunteerMustAcceptConfidentiality(t *testing.T) {
	s, h := newLegalTestServer(t)
	adminTok := registerLegal(t, h, "Admin", "admin@example.com")
	volTok := registerLegal(t, h, "Vol", "vol2@example.com")
	signupBody := map[string]any{
		"fullName": "Vol Two", "phone": "+15550003333", "state": "NY",
		"volunteerLanguages":    []string{"en"},
		"acceptConfidentiality": true,
	}
	if rec := doJSON(t, h, http.MethodPost, "/api/volunteer/signup", volTok, signupBody); rec.Code != http.StatusCreated {
		t.Fatalf("signup %d %s", rec.Code, rec.Body.String())
	}
	volID := volunteerUserID(t, s, "vol2@example.com")
	if rec := doJSON(t, h, http.MethodPost, "/api/admin/volunteers/"+volID+"/approve", adminTok, map[string]any{}); rec.Code != http.StatusOK {
		t.Fatalf("approve %d", rec.Code)
	}
	if _, err := s.store.Exec(`UPDATE volunteers SET confidentiality_accepted_at = '' WHERE user_id = ?`, volID); err != nil {
		t.Fatal(err)
	}
	list := doJSON(t, h, http.MethodGet, "/api/help-requests", volTok, nil)
	if list.Code != http.StatusForbidden {
		t.Fatalf("without agreement status %d %s", list.Code, list.Body.String())
	}
	accept := doJSON(t, h, http.MethodPost, "/api/volunteer/me/confidentiality", volTok, map[string]any{})
	if accept.Code != http.StatusOK {
		t.Fatalf("accept %d %s", accept.Code, accept.Body.String())
	}
	list = doJSON(t, h, http.MethodGet, "/api/help-requests", volTok, nil)
	if list.Code != http.StatusOK {
		t.Fatalf("after accept %d %s", list.Code, list.Body.String())
	}
}

func volunteerUserID(t *testing.T, s *server, email string) string {
	t.Helper()
	u, err := s.store.GetUserByEmail(email)
	if err != nil {
		t.Fatal(err)
	}
	return u.ID
}

func TestCreateConsentPersistsTimestamp(t *testing.T) {
	before := time.Now().UTC().Add(-time.Minute)
	svc := help.NewService(mustSQLite(t))
	req, err := svc.Create("", help.CreateInput{
		Story: "help needed", Phone: "+15550001111", State: "NY",
		ConsentAge: true, ConsentContact: true, ConsentTruth: true, SubmitterRole: "authorized",
	})
	if err != nil {
		t.Fatal(err)
	}
	if req.SubmitterRole != "authorized" {
		t.Fatalf("role = %q", req.SubmitterRole)
	}
	if req.ConsentAgeAt == nil || req.ConsentAgeAt.Before(before) {
		t.Fatalf("consent timestamp = %v", req.ConsentAgeAt)
	}
}

func mustSQLite(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.OpenSQLite(filepath.Join(t.TempDir(), uuid.NewString()+".db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}
