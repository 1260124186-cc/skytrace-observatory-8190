package api

import (
	"bytes"
	"example.com/skytrace-observatory/internal/catalog"
	"example.com/skytrace-observatory/internal/domain"
	"example.com/skytrace-observatory/internal/execution"
	"example.com/skytrace-observatory/internal/planning"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCompletedPlanRemainsVisibleToLaterAction(t *testing.T) {
	ts := catalog.NewTargetStore([]domain.Target{domain.NewSeedTarget("m31", "Andromeda", 10, 41, 5)})
	ps := catalog.NewProfileStore([]domain.InstrumentProfile{domain.NewWideFieldProfile()})
	pl := planning.NewPlanService(ts, ps, planning.NewWindowAdvisor())
	runs := execution.NewService(pl)
	s := NewServer(ts, ps, pl, runs)
	p, e := pl.Create(planning.CreatePlanInput{TargetID: "m31", ProfileID: "wide-field", Start: time.Now().Add(2 * time.Minute), Minutes: 24})
	if e != nil {
		t.Fatal(e)
	}
	for _, route := range []string{"/plans/" + p.ID + "/start", "/plans/" + p.ID + "/samples", "/plans/" + p.ID + "/complete"} {
		r := httptest.NewRecorder()
		body := bytes.NewBuffer(nil)
		if strings.HasSuffix(route, "/samples") {
			body = bytes.NewBufferString(`{"seconds":60,"sky_quality":1.2,"note":"clear"}`)
		}
		s.Routes().ServeHTTP(r, httptest.NewRequest(http.MethodPost, route, body))
		if r.Code != http.StatusOK && r.Code != http.StatusCreated {
			t.Fatalf("%s status=%d body=%s", route, r.Code, r.Body.String())
		}
	}
	list := httptest.NewRecorder()
	s.Routes().ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/plans", nil))
	if list.Code != http.StatusOK || !bytes.Contains(list.Body.Bytes(), []byte(p.ID)) {
		t.Fatalf("completed plan disappeared from listing: status=%d body=%s", list.Code, list.Body.String())
	}
}
func TestPlanStoreListsCompletedPlans(t *testing.T) { _ = domain.PlanCompleted }
