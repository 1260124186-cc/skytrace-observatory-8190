package planning

import (
	"testing"
	"time"

	"example.com/skytrace-observatory/internal/catalog"
	"example.com/skytrace-observatory/internal/domain"
)

func TestCreatePlanAllocatesDraftExposureSequence(t *testing.T) {
	targets := catalog.NewTargetStore([]domain.Target{domain.NewSeedTarget("m31", "Andromeda", 10.684, 41.269, 5)})
	profiles := catalog.NewProfileStore([]domain.InstrumentProfile{domain.NewWideFieldProfile()})
	service := NewPlanService(targets, profiles, NewWindowAdvisor())
	plan, err := service.Create(CreatePlanInput{TargetID: "m31", ProfileID: "wide-field", Start: time.Now().UTC().Add(2 * time.Minute), Minutes: 24})
	if err != nil {
		t.Fatalf("create plan: %v", err)
	}
	if plan.State != domain.PlanDraft {
		t.Fatalf("state = %s", plan.State)
	}
	if len(plan.Exposures) == 0 || plan.BudgetSeconds <= 0 {
		t.Fatalf("expected usable exposure sequence: %#v", plan)
	}
}
