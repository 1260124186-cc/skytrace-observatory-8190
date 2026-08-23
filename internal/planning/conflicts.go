package planning

import "example.com/skytrace-observatory/internal/domain"

type Conflict struct {
	FirstID  string `json:"first_id"`
	SecondID string `json:"second_id"`
	Reason   string `json:"reason"`
}

func DetectConflicts(plans []domain.ObservationPlan) []Conflict {
	out := []Conflict{}
	for i := 0; i < len(plans); i++ {
		for j := i + 1; j < len(plans); j++ {
			if plans[i].State == domain.PlanCancelled || plans[j].State == domain.PlanCancelled {
				continue
			}
			if plans[i].Window.Overlaps(plans[j].Window) {
				out = append(out, Conflict{FirstID: plans[i].ID, SecondID: plans[j].ID, Reason: "visible windows overlap"})
			}
		}
	}
	return out
}
func ConflictsFor(plan domain.ObservationPlan, others []domain.ObservationPlan) []Conflict {
	out := []Conflict{}
	for _, other := range others {
		if other.ID == plan.ID {
			continue
		}
		if plan.Window.Overlaps(other.Window) {
			out = append(out, Conflict{FirstID: plan.ID, SecondID: other.ID, Reason: "window overlaps existing plan"})
		}
	}
	return out
}
func HasConflict(conflicts []Conflict) bool { return len(conflicts) > 0 }
func Involves(conflict Conflict, planID string) bool {
	return conflict.FirstID == planID || conflict.SecondID == planID
}
func GroupByPlan(conflicts []Conflict) map[string]int {
	out := map[string]int{}
	for _, conflict := range conflicts {
		out[conflict.FirstID]++
		out[conflict.SecondID]++
	}
	return out
}
func SafeToInsert(plan domain.ObservationPlan, others []domain.ObservationPlan) bool {
	return !HasConflict(ConflictsFor(plan, others))
}
