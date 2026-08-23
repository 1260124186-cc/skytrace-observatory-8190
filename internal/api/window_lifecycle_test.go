package api

import (
 "bytes"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"
 "example.com/skytrace-observatory/internal/catalog"
 "example.com/skytrace-observatory/internal/domain"
 "example.com/skytrace-observatory/internal/execution"
 "example.com/skytrace-observatory/internal/planning"
)
func TestObservationWindowLifecycleRejectsEarlyStartAndKeepsOpenWindows(t *testing.T) {
 targets:=catalog.NewTargetStore([]domain.Target{domain.NewSeedTarget("m31","Andromeda",10,41,5)})
 profiles:=catalog.NewProfileStore([]domain.InstrumentProfile{domain.NewWideFieldProfile()})
 plans:=planning.NewPlanService(targets,profiles,planning.NewWindowAdvisor()); runs:=execution.NewService(plans); h:=NewServer(targets,profiles,plans,runs).Routes()
 open:=time.Now().UTC().Add(-2*time.Minute).Truncate(time.Second)
 r:=httptest.NewRecorder(); q:=httptest.NewRequest(http.MethodPost,"/plans",bytes.NewBufferString(`{"target_id":"m31","profile_id":"wide-field","start":"`+open.Format(time.RFC3339)+`","minutes":20}`)); h.ServeHTTP(r,q)
 if r.Code!=http.StatusCreated { t.Fatalf("open window create status=%d body=%s",r.Code,r.Body.String()) }
 var created domain.ObservationPlan; _=json.Unmarshal(r.Body.Bytes(),&created)
 if !created.Window.Start.Equal(open) { t.Fatalf("window start shifted to %s, want %s",created.Window.Start,open) }
 future:=time.Now().UTC().Add(10*time.Minute).Truncate(time.Second)
 r=httptest.NewRecorder(); q=httptest.NewRequest(http.MethodPost,"/plans",bytes.NewBufferString(`{"target_id":"m31","profile_id":"wide-field","start":"`+future.Format(time.RFC3339)+`","minutes":20}`)); h.ServeHTTP(r,q)
 if r.Code!=http.StatusCreated { t.Fatalf("future create status=%d body=%s",r.Code,r.Body.String()) }
 var upcoming domain.ObservationPlan; _=json.Unmarshal(r.Body.Bytes(),&upcoming)
 r=httptest.NewRecorder(); q=httptest.NewRequest(http.MethodPost,"/plans/"+upcoming.ID+"/start",nil); h.ServeHTTP(r,q)
 if r.Code!=http.StatusBadRequest { t.Fatalf("early start status=%d body=%s",r.Code,r.Body.String()) }
}
