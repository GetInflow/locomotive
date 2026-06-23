package reconstruct_loki

import (
	"encoding/json"
	"regexp"

	"github.com/tidwall/gjson"
)

// Loki per-entry structured metadata limits (defaults). Stay safely under them
// and spill any overflow into the log line rather than dropping the entry.
const (
	maxMetadataEntries = 128
	maxMetadataBytes   = 60 * 1024 // headroom under Loki's 64KB cap
)

// Loki structured metadata keys must look like label names.
var keySanitizer = regexp.MustCompile(`[^A-Za-z0-9_]`)

// buildLineObject produces a single, always-valid JSON object that carries the
// full log payload: an optional base object, every attribute (structure
// preserved via json.RawMessage), and the original message. This becomes the
// Loki log line so all fields remain queryable with `| json`.
func buildLineObject(baseJSON []byte, attrs map[string]string, message string) []byte {
	obj := map[string]json.RawMessage{}

	if len(baseJSON) > 0 && json.Valid(baseJSON) {
		// Ignore errors: if baseJSON is not an object, obj simply stays empty.
		_ = json.Unmarshal(baseJSON, &obj)
	}

	for k, v := range attrs {
		if json.Valid([]byte(v)) {
			obj[k] = json.RawMessage(v)
		} else {
			b, _ := json.Marshal(v)
			obj[k] = b
		}
	}

	if message != "" {
		if _, exists := obj["message"]; !exists {
			b, _ := json.Marshal(message)
			obj["message"] = b
		}
	}

	out, err := json.Marshal(obj)
	if err != nil {
		// Guaranteed-valid fallback so a single bad value can never break JSON.
		b, _ := json.Marshal(message)
		return b
	}

	return out
}

// buildMetadata returns a flat string->string JSON object for the allowlisted
// fields only. Values are read (never written) via gjson/labels, keys are
// sanitized, and the result is marshaled with encoding/json so it is always
// valid and within Loki's per-entry caps.
func buildMetadata(lineJSON []byte, labels map[string]string) []byte {
	meta := map[string]string{}
	size := 0

	for _, path := range metadataAllowlist {
		if len(meta) >= maxMetadataEntries {
			break
		}

		var (
			val   string
			found bool
		)

		if lv, ok := labels[path]; ok {
			val, found = lv, true
		} else if res := gjson.GetBytes(lineJSON, path); res.Exists() {
			val, found = res.String(), true
		}

		if !found {
			continue
		}

		key := keySanitizer.ReplaceAllString(path, "_")

		if size+len(key)+len(val) > maxMetadataBytes {
			continue
		}

		meta[key] = val
		size += len(key) + len(val)
	}

	out, err := json.Marshal(meta)
	if err != nil {
		return []byte(`{}`)
	}

	return out
}
