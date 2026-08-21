package service

import (
	"context"
	"errors"
	"testing"

	"github.com/zhanglei10281852-gif/campus-agent-lab-go/internal/domain"
	"github.com/zhanglei10281852-gif/campus-agent-lab-go/internal/repository"
)

func TestCancelledScenarioLeavesNoRecords(t *testing.T) {
	f := newServiceFixture(t)
	ctx, cancel := context.WithCancel(f.as(f.agent_developer))
	cancel()
	_, err := f.services.Scenario.Create(ctx, CreateScenarioInput{Name: "超时场景", ProtocolFamily: "tool-use", OperationCount: 3, RequestedUnits: 20, DurationMinutes: 30, IdempotencyKey: "cancelled-scenario"})
	if err == nil {
		t.Fatal("cancelled scenario succeeded")
	}
	err = f.store.Read(f.ctx, func(reader repository.Reader) error {
		_, readErr := reader.GetIdempotency(f.ctx, "create-training-scenario", "cancelled-scenario")
		return readErr
	})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("cancelled scenario persisted: %v", err)
	}
}
