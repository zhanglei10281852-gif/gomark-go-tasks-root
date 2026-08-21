package worker

import (
	"context"
	"errors"
	"testing"
)

func TestRunOnceRejectsCancelledBatch(t *testing.T) {
	worker, _, _, _ := workerFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := worker.RunOnce(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("RunOnce error = %v, want context cancellation", err)
	}
}
