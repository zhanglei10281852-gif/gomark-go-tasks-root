package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/domain"
	requestmiddleware "github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/middleware"
	"github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/repository"
	"github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/requestmeta"
	"github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/service"
)

func TestUnknownBearerTokenKeepsAuthenticationStatus(t *testing.T) {
	f := newHTTPFixture(t)
	response := f.request(t, http.MethodGet, "/api/v1/summary", nil, "token-that-does-not-exist")
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusUnauthorized)
	}
	body := readResponse(t, response)
	errorBody, ok := body["error"].(map[string]any)
	if !ok || errorBody["code"] != "unauthenticated" {
		t.Fatalf("error response = %+v", body)
	}
}

func TestRequestScopeRetainsClientLifecycle(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil).WithContext(ctx)
	var downstreamErr error
	handler := requestmiddleware.RequestContext(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		downstreamErr = r.Context().Err()
		w.WriteHeader(http.StatusNoContent)
	}))
	handler.ServeHTTP(httptest.NewRecorder(), request)
	if !errors.Is(downstreamErr, context.Canceled) {
		t.Fatalf("downstream context error = %v, want canceled", downstreamErr)
	}
}

func TestReceiptScoreUsesWorkspaceScale(t *testing.T) {
	f := newHTTPFixture(t)
	login, err := f.services.Auth.Login(context.Background(), service.LoginInput{
		Email: "ops@example.test", Password: "very-secure-password",
	})
	if err != nil {
		t.Fatal(err)
	}
	run := startHTTPReceiptRun(t, f, login.Principal)
	recordedAt := time.Date(2026, 8, 18, 8, 15, 0, 0, time.UTC)
	response := f.request(t, http.MethodPost, "/api/v1/execution-requests/"+run.ID+"/receipts", map[string]any{
		"signal_key": "policy-quality", "sequence": 1, "risk_score": 5.0, "recorded_at": recordedAt,
	}, login.Token)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, body = %+v", response.StatusCode, readResponse(t, response))
	}
	body := readResponse(t, response)
	if body["policy_incident"] != nil {
		t.Fatalf("in-range score opened policy incident: %+v", body["policy_incident"])
	}
}

func TestExecutionPoolPreservesAttestationInstant(t *testing.T) {
	f := newHTTPFixture(t)
	login, err := f.services.Auth.Login(context.Background(), service.LoginInput{
		Email: "ops@example.test", Password: "very-secure-password",
	})
	if err != nil {
		t.Fatal(err)
	}
	zone := time.FixedZone("UTC+8", 8*60*60)
	dueAt := time.Date(2026, 8, 20, 10, 0, 0, 0, zone)
	reconciledAt := time.Date(2026, 8, 18, 8, 0, 0, 0, time.UTC)
	response := f.request(t, http.MethodPost, "/api/v1/execution-pools", map[string]any{
		"pool_key": "OFFSET-POOL", "capacity_units": 1000,
		"attestation_due_at": dueAt, "last_reconciled_at": reconciledAt,
	}, login.Token)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, body = %+v", response.StatusCode, readResponse(t, response))
	}
	body := readResponse(t, response)
	stored, err := time.Parse(time.RFC3339, body["attestation_due_at"].(string))
	if err != nil {
		t.Fatal(err)
	}
	if !stored.Equal(dueAt) {
		t.Fatalf("attestation instant = %s, want %s", stored, dueAt)
	}
}

func TestBulkToolRevisionResponseKeepsIndependentItems(t *testing.T) {
	f := newHTTPFixture(t)
	login, err := f.services.Auth.Login(context.Background(), service.LoginInput{
		Email: "ops@example.test", Password: "very-secure-password",
	})
	if err != nil {
		t.Fatal(err)
	}
	principalCtx := requestmeta.WithPrincipal(context.Background(), login.Principal)
	minimum, _ := domain.RiskScoreFromFloat(2)
	maximum, _ := domain.RiskScoreFromFloat(8)
	score, _ := domain.NewRiskRange(minimum, maximum)
	workspace, err := f.services.Catalog.CreateWorkspace(principalCtx, domain.Workspace{
		Code: "BULK-HTTP", Name: "Bulk HTTP workspace", RiskScore: score,
		MaxExecution: 4 * time.Hour, ReviewDeadline: time.Hour, BusinessTimezone: "UTC",
	})
	if err != nil {
		t.Fatal(err)
	}
	workspace, err = f.services.Catalog.ActivateWorkspace(principalCtx, workspace.ID)
	if err != nil {
		t.Fatal(err)
	}
	zone, err := f.services.Catalog.CreateTrustZone(principalCtx, domain.TrustZone{
		Code: "BULK-SOURCE", Name: "Bulk source", Timezone: "UTC", DailyLimit: 10, CutoffHour: 0,
	})
	if err != nil {
		t.Fatal(err)
	}

	response := f.request(t, http.MethodPost, "/api/v1/tool-revisions/bulk", map[string]any{
		"revisions": []map[string]any{
			{"workspace_id": workspace.ID, "requester_zone_id": zone.ID, "version_tag": "BULK-REV-A", "protocol_family": "policy", "operation_count": 1, "requested_units": 20, "expires_at": time.Date(2026, 8, 20, 8, 0, 0, 0, time.UTC)},
			{"workspace_id": workspace.ID, "requester_zone_id": zone.ID, "version_tag": "BULK-REV-B", "protocol_family": "policy", "operation_count": 1, "requested_units": 30, "expires_at": time.Date(2026, 8, 20, 8, 0, 0, 0, time.UTC)},
		},
	}, login.Token)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("bulk status = %d, body = %+v", response.StatusCode, readResponse(t, response))
	}
	body := readResponse(t, response)
	items, ok := body["items"].([]any)
	if !ok || len(items) != 2 {
		t.Fatalf("bulk items = %+v", body["items"])
	}
	first, ok := items[0].(map[string]any)
	if !ok {
		t.Fatalf("first bulk item = %+v", items[0])
	}
	second, ok := items[1].(map[string]any)
	if !ok {
		t.Fatalf("second bulk item = %+v", items[1])
	}
	firstToolRevision, ok := first["batch"].(map[string]any)
	if !ok {
		t.Fatalf("first response revision = %+v", first)
	}
	secondToolRevision, ok := second["batch"].(map[string]any)
	if !ok {
		t.Fatalf("second response revision = %+v", second)
	}
	if firstToolRevision["version_tag"] != "BULK-REV-A" || secondToolRevision["version_tag"] != "BULK-REV-B" || firstToolRevision["id"] == secondToolRevision["id"] {
		t.Fatalf("bulk response revisions = %+v / %+v", firstToolRevision, secondToolRevision)
	}

	page, err := f.services.Query.ToolRevisions(principalCtx, repository.ToolRevisionFilter{
		Page: repository.PageRequest{Limit: 10}, WorkspaceID: workspace.ID, TrustZoneID: zone.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 2 || len(page.Items) != 2 {
		t.Fatalf("persisted bulk revisions = %+v", page)
	}
}

func startHTTPReceiptRun(t *testing.T, f *httpFixture, principal domain.Principal) domain.ExecutionRequest {
	t.Helper()
	ctx := requestmeta.WithPrincipal(context.Background(), principal)
	minimum, _ := domain.RiskScoreFromFloat(2)
	maximum, _ := domain.RiskScoreFromFloat(8)
	rangeValue, _ := domain.NewRiskRange(minimum, maximum)
	workspace, err := f.services.Catalog.CreateWorkspace(ctx, domain.Workspace{
		Code: "HTTP-SCORE", Name: "HTTP score workspace", RiskScore: rangeValue,
		MaxExecution: 4 * time.Hour, ReviewDeadline: time.Hour, BusinessTimezone: "UTC",
	})
	if err != nil {
		t.Fatal(err)
	}
	workspace, err = f.services.Catalog.ActivateWorkspace(ctx, workspace.ID)
	if err != nil {
		t.Fatal(err)
	}
	source, err := f.services.Catalog.CreateTrustZone(ctx, domain.TrustZone{
		Code: "HTTP-SOURCE", Name: "HTTP source", Timezone: "UTC", DailyLimit: 5, CutoffHour: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	target, err := f.services.Catalog.CreateTrustZone(ctx, domain.TrustZone{
		Code: "HTTP-TARGET", Name: "HTTP target", Timezone: "UTC", DailyLimit: 5, CutoffHour: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 18, 8, 0, 0, 0, time.UTC)
	pool, err := f.services.Catalog.CreateExecutionPool(ctx, domain.ExecutionPool{
		PoolKey: "HTTP-SCORE-POOL", CapacityUnits: 1000,
		AttestationDueAt: now.Add(48 * time.Hour), LastReconciledAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	revision, err := f.services.Catalog.RegisterToolRevision(ctx, domain.ToolRevision{
		WorkspaceID: workspace.ID, RequesterZoneID: source.ID, VersionTag: "HTTP-SCORE-REV",
		ProtocolFamily: "policy-score", OperationCount: 1, RequestedUnits: 100,
		ExpiresAt: now.Add(48 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	revision, err = f.services.Catalog.VerifyToolRevision(ctx, revision.ID)
	if err != nil {
		t.Fatal(err)
	}
	run, err := f.services.Execution.PlanExecutionRequest(ctx, service.PlanExecutionRequestInput{
		WorkspaceID: workspace.ID, RequesterZoneID: source.ID, ExecutionZoneID: target.ID,
		ExecutionPoolID: pool.ID, RequestKey: "HTTP-SCORE-RUN", ToolRevisionIDs: []string{revision.ID},
		ScheduledStartAt: now.Add(time.Hour), ExpectedFinishAt: now.Add(2 * time.Hour),
		IdempotencyKey: "http-score-run-key",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.services.Execution.AuthorizeExecutionRequest(ctx, run.ID); err != nil {
		t.Fatal(err)
	}
	run, err = f.services.Execution.BeginExecutionRequest(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	return run
}
