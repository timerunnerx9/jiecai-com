package auth_test

import (
	"path/filepath"
	"testing"

	"jiecai.com/api/internal/auth"
	"jiecai.com/api/internal/store"
)

func TestUpdateProfileAndPassword(t *testing.T) {
	dir := t.TempDir()
	st, err := store.OpenSQLite(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer st.Close()

	svc := auth.NewService(st)
	reg, err := svc.Register(auth.RegisterInput{
		Name:     "测试用户",
		Email:    "User@Example.COM",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if reg.User.Email != "user@example.com" {
		t.Fatalf("email not lowercased: %q", reg.User.Email)
	}
	if reg.User.Locale != "zh" {
		t.Fatalf("locale: %q", reg.User.Locale)
	}

	_, err = svc.Register(auth.RegisterInput{
		Name:     "Other",
		Email:    "other@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("register other: %v", err)
	}

	_, err = svc.UpdateProfile(reg.User.ID, auth.UpdateProfileInput{
		Name:   "新名字",
		Email:  "OTHER@example.com",
		Phone:  "555-0100",
		Locale: "en",
	})
	if err == nil {
		t.Fatal("expected email conflict")
	}
	if err != auth.ErrConflict {
		t.Fatalf("want ErrConflict, got %v", err)
	}

	out, err := svc.UpdateProfile(reg.User.ID, auth.UpdateProfileInput{
		Name:   "新名字",
		Email:  "Fresh@Example.com",
		Phone:  "555-0100",
		Locale: "en",
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if out.Name != "新名字" || out.Email != "fresh@example.com" || out.Phone != "555-0100" || out.Locale != "en" {
		t.Fatalf("unexpected profile: %+v", out)
	}

	if err := svc.ChangePassword(reg.User.ID, auth.ChangePasswordInput{
		CurrentPassword: "password123",
		NewPassword:     "newpass99",
	}); err != nil {
		t.Fatalf("change password: %v", err)
	}
	if _, err := svc.Login(auth.LoginInput{Email: "fresh@example.com", Password: "newpass99"}); err != nil {
		t.Fatalf("login after change: %v", err)
	}
}
