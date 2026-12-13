package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	chimw "github.com/go-chi/chi/v5/middleware"
)

func TestLimitByClientIPReturns429(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	h := chimw.ClientIPFromRemoteAddr(limitByClientIP(2, time.Minute)(ok))

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
		req.RemoteAddr = "203.0.113.10:12345"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d: status = %d", i+1, rec.Code)
		}
	}

	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
	req.RemoteAddr = "203.0.113.10:12345"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", rec.Code)
	}
	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["error"] == "" {
		t.Fatalf("expected JSON error body, got %#v", body)
	}

	// A different IP still gets through.
	other := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
	other.RemoteAddr = "203.0.113.20:12345"
	otherRec := httptest.NewRecorder()
	h.ServeHTTP(otherRec, other)
	if otherRec.Code != http.StatusOK {
		t.Fatalf("other IP status = %d", otherRec.Code)
	}
}

func TestLimitByClientIPSeparateLimiters(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	login := chimw.ClientIPFromRemoteAddr(limitByClientIP(1, time.Minute)(ok))
	register := chimw.ClientIPFromRemoteAddr(limitByClientIP(1, time.Minute)(ok))

	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.RemoteAddr = "198.51.100.1:1"
	loginRec := httptest.NewRecorder()
	login.ServeHTTP(loginRec, req)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("login first = %d", loginRec.Code)
	}

	// Exhausting login must not exhaust register (separate limiter instances).
	regReq := httptest.NewRequest(http.MethodPost, "/", nil)
	regReq.RemoteAddr = "198.51.100.1:1"
	regRec := httptest.NewRecorder()
	register.ServeHTTP(regRec, regReq)
	if regRec.Code != http.StatusOK {
		t.Fatalf("register should still allow, got %d", regRec.Code)
	}
}
