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

func TestDemoAuthEnabled(t *testing.T) {
	cases := []struct {
		env  string
		want bool
	}{
		{"", false},
		{"0", false},
		{"false", false},
		{"no", false},
		{"off", false},
		{"1", true},
		{"true", true},
		{"TRUE", true},
		{"yes", true},
		{"on", true},
		{" On ", true},
	}
	for _, tc := range cases {
		t.Run(tc.env, func(t *testing.T) {
			t.Setenv("JIECAI_ENABLE_DEMO_AUTH", tc.env)
			if got := demoAuthEnabled(); got != tc.want {
				t.Fatalf("demoAuthEnabled(%q)=%v want %v", tc.env, got, tc.want)
			}
		})
	}
}

func testServer(t *testing.T) *server {
	t.Helper()
	st, err := store.OpenSQLite(filepath.Join(t.TempDir(), "demo.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	t.Setenv("WECHAT_APP_ID", "")
	t.Setenv("WECHAT_APP_SECRET", "")
	return &server{
		auth:   auth.NewService(st),
		wechat: auth.NewWeChatOAuth(auth.LoadWeChatConfig()),
		store:  st,
	}
}

func TestDemoAuthEndpointsGated(t *testing.T) {
	s := testServer(t)

	t.Run("status default off", func(t *testing.T) {
		t.Setenv("JIECAI_ENABLE_DEMO_AUTH", "")
		req := httptest.NewRequest(http.MethodGet, "/api/auth/demo-status", nil)
		rec := httptest.NewRecorder()
		s.handleDemoStatus(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
		var body map[string]any
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["enabled"] != false {
			t.Fatalf("enabled=%v", body["enabled"])
		}
	})

	t.Run("google forbidden when off", func(t *testing.T) {
		t.Setenv("JIECAI_ENABLE_DEMO_AUTH", "")
		req := httptest.NewRequest(
			http.MethodPost,
			"/api/auth/google",
			bytes.NewBufferString(`{"name":"Demo","email":"demo@example.com"}`),
		)
		rec := httptest.NewRecorder()
		s.handleGoogle(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
	})

	t.Run("wechat demo forbidden when off", func(t *testing.T) {
		t.Setenv("JIECAI_ENABLE_DEMO_AUTH", "")
		req := httptest.NewRequest(
			http.MethodPost,
			"/api/auth/wechat",
			bytes.NewBufferString(`{"name":"Demo","openId":"wx-demo-user"}`),
		)
		rec := httptest.NewRecorder()
		s.handleWeChatDemo(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
	})

	t.Run("google ok when on", func(t *testing.T) {
		t.Setenv("JIECAI_ENABLE_DEMO_AUTH", "1")
		req := httptest.NewRequest(
			http.MethodPost,
			"/api/auth/google",
			bytes.NewBufferString(`{"name":"Demo","email":"demo@example.com"}`),
		)
		rec := httptest.NewRecorder()
		s.handleGoogle(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
		var body map[string]any
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["token"] == nil || body["token"] == "" {
			t.Fatalf("missing token: %v", body)
		}
	})

	t.Run("wechat demo ok when on", func(t *testing.T) {
		t.Setenv("JIECAI_ENABLE_DEMO_AUTH", "true")
		req := httptest.NewRequest(
			http.MethodPost,
			"/api/auth/wechat",
			bytes.NewBufferString(`{"name":"Demo","openId":"wx-demo-user"}`),
		)
		rec := httptest.NewRecorder()
		s.handleWeChatDemo(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
	})

	t.Run("wechat status disabled when demo off", func(t *testing.T) {
		t.Setenv("JIECAI_ENABLE_DEMO_AUTH", "")
		req := httptest.NewRequest(http.MethodGet, "/api/auth/wechat/status", nil)
		rec := httptest.NewRecorder()
		s.handleWeChatStatus(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
		var body map[string]any
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["enabled"] != false || body["mode"] != "demo" {
			t.Fatalf("body=%v", body)
		}
	})
}
