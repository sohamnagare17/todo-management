// Package internalapi serves the cluster-only endpoints the Auth service calls
// (ARC-3, ARC-4). The ingress never routes /internal paths.
package internalapi

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	httptransport "github.com/go-kit/kit/transport/http"
)

// SecretHeader carries the shared service secret (api/todo.yaml, serviceSecret).
const SecretHeader = "X-Service-Secret"

// Route is the owns-team route pattern.
const Route = "GET /internal/v1/users/{userId}/owns-team"

// TeamOwnership answers whether a user owns at least one team workspace.
type TeamOwnership interface {
	OwnsTeam(ctx context.Context, userID string) (bool, error)
}

// NoTeams is the stub used until workspaces exist (M2-09 replaces it, DLV-11).
type NoTeams struct{}

// OwnsTeam always answers false.
func (NoTeams) OwnsTeam(context.Context, string) (bool, error) { return false, nil }

type ownsTeamRequest struct{ UserID string }

type ownsTeamResponse struct {
	OwnsTeam bool `json:"ownsTeam"`
}

var errUnauthorized = errors.New("unauthorized")

// makeOwnsTeamEndpoint is the go-kit endpoint layer (ARC-6).
func makeOwnsTeamEndpoint(svc TeamOwnership) endpoint.Endpoint {
	return func(ctx context.Context, req any) (any, error) {
		owns, err := svc.OwnsTeam(ctx, req.(ownsTeamRequest).UserID)
		if err != nil {
			return nil, err
		}
		return ownsTeamResponse{OwnsTeam: owns}, nil
	}
}

// NewOwnsTeamHandler is the go-kit HTTP transport for the owns-team check.
// Calls without the correct secret get 401 before reaching the endpoint.
func NewOwnsTeamHandler(svc TeamOwnership, secret string) http.Handler {
	kit := httptransport.NewServer(
		makeOwnsTeamEndpoint(svc),
		func(_ context.Context, r *http.Request) (any, error) {
			return ownsTeamRequest{UserID: r.PathValue("userId")}, nil
		},
		httptransport.EncodeJSONResponse,
		httptransport.ServerErrorEncoder(encodeError),
	)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get(SecretHeader)
		if secret == "" || subtle.ConstantTimeCompare([]byte(got), []byte(secret)) != 1 {
			encodeError(r.Context(), errUnauthorized, w)
			return
		}
		kit.ServeHTTP(w, r)
	})
}

// encodeError writes a minimal problem+json body; the full API toolkit arrives with M0-06.
func encodeError(_ context.Context, err error, w http.ResponseWriter) {
	status, code := http.StatusInternalServerError, "internal_error"
	if errors.Is(err, errUnauthorized) {
		status, code = http.StatusUnauthorized, "unauthorized"
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"type": "about:blank", "title": http.StatusText(status), "status": status, "code": code,
	})
}
