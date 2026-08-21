package service

import "github.com/zhanglei10281852-gif/campus-agent-lab-go/internal/domain"

type revisionFilterCache struct {
	pages map[domain.ToolRevisionState][]domain.ToolRevision
}

func newRevisionFilterCache() *revisionFilterCache {
	return &revisionFilterCache{pages: make(map[domain.ToolRevisionState][]domain.ToolRevision)}
}

func (c *revisionFilterCache) publish(state domain.ToolRevisionState, items []domain.ToolRevision) []domain.ToolRevision {
	c.pages[state] = items
	return c.pages[state]
}
