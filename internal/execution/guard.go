package execution

import (
	"example.com/skytrace-observatory/internal/domain"
)

func CanStart(plan domain.ObservationPlan, ledger *Ledger) error {
	if plan.State != domain.PlanDraft {
		return domain.Invalid("plan state", "must be draft before start")
	}
	if ledger.HasKind(plan.ID, domain.EventStarted) {
		return domain.Invalid("execution", "already started")
	}
	return nil
}
// CanSample validates the immutable preconditions for a sample. The budget
// check is intentionally NOT performed here because, under concurrent
// samplers, it would observe a stale total and admit samples that together
// exceed the plan budget. The authoritative budget check is performed
// atomically with the append by Ledger.ReserveSample.
func CanSample(plan domain.ObservationPlan, seconds int, quality float64) error {
	if plan.State != domain.PlanActive {
		return domain.Invalid("plan state", "must be active before sample")
	}
	if seconds <= 0 {
		return domain.Invalid("sample exposure", "must be positive")
	}
	if quality < 0.1 || quality > 10 {
		return domain.Invalid("sky quality", "must be within [0.1, 10]")
	}
	return nil
}
func CanComplete(plan domain.ObservationPlan, ledger *Ledger) error {
	if plan.State != domain.PlanActive {
		return domain.Invalid("plan state", "must be active before completion")
	}
	if !ledger.HasKind(plan.ID, domain.EventSampled) {
		return domain.Invalid("execution", "requires at least one sample")
	}
	return nil
}
func CanCancel(plan domain.ObservationPlan) error {
	if plan.State == domain.PlanCompleted || plan.State == domain.PlanCancelled {
		return domain.Invalid("plan state", "is terminal")
	}
	return nil
}
