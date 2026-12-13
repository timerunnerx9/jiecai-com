package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRegisterPasswordMinimum(t *testing.T) {
	s := testServer(t)
	h := s.routes()

	post := func(password string) *httptest.ResponseRecorder {
		t.Helper()
		body, _ := json.Marshal(map[string]string{
			"name":     "Tester",
			"email":    "newuser@example.com",
			"password": password,
		})
		req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	rec := post("1234567")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("7-char password: status %d body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "8") {
		t.Fatalf("expected 8-char minimum in error, got %s", rec.Body.String())
	}

	rec = post("12345678")
	if rec.Code != http.StatusCreated {
		t.Fatalf("8-char password: status %d body %s", rec.Code, rec.Body.String())
	}
}
