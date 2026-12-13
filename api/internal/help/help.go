package help

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"jiecai.com/api/internal/store"
)

var (
	ErrStoryRequired = errors.New("story required")
	ErrPhoneRequired = errors.New("phone required")
	ErrInvalidStatus = errors.New("invalid status")
)

var allowedStatuses = map[string]bool{
	"new":         true,
	"contacted":   true,
	"in_progress": true,
	"resolved":    true,
}

type Service struct {
	store *store.Store
}

func NewService(s *store.Store) *Service {
	return &Service{store: s}
}

type CreateInput struct {
	Story       string `json:"story"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	ContactName string `json:"contactName"`
}

func (s *Service) Create(userID string, in CreateInput) (*store.HelpRequest, error) {
	story := strings.TrimSpace(in.Story)
	phone := strings.TrimSpace(in.Phone)
	if story == "" {
		return nil, ErrStoryRequired
	}
	if phone == "" {
		return nil, ErrPhoneRequired
	}

	now := time.Now().UTC()
	r := &store.HelpRequest{
		ID:          uuid.NewString(),
		UserID:      userID,
		Story:       story,
		Phone:       phone,
		Email:       strings.TrimSpace(in.Email),
		ContactName: strings.TrimSpace(in.ContactName),
		Status:      "new",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateHelpRequest(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) List() ([]store.HelpRequest, error) {
	items, err := s.store.ListHelpRequests()
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []store.HelpRequest{}
	}
	return items, nil
}

func (s *Service) Get(id string) (*store.HelpRequest, error) {
	return s.store.GetHelpRequest(id)
}

type UpdateInput struct {
	Status string `json:"status"`
	Notes  string `json:"notes"`
}

func (s *Service) Update(id string, in UpdateInput) (*store.HelpRequest, error) {
	status := strings.TrimSpace(in.Status)
	if status == "" || !allowedStatuses[status] {
		return nil, ErrInvalidStatus
	}
	if err := s.store.UpdateHelpRequestStatus(id, status, strings.TrimSpace(in.Notes)); err != nil {
		return nil, err
	}
	return s.store.GetHelpRequest(id)
}
