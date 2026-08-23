package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/skytrace-observatory/internal/catalog"
	"example.com/skytrace-observatory/internal/domain"
	"example.com/skytrace-observatory/internal/execution"
	"example.com/skytrace-observatory/internal/planning"
)

func TestDemoCompletionRetryIsIdempotent(t *testing.T) {
	targets := catalog.NewTargetStore([]domain.Target{domain.NewSeedTarget("andromeda", "Andromeda", 10.684, 41.269, 5)})
	profiles := catalog.NewProfileStore([]domain.InstrumentProfile{domain.NewWideFieldProfile()})
	plans := planning.NewPlanService(targets, profiles, planning.NewWindowAdvisor())
	runs := execution.NewService(plans)
	h := NewServer(targets, profiles, plans, runs).Routes()

	first := httptest.NewRecorder()
	h.ServeHTTP(first, httptest.NewRequest(http.MethodPost, "/demo/complete", bytes.NewBuffer(nil)))
	if first.Code != http.StatusOK {
		t.Fatalf("first completion status=%d body=%s", first.Code, first.Body.String())
	}

	second := httptest.NewRecorder()
	h.ServeHTTP(second, httptest.NewRequest(http.MethodPost, "/demo/complete", bytes.NewBuffer(nil)))
	if second.Code != http.StatusOK {
		t.Fatalf("retry completion status=%d body=%s", second.Code, second.Body.String())
	}

	events := runs.Events("demo")
	var sampled, completed int
	for _, event := range events {
		switch event.Kind {
		case domain.EventSampled:
			sampled++
		case domain.EventCompleted:
			completed++
		}
	}
	if sampled != 1 || completed != 1 {
		t.Fatalf("retry appended lifecycle events: sampled=%d completed=%d events=%#v", sampled, completed, events)
	}
}
