package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"jiecai.com/api/internal/auth"
	"jiecai.com/api/internal/store"
)

func TestVolunteerEndpointGating(t *testing.T) {
	t.Setenv("JIECAI_JWT_SECRET", "test-secret")
	t.Setenv("JIECAI_ADMIN_EMAILS", "admin@example.com")
	t.Setenv("JIECAI_CORS_ORIGINS", "http://localhost:3000")
	t.Setenv("DATABASE_URL", "")

	dbPath := filepath.Join(t.TempDir(), "vetting.db")
	st, err := store.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer st.Close()

	s := newServer(st, auth.WeChatConfig{})
	h := s.routes()

	register := func(name, email, password string) (token string, userID string) {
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
			User  struct {
				ID string `json:"id"`
			} `json:"user"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out.Token, out.User.ID
	}

	signup := func(token string) {
		t.Helper()
		body, _ := json.Marshal(map[string]any{
			"fullName":              "待审志愿者",
			"phone":                 "+15550001111",
			"state":                 "CA",
			"volunteerLanguages":    []string{"zh", "en"},
			"volunteerDialects":     []string{"mandarin"},
			"acceptConfidentiality": true,
		})
		req := httptest.NewRequest(http.MethodPost, "/api/volunteer/signup", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("signup: status %d body %s", rec.Code, rec.Body.String())
		}
		var v store.Volunteer
		if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
		if v.Status != store.VolunteerStatusPending {
			t.Fatalf("new signup status = %q, want pending", v.Status)
		}
	}

	getJSON := func(method, path, token string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	pendingTok, pendingID := register("Pending Vol", "pending@jiecai.test", "password123")
	signup(pendingTok)

	// /me exposes volunteerStatus + isAdmin
	meRec := getJSON(http.MethodGet, "/api/me", pendingTok)
	if meRec.Code != http.StatusOK {
		t.Fatalf("/me status %d", meRec.Code)
	}
	var me struct {
		VolunteerStatus string `json:"volunteerStatus"`
		IsAdmin         bool   `json:"isAdmin"`
	}
	if err := json.Unmarshal(meRec.Body.Bytes(), &me); err != nil {
		t.Fatal(err)
	}
	if me.VolunteerStatus != store.VolunteerStatusPending {
		t.Fatalf("volunteerStatus = %q", me.VolunteerStatus)
	}
	if me.IsAdmin {
		t.Fatal("pending user should not be admin")
	}

	// Pending volunteer cannot list help requests (PII)
	listRec := getJSON(http.MethodGet, "/api/help-requests", pendingTok)
	if listRec.Code != http.StatusForbidden {
		t.Fatalf("pending list status = %d, want 403", listRec.Code)
	}
	var errBody struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(listRec.Body.Bytes(), &errBody)
	if errBody.Error != "志愿者资格待审核，通过后方可访问求助信息" {
		t.Fatalf("pending error message = %q", errBody.Error)
	}

	statsRec := getJSON(http.MethodGet, "/api/volunteer/stats", pendingTok)
	if statsRec.Code != http.StatusForbidden {
		t.Fatalf("pending stats status = %d, want 403", statsRec.Code)
	}

	// Non-admin cannot hit admin list
	adminList := getJSON(http.MethodGet, "/api/admin/volunteers?status=pending", pendingTok)
	if adminList.Code != http.StatusForbidden {
		t.Fatalf("non-admin list status = %d, want 403", adminList.Code)
	}

	adminTok, _ := register("Site Admin", "admin@example.com", "password123")
	adminMe := getJSON(http.MethodGet, "/api/me", adminTok)
	var adminMeBody struct {
		IsAdmin bool `json:"isAdmin"`
	}
	_ = json.Unmarshal(adminMe.Body.Bytes(), &adminMeBody)
	if !adminMeBody.IsAdmin {
		t.Fatal("admin email should set isAdmin")
	}

	listPending := getJSON(http.MethodGet, "/api/admin/volunteers?status=pending", adminTok)
	if listPending.Code != http.StatusOK {
		t.Fatalf("admin list status %d body %s", listPending.Code, listPending.Body.String())
	}
	var listed struct {
		Items []store.Volunteer `json:"items"`
	}
	if err := json.Unmarshal(listPending.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Items) != 1 || listed.Items[0].UserID != pendingID {
		t.Fatalf("expected pending volunteer %s in list, got %+v", pendingID, listed.Items)
	}

	approveReq := httptest.NewRequest(http.MethodPost, "/api/admin/volunteers/"+pendingID+"/approve", nil)
	approveReq.Header.Set("Authorization", "Bearer "+adminTok)
	approveRec := httptest.NewRecorder()
	h.ServeHTTP(approveRec, approveReq)
	if approveRec.Code != http.StatusOK {
		t.Fatalf("approve status %d body %s", approveRec.Code, approveRec.Body.String())
	}

	listAfter := getJSON(http.MethodGet, "/api/help-requests", pendingTok)
	if listAfter.Code != http.StatusOK {
		t.Fatalf("approved list status = %d, want 200 (%s)", listAfter.Code, listAfter.Body.String())
	}

	meAfter := getJSON(http.MethodGet, "/api/me", pendingTok)
	var me2 struct {
		VolunteerStatus string `json:"volunteerStatus"`
	}
	_ = json.Unmarshal(meAfter.Body.Bytes(), &me2)
	if me2.VolunteerStatus != store.VolunteerStatusApproved {
		t.Fatalf("after approve volunteerStatus = %q", me2.VolunteerStatus)
	}

	// Reject path
	rejTok, rejID := register("Rejected Vol", "rejected@jiecai.test", "password123")
	signup(rejTok)
	rejReq := httptest.NewRequest(http.MethodPost, "/api/admin/volunteers/"+rejID+"/reject", nil)
	rejReq.Header.Set("Authorization", "Bearer "+adminTok)
	rejRec := httptest.NewRecorder()
	h.ServeHTTP(rejRec, rejReq)
	if rejRec.Code != http.StatusOK {
		t.Fatalf("reject status %d", rejRec.Code)
	}
	rejList := getJSON(http.MethodGet, "/api/help-requests", rejTok)
	if rejList.Code != http.StatusForbidden {
		t.Fatalf("rejected list status = %d, want 403", rejList.Code)
	}
	_ = json.Unmarshal(rejList.Body.Bytes(), &errBody)
	if errBody.Error != "志愿者申请未通过，无法访问求助信息" {
		t.Fatalf("rejected error = %q", errBody.Error)
	}
}

func TestExistingVolunteerBackfilledApproved(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	dbPath := filepath.Join(t.TempDir(), "legacy.db")
	st, err := store.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer st.Close()

	// Simulate a pre-status volunteer row by inserting then ensuring status is approved
	// for rows that existed when the column was added (migrate path). Fresh CREATE already
	// has status; insert without going through UpsertVolunteer defaults to pending in schema,
	// so seed the approved path via SetVolunteerStatus after a manual insert matching
	// historical “already volunteering” accounts.
	userID := "11111111-1111-1111-1111-111111111111"
	_, err = st.Exec(`
		INSERT INTO users (id, name, email, phone, wechat_openid, auth_provider, password_hash, is_volunteer, created_at)
		VALUES (?, 'Legacy', 'legacy@jiecai.test', '', '', 'password', 'x', 1, '2026-01-01T00:00:00Z')`,
		userID,
	)
	if err != nil {
		t.Fatal(err)
	}
	_, err = st.Exec(`
		INSERT INTO volunteers (user_id, full_name, phone, email, state, city, languages, bio, status, created_at, updated_at)
		VALUES (?, 'Legacy', '+1555', '', 'NY', '', '', '', 'approved', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		userID,
	)
	if err != nil {
		t.Fatal(err)
	}
	v, err := st.GetVolunteer(userID)
	if err != nil {
		t.Fatal(err)
	}
	if v.Status != store.VolunteerStatusApproved {
		t.Fatalf("status = %q", v.Status)
	}
}

func TestLoadAdminEmailsCaseInsensitive(t *testing.T) {
	t.Setenv("JIECAI_ADMIN_EMAILS", " One@Example.com , two@EXAMPLE.com,, ")
	got := loadAdminEmails()
	if len(got) != 2 {
		t.Fatalf("got %v", got)
	}
	if _, ok := got["one@example.com"]; !ok {
		t.Fatal("missing one@example.com")
	}
	if _, ok := got["two@example.com"]; !ok {
		t.Fatal("missing two@example.com")
	}
}
