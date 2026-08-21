package worker

import (
	"context"
	"sync"
	"testing"
)

func TestConcurrentRunOnceHasIsolatedBatchState(t *testing.T) {
	w, _, _, _ := workerFixture(t)
	start := make(chan struct{})
	errorsByCall := make(chan error, 16)
	var ready sync.WaitGroup
	var done sync.WaitGroup
	ready.Add(16)
	done.Add(16)
	for index := 0; index < 16; index++ {
		go func() {
			defer done.Done()
			ready.Done()
			<-start
			errorsByCall <- w.RunOnce(context.Background())
		}()
	}
	ready.Wait()
	close(start)
	done.Wait()
	close(errorsByCall)
	for err := range errorsByCall {
		if err != nil {
			t.Fatal(err)
		}
	}
}
