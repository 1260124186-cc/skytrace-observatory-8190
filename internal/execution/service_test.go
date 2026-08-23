package execution

import (
	"testing"

	"example.com/skytrace-observatory/internal/catalog"
	"example.com/skytrace-observatory/internal/domain"
	"example.com/skytrace-observatory/internal/planning"
)

func TestRunDemoCompletesFreshPlan(t *testing.T) {
	targets := catalog.NewTargetStore([]domain.Target{domain.NewSeedTarget("andromeda", "Andromeda", 10.684, 41.269, 5)})
	profiles := catalog.NewProfileStore([]domain.InstrumentProfile{domain.NewWideFieldProfile()})
	plans := planning.NewPlanService(targets, profiles, planning.NewWindowAdvisor())
	runs := NewService(plans)
	if _, err := plans.CreateDemo(); err != nil {
		t.Fatalf("create demo: %v", err)
	}
	completed, err := runs.RunDemo()
	if err != nil {
		t.Fatalf("run demo: %v", err)
	}
	if completed.State != domain.PlanCompleted {
		t.Fatalf("state=%s, want completed", completed.State)
	}
	if len(runs.Events("demo")) != 3 {
		t.Fatalf("events=%d, want start/sample/complete", len(runs.Events("demo")))
	}
}
