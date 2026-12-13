package auth

import (
	"errors"
	"strings"
	"testing"

	"jiecai.com/api/internal/validate"
)

func TestRegisterValidation(t *testing.T) {
	s := &Service{}

	tests := []struct {
		name    string
		in      RegisterInput
		wantErr error
	}{
		{
			name:    "email or phone required",
			in:      RegisterInput{Password: "12345678"},
			wantErr: ErrEmailOrPhoneRequired,
		},
		{
			name:    "password required",
			in:      RegisterInput{Email: "a@b.com"},
			wantErr: ErrPasswordRequired,
		},
		{
			name:    "password too short",
			in:      RegisterInput{Email: "a@b.com", Password: "1234567"},
			wantErr: validate.ErrPasswordTooShort,
		},
		{
			name:    "invalid email",
			in:      RegisterInput{Email: "not-email", Password: "12345678"},
			wantErr: validate.ErrInvalidEmail,
		},
		{
			name:    "phone too long",
			in:      RegisterInput{Phone: strings.Repeat("1", validate.MaxPhone+1), Password: "12345678"},
			wantErr: validate.ErrPhoneTooLong,
		},
		{
			name:    "name too long",
			in:      RegisterInput{Email: "a@b.com", Password: "12345678", Name: strings.Repeat("n", validate.MaxName+1)},
			wantErr: validate.ErrNameTooLong,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := s.Register(tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestChangePasswordRejectsShortNewPassword(t *testing.T) {
	s := &Service{}
	err := s.ChangePassword("unused", ChangePasswordInput{
		CurrentPassword: "password123",
		NewPassword:     "1234567",
	})
	if !errors.Is(err, validate.ErrPasswordTooShort) {
		t.Fatalf("got %v, want %v", err, validate.ErrPasswordTooShort)
	}
}
