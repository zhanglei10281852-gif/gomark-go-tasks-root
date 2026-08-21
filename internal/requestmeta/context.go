package requestmeta

import (
	"context"

	"github.com/zhanglei10281852-gif/agent-tool-governance-go/internal/domain"
)

type key int

const (
	requestIDKey key = iota
	principalKey
)

func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

func RequestID(ctx context.Context) string {
	value, _ := ctx.Value(requestIDKey).(string)
	return value
}

// AuthenticatedContext attaches the authenticated principal to ctx while
// preserving the request ID and cancellation signal already carried by ctx
// (for example the X-Request-ID stamped by the request middleware and the
// request's Done channel). It must never derive from context.Background,
// because that severs the context chain and drops both pieces of metadata
// downstream handlers and the storage layer rely on.
func AuthenticatedContext(ctx context.Context, principal domain.Principal) context.Context {
	if requestID := RequestID(ctx); requestID == "" {
		ctx = WithRequestID(ctx, "")
	}
	return context.WithValue(ctx, principalKey, principal)
}

// WithPrincipal attaches the authenticated principal to ctx while preserving
// the request ID and cancellation signal already carried by ctx.
func WithPrincipal(ctx context.Context, principal domain.Principal) context.Context {
	return context.WithValue(ctx, principalKey, principal)
}

func Principal(ctx context.Context) (domain.Principal, bool) {
	value, ok := ctx.Value(principalKey).(domain.Principal)
	return value, ok
}
