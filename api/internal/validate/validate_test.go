package validate

import (
	"errors"
	"strings"
	"testing"
)

func TestPassword(t *testing.T) {
	tests := []struct {
		name    string
		pw      string
		wantErr error
	}{
		{name: "ok min length", pw: "12345678"},
		{name: "ok longer", pw: "password123"},
		{name: "too short 6", pw: "123456", wantErr: ErrPasswordTooShort},
		{name: "too short 7", pw: "1234567", wantErr: ErrPasswordTooShort},
		{name: "too short", pw: "12345", wantErr: ErrPasswordTooShort},
		{name: "empty", pw: "", wantErr: ErrPasswordTooShort},
		{name: "unicode counted", pw: "密码一二三四", wantErr: ErrPasswordTooShort},
		{name: "unicode ok", pw: "密码一二三四五六"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Password(tt.pw)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Password(%q) = %v, want %v", tt.pw, err, tt.wantErr)
			}
		})
	}
}

func TestEmail(t *testing.T) {
	tests := []struct {
		name    string
		email   string
		wantErr error
	}{
		{name: "empty optional", email: ""},
		{name: "valid", email: "user@jiecai.test"},
		{name: "valid plus", email: "a+b@example.com"},
		{name: "no at", email: "not-an-email", wantErr: ErrInvalidEmail},
		{name: "spaces", email: "a @b.com", wantErr: ErrInvalidEmail},
		{name: "display name rejected", email: "Name <a@b.com>", wantErr: ErrInvalidEmail},
		{name: "too long", email: strings.Repeat("a", 250) + "@x.com", wantErr: ErrEmailTooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Email(tt.email)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Email(%q) = %v, want %v", tt.email, err, tt.wantErr)
			}
		})
	}
}

func TestNamePhoneCityLength(t *testing.T) {
	tests := []struct {
		name    string
		fn      func(string) error
		value   string
		wantErr error
	}{
		{name: "name ok", fn: Name, value: "梁杰财"},
		{name: "name empty", fn: Name, value: ""},
		{name: "name too long", fn: Name, value: strings.Repeat("名", MaxName+1), wantErr: ErrNameTooLong},
		{name: "phone ok", fn: Phone, value: "+1-555-0100"},
		{name: "phone too long", fn: Phone, value: strings.Repeat("1", MaxPhone+1), wantErr: ErrPhoneTooLong},
		{name: "city ok", fn: City, value: "San Francisco"},
		{name: "city too long", fn: City, value: strings.Repeat("市", MaxCity+1), wantErr: ErrCityTooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.fn(tt.value)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestState(t *testing.T) {
	tests := []struct {
		name    string
		state   string
		wantErr error
	}{
		{name: "empty optional", state: ""},
		{name: "CA", state: "CA"},
		{name: "lowercase", state: "ny"},
		{name: "trimmed", state: "  TX  "},
		{name: "DC allowed", state: "DC"},
		{name: "invalid XX", state: "XX", wantErr: ErrInvalidState},
		{name: "too long", state: "California", wantErr: ErrInvalidState},
		{name: "one letter", state: "C", wantErr: ErrInvalidState},
		{name: "numeric", state: "12", wantErr: ErrInvalidState},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := State(tt.state)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("State(%q) = %v, want %v", tt.state, err, tt.wantErr)
			}
		})
	}
}

func TestRequireState(t *testing.T) {
	tests := []struct {
		name    string
		state   string
		wantErr error
	}{
		{name: "empty required", state: "", wantErr: ErrInvalidState},
		{name: "valid", state: "wa"},
		{name: "invalid", state: "ZZ", wantErr: ErrInvalidState},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := RequireState(tt.state)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("RequireState(%q) = %v, want %v", tt.state, err, tt.wantErr)
			}
		})
	}
}

func TestNormalizeState(t *testing.T) {
	if got := NormalizeState(" ca "); got != "CA" {
		t.Fatalf("got %q", got)
	}
}

func TestIsUSStateCount(t *testing.T) {
	if len(usStates) != 51 {
		t.Fatalf("expected 50 states + DC = 51, got %d", len(usStates))
	}
}
