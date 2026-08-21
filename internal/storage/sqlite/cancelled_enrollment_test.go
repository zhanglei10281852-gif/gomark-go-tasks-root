package sqlite

import (
	"context"
	"testing"

	"github.com/zhanglei10281852-gif/campus-agent-lab-go/internal/repository"
)

func TestCancelledEnrollmentDoesNotPersist(t *testing.T) {
	store := trainingStore(t)
	cohort := createActiveCohort(t, store, 4)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := store.CreateTrainee(ctx, trainee("CANCEL-1", cohort.ID), "operator", "req-cancel"); err == nil {
		t.Fatal("cancelled enrollment succeeded")
	}
	items, total, err := store.ListTrainees(context.Background(), repository.PageRequest{Limit: 20}, "", "CANCEL-1", cohort.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 || len(items) != 0 {
		t.Fatalf("cancelled enrollment persisted: total=%d items=%v", total, items)
	}
}
