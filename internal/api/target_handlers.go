package api

import (
	"example.com/skytrace-observatory/internal/catalog"
	"example.com/skytrace-observatory/internal/domain"
	"net/http"
	"strings"
	"time"
)

type targetRequest struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	RA       float64  `json:"ra"`
	Dec      float64  `json:"dec"`
	Priority int      `json:"priority"`
	Tags     []string `json:"tags"`
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ready", "targets": s.targets.Count()})
}
func (s *Server) listTargets(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"targets": s.targets.List()})
}
func (s *Server) createTarget(w http.ResponseWriter, r *http.Request) {
	var input targetRequest
	if err := readJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid target payload")
		return
	}
	id := strings.TrimSpace(input.ID)
	if id == "" {
		id = catalog.SuggestTargetID(input.Name)
	}
	target := domain.Target{ID: id, Name: input.Name, RA: input.RA, Dec: input.Dec, Priority: input.Priority, Tags: append([]string(nil), input.Tags...), CreatedAt: time.Now().UTC()}
	if err := catalog.ValidateTargetDraft(target); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.targets.Insert(target); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, target)
}
func (s *Server) listProfiles(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"profiles": s.profiles.ListEnabled()})
}
