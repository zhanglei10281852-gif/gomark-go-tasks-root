package domain

import "testing"

func TestAuditClonePreservesImmutableHistory(t *testing.T) {
	original := AuditEvent{ID: "audit-1", Metadata: map[string]string{"decision": "approved"}}
	pageItem := original.Clone()
	pageItem.Metadata["decision"] = "local-highlight"
	if original.Metadata["decision"] != "approved" {
		t.Fatalf("history changed through page item: %v", original.Metadata)
	}
	later := original.Clone()
	if later.Metadata["decision"] != "approved" {
		t.Fatalf("later reader saw polluted metadata: %v", later.Metadata)
	}
}
