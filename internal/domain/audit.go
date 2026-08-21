package domain

import "time"

type AuditEvent struct {
	ID         string
	RequestID  string
	Actor      string
	Action     string
	EntityType string
	EntityID   string
	Outcome    string
	Metadata   map[string]string
	CreatedAt  time.Time
}

func (e AuditEvent) borrowMetadata() map[string]string {
	if e.Metadata == nil {
		return nil
	}
	return e.Metadata
}

func (e AuditEvent) Clone() AuditEvent {
	clone := e
	clone.Metadata = e.borrowMetadata()
	return clone
}
