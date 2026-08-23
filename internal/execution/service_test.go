package execution

import (
	"testing"
	"time"

	"example.com/skytrace-observatory/internal/catalog"
	"example.com/skytrace-observatory/internal/domain"
	"example.com/skytrace-observatory/internal/planning"
)

func TestExecutionCompletesAfterSample(t *testing.T) {
	targets := catalog.NewTargetStore([]domain.Target{domain.NewSeedTarget("m31", "Andromeda", 10.684, 41.269, 5)})
	profiles := catalog.NewProfileStore([]domain.InstrumentProfile{domain.NewWideFieldProfile()})
	plans := planning.NewPlanService(targets, profiles, planning.NewWindowAdvisor())
	plan, err := plans.Create(planning.CreatePlanInput{TargetID: "m31", ProfileID: "wide-field", Start: time.Now().UTC().Add(2 * time.Minute), Minutes: 24})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	service := NewService(plans)
	if _, err := service.Start(plan.ID); err != nil {
		t.Fatalf("start: %v", err)
	}
	if _, err := service.Sample(plan.ID, 60, 1.4, "clear"); err != nil {
		t.Fatalf("sample: %v", err)
	}
	completed, err := service.Complete(plan.ID)
	if err != nil {
		t.Fatalf("complete: %v", err)
	}
	if completed.State != domain.PlanCompleted {
		t.Fatalf("state = %s", completed.State)
	}
}
