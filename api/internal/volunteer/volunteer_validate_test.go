package volunteer

import (
	"errors"
	"strings"
	"testing"

	"jiecai.com/api/internal/validate"
)

func TestSignupValidation(t *testing.T) {
	s := &Service{}

	tests := []struct {
		name    string
		in      SignupInput
		wantErr error
	}{
		{
			name:    "name required",
			in:      SignupInput{Phone: "555", State: "CA"},
			wantErr: ErrNameRequired,
		},
		{
			name:    "phone required",
			in:      SignupInput{FullName: "A", State: "CA"},
			wantErr: ErrPhoneRequired,
		},
		{
			name:    "state required",
			in:      SignupInput{FullName: "A", Phone: "555"},
			wantErr: ErrStateRequired,
		},
		{
			name:    "invalid state",
			in:      SignupInput{FullName: "A", Phone: "555", State: "California"},
			wantErr: validate.ErrInvalidState,
		},
		{
			name:    "invalid email",
			in:      SignupInput{FullName: "A", Phone: "555", State: "CA", Email: "bad"},
			wantErr: validate.ErrInvalidEmail,
		},
		{
			name:    "name too long",
			in:      SignupInput{FullName: strings.Repeat("名", validate.MaxName+1), Phone: "555", State: "CA"},
			wantErr: validate.ErrNameTooLong,
		},
		{
			name:    "phone too long",
			in:      SignupInput{FullName: "A", Phone: strings.Repeat("1", validate.MaxPhone+1), State: "CA"},
			wantErr: validate.ErrPhoneTooLong,
		},
		{
			name:    "city too long",
			in:      SignupInput{FullName: "A", Phone: "555", State: "CA", City: strings.Repeat("市", validate.MaxCity+1)},
			wantErr: validate.ErrCityTooLong,
		},
		{
			name: "confidentiality required",
			in: SignupInput{
				FullName: "A", Phone: "555", State: "CA",
				VolunteerLanguages: []string{"zh"}, VolunteerDialects: []string{"mandarin"},
			},
			wantErr: ErrConfidentialityRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := s.Signup("user-1", tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got %v, want %v", err, tt.wantErr)
			}
		})
	}
}
