// Package apiversion names the API version prefix (FR-API-08, AP-3). Routing
// itself lives in the services.
package apiversion

// Prefix starts every path of product V1. Auth paths use AuthPrefix (ARC-12).
const (
	Prefix     = "/v1"
	AuthPrefix = Prefix + "/auth"
)

// Path joins Prefix and p, e.g. Path("/tasks") == "/v1/tasks".
func Path(p string) string { return Prefix + p }
