package service

import "github.com/zhanglei10281852-gif/campus-agent-lab-go/internal/domain"

type auditPageCache struct {
	items []domain.AuditEvent
}

func (c *auditPageCache) remember(items []domain.AuditEvent) []domain.AuditEvent {
	if c.items == nil {
		c.items = items
	}
	return c.items
}
