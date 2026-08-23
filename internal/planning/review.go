package planning

import "example.com/skytrace-observatory/internal/domain"

type PlanReview struct {
	PlanID string   `json:"plan_id"`
	Ready  bool     `json:"ready"`
	Notes  []string `json:"notes"`
}

func Review(plan domain.ObservationPlan, profile domain.InstrumentProfile) PlanReview {
	notes := []string{}
	if !profile.Enabled {
		notes = append(notes, "instrument profile is disabled")
	}
	if !domain.FitsWindow(profile, plan.Window, plan.Exposures) {
		notes = append(notes, "exposures do not fit visible window")
	}
	if plan.TotalExposureSeconds() != plan.BudgetSeconds {
		notes = append(notes, "budget does not match exposures")
	}
	if plan.State != domain.PlanDraft {
		notes = append(notes, "plan is not awaiting execution")
	}
	return PlanReview{PlanID: plan.ID, Ready: len(notes) == 0, Notes: notes}
}
func (r PlanReview) Summary() string {
	if r.Ready {
		return "ready"
	}
	return "requires review"
}
func (r PlanReview) HasNote(note string) bool {
	for _, candidate := range r.Notes {
		if candidate == note {
			return true
		}
	}
	return false
}
