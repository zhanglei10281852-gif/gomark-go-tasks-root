package audit

import (
	"sync"
	"testing"
)

func TestConcurrentMetadataSanitizationDoesNotMutateCaller(t *testing.T) {
	metadata := map[string]string{" spaced-key ": " value ", "stable": "original"}
	start := make(chan struct{})
	var ready sync.WaitGroup
	var done sync.WaitGroup
	ready.Add(16)
	done.Add(16)
	for index := 0; index < 16; index++ {
		go func() { defer done.Done(); ready.Done(); <-start; _ = SanitizeMetadata(metadata) }()
	}
	ready.Wait()
	close(start)
	done.Wait()
	if metadata[" spaced-key "] != " value " || metadata["stable"] != "original" {
		t.Fatalf("caller metadata was changed: %v", metadata)
	}
}
