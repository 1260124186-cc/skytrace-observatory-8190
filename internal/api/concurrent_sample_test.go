package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"example.com/skytrace-observatory/internal/catalog"
	"example.com/skytrace-observatory/internal/domain"
	"example.com/skytrace-observatory/internal/execution"
	"example.com/skytrace-observatory/internal/planning"
)

func TestConcurrentSamplesNeverExceedPlanBudget(t *testing.T) {
	targets := catalog.NewTargetStore([]domain.Target{domain.NewSeedTarget("m31", "Andromeda", 10.684, 41.269, 5)})
	profiles := catalog.NewProfileStore([]domain.InstrumentProfile{domain.NewWideFieldProfile()})
	plans := planning.NewPlanService(targets, profiles, planning.NewWindowAdvisor())
	runs := execution.NewService(plans)
	server := NewServer(targets, profiles, plans, runs)
	plan, err := plans.Create(planning.CreatePlanInput{TargetID: "m31", ProfileID: "wide-field", Start: time.Now().UTC().Add(2 * time.Minute), Minutes: 18})
	if err != nil {
		t.Fatalf("create plan: %v", err)
	}
	if _, err := runs.Start(plan.ID); err != nil {
		t.Fatalf("start plan: %v", err)
	}

	const callers = 4
	start := make(chan struct{})
	codes := make(chan int, callers)
	var wg sync.WaitGroup
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			payload, _ := json.Marshal(map[string]any{"seconds": 600, "sky_quality": 1.2, "note": "parallel"})
			request := httptest.NewRequest(http.MethodPost, "/plans/"+plan.ID+"/samples", bytes.NewReader(payload))
			response := httptest.NewRecorder()
			server.Routes().ServeHTTP(response, request)
			codes <- response.Code
		}()
	}
	close(start)
	wg.Wait()
	close(codes)

	successes := 0
	for code := range codes {
		if code == http.StatusCreated {
			successes++
		}
	}
	summary := runs.Summary(plan.ID)
	if summary.ExposureSeconds > plan.BudgetSeconds {
		t.Fatalf("parallel samples used %d seconds, budget is %d", summary.ExposureSeconds, plan.BudgetSeconds)
	}
	if successes < 1 || successes > 2 {
		t.Fatalf("successful samples = %d, want at least one and no more than two", successes)
	}
}
