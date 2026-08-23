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

func TestTargetEndpointCreatesTarget(t *testing.T) {
	targets := catalog.NewTargetStore([]domain.Target{domain.NewSeedTarget("andromeda", "Andromeda", 10.684, 41.269, 5)})
	profiles := catalog.NewProfileStore([]domain.InstrumentProfile{domain.NewWideFieldProfile()})
	plans := planning.NewPlanService(targets, profiles, planning.NewWindowAdvisor())
	server := NewServer(targets, profiles, plans, execution.NewService(plans))
	request := httptest.NewRequest(http.MethodPost, "/targets", bytes.NewBufferString(`{"name":"Triangulum","ra":23.4,"dec":30.6,"priority":4}`))
	response := httptest.NewRecorder()
	server.Routes().ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if !targets.HasName("Triangulum") {
		t.Fatal("target was not stored")
	}
}
