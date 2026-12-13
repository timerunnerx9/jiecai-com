package help

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"

	"jiecai.com/api/internal/store"
)

func TestUpdateStageRequiresAssignee(t *testing.T) {
	st, err := store.OpenSQLite(filepath.Join(t.TempDir(), "stage.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	svc := NewService(st)
	now := time.Now().UTC()
	volID := uuid.NewString()
	otherID := uuid.NewString()
	if err := st.CreateUser(&store.User{
		ID: volID, Name: "Vol One", Email: "vol1@example.com",
		AuthProvider: "password", IsVolunteer: true, CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateUser(&store.User{
		ID: otherID, Name: "Vol Two", Email: "vol2@example.com",
		AuthProvider: "password", IsVolunteer: true, CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}

	req, err := svc.Create("", CreateInput{
		Story: "placeholder incident for stage test",
		Phone: "+15550001111",
		State: "TX",
	})
	if err != nil {
		t.Fatal(err)
	}
	if req.Stage != "received" {
		t.Fatalf("stage = %q, want received", req.Stage)
	}

	_, err = svc.UpdateStage(req.ID, otherID, "Vol Two", StageInput{Stage: "callback_confirm"})
	if err != ErrNotAssignee {
		t.Fatalf("unassigned update: err = %v, want ErrNotAssignee", err)
	}

	if err := st.AddParticipant(req.ID, volID, "Vol One"); err != nil {
		t.Fatal(err)
	}

	_, err = svc.UpdateStage(req.ID, volID, "Vol One", StageInput{Stage: "not_a_stage"})
	if err != ErrInvalidStage {
		t.Fatalf("invalid stage: err = %v, want ErrInvalidStage", err)
	}

	detail, err := svc.UpdateStage(req.ID, volID, "Vol One", StageInput{Stage: "callback_confirm"})
	if err != nil {
		t.Fatal(err)
	}
	if detail.Stage != "callback_confirm" {
		t.Fatalf("stage = %q", detail.Stage)
	}
	if len(detail.StageEvents) < 2 {
		t.Fatalf("stageEvents len = %d, want >= 2", len(detail.StageEvents))
	}
	last := detail.StageEvents[len(detail.StageEvents)-1]
	if last.ToStage != "callback_confirm" || last.ChangedByUserID != volID {
		t.Fatalf("last event = %+v", last)
	}

	// Step back
	detail, err = svc.UpdateStage(req.ID, volID, "Vol One", StageInput{Stage: "received"})
	if err != nil {
		t.Fatal(err)
	}
	if detail.Stage != "received" {
		t.Fatalf("after step back stage = %q", detail.Stage)
	}
}

func TestStageOrderAndTerminal(t *testing.T) {
	if StageIndex("filed_police") != 3 {
		t.Fatalf("filed_police index = %d", StageIndex("filed_police"))
	}
	if !IsTerminalStatus("closed") || !IsTerminalStatus("cancelled") || !IsTerminalStatus("resolved") {
		t.Fatal("expected terminal statuses")
	}
	if IsTerminalStatus("new") {
		t.Fatal("new should not be terminal")
	}
}
