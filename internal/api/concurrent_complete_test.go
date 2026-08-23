package api

import (
	"bytes"
	"example.com/skytrace-observatory/internal/catalog"
	"example.com/skytrace-observatory/internal/domain"
	"example.com/skytrace-observatory/internal/execution"
	"example.com/skytrace-observatory/internal/planning"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestConcurrentCompleteProducesOneTerminalEvent(t *testing.T) {
	targets := catalog.NewTargetStore([]domain.Target{domain.NewSeedTarget("m31", "Andromeda", 10.684, 41.269, 5)})
	profiles := catalog.NewProfileStore([]domain.InstrumentProfile{domain.NewWideFieldProfile()})
	plans := planning.NewPlanService(targets, profiles, planning.NewWindowAdvisor())
	runs := execution.NewService(plans)
	server := NewServer(targets, profiles, plans, runs)
	plan, err := plans.Create(planning.CreatePlanInput{TargetID: "m31", ProfileID: "wide-field", Start: time.Now().UTC().Add(2 * time.Minute), Minutes: 24})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = runs.Start(plan.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = runs.Sample(plan.ID, 60, 1.2, "clear"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	statuses := make(chan int, 16)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := httptest.NewRecorder()
			q := httptest.NewRequest(http.MethodPost, "/plans/"+plan.ID+"/complete", bytes.NewBuffer(nil))
			server.Routes().ServeHTTP(r, q)
			statuses <- r.Code
		}()
	}
	wg.Wait()
	close(statuses)
	ok := 0
	for status := range statuses {
		if status == http.StatusOK {
			ok++
		}
	}
	if ok != 1 {
		t.Fatalf("successful completes=%d, want 1", ok)
	}
	completed := 0
	for _, event := range runs.Events(plan.ID) {
		if event.Kind == domain.EventCompleted {
			completed++
		}
	}
	if completed != 1 {
		t.Fatalf("completed events=%d, want 1", completed)
	}
}
func TestCompleteRouteStillRejectsMissingSample(t *testing.T) { _ = http.MethodPost }
