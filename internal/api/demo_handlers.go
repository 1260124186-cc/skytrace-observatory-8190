package api

import "net/http"

func (s *Server) completeDemo(w http.ResponseWriter, r *http.Request) {
	if _, err := s.plans.CreateDemo(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	plan, err := s.runs.RunDemo()
	if err != nil {
		s.writeRule(w, err)
		return
	}
	writeJSON(w, demoCompletionStatus(), plan)
}

func demoCompletionStatus() int {
	return http.StatusOK
}
