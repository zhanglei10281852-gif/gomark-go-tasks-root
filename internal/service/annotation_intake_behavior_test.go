package service

import (
	"errors"
	"testing"
	"time"

	"github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/domain"
	"github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/repository"
)

func TestDailyLimitSeparatesAdjacentLocalBusinessDays(t *testing.T) {
	f := newServiceFixture(t)
	ctx := f.as(f.agent_developer)
	source, err := f.services.Catalog.CreateTrustZone(ctx, domain.TrustZone{
		Code: "DST-SOURCE", Name: "DST source", Timezone: "America/New_York", DailyLimit: 1, CutoffHour: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := f.services.Catalog.CreateExecutionPool(ctx, domain.ExecutionPool{
		PoolKey: "DST-POOL", CapacityUnits: 1000,
		AttestationDueAt: time.Date(2027, 3, 16, 0, 0, 0, 0, time.UTC), LastReconciledAt: f.clock.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	revision, err := f.services.Catalog.RegisterToolRevision(ctx, domain.ToolRevision{
		WorkspaceID: f.workspace.ID, RequesterZoneID: source.ID, VersionTag: "DST-REV",
		ProtocolFamily: "regional-policy", OperationCount: 1, RequestedUnits: 100,
		ExpiresAt: time.Date(2027, 3, 16, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	revision, err = f.services.Catalog.VerifyToolRevision(ctx, revision.ID)
	if err != nil {
		t.Fatal(err)
	}
	nextLocalDay := time.Date(2027, 3, 15, 4, 30, 0, 0, time.UTC)
	existing := domain.ExecutionRequest{
		ID: "run_dst_next_day", WorkspaceID: f.workspace.ID, RequesterZoneID: source.ID,
		ExecutionZoneID: f.destination.ID, ExecutionPoolID: pool.ID, RequestKey: "DST-NEXT-DAY",
		State: domain.ExecutionRequestSubmitted, ScheduledStartAt: nextLocalDay,
		ExpectedFinishAt: nextLocalDay.Add(time.Hour), TotalRequestedUnits: 10,
		Version: 1, CreatedAt: f.clock.Now(), UpdatedAt: f.clock.Now(),
	}
	if err := f.store.WithTx(ctx, func(tx repository.Tx) error { return tx.InsertExecutionRequest(ctx, existing) }); err != nil {
		t.Fatal(err)
	}
	currentLocalDay := time.Date(2027, 3, 14, 16, 0, 0, 0, time.UTC)
	created, err := f.services.Execution.PlanExecutionRequest(ctx, PlanExecutionRequestInput{
		WorkspaceID: f.workspace.ID, RequesterZoneID: source.ID, ExecutionZoneID: f.destination.ID,
		ExecutionPoolID: pool.ID, RequestKey: "DST-CURRENT-DAY", ToolRevisionIDs: []string{revision.ID},
		ScheduledStartAt: currentLocalDay, ExpectedFinishAt: currentLocalDay.Add(time.Hour),
		IdempotencyKey: "dst-current-day-key",
	})
	if err != nil {
		t.Fatalf("plan on preceding local business day: %v", err)
	}
	if created.ID == "" {
		t.Fatal("plan returned an empty run")
	}
}

func TestPlanningUsesTotalToolRevisionRowsForCapacity(t *testing.T) {
	f := newServiceFixture(t)
	ctx := f.as(f.agent_developer)
	pool, err := f.services.Catalog.CreateExecutionPool(ctx, domain.ExecutionPool{
		PoolKey: "TOTAL-ROWS-POOL", CapacityUnits: 500,
		AttestationDueAt: f.clock.Now().Add(48 * time.Hour), LastReconciledAt: f.clock.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	revision, err := f.services.Catalog.RegisterToolRevision(ctx, domain.ToolRevision{
		WorkspaceID: f.workspace.ID, RequesterZoneID: f.origin.ID, VersionTag: "TOTAL-ROWS-REV",
		ProtocolFamily: "partitioned-policy", OperationCount: 6, RequestedUnits: 600,
		ExpiresAt: f.clock.Now().Add(48 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	revision, err = f.services.Catalog.VerifyToolRevision(ctx, revision.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.services.Execution.PlanExecutionRequest(ctx, PlanExecutionRequestInput{
		WorkspaceID: f.workspace.ID, RequesterZoneID: f.origin.ID, ExecutionZoneID: f.destination.ID,
		ExecutionPoolID: pool.ID, RequestKey: "TOTAL-ROWS-RUN", ToolRevisionIDs: []string{revision.ID},
		ScheduledStartAt: f.clock.Now().Add(time.Hour), ExpectedFinishAt: f.clock.Now().Add(2 * time.Hour),
		IdempotencyKey: "total-rows-run-key",
	})
	if !errors.Is(err, domain.ErrCapacityExceeded) {
		t.Fatalf("planning error = %v, want capacity exceeded", err)
	}
}

func TestIdempotencyKeyIncludesExpectedFinishAt(t *testing.T) {
	f := newServiceFixture(t)
	ctx := f.as(f.agent_developer)
	input := PlanExecutionRequestInput{
		WorkspaceID: f.workspace.ID, RequesterZoneID: f.origin.ID, ExecutionZoneID: f.destination.ID,
		ExecutionPoolID: f.execution_pool.ID, RequestKey: "RANK-V42", ToolRevisionIDs: []string{f.batch.ID},
		ScheduledStartAt: f.clock.Now().Add(time.Hour), ExpectedFinishAt: f.clock.Now().Add(2 * time.Hour),
		IdempotencyKey: "finish-time-key",
	}
	first, err := f.services.Execution.PlanExecutionRequest(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	input.ExpectedFinishAt = input.ExpectedFinishAt.Add(time.Hour)
	second, err := f.services.Execution.PlanExecutionRequest(ctx, input)
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("changed finish time error = %v, want conflict (run=%+v)", err, second)
	}
	if err := f.store.Read(ctx, func(reader repository.Reader) error {
		page, err := reader.ListExecutionRequests(ctx, repository.ExecutionRequestFilter{
			Page: repository.PageRequest{Limit: 10}, WorkspaceID: f.workspace.ID,
		})
		if err != nil {
			return err
		}
		if page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != first.ID || !page.Items[0].ExpectedFinishAt.Equal(input.ExpectedFinishAt.Add(-time.Hour)) {
			t.Fatalf("runs after changed idempotency request = %+v", page)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestPolicyIncidentKeepsTelemetryEventTimes(t *testing.T) {
	f := newServiceFixture(t)
	run := f.planAndStart(t, "RUN-EVENT-TIMES")
	firstRecordedAt := f.clock.Now().Add(-2 * time.Hour)
	_, incident, err := f.services.Receipts.RecordReceipt(f.as(f.tool_operator), RecordReceiptInput{
		ExecutionRequestID: run.ID, SignalKey: "delayed-policy", Sequence: 1,
		RiskScore: 12000, RecordedAt: firstRecordedAt,
	})
	if err != nil || incident == nil {
		t.Fatalf("first receipt incident=%+v error=%v", incident, err)
	}
	f.clock.Advance(5 * time.Minute)
	lastRecordedAt := firstRecordedAt.Add(45 * time.Minute)
	_, incident, err = f.services.Receipts.RecordReceipt(f.as(f.tool_operator), RecordReceiptInput{
		ExecutionRequestID: run.ID, SignalKey: "delayed-policy", Sequence: 2,
		RiskScore: 13000, RecordedAt: lastRecordedAt,
	})
	if err != nil || incident == nil {
		t.Fatalf("second receipt incident=%+v error=%v", incident, err)
	}
	if !incident.FirstReceiptAt.Equal(firstRecordedAt) || !incident.LastReceiptAt.Equal(lastRecordedAt) {
		t.Fatalf("incident event window = %s..%s, want %s..%s",
			incident.FirstReceiptAt, incident.LastReceiptAt, firstRecordedAt, lastRecordedAt)
	}
}

func TestExecutionWindowRejectsRunBeyondConfiguredLimit(t *testing.T) {
	f := newServiceFixture(t)
	ctx := f.as(f.agent_developer)
	workspace, err := f.services.Catalog.CreateWorkspace(ctx, domain.Workspace{
		Code: "SHORT-RUNS", Name: "Short execution workspace", RiskScore: f.workspace.RiskScore,
		MaxExecution: time.Hour, ReviewDeadline: f.workspace.ReviewDeadline, BusinessTimezone: "UTC",
	})
	if err != nil {
		t.Fatal(err)
	}
	workspace, err = f.services.Catalog.ActivateWorkspace(ctx, workspace.ID)
	if err != nil {
		t.Fatal(err)
	}
	revision, err := f.services.Catalog.RegisterToolRevision(ctx, domain.ToolRevision{
		WorkspaceID: workspace.ID, RequesterZoneID: f.origin.ID, VersionTag: "SHORT-RUN-INPUT",
		ProtocolFamily: "agent-policy", OperationCount: 1, RequestedUnits: 100,
		ExpiresAt: f.clock.Now().Add(6 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	revision, err = f.services.Catalog.VerifyToolRevision(ctx, revision.ID)
	if err != nil {
		t.Fatal(err)
	}
	start := f.clock.Now().Add(time.Hour)
	_, err = f.services.Execution.PlanExecutionRequest(ctx, PlanExecutionRequestInput{
		WorkspaceID: workspace.ID, RequesterZoneID: f.origin.ID, ExecutionZoneID: f.destination.ID,
		ExecutionPoolID: f.execution_pool.ID, RequestKey: "RUN-TOO-LONG", ToolRevisionIDs: []string{revision.ID},
		ScheduledStartAt: start, ExpectedFinishAt: start.Add(time.Hour + 59*time.Minute),
		IdempotencyKey: "run-too-long-key",
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("plan error = %v, want conflict", err)
	}
	if err := f.store.Read(ctx, func(reader repository.Reader) error {
		runs, err := reader.ListExecutionRequests(ctx, repository.ExecutionRequestFilter{
			Page: repository.PageRequest{Limit: 10}, WorkspaceID: workspace.ID,
		})
		if err != nil {
			return err
		}
		if runs.Total != 0 || len(runs.Items) != 0 {
			t.Fatalf("rejected plan persisted runs: %+v", runs)
		}
		storedToolRevision, err := reader.GetToolRevision(ctx, revision.ID)
		if err != nil {
			return err
		}
		if storedToolRevision.State != domain.ToolRevisionVerified || storedToolRevision.ExecutionRequestID != "" {
			t.Fatalf("rejected plan reserved revision: %+v", storedToolRevision)
		}
		pool, err := reader.GetExecutionPool(ctx, f.execution_pool.ID)
		if err != nil {
			return err
		}
		if pool.State != domain.ExecutionPoolAvailable || pool.ReservedRequestID != "" {
			t.Fatalf("rejected plan reserved execution pool: %+v", pool)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
