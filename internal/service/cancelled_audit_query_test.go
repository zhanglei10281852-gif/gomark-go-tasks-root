package service

import (
	"context"
	"testing"

	"github.com/zhanglei10281852-gif/campus-agent-lab-go/internal/repository"
)

func TestCancelledAuditQueryReturnsNoPage(t *testing.T) {
	f := newServiceFixture(t)
	ctx, cancel := context.WithCancel(f.as(f.agent_developer))
	cancel()
	page, err := f.services.Query.Audit(ctx, repository.AuditFilter{Page: repository.PageRequest{Limit: 50}})
	if err == nil || len(page.Items) != 0 {
		t.Fatalf("cancelled audit returned page=%+v error=%v", page, err)
	}
}
