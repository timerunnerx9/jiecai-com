package volunteer

import (
	"errors"
	"strings"
	"time"

	"jiecai.com/api/internal/store"
)

var (
	ErrNameRequired  = errors.New("full name required")
	ErrPhoneRequired = errors.New("phone required")
	ErrStateRequired = errors.New("state required")
)

type Service struct {
	store *store.Store
}

func NewService(s *store.Store) *Service {
	return &Service{store: s}
}

type SignupInput struct {
	FullName  string `json:"fullName"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
	State     string `json:"state"`
	City      string `json:"city"`
	Languages string `json:"languages"`
	Bio       string `json:"bio"`
}

func (s *Service) Signup(userID string, in SignupInput) (*store.Volunteer, error) {
	fullName := strings.TrimSpace(in.FullName)
	phone := strings.TrimSpace(in.Phone)
	state := strings.ToUpper(strings.TrimSpace(in.State))
	if fullName == "" {
		return nil, ErrNameRequired
	}
	if phone == "" {
		return nil, ErrPhoneRequired
	}
	if state == "" {
		return nil, ErrStateRequired
	}

	v := &store.Volunteer{
		UserID:    userID,
		FullName:  fullName,
		Phone:     phone,
		Email:     strings.TrimSpace(in.Email),
		State:     state,
		City:      strings.TrimSpace(in.City),
		Languages: strings.TrimSpace(in.Languages),
		Bio:       strings.TrimSpace(in.Bio),
		Status:    store.VolunteerStatusPending,
		CreatedAt: time.Now().UTC(),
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

func (s *Service) List(status string) ([]store.Volunteer, error) {
	return s.store.ListVolunteers(status)
}

func (s *Service) SetStatus(userID, status string) (*store.Volunteer, error) {
	if err := s.store.SetVolunteerStatus(userID, status); err != nil {
		return nil, err
	}
	return s.store.GetVolunteer(userID)
}
