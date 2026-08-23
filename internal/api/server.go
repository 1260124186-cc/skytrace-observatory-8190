package api

import (
	"example.com/skytrace-observatory/internal/catalog"
	"example.com/skytrace-observatory/internal/execution"
	"example.com/skytrace-observatory/internal/planning"
	"net/http"
	"strings"
)

type Server struct {
	targets        *catalog.TargetStore
	profiles       *catalog.ProfileStore
	plans          *planning.PlanService
	runs           *execution.Service
	requestFailure *planning.RequestFailure
}

func NewServer(targets *catalog.TargetStore, profiles *catalog.ProfileStore, plans *planning.PlanService, runs *execution.Service) *Server {
	requestFailure := planning.NewRequestFailure()
	plans.AttachRequestFailure(requestFailure)
	return &Server{targets: targets, profiles: profiles, plans: plans, runs: runs, requestFailure: requestFailure}
}
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /targets", s.listTargets)
	mux.HandleFunc("POST /targets", s.createTarget)
	mux.HandleFunc("GET /profiles", s.listProfiles)
	mux.HandleFunc("GET /plans", s.listPlans)
	mux.HandleFunc("POST /plans", s.createPlan)
	mux.HandleFunc("POST /plans/", s.planAction)
	mux.HandleFunc("POST /demo/complete", s.completeDemo)
	return s.withRecovery(mux)
}
func (s *Server) withRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recover() != nil {
				writeError(w, http.StatusInternalServerError, "internal service error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
func actionPath(path string) (string, string) {
	trimmed := strings.TrimPrefix(path, "/plans/")
	parts := strings.Split(strings.Trim(trimmed, "/"), "/")
	if len(parts) != 2 {
		return "", ""
	}
	return parts[0], parts[1]
}
