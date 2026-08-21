package httpapi

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
)

type concurrentBody struct {
	StudentNo string `json:"student_no"`
	Name      string `json:"name"`
	Padding   string `json:"padding"`
}

func TestConcurrentJSONRequestsKeepIndependentBodies(t *testing.T) {
	start := make(chan struct{})
	var ready sync.WaitGroup
	var done sync.WaitGroup
	errs := make(chan error, 12)
	ready.Add(12)
	done.Add(12)
	for index := 0; index < 12; index++ {
		index := index
		go func() {
			defer done.Done()
			ready.Done()
			<-start
			studentNo := fmt.Sprintf("STU-%02d", index)
			name := fmt.Sprintf("Student-%02d", index)
			payload := fmt.Sprintf(`{"student_no":%q,"name":%q,"padding":%q}`, studentNo, name, strings.Repeat(string(rune('a'+index)), 256*1024))
			request, _ := http.NewRequest(http.MethodPost, "/api/v1/trainees", bytes.NewBufferString(payload))
			var decoded concurrentBody
			if err := decodeJSON(request, &decoded); err != nil {
				errs <- err
				return
			}
			if decoded.StudentNo != studentNo || decoded.Name != name || len(decoded.Padding) != 256*1024 {
				errs <- fmt.Errorf("request %d decoded as %s/%s/%d", index, decoded.StudentNo, decoded.Name, len(decoded.Padding))
				return
			}
			errs <- nil
		}()
	}
	ready.Wait()
	close(start)
	done.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
}
