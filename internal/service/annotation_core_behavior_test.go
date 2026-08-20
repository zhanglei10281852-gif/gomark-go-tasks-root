package service

import (
	"errors"
	"testing"
	"time"

	"github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/domain"
	"github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/repository"
)

func TestLogoutRevokesOnlyCurrentSession(t *testing.T) {
	f := newServiceFixture(t)
	first, err := f.services.Auth.Login(f.ctx, LoginInput{Email: f.agent_developer.Email, Password: "very-secure-password"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := f.services.Auth.Login(f.ctx, LoginInput{Email: f.agent_developer.Email, Password: "very-secure-password"})
	if err != nil {
		t.Fatal(err)
	}
	if first.Token == second.Token || first.Principal.SessionID == second.Principal.SessionID {
		t.Fatal("independent logins returned the same session")
	}

	if err := f.services.Auth.Logout(f.as(first.Principal), first.Principal); err != nil {
		t.Fatal(err)
	}
	if _, err := f.services.Auth.Authenticate(f.ctx, first.Token); !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("logged-out session authentication error = %v", err)
	}
	principal, err := f.services.Auth.Authenticate(f.ctx, second.Token)
	if err != nil {
		t.Fatalf("other active session authentication: %v", err)
	}
	if principal.UserID != f.agent_developer.UserID || principal.SessionID != second.Principal.SessionID {
		t.Fatalf("other session principal = %+v", principal)
	}
}

func TestLoginSessionTTLStartsAtLogin(t *testing.T) {
	f := newServiceFixture(t)
	f.clock.Advance(24 * time.Hour)
	loggedInAt := f.clock.Now()

	login, err := f.services.Auth.Login(f.ctx, LoginInput{Email: f.agent_developer.Email, Password: "very-secure-password"})
	if err != nil {
		t.Fatal(err)
	}
	wantExpiry := loggedInAt.Add(4 * time.Hour)
	if !login.ExpiresAt.Equal(wantExpiry) {
		t.Fatalf("session expiry = %s, want %s", login.ExpiresAt, wantExpiry)
	}
	if _, err := f.services.Auth.Authenticate(f.ctx, login.Token); err != nil {
		t.Fatalf("new session is not immediately usable: %v", err)
	}
}

func TestDuplicateToolRevisionRegistrationDoesNotReturnGhostRecord(t *testing.T) {
	f := newServiceFixture(t)
	ctx := f.as(f.agent_developer)
	_, err := f.services.Catalog.RegisterToolRevision(ctx, domain.ToolRevision{
		WorkspaceID: f.workspace.ID, RequesterZoneID: f.origin.ID,
		VersionTag: f.batch.VersionTag, ProtocolFamily: "plasma-v2",
		OperationCount: 3, RequestedUnits: 150, ExpiresAt: f.clock.Now().Add(72 * time.Hour),
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate registration error = %v", err)
	}

	page, err := f.services.Query.ToolRevisions(ctx, repository.ToolRevisionFilter{
		Page: repository.PageRequest{Limit: 20}, WorkspaceID: f.workspace.ID, TrustZoneID: f.origin.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != f.batch.ID {
		t.Fatalf("revisions after duplicate registration = %+v", page)
	}
}

func TestDailyLimitUsesScheduledBusinessDay(t *testing.T) {
	f := newServiceFixture(t)
	ctx := f.as(f.agent_developer)
	source, err := f.services.Catalog.CreateTrustZone(ctx, domain.TrustZone{
		Code: "SCHEDULED-DAY", Name: "Scheduled day source", Timezone: "UTC", DailyLimit: 1, CutoffHour: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := f.services.Catalog.CreateExecutionPool(ctx, domain.ExecutionPool{
		PoolKey: "SCHEDULED-POOL", CapacityUnits: 1000,
		AttestationDueAt: f.clock.Now().Add(72 * time.Hour), LastReconciledAt: f.clock.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	revision, err := f.services.Catalog.RegisterToolRevision(ctx, domain.ToolRevision{
		WorkspaceID: f.workspace.ID, RequesterZoneID: source.ID, VersionTag: "SCHEDULED-REV",
		ProtocolFamily: "agent-policy", OperationCount: 1, RequestedUnits: 100,
		ExpiresAt: f.clock.Now().Add(72 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	revision, err = f.services.Catalog.VerifyToolRevision(ctx, revision.ID)
	if err != nil {
		t.Fatal(err)
	}

	todayStart := f.clock.Now().Add(time.Hour)
	existing := domain.ExecutionRequest{
		ID: "run_today_quota", WorkspaceID: f.workspace.ID, RequesterZoneID: source.ID,
		ExecutionZoneID: f.destination.ID, ExecutionPoolID: pool.ID, RequestKey: "TODAY-QUOTA",
		State: domain.ExecutionRequestSubmitted, ScheduledStartAt: todayStart,
		ExpectedFinishAt: todayStart.Add(time.Hour), TotalRequestedUnits: 10,
		Version: 1, CreatedAt: f.clock.Now(), UpdatedAt: f.clock.Now(),
	}
	if err := f.store.WithTx(ctx, func(tx repository.Tx) error { return tx.InsertExecutionRequest(ctx, existing) }); err != nil {
		t.Fatal(err)
	}

	tomorrowStart := f.clock.Now().Add(25 * time.Hour)
	created, err := f.services.Execution.PlanExecutionRequest(ctx, PlanExecutionRequestInput{
		WorkspaceID: f.workspace.ID, RequesterZoneID: source.ID, ExecutionZoneID: f.destination.ID,
		ExecutionPoolID: pool.ID, RequestKey: "TOMORROW-QUOTA", ToolRevisionIDs: []string{revision.ID},
		ScheduledStartAt: tomorrowStart, ExpectedFinishAt: tomorrowStart.Add(time.Hour),
		IdempotencyKey: "tomorrow-quota-key",
	})
	if err != nil {
		t.Fatalf("plan for the next business day: %v", err)
	}
	if created.ScheduledStartAt.UTC().Format("2006-01-02") == existing.ScheduledStartAt.UTC().Format("2006-01-02") {
		t.Fatalf("test setup did not cross a business-day boundary: %+v / %+v", existing, created)
	}
}

func TestPlanRejectsToolRevisionExpiringBeforeExpectedFinish(t *testing.T) {
	f := newServiceFixture(t)
	ctx := f.as(f.agent_developer)
	revision, err := f.services.Catalog.RegisterToolRevision(ctx, domain.ToolRevision{
		WorkspaceID: f.workspace.ID, RequesterZoneID: f.origin.ID, VersionTag: "SHORT-LIVED-REV",
		ProtocolFamily: "ranking-v4", OperationCount: 1, RequestedUnits: 100,
		ExpiresAt: f.clock.Now().Add(90 * time.Minute),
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
		ExecutionPoolID: f.execution_pool.ID, RequestKey: "SHORT-LIVED-RUN", ToolRevisionIDs: []string{revision.ID},
		ScheduledStartAt: f.clock.Now().Add(time.Hour), ExpectedFinishAt: f.clock.Now().Add(2 * time.Hour),
		IdempotencyKey: "short-lived-run-key",
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("plan with an input expiring during execution error = %v", err)
	}
}

func TestStartingRunDoesNotAdvanceSiblingRunToolRevisions(t *testing.T) {
	f := newServiceFixture(t)
	ctx := f.as(f.agent_developer)
	first, err := f.services.Execution.PlanExecutionRequest(ctx, PlanExecutionRequestInput{
		WorkspaceID: f.workspace.ID, RequesterZoneID: f.origin.ID, ExecutionZoneID: f.destination.ID,
		ExecutionPoolID: f.execution_pool.ID, RequestKey: "RUN-FIRST", ToolRevisionIDs: []string{f.batch.ID},
		ScheduledStartAt: f.clock.Now().Add(time.Hour), ExpectedFinishAt: f.clock.Now().Add(2 * time.Hour),
		IdempotencyKey: "run-first-key",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.services.Execution.AuthorizeExecutionRequest(ctx, first.ID); err != nil {
		t.Fatal(err)
	}

	secondPool, err := f.services.Catalog.CreateExecutionPool(ctx, domain.ExecutionPool{
		PoolKey: "SIBLING-POOL", CapacityUnits: 1000,
		AttestationDueAt: f.clock.Now().Add(48 * time.Hour), LastReconciledAt: f.clock.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	secondToolRevision, err := f.services.Catalog.RegisterToolRevision(ctx, domain.ToolRevision{
		WorkspaceID: f.workspace.ID, RequesterZoneID: f.origin.ID, VersionTag: "SIBLING-REV",
		ProtocolFamily: "ranking-v5", OperationCount: 1, RequestedUnits: 100,
		ExpiresAt: f.clock.Now().Add(48 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	secondToolRevision, err = f.services.Catalog.VerifyToolRevision(ctx, secondToolRevision.ID)
	if err != nil {
		t.Fatal(err)
	}
	second, err := f.services.Execution.PlanExecutionRequest(ctx, PlanExecutionRequestInput{
		WorkspaceID: f.workspace.ID, RequesterZoneID: f.origin.ID, ExecutionZoneID: f.destination.ID,
		ExecutionPoolID: secondPool.ID, RequestKey: "RUN-SECOND", ToolRevisionIDs: []string{secondToolRevision.ID},
		ScheduledStartAt: f.clock.Now().Add(3 * time.Hour), ExpectedFinishAt: f.clock.Now().Add(4 * time.Hour),
		IdempotencyKey: "run-second-key",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.services.Execution.AuthorizeExecutionRequest(ctx, second.ID); err != nil {
		t.Fatal(err)
	}

	if _, err := f.services.Execution.BeginExecutionRequest(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	_, siblingInputs, err := f.services.Query.ExecutionRequest(ctx, second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(siblingInputs) != 1 || siblingInputs[0].ID != secondToolRevision.ID {
		t.Fatalf("sibling run inputs = %+v", siblingInputs)
	}
	if siblingInputs[0].State != domain.ToolRevisionReserved || siblingInputs[0].ExecutionRequestID != second.ID {
		t.Fatalf("sibling revision changed when another run started: %+v", siblingInputs[0])
	}
}

func TestAuthenticationCacheIsScopedByToken(t *testing.T) {
	f := newServiceFixture(t)
	mlLogin, err := f.services.Auth.Login(f.ctx, LoginInput{Email: f.agent_developer.Email, Password: "very-secure-password"})
	if err != nil {
		t.Fatal(err)
	}
	dataLogin, err := f.services.Auth.Login(f.ctx, LoginInput{Email: f.tool_operator.Email, Password: "very-secure-password"})
	if err != nil {
		t.Fatal(err)
	}
	if mlLogin.Token == dataLogin.Token {
		t.Fatal("different users received the same token")
	}

	mlPrincipal, err := f.services.Auth.Authenticate(f.ctx, mlLogin.Token)
	if err != nil {
		t.Fatal(err)
	}
	dataPrincipal, err := f.services.Auth.Authenticate(f.ctx, dataLogin.Token)
	if err != nil {
		t.Fatal(err)
	}
	if mlPrincipal.UserID != f.agent_developer.UserID || mlPrincipal.Role != domain.RoleAgentDeveloper {
		t.Fatalf("ML principal = %+v", mlPrincipal)
	}
	if dataPrincipal.UserID != f.tool_operator.UserID || dataPrincipal.Role != domain.RoleToolOperator {
		t.Fatalf("data principal = %+v", dataPrincipal)
	}
}
