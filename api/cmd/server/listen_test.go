package main

import "testing"

func TestListenAddr(t *testing.T) {
	t.Setenv("JIECAI_ADDR", "")
	t.Setenv("PORT", "")
	if got := listenAddr(); got != ":8080" {
		t.Fatalf("default = %q", got)
	}

	t.Setenv("PORT", "10000")
	if got := listenAddr(); got != ":10000" {
		t.Fatalf("PORT = %q", got)
	}

	t.Setenv("PORT", ":9090")
	if got := listenAddr(); got != ":9090" {
		t.Fatalf("PORT with colon = %q", got)
	}

	t.Setenv("JIECAI_ADDR", ":8080")
	t.Setenv("PORT", "10000")
	if got := listenAddr(); got != ":8080" {
		t.Fatalf("JIECAI_ADDR should win, got %q", got)
	}
}

func TestAllowedOriginsDefaultIncludesVercel(t *testing.T) {
	t.Setenv("JIECAI_CORS_ORIGINS", "")
	got := allowedOrigins()
	want := []string{
		"http://localhost:3000",
		"http://127.0.0.1:3000",
		"https://jiecai-com.vercel.app",
	}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
}

func TestAllowedOriginsFromEnv(t *testing.T) {
	t.Setenv("JIECAI_CORS_ORIGINS", " https://jiecai-com.vercel.app/ , http://localhost:3000 ")
	got := allowedOrigins()
	if len(got) != 2 || got[0] != "https://jiecai-com.vercel.app" || got[1] != "http://localhost:3000" {
		t.Fatalf("got %v", got)
	}
}

func TestRequirePostgresOnRender(t *testing.T) {
	t.Setenv("RENDER", "")
	t.Setenv("DATABASE_URL", "")
	if err := requirePostgresOnRender(); err != nil {
		t.Fatal(err)
	}

	t.Setenv("RENDER", "true")
	if err := requirePostgresOnRender(); err == nil {
		t.Fatal("expected DATABASE_URL to be required on Render")
	}

	t.Setenv("DATABASE_URL", "postgres://example.invalid/jiecai?sslmode=require")
	if err := requirePostgresOnRender(); err != nil {
		t.Fatal(err)
	}
}
