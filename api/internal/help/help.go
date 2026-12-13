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
	ErrStoryRequired           = errors.New("story required")
	ErrPhoneRequired           = errors.New("phone required")
	ErrInvalidStatus           = errors.New("invalid status")
	ErrInvalidStage            = errors.New("invalid stage")
	ErrNoteRequired            = errors.New("note required")
	ErrNotAssignee             = errors.New("not an assignee")
	ErrNotVolunteer            = errors.New("not a volunteer")
	ErrConsentRequired         = errors.New("consent required")
	ErrSubmitterRoleRequired   = errors.New("submitter role required")
	ErrFilingNoteRequired      = errors.New("filing confirmation note required")
	ErrConfidentialityRequired = errors.New("confidentiality agreement required")
)

var allowedStatuses = map[string]bool{
	"new":         true,
	"contacted":   true,
	"in_progress": true,
	"resolved":    true,
	"closed":      true,
	"cancelled":   true,
}

type Service struct {
	store *store.Store
}

func NewService(s *store.Store) *Service {
	return &Service{store: s}
}

type CreateInput struct {
	Story          string `json:"story"`
	Phone          string `json:"phone"`
	Email          string `json:"email"`
	ContactName    string `json:"contactName"`
	State          string `json:"state"`
	City           string `json:"city"`
	ConsentAge     bool   `json:"consentAge"`
	ConsentContact bool   `json:"consentContact"`
	ConsentTruth   bool   `json:"consentTruth"`
	SubmitterRole  string `json:"submitterRole"`
}

type Detail struct {
	store.HelpRequest
	Notes        []store.RequestNote `json:"notes"`
	Participants []store.Participant `json:"participants"`
	StageEvents  []store.StageEvent  `json:"stageEvents"`
}

// ListItem is a help request with stage history for stepper timestamps.
type ListItem struct {
	store.HelpRequest
	StageEvents []store.StageEvent `json:"stageEvents"`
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
	if !in.ConsentAge || !in.ConsentContact || !in.ConsentTruth {
		return nil, ErrConsentRequired
	}
	role := strings.ToLower(strings.TrimSpace(in.SubmitterRole))
	if role != "self" && role != "authorized" {
		return nil, ErrSubmitterRoleRequired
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
	consentAt := now
	r := &store.HelpRequest{
		ID:               id,
		ShortID:          store.ShortIDFromUUID(id),
		UserID:           userID,
		Story:            story,
		Phone:            phone,
		Email:            email,
		ContactName:      contactName,
		State:            state,
		City:             city,
		Status:           "new",
		Stage:            "received",
		ConsentAgeAt:     &consentAt,
		ConsentContactAt: &consentAt,
		ConsentTruthAt:   &consentAt,
		SubmitterRole:    role,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := s.store.CreateHelpRequest(r); err != nil {
		return nil, err
	}
	_ = s.store.CreateStageEvent(&store.StageEvent{
		ID:            uuid.NewString(),
		HelpRequestID: r.ID,
		FromStage:     "",
		ToStage:       "received",
		CreatedAt:     now,
	})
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

// ListMine returns help requests created by the given user (requester lookup),
// including stageEvents for stepper timestamps.
func (s *Service) ListMine(userID string, page, pageSize int) (*MineListResult, error) {
	userID = strings.TrimSpace(userID)
	empty := &MineListResult{Items: []ListItem{}, Total: 0, Page: 1, Pages: 1}
	if userID == "" {
		return empty, nil
	}
	res, err := s.List(store.HelpListFilter{
		UserID:   userID,
		Sort:     "newest",
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(res.Items))
	for i := range res.Items {
		ids[i] = res.Items[i].ID
	}
	eventsByID, err := s.store.ListStageEventsForRequests(ids)
	if err != nil {
		return nil, err
	}
	items := make([]ListItem, 0, len(res.Items))
	for _, r := range res.Items {
		ev := eventsByID[r.ID]
		if ev == nil {
			ev = []store.StageEvent{}
		}
		items = append(items, ListItem{HelpRequest: r, StageEvents: ev})
	}
	return &MineListResult{
		Items: items,
		Total: res.Total,
		Page:  res.Page,
		Pages: res.Pages,
	}, nil
}

type MineListResult struct {
	Items []ListItem `json:"items"`
	Total int        `json:"total"`
	Page  int        `json:"page"`
	Pages int        `json:"pages"`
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
	events, err := s.store.ListStageEvents(r.ID)
	if err != nil {
		return nil, err
	}
	return &Detail{HelpRequest: *r, Notes: notes, Participants: parts, StageEvents: events}, nil
}

type UpdateInput struct {
	Status string `json:"status"`
}

func (s *Service) UpdateStatus(id, volunteerUserID string, in UpdateInput, isAdmin bool) (*Detail, error) {
	status := strings.TrimSpace(in.Status)
	if status == "" || !allowedStatuses[status] {
		return nil, ErrInvalidStatus
	}
	r, err := s.store.GetHelpRequest(id)
	if err != nil {
		return nil, err
	}
	if !isAdmin {
		ok, err := s.store.IsParticipant(r.ID, volunteerUserID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrNotAssignee
		}
	}
	if err := s.store.UpdateHelpRequestStatus(r.ID, status); err != nil {
		return nil, err
	}
	return s.GetDetail(r.ID)
}

type StageInput struct {
	Stage              string `json:"stage"`
	ConfirmationNote   string `json:"confirmationNote"`
	PoliceReportNumber string `json:"policeReportNumber"`
}

// UpdateStage moves the progress stage. Caller must be an assigned volunteer or admin.
func (s *Service) UpdateStage(id, volunteerUserID, volunteerName string, in StageInput, isAdmin bool) (*Detail, error) {
	stage := strings.TrimSpace(in.Stage)
	if stage == "" || !allowedStages[stage] {
		return nil, ErrInvalidStage
	}
	volunteerUserID = strings.TrimSpace(volunteerUserID)
	if volunteerUserID == "" {
		return nil, ErrNotVolunteer
	}
	r, err := s.store.GetHelpRequest(id)
	if err != nil {
		return nil, err
	}
	if !isAdmin {
		ok, err := s.store.IsParticipant(r.ID, volunteerUserID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrNotAssignee
		}
	}
	from := r.Stage
	if strings.TrimSpace(from) == "" {
		from = "received"
	}
	if from == stage {
		return s.GetDetail(r.ID)
	}
	note := strings.TrimSpace(in.ConfirmationNote)
	reportNo := strings.TrimSpace(in.PoliceReportNumber)
	if stage == "filed_police" && from != "filed_police" && note == "" {
		return nil, ErrFilingNoteRequired
	}
	if err := s.store.UpdateHelpRequestStage(r.ID, stage); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(volunteerName)
	if name == "" {
		name = "志愿者"
	}
	if err := s.store.CreateStageEvent(&store.StageEvent{
		ID:                 uuid.NewString(),
		HelpRequestID:      r.ID,
		FromStage:          from,
		ToStage:            stage,
		ChangedByUserID:    volunteerUserID,
		ChangedByName:      name,
		Note:               note,
		PoliceReportNumber: reportNo,
		CreatedAt:          time.Now().UTC(),
	}); err != nil {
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
