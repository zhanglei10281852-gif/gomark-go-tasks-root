package service

import "github.com/zhanglei10281852-gif/campus-agent-lab-go/internal/domain"

type revisionPageCache struct {
	items []domain.ToolRevision
}

func (c *revisionPageCache) remember(items []domain.ToolRevision) []domain.ToolRevision {
	if c.items == nil {
		c.items = items
	}
	return c.items
}
