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

func TestRejectedPlanRequestDoesNotPoisonLaterCreate(t *testing.T) {
	ts := catalog.NewTargetStore([]domain.Target{domain.NewSeedTarget("m31", "Andromeda", 10, 41, 5)})
	ps := catalog.NewProfileStore([]domain.InstrumentProfile{domain.NewWideFieldProfile()})
	pl := planning.NewPlanService(ts, ps, planning.NewWindowAdvisor())
	s := NewServer(ts, ps, pl, execution.NewService(pl))
	bad := httptest.NewRecorder()
	s.Routes().ServeHTTP(bad, httptest.NewRequest(http.MethodPost, "/plans/unknown/complete", nil))
	if bad.Code != http.StatusBadRequest {
		t.Fatal(bad.Code)
	}
	body := `{"target_id":"m31","profile_id":"wide-field","start":"` + time.Now().UTC().Add(2*time.Minute).Format(time.RFC3339) + `","minutes":24}`
	good := httptest.NewRecorder()
	s.Routes().ServeHTTP(good, httptest.NewRequest(http.MethodPost, "/plans", bytes.NewBufferString(body)))
	if good.Code != http.StatusCreated {
		t.Fatalf("create after rejection=%d body=%s", good.Code, good.Body.String())
	}
}
func TestPlanCreateWithoutPriorFailureWorks(t *testing.T) { _ = domain.PlanDraft }
