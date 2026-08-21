package service

import (
	"testing"

	"github.com/zhanglei10281852-gif/campus-agent-lab-go/internal/repository"
)

func TestAuditQueriesDoNotSharePageMetadata(t *testing.T) {
	f := newServiceFixture(t)
	ctx := f.as(f.agent_developer)
	first, err := f.services.Query.Audit(ctx, repository.AuditFilter{Page: repository.PageRequest{Limit: 50}})
	if err != nil || len(first.Items) == 0 {
		t.Fatalf("first audit page=%+v error=%v", first, err)
	}
	first.Items[0].Metadata["local_mark"] = "reviewed-on-screen"
	second, err := f.services.Query.Audit(ctx, repository.AuditFilter{Page: repository.PageRequest{Limit: 50}})
	if err != nil {
		t.Fatal(err)
	}
	if second.Items[0].Metadata["local_mark"] != "" {
		t.Fatalf("local mark leaked: %v", second.Items[0].Metadata)
	}
}
