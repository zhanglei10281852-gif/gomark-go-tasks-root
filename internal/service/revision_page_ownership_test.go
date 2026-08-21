package service

import (
	"testing"

	"github.com/zhanglei10281852-gif/campus-agent-lab-go/internal/repository"
)

func TestToolRevisionQueriesReturnIndependentPages(t *testing.T) {
	f := newServiceFixture(t)
	ctx := f.as(f.agent_developer)
	first, err := f.services.Query.ToolRevisions(ctx, repository.ToolRevisionFilter{Page: repository.PageRequest{Limit: 20}})
	if err != nil || len(first.Items) == 0 {
		t.Fatalf("first page=%+v error=%v", first, err)
	}
	original := first.Items[0].VersionTag
	first.Items[0].VersionTag = "LOCAL-DISPLAY"
	second, err := f.services.Query.ToolRevisions(ctx, repository.ToolRevisionFilter{Page: repository.PageRequest{Limit: 20}})
	if err != nil {
		t.Fatal(err)
	}
	if second.Items[0].VersionTag != original {
		t.Fatalf("second page inherited %q", second.Items[0].VersionTag)
	}
	stored, err := f.services.Query.ToolRevisions(ctx, repository.ToolRevisionFilter{Page: repository.PageRequest{Limit: 20}})
	if err != nil || stored.Items[0].VersionTag != original {
		t.Fatalf("stored view=%+v error=%v", stored.Items, err)
	}
}
