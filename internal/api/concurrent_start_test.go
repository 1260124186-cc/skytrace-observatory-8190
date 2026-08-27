package api

import (
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync"
	"testing"
	"time"

	"example.com/skytrace-observatory/internal/catalog"
	"example.com/skytrace-observatory/internal/domain"
	"example.com/skytrace-observatory/internal/execution"
	"example.com/skytrace-observatory/internal/planning"
)

func TestConcurrentPlanStartsAreIdempotent(t *testing.T) {
	runtime.GOMAXPROCS(1)
	for attempt := 0; attempt < 100; attempt++ {
		targets := catalog.NewTargetStore([]domain.Target{domain.NewSeedTarget("m31", "Andromeda", 10.684, 41.269, 5)})
		profiles := catalog.NewProfileStore([]domain.InstrumentProfile{domain.NewWideFieldProfile()})
		plans := planning.NewPlanService(targets, profiles, planning.NewWindowAdvisor())
		plan, err := plans.Create(planning.CreatePlanInput{
			TargetID: "m31", ProfileID: "wide-field", Start: time.Now().UTC().Add(2 * time.Minute), Minutes: 24,
		})
		if err != nil {
			t.Fatalf("create plan: %v", err)
		}
		runs := execution.NewService(plans)
		server := NewServer(targets, profiles, plans, runs).Routes()

		const callers = 16
		start := make(chan struct{})
		statuses := make(chan int, callers)
		var wg sync.WaitGroup
		for i := 0; i < callers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				req := httptest.NewRequest(http.MethodPost, "/plans/"+plan.ID+"/start", nil)
				res := httptest.NewRecorder()
				server.ServeHTTP(res, req)
				statuses <- res.Code
			}()
		}
		close(start)
		wg.Wait()
		close(statuses)

		successes := 0
		for status := range statuses {
			if status == http.StatusOK {
				successes++
			}
		}
		if successes != 1 {
			t.Fatalf("attempt %d: concurrent start successes = %d, want 1", attempt, successes)
		}
		started := 0
		for _, event := range runs.Events(plan.ID) {
			if event.Kind == domain.EventStarted {
				started++
			}
		}
		if started != 1 {
			t.Fatalf("attempt %d: started events = %d, want 1", attempt, started)
		}
	}
}
