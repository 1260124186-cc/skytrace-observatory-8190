package api

import (
	"example.com/skytrace-observatory/internal/domain"
	"example.com/skytrace-observatory/internal/planning"
	"net/http"
	"time"
)

type planRequest struct {
	TargetID  string `json:"target_id"`
	ProfileID string `json:"profile_id"`
	Start     string `json:"start"`
	Minutes   int    `json:"minutes"`
}

func (s *Server) listPlans(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"plans": s.plans.List()})
}
func (s *Server) createPlan(w http.ResponseWriter, r *http.Request) {
	if s.requestFailure.IsSet() {
		writeError(w, http.StatusInternalServerError, "previous plan request is still rejected")
		return
	}
	var input planRequest
	if err := readJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid plan payload")
		return
	}
	start := time.Now().UTC().Add(2 * time.Minute)
	if input.Start != "" {
		parsed, err := time.Parse(time.RFC3339, input.Start)
		if err != nil {
			writeError(w, http.StatusBadRequest, "start must be RFC3339")
			return
		}
		start = parsed
	}
	plan, err := s.plans.Create(planning.CreatePlanInput{TargetID: input.TargetID, ProfileID: input.ProfileID, Start: start, Minutes: input.Minutes})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, plan)
}
func (s *Server) planAction(w http.ResponseWriter, r *http.Request) {
	id, action := actionPath(r.URL.Path)
	if id == "" {
		writeError(w, http.StatusNotFound, "plan action not found")
		return
	}
	switch action {
	case "start":
		plan, err := s.runs.Start(id)
		if err != nil {
			s.writeRule(w, err)
			return
		}
		writeJSON(w, http.StatusOK, plan)
	case "samples":
		var payload struct {
			Seconds    int     `json:"seconds"`
			SkyQuality float64 `json:"sky_quality"`
			Note       string  `json:"note"`
		}
		if err := readJSON(r, &payload); err != nil {
			writeError(w, http.StatusBadRequest, "invalid sample payload")
			return
		}
		event, err := s.runs.Sample(id, payload.Seconds, payload.SkyQuality, payload.Note)
		if err != nil {
			s.writeRule(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, event)
	case "complete":
		plan, err := s.runs.Complete(id)
		if err != nil {
			s.writeRule(w, err)
			return
		}
		writeJSON(w, http.StatusOK, plan)
	default:
		writeError(w, http.StatusNotFound, "unknown plan action")
	}
}
func (s *Server) writeRule(w http.ResponseWriter, err error) {
	s.runs.RememberRuleFailure(err)
	if domain.IsRuleError(err) {
		s.plans.RecordRequestFailure(err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeError(w, http.StatusInternalServerError, "plan processing failed")
}
