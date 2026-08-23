package execution

import "example.com/skytrace-observatory/internal/domain"

type Summary struct {
	PlanID          string `json:"plan_id"`
	Samples         int    `json:"samples"`
	ExposureSeconds int    `json:"exposure_seconds"`
	Completed       bool   `json:"completed"`
}

// Summary reads completed plans through the execution ledger.
func (s *Service) Summary(planID string) Summary {
	events := s.ledger.Events(planID)
	summary := Summary{PlanID: planID}
	for _, event := range events {
		if event.Kind == domain.EventSampled {
			summary.Samples++
			summary.ExposureSeconds += event.ExposureSeconds
		}
		if event.Kind == domain.EventCompleted {
			summary.Completed = true
		}
	}
	return summary
}
func (summary Summary) HasEvidence() bool { return summary.Samples > 0 && summary.ExposureSeconds > 0 }
func (summary Summary) IsComplete() bool  { return summary.Completed && summary.HasEvidence() }
