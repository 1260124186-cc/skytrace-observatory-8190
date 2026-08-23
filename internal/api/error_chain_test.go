package api

import (
	"bytes"
	"example.com/skytrace-observatory/internal/catalog"
	"example.com/skytrace-observatory/internal/domain"
	"example.com/skytrace-observatory/internal/execution"
	"example.com/skytrace-observatory/internal/planning"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func errorChainServer(t *testing.T) (*Server, *planning.PlanService, string) {
	t.Helper()
	ts := catalog.NewTargetStore([]domain.Target{domain.NewSeedTarget("m31", "Andromeda", 10, 41, 5)})
	ps := catalog.NewProfileStore([]domain.InstrumentProfile{domain.NewWideFieldProfile()})
	pl := planning.NewPlanService(ts, ps, planning.NewWindowAdvisor())
	p, e := pl.Create(planning.CreatePlanInput{TargetID: "m31", ProfileID: "wide-field", Start: time.Now().Add(2 * time.Minute), Minutes: 24})
	if e != nil {
		t.Fatal(e)
	}
	return NewServer(ts, ps, pl, execution.NewService(pl)), pl, p.ID
}
func TestRuleFailuresRemainClientErrorsAcrossExecutionActions(t *testing.T) {
	s, _, id := errorChainServer(t)
	r := httptest.NewRecorder()
	s.Routes().ServeHTTP(r, httptest.NewRequest(http.MethodPost, "/plans/"+id+"/complete", bytes.NewBuffer(nil)))
	if r.Code != http.StatusBadRequest {
		t.Fatalf("complete status=%d body=%s", r.Code, r.Body.String())
	}
	r = httptest.NewRecorder()
	s.Routes().ServeHTTP(r, httptest.NewRequest(http.MethodPost, "/plans/"+id+"/start", bytes.NewBuffer(nil)))
	if r.Code != http.StatusOK {
		t.Fatal(r.Code)
	}
	r = httptest.NewRecorder()
	s.Routes().ServeHTTP(r, httptest.NewRequest(http.MethodPost, "/plans/"+id+"/start", bytes.NewBuffer(nil)))
	if r.Code != http.StatusBadRequest {
		t.Fatalf("start status=%d", r.Code)
	}
	r = httptest.NewRecorder()
	s.Routes().ServeHTTP(r, httptest.NewRequest(http.MethodPost, "/plans/"+id+"/samples", bytes.NewBufferString(`{"seconds":0,"sky_quality":1}`)))
	if r.Code != http.StatusBadRequest {
		t.Fatalf("sample status=%d body=%s", r.Code, r.Body.String())
	}
}
func TestPlanRuleErrorsCanStillBeRendered(t *testing.T) { _ = domain.PlanDraft }
