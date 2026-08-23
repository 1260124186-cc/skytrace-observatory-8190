package execution

import (
	"example.com/skytrace-observatory/internal/domain"
	"time"
)

func CanStart(plan domain.ObservationPlan, ledger *Ledger) error {
	if plan.State != domain.PlanDraft {
		return domain.Invalid("plan state", "must be draft before start")
	}
	now := time.Now().UTC()
	switch plan.Window.Phase(now) {
	case domain.WindowFuture:
		return domain.Invalid("window", "has not opened yet")
	case domain.WindowClosed:
		return domain.Invalid("window", "is closed")
	}
	if ledger.HasKind(plan.ID, domain.EventStarted) {
		return domain.Invalid("execution", "already started")
	}
	return nil
}
func CanSample(plan domain.ObservationPlan, ledger *Ledger, seconds int, quality float64) error {
	if plan.State != domain.PlanActive {
		return domain.Invalid("plan state", "must be active before sample")
	}
	if seconds <= 0 {
		return domain.Invalid("sample exposure", "must be positive")
	}
	if quality < 0.1 || quality > 10 {
		return domain.Invalid("sky quality", "must be within [0.1, 10]")
	}
	if ledger.SampleTotal(plan.ID)+seconds > plan.BudgetSeconds {
		return domain.Invalid("sample exposure", "would exceed plan budget")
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
