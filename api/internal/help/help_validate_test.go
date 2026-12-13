package help

import (
	"errors"
	"strings"
	"testing"

	"jiecai.com/api/internal/validate"
)

func TestCreateValidation(t *testing.T) {
	s := &Service{} // store unused when validation fails first

	tests := []struct {
		name    string
		in      CreateInput
		wantErr error
	}{
		{
			name:    "story required",
			in:      CreateInput{Phone: "555"},
			wantErr: ErrStoryRequired,
		},
		{
			name:    "phone required",
			in:      CreateInput{Story: "help"},
			wantErr: ErrPhoneRequired,
		},
		{
			name:    "consent required",
			in:      CreateInput{Story: "help", Phone: "555", SubmitterRole: "self"},
			wantErr: ErrConsentRequired,
		},
		{
			name:    "submitter role required",
			in:      CreateInput{Story: "help", Phone: "555", ConsentAge: true, ConsentContact: true, ConsentTruth: true},
			wantErr: ErrSubmitterRoleRequired,
		},
		{
			name: "invalid state returns validation error",
			in: CreateInput{
				Story: "help", Phone: "555", State: "California",
				ConsentAge: true, ConsentContact: true, ConsentTruth: true, SubmitterRole: "self",
			},
			wantErr: validate.ErrInvalidState,
		},
		{
			name: "XX state",
			in: CreateInput{
				Story: "help", Phone: "555", State: "XX",
				ConsentAge: true, ConsentContact: true, ConsentTruth: true, SubmitterRole: "self",
			},
			wantErr: validate.ErrInvalidState,
		},
		{
			name: "invalid email",
			in: CreateInput{
				Story: "help", Phone: "555", Email: "nope",
				ConsentAge: true, ConsentContact: true, ConsentTruth: true, SubmitterRole: "self",
			},
			wantErr: validate.ErrInvalidEmail,
		},
		{
			name: "phone too long",
			in: CreateInput{
				Story: "help", Phone: strings.Repeat("1", validate.MaxPhone+1),
				ConsentAge: true, ConsentContact: true, ConsentTruth: true, SubmitterRole: "self",
			},
			wantErr: validate.ErrPhoneTooLong,
		},
		{
			name: "city too long",
			in: CreateInput{
				Story: "help", Phone: "555", City: strings.Repeat("c", validate.MaxCity+1),
				ConsentAge: true, ConsentContact: true, ConsentTruth: true, SubmitterRole: "self",
			},
			wantErr: validate.ErrCityTooLong,
		},
		{
			name: "name too long",
			in: CreateInput{
				Story: "help", Phone: "555", ContactName: strings.Repeat("n", validate.MaxName+1),
				ConsentAge: true, ConsentContact: true, ConsentTruth: true, SubmitterRole: "self",
			},
			wantErr: validate.ErrNameTooLong,
		},
		{
			name: "empty state ok (optional)",
			in:   CreateInput{Story: "help", Phone: "555", State: ""},
			// would hit nil store — skip by checking only that State() would pass
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantErr == nil {
				// Optional empty state: only assert validate.State accepts it.
				if err := validate.State(tt.in.State); err != nil {
					t.Fatal(err)
				}
				return
			}
			_, err := s.Create("", tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got %v, want %v", err, tt.wantErr)
			}
		})
	}
}
