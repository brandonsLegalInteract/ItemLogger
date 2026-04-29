package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// parseFieldFlags merges the typed flag values, the repeatable --field
// key=value pairs, and the optional --fields-file JSON into a single map of
// reference-name → value. Later sources override earlier ones, so the
// resolution order is:
//
//	typedFields  →  --field flags  →  --fields-file
//
// This means an explicit flag beats the default-derived typed flag, and a
// file (which is the most "scripty" source) beats both.
func parseFieldFlags(typedFields map[string]any, fieldKVs []string, fieldsFilePath string) (map[string]any, error) {
	out := make(map[string]any, len(typedFields)+len(fieldKVs)+8)
	for k, v := range typedFields {
		out[k] = v
	}

	for _, kv := range fieldKVs {
		eq := strings.IndexByte(kv, '=')
		if eq <= 0 {
			return nil, fmt.Errorf("--field must be ref.name=value, got %q", kv)
		}
		key := strings.TrimSpace(kv[:eq])
		val := kv[eq+1:]
		if key == "" {
			return nil, fmt.Errorf("--field has empty key in %q", kv)
		}
		out[key] = val
	}

	if fieldsFilePath != "" {
		data, err := os.ReadFile(fieldsFilePath)
		if err != nil {
			return nil, fmt.Errorf("read --fields-file: %w", err)
		}
		var fileFields map[string]any
		if err := json.Unmarshal(data, &fileFields); err != nil {
			return nil, fmt.Errorf("parse --fields-file as JSON object: %w", err)
		}
		for k, v := range fileFields {
			out[k] = v
		}
	}

	return out, nil
}
