package worker

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/domain"
	"github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/repository"
	"github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/requestmeta"
	"github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/service"
)

func TestPlannedOutboxPayloadMatchesPersistedRun(t *testing.T) {
	worker, store, ctx, now := workerFixture(t)
	minimum, _ := domain.RiskScoreFromFloat(2)
	maximum, _ := domain.RiskScoreFromFloat(8)
	rangeValue, _ := domain.NewRiskRange(minimum, maximum)
	workspace := domain.Workspace{
		ID: "workspace_outbox", Code: "OUTBOX", Name: "Outbox contract", Status: domain.WorkspaceActive,
		RiskScore: rangeValue, MaxExecution: 4 * time.Hour, ReviewDeadline: time.Hour,
		BusinessTimezone: "UTC", Version: 1, CreatedAt: now, UpdatedAt: now,
	}
	origin := domain.TrustZone{ID: "origin_outbox", Code: "ORIGIN-O", Name: "Origin", Timezone: "UTC", Status: domain.TrustZoneActive, DailyLimit: 10, CutoffHour: 0, Version: 1, CreatedAt: now, UpdatedAt: now}
	destination := domain.TrustZone{ID: "destination_outbox", Code: "DEST-O", Name: "Destination", Timezone: "UTC", Status: domain.TrustZoneActive, DailyLimit: 10, CutoffHour: 0, Version: 1, CreatedAt: now, UpdatedAt: now}
	pool := domain.ExecutionPool{ID: "pool_outbox", PoolKey: "POOL-O", State: domain.ExecutionPoolAvailable, CapacityUnits: 1000, AttestationDueAt: now.Add(48 * time.Hour), LastReconciledAt: now, Version: 1, CreatedAt: now, UpdatedAt: now}
	revision := domain.ToolRevision{ID: "revision_outbox", WorkspaceID: workspace.ID, RequesterZoneID: origin.ID, VersionTag: "REV-O", ProtocolFamily: "ranking-v6", OperationCount: 2, RequestedUnits: 240, State: domain.ToolRevisionVerified, ExpiresAt: now.Add(48 * time.Hour), Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := store.WithTx(ctx, func(tx repository.Tx) error {
		if err := tx.InsertWorkspace(ctx, workspace); err != nil {
			return err
		}
		if err := tx.InsertTrustZone(ctx, origin); err != nil {
			return err
		}
		if err := tx.InsertTrustZone(ctx, destination); err != nil {
			return err
		}
		if err := tx.InsertExecutionPool(ctx, pool); err != nil {
			return err
		}
		return tx.InsertToolRevision(ctx, revision)
	}); err != nil {
		t.Fatal(err)
	}

	services := service.New(store, worker.clock, 4*time.Hour, 30*time.Minute)
	principalCtx := requestmeta.WithPrincipal(ctx, domain.Principal{UserID: "ml_outbox", Role: domain.RoleAgentDeveloper})
	created, err := services.Execution.PlanExecutionRequest(principalCtx, service.PlanExecutionRequestInput{
		WorkspaceID: workspace.ID, RequesterZoneID: origin.ID, ExecutionZoneID: destination.ID,
		ExecutionPoolID: pool.ID, RequestKey: "OUTBOX-RUN", ToolRevisionIDs: []string{revision.ID},
		ScheduledStartAt: now.Add(time.Hour), ExpectedFinishAt: now.Add(2 * time.Hour),
		IdempotencyKey: "outbox-contract-key",
	})
	if err != nil {
		t.Fatal(err)
	}

	var persisted domain.ExecutionRequest
	if err := store.Read(ctx, func(reader repository.Reader) error {
		var err error
		persisted, err = reader.GetExecutionRequest(ctx, created.ID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.WithTx(ctx, func(tx repository.Tx) error {
		jobs, err := tx.ClaimJobs(ctx, now, 10)
		if err != nil {
			return err
		}
		if len(jobs) != 1 {
			t.Fatalf("planned jobs = %+v", jobs)
		}
		job := jobs[0]
		if job.Kind != "execution_request_submitted" || job.AggregateID != persisted.ID {
			t.Fatalf("planned job = %+v", job)
		}
		var event domain.ExecutionRequest
		if err := json.Unmarshal(job.Payload, &event); err != nil {
			t.Fatalf("decode planned run payload: %v", err)
		}
		if event.ID != persisted.ID || event.RequestKey != persisted.RequestKey || event.TotalRequestedUnits != persisted.TotalRequestedUnits {
			t.Fatalf("planned payload = %+v, persisted run = %+v", event, persisted)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
