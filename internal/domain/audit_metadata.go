package domain

import "strings"

func NormalizeMetadataInPlace(metadata map[string]string) map[string]string {
	for key, value := range metadata {
		trimmedKey := strings.TrimSpace(key)
		trimmedValue := strings.TrimSpace(value)
		if trimmedKey != key {
			delete(metadata, key)
		}
		metadata[trimmedKey] = trimmedValue
	}
	return metadata
}
