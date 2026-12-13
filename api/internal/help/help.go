package help

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"jiecai.com/api/internal/store"
	"jiecai.com/api/internal/validate"
)

var (
	ErrStoryRequired = errors.New("story required")
	ErrPhoneRequired = errors.New("phone required")
	ErrInvalidStatus = errors.New("invalid status")
	ErrNoteRequired  = errors.New("note required")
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
	State       string `json:"state"`
	City        string `json:"city"`
}

type Detail struct {
	store.HelpRequest
	Notes        []store.RequestNote  `json:"notes"`
	Participants []store.Participant  `json:"participants"`
}

func daysOpen(created time.Time) int {
	d := int(time.Since(created).Hours() / 24)
	if d < 0 {
		return 0
	}
	return d
}

func withDays(r *store.HelpRequest) *store.HelpRequest {
	if r == nil {
		return nil
	}
	r.DaysOpen = daysOpen(r.CreatedAt)
	return r
}

func (s *Service) Create(userID string, in CreateInput) (*store.HelpRequest, error) {
	story := strings.TrimSpace(in.Story)
	phone := strings.TrimSpace(in.Phone)
	email := strings.TrimSpace(in.Email)
	contactName := strings.TrimSpace(in.ContactName)
	city := strings.TrimSpace(in.City)
	state := validate.NormalizeState(in.State)
	if story == "" {
		return nil, ErrStoryRequired
	}
	if phone == "" {
		return nil, ErrPhoneRequired
	}
	if err := validate.Phone(phone); err != nil {
		return nil, err
	}
	if err := validate.Email(email); err != nil {
		return nil, err
	}
	if err := validate.Name(contactName); err != nil {
		return nil, err
	}
	if err := validate.City(city); err != nil {
		return nil, err
	}
	if err := validate.State(state); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	id := uuid.NewString()
	r := &store.HelpRequest{
		ID:          id,
		ShortID:     store.ShortIDFromUUID(id),
		UserID:      userID,
		Story:       story,
		Phone:       phone,
		Email:       email,
		ContactName: contactName,
		State:       state,
		City:        city,
		Status:      "new",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateHelpRequest(r); err != nil {
		return nil, err
	}
	return withDays(r), nil
}

func (s *Service) List(f store.HelpListFilter) (*store.HelpListResult, error) {
	res, err := s.store.QueryHelpRequests(f)
	if err != nil {
		return nil, err
	}
	for i := range res.Items {
		res.Items[i].DaysOpen = daysOpen(res.Items[i].CreatedAt)
	}
	return res, nil
}

// ListMine returns help requests created by the given user (requester lookup).
func (s *Service) ListMine(userID string, page, pageSize int) (*store.HelpListResult, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return &store.HelpListResult{Items: []store.HelpRequest{}, Total: 0, Page: 1, Pages: 1}, nil
	}
	return s.List(store.HelpListFilter{
		UserID:   userID,
		Sort:     "newest",
		Page:     page,
		PageSize: pageSize,
	})
}

func (s *Service) GetDetail(id string) (*Detail, error) {
	r, err := s.store.GetHelpRequest(id)
	if err != nil {
		return nil, err
	}
	withDays(r)
	notes, err := s.store.ListRequestNotes(r.ID)
	if err != nil {
		return nil, err
	}
	parts, err := s.store.ListParticipants(r.ID)
	if err != nil {
		return nil, err
	}
	return &Detail{HelpRequest: *r, Notes: notes, Participants: parts}, nil
}

type UpdateInput struct {
	Status string `json:"status"`
}

func (s *Service) UpdateStatus(id string, in UpdateInput) (*Detail, error) {
	status := strings.TrimSpace(in.Status)
	if status == "" || !allowedStatuses[status] {
		return nil, ErrInvalidStatus
	}
	r, err := s.store.GetHelpRequest(id)
	if err != nil {
		return nil, err
	}
	if err := s.store.UpdateHelpRequestStatus(r.ID, status); err != nil {
		return nil, err
	}
	return s.GetDetail(r.ID)
}

type NoteInput struct {
	Body string `json:"body"`
}

func (s *Service) AddNote(helpID, volunteerUserID, volunteerName string, in NoteInput) (*Detail, error) {
	body := strings.TrimSpace(in.Body)
	if body == "" {
		return nil, ErrNoteRequired
	}
	r, err := s.store.GetHelpRequest(helpID)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(volunteerName)
	if name == "" {
		name = "志愿者"
	}
	if err := s.store.AddParticipant(r.ID, volunteerUserID, name); err != nil {
		return nil, err
	}
	note := &store.RequestNote{
		ID:              uuid.NewString(),
		HelpRequestID:   r.ID,
		VolunteerUserID: volunteerUserID,
		VolunteerName:   name,
		Body:            body,
		CreatedAt:       time.Now().UTC(),
	}
	if err := s.store.CreateRequestNote(note); err != nil {
		return nil, err
	}
	return s.GetDetail(r.ID)
}

func (s *Service) Join(helpID, volunteerUserID, volunteerName string) (*Detail, error) {
	r, err := s.store.GetHelpRequest(helpID)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(volunteerName)
	if name == "" {
		name = "志愿者"
	}
	if err := s.store.AddParticipant(r.ID, volunteerUserID, name); err != nil {
		return nil, err
	}
	return s.GetDetail(r.ID)
}

func (s *Service) Stats(volunteerUserID string) (*store.VolunteerStats, error) {
	return s.store.GetVolunteerStats(volunteerUserID)
}
