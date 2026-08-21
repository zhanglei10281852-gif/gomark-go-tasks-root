package service

import (
	"errors"
	"testing"

	"github.com/zhanglei10281852-gif/campus-agent-lab-go/internal/domain"
)

func TestApprovalRejectsDifferentToolOperator(t *testing.T) {
	f := newServiceFixture(t)
	run := f.planAndStart(t, "RUN-OWNER")
	task, err := f.services.Approval.CreateApprovalTask(f.as(f.tool_operator), CreateApprovalTaskInput{ExecutionRequestID: run.ID, RequesterID: f.agent_developer.UserID, ReviewerID: f.tool_operator.UserID, ReviewQueue: "Queue A"})
	if err != nil {
		t.Fatal(err)
	}
	other := domain.Principal{UserID: "other-tool-operator", Role: domain.RoleToolOperator}
	if _, err := f.services.Approval.ResolveApprovalTask(f.as(other), task.ID, true, "not assigned"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("different operator error = %v", err)
	}
	stored, err := f.services.Approval.ResolveApprovalTask(f.as(f.tool_operator), task.ID, true, "assigned operator")
	if err != nil || stored.Status != domain.ApprovalTaskAccepted {
		t.Fatalf("assigned resolution=%+v error=%v", stored, err)
	}
}
