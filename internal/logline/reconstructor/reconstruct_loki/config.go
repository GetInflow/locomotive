package reconstruct_loki

import (
	"os"
	"strings"
)

// metadataAllowlist controls which fields are emitted as Loki structured
// metadata. Everything else is still relayed inside the log line (queryable
// with `| json`). Entries are gjson read-paths evaluated against the line
// object, with a fallback lookup against the stream labels (e.g. service_name).
//
// Read directly from the environment because the config package imports this
// package, so importing config here would create a cycle.
var metadataAllowlist = parseAllowlist(os.Getenv("LOCOMOTIVE_LOKI_METADATA_KEYS"))

const defaultAllowlist = "eventName,level,properties.requestId,properties.environment,service_name"

func parseAllowlist(v string) []string {
	if strings.TrimSpace(v) == "" {
		v = defaultAllowlist
	}

	parts := strings.Split(v, ",")

	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}

	return out
}
