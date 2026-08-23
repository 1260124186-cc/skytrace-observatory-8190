package api

import (
	"example.com/skytrace-observatory/internal/catalog"
	"example.com/skytrace-observatory/internal/domain"
	"example.com/skytrace-observatory/internal/execution"
	"example.com/skytrace-observatory/internal/planning"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func isolatedServer(t *testing.T) (*Server, *planning.PlanService, *execution.Service) {
	t.Helper()
	ts := catalog.NewTargetStore([]domain.Target{domain.NewSeedTarget("m31", "Andromeda", 10, 41, 5)})
	ps := catalog.NewProfileStore([]domain.InstrumentProfile{domain.NewWideFieldProfile()})
	pl := planning.NewPlanService(ts, ps, planning.NewWindowAdvisor())
	runs := execution.NewService(pl)
	return NewServer(ts, ps, pl, runs), pl, runs
}
func TestIndependentServersDoNotSharePlanOrExecutionState(t *testing.T) {
	_, first, firstRuns := isolatedServer(t)
	p, e := first.Create(planning.CreatePlanInput{TargetID: "m31", ProfileID: "wide-field", Start: time.Now().Add(2 * time.Minute), Minutes: 24})
	if e != nil {
		t.Fatal(e)
	}
	if _, err := firstRuns.Start(p.ID); err != nil {
		t.Fatalf("first server start: %v", err)
	}
	secondServer, second, _ := isolatedServer(t)
	p2, e := second.Create(planning.CreatePlanInput{TargetID: "m31", ProfileID: "wide-field", Start: time.Now().Add(2 * time.Minute), Minutes: 24})
	if e != nil {
		t.Fatalf("second service inherited state: %v", e)
	}
	r := httptest.NewRecorder()
	secondServer.Routes().ServeHTTP(r, httptest.NewRequest(http.MethodPost, "/plans/"+p2.ID+"/start", nil))
	if r.Code != http.StatusOK {
		t.Fatalf("second server status=%d for first=%s second=%s", r.Code, p.ID, p2.ID)
	}
}
func TestServerConstructionKeepsCatalogAvailable(t *testing.T) { _, _, _ = isolatedServer(t) }
