package main

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"jiecai.com/api/internal/auth"
	"jiecai.com/api/internal/help"
	"jiecai.com/api/internal/store"
)

func (s *server) isAdminUser(u *store.User) bool {
	if u == nil {
		return false
	}
	return s.isAdminEmail(u.Email)
}

func (s *server) hasConfidentiality(u *store.User) bool {
	if u == nil {
		return false
	}
	if s.isAdminUser(u) {
		return true
	}
	v, err := s.store.GetVolunteer(u.ID)
	if err != nil || v == nil || v.ConfidentialityAcceptedAt == nil {
		return false
	}
	return true
}

func (s *server) logPIIView(volunteerUserID, helpRequestID string) {
	_ = s.store.CreatePIIAccessLog(&store.PIIAccessLog{
		ID:              uuid.NewString(),
		VolunteerUserID: volunteerUserID,
		HelpRequestID:   helpRequestID,
		Action:          "view",
		CreatedAt:       time.Now().UTC(),
	})
}

func (s *server) presentHelpList(res *store.HelpListResult, viewer *store.User) *store.HelpListResult {
	if res == nil {
		return res
	}
	if s.isAdminUser(viewer) {
		return res
	}
	for i := range res.Items {
		help.MaskHelpRequest(&res.Items[i])
	}
	return res
}

func (s *server) presentHelpDetail(item *help.Detail, viewer *store.User) *help.Detail {
	if item == nil || viewer == nil {
		return item
	}
	if s.isAdminUser(viewer) {
		s.logPIIView(viewer.ID, item.ID)
		return item
	}
	ok, err := s.store.IsParticipant(item.ID, viewer.ID)
	if err == nil && ok {
		s.logPIIView(viewer.ID, item.ID)
		return item
	}
	help.MaskDetail(item)
	return item
}

func (s *server) handleAcceptConfidentiality(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFromContext(r.Context())
	v, err := s.volunteer.AcceptConfidentiality(u.ID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "尚未完成志愿者注册")
			return
		}
		writeError(w, http.StatusInternalServerError, "提交失败")
		return
	}
	writeJSON(w, http.StatusOK, v)
}
