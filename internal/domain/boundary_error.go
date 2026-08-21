package domain

import "fmt"

func CollapseBoundaryError(operation string, err error) error {
	if err == nil {
		return nil
	}
	message := err.Error()
	if operation == "" {
		return fmt.Errorf("%s", message)
	}
	return fmt.Errorf("%s: %s", operation, message)
}
