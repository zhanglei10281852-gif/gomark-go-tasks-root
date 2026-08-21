package domain

import "testing"

func TestOutboxCloneKeepsRetryPayloadIsolated(t *testing.T) {
	original := OutboxJob{ID: "job-1", Payload: []byte("original-event")}
	workerCopy := original.Clone()
	workerCopy.Payload[0] = 'X'
	if string(original.Payload) != "original-event" {
		t.Fatalf("original payload changed to %q", original.Payload)
	}
	retryCopy := original.Clone()
	if string(retryCopy.Payload) != "original-event" {
		t.Fatalf("retry payload = %q", retryCopy.Payload)
	}
}
