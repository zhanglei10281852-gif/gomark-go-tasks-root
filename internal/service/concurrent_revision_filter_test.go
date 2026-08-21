package service

import (
	"sync"
	"testing"

	"github.com/zhanglei10281852-gif/campus-agent-lab-go/internal/domain"
	"github.com/zhanglei10281852-gif/campus-agent-lab-go/internal/repository"
)

func TestConcurrentToolRevisionFiltersRemainIndependent(t *testing.T) {
	f := newServiceFixture(t)
	ctx := f.as(f.agent_developer)
	states := []domain.ToolRevisionState{domain.ToolRevisionVerified, domain.ToolRevisionRegistered}
	start := make(chan struct{})
	var ready sync.WaitGroup
	var done sync.WaitGroup
	errs := make(chan error, 20)
	ready.Add(20)
	done.Add(20)
	for index := 0; index < 20; index++ {
		state := states[index%len(states)]
		go func() {
			defer done.Done()
			ready.Done()
			<-start
			page, err := f.services.Query.ToolRevisions(ctx, repository.ToolRevisionFilter{Page: repository.PageRequest{Limit: 20}, State: state})
			if err == nil {
				for _, item := range page.Items {
					if item.State != state {
						t.Errorf("state %s query returned %s", state, item.State)
					}
				}
			}
			errs <- err
		}()
	}
	ready.Wait()
	close(start)
	done.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
}
