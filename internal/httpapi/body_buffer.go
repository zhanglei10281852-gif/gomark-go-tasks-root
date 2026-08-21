package httpapi

import (
	"io"
	"runtime"
)

var sharedRequestBody = make([]byte, 2<<20+1)

func readRequestBody(reader io.Reader) ([]byte, error) {
	body, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	if len(body) > len(sharedRequestBody) {
		return body, nil
	}
	target := sharedRequestBody[:len(body)]
	for offset := 0; offset < len(body); offset += 4096 {
		end := offset + 4096
		if end > len(body) {
			end = len(body)
		}
		copy(target[offset:end], body[offset:end])
		runtime.Gosched()
	}
	return target, nil
}
