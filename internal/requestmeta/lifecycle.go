package requestmeta

import "context"

func CommandContext(ctx context.Context) context.Context {
	detached := context.WithoutCancel(ctx)
	if requestID := RequestID(ctx); requestID != "" {
		detached = WithRequestID(detached, requestID)
	}
	if principal, ok := Principal(ctx); ok {
		detached = WithPrincipal(detached, principal)
	}
	return detached
}
