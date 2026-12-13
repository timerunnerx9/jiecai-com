package volunteer

import (
	"errors"
	"strings"
	"time"

	"jiecai.com/api/internal/store"
	"jiecai.com/api/internal/validate"
)

var (
	ErrNameRequired            = errors.New("full name required")
	ErrPhoneRequired           = errors.New("phone required")
	ErrStateRequired           = errors.New("state required")
	ErrConfidentialityRequired = errors.New("confidentiality agreement required")
)

type Service struct {
	store *store.Store
}

func NewService(s *store.Store) *Service {
	return &Service{store: s}
}

type SignupInput struct {
	FullName              string   `json:"fullName"`
	Phone                 string   `json:"phone"`
	Email                 string   `json:"email"`
	State                 string   `json:"state"`
	City                  string   `json:"city"`
	Languages             string   `json:"languages"`
	VolunteerLanguages    []string `json:"volunteerLanguages"`
	VolunteerDialects     []string `json:"volunteerDialects"`
	DialectOther          string   `json:"dialectOther"`
	Bio                   string   `json:"bio"`
	AcceptConfidentiality bool     `json:"acceptConfidentiality"`
}

type UpdateLanguagesInput struct {
	VolunteerLanguages []string `json:"volunteerLanguages"`
	VolunteerDialects  []string `json:"volunteerDialects"`
	DialectOther       string   `json:"dialectOther"`
}

func (s *Service) Signup(userID string, in SignupInput) (*store.Volunteer, error) {
	fullName := strings.TrimSpace(in.FullName)
	phone := strings.TrimSpace(in.Phone)
	email := strings.TrimSpace(in.Email)
	city := strings.TrimSpace(in.City)
	state := validate.NormalizeState(in.State)
	if fullName == "" {
		return nil, ErrNameRequired
	}
	if phone == "" {
		return nil, ErrPhoneRequired
	}
	if state == "" {
		return nil, ErrStateRequired
	}
	if err := validate.Name(fullName); err != nil {
		return nil, err
	}
	if err := validate.Phone(phone); err != nil {
		return nil, err
	}
	if err := validate.Email(email); err != nil {
		return nil, err
	}
	if err := validate.City(city); err != nil {
		return nil, err
	}
	if err := validate.State(state); err != nil {
		return nil, err
	}

	langFields, err := ValidateAndNormalizeLanguages(in.VolunteerLanguages, in.VolunteerDialects, in.DialectOther)
	if err != nil {
		return nil, err
	}
	if !in.AcceptConfidentiality {
		return nil, ErrConfidentialityRequired
	}

	v := &store.Volunteer{
		UserID:                    userID,
		FullName:                  fullName,
		Phone:                     phone,
		Email:                     email,
		State:                     state,
		City:                      city,
		Languages:                 FormatLanguagesDisplay(langFields),
		VolunteerLanguages:        langFields.Languages,
		VolunteerDialects:         langFields.Dialects,
		DialectOther:              langFields.DialectOther,
		Bio:                       strings.TrimSpace(in.Bio),
		Status:                    store.VolunteerStatusPending,
		ConfidentialityAcceptedAt: ptrTime(time.Now().UTC()),
		CreatedAt:                 time.Now().UTC(),
	}
	if err := s.store.UpsertVolunteer(v); err != nil {
		return nil, err
	}
	if err := s.store.SetVolunteer(userID, true); err != nil {
		return nil, err
	}
	return v, nil
}

func (s *Service) Get(userID string) (*store.Volunteer, error) {
	return s.store.GetVolunteer(userID)
}

func (s *Service) AcceptConfidentiality(userID string) (*store.Volunteer, error) {
	if err := s.store.SetConfidentialityAccepted(userID, time.Now().UTC()); err != nil {
		return nil, err
	}
	return s.store.GetVolunteer(userID)
}

func ptrTime(t time.Time) *time.Time {
	return &t
}

func (s *Service) List(status string) ([]store.Volunteer, error) {
	return s.store.ListVolunteers(status)
}

func (s *Service) SetStatus(userID, status string) (*store.Volunteer, error) {
	if err := s.store.SetVolunteerStatus(userID, status); err != nil {
		return nil, err
	}
	return s.store.GetVolunteer(userID)
}

func (s *Service) UpdateLanguages(userID string, in UpdateLanguagesInput) (*store.Volunteer, error) {
	existing, err := s.store.GetVolunteer(userID)
	if err != nil {
		return nil, err
	}
	langFields, err := ValidateAndNormalizeLanguages(in.VolunteerLanguages, in.VolunteerDialects, in.DialectOther)
	if err != nil {
		return nil, err
	}
	existing.VolunteerLanguages = langFields.Languages
	existing.VolunteerDialects = langFields.Dialects
	existing.DialectOther = langFields.DialectOther
	existing.Languages = FormatLanguagesDisplay(langFields)
	if err := s.store.UpsertVolunteer(existing); err != nil {
		return nil, err
	}
	return existing, nil
}
