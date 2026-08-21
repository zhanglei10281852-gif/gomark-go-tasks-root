package service

import (
	"context"
	"testing"
	"time"

	"github.com/zhanglei10281852-gif/campus-agent-lab-go/internal/domain"
	"github.com/zhanglei10281852-gif/campus-agent-lab-go/internal/repository"
)

func TestCancelledVerificationDoesNotAdvanceRegisteredRevision(t *testing.T) {
	f := newServiceFixture(t)
	registered, err := f.services.Catalog.RegisterToolRevision(f.as(f.agent_developer), domain.ToolRevision{WorkspaceID: f.workspace.ID, RequesterZoneID: f.origin.ID, VersionTag: "CANCEL-VERIFY", ProtocolFamily: "tool-use", OperationCount: 2, RequestedUnits: 10, ExpiresAt: f.clock.Now().Add(24 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(f.as(f.agent_developer))
	cancel()
	if _, err := f.services.Catalog.VerifyToolRevision(ctx, registered.ID); err == nil {
		t.Fatal("cancelled verification succeeded")
	}
	var stored domain.ToolRevision
	if err := f.store.Read(f.ctx, func(reader repository.Reader) error {
		var readErr error
		stored, readErr = reader.GetToolRevision(f.ctx, registered.ID)
		return readErr
	}); err != nil {
		t.Fatal(err)
	}
	if stored.State != domain.ToolRevisionRegistered {
		t.Fatalf("state = %s", stored.State)
	}
}
