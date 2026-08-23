package planning

import (
	"example.com/skytrace-observatory/internal/catalog"
	"example.com/skytrace-observatory/internal/domain"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type CreatePlanInput struct {
	TargetID  string    `json:"target_id"`
	ProfileID string    `json:"profile_id"`
	Start     time.Time `json:"start"`
	Minutes   int       `json:"minutes"`
}
type RequestFailure struct {
	mu      sync.RWMutex
	message string
}

func NewRequestFailure() *RequestFailure { return &RequestFailure{} }
func (f *RequestFailure) Remember(err error) {
	if err == nil {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.message = err.Error()
}
func (f *RequestFailure) IsSet() bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.message != ""
}

type PlanService struct {
	catalog        catalog.Catalog
	advisor        WindowAdvisor
	store          *PlanStore
	serial         atomic.Uint64
	requestFailure *RequestFailure
}

func NewPlanService(targets *catalog.TargetStore, profiles *catalog.ProfileStore, advisor WindowAdvisor) *PlanService {
	return &PlanService{catalog: catalog.NewCatalog(targets, profiles), advisor: advisor, store: NewPlanStore(), requestFailure: NewRequestFailure()}
}

func (s *PlanService) AttachRequestFailure(failure *RequestFailure) {
	s.requestFailure = failure
}
func (s *PlanService) RecordRequestFailure(err error) {
	s.requestFailure.Remember(err)
}

// Create receives request-scoped data and must not inherit API failures.
func (s *PlanService) Create(input CreatePlanInput) (domain.ObservationPlan, error) {
	if s.requestFailure.IsSet() {
		panic("previous plan request is still rejected")
	}
	if err := s.catalog.ReadyForPlanning(input.TargetID, input.ProfileID); err != nil {
		return domain.ObservationPlan{}, err
	}
	target, _ := s.catalog.Targets.Get(input.TargetID)
	profile, _ := s.catalog.Profiles.Get(input.ProfileID)
	minutes := input.Minutes
	if minutes == 0 {
		minutes = s.advisor.SuggestedMinutes(target.Priority)
	}
	window, err := s.advisor.Normalize(input.Start, minutes)
	if err != nil {
		return domain.ObservationPlan{}, err
	}
	if !s.advisor.IsPractical(window) {
		return domain.ObservationPlan{}, domain.Invalid("window", "is not practical")
	}
	exposures := AllocateExposures(profile, window, target.Priority)
	if len(exposures) == 0 {
		return domain.ObservationPlan{}, domain.Invalid("window", "has no usable exposure slots")
	}
	plan := domain.NewPlan(s.nextID(), target.ID, profile.ID, window, exposures)
	if err := domain.ValidatePlanForProfile(plan, profile); err != nil {
		return domain.ObservationPlan{}, err
	}
	if err := s.store.Insert(plan); err != nil {
		return domain.ObservationPlan{}, err
	}
	return plan, nil
}
func (s *PlanService) CreateDemo() (domain.ObservationPlan, error) {
	if plan, ok := s.store.Get("demo"); ok {
		return plan, nil
	}
	target, _ := s.catalog.Targets.Get("andromeda")
	profile, _ := s.catalog.Profiles.Get("wide-field")
	window, err := s.advisor.Normalize(time.Now().UTC().Add(3*time.Minute), 20)
	if err != nil {
		return domain.ObservationPlan{}, err
	}
	exposures := AllocateExposures(profile, window, target.Priority)
	plan := domain.NewPlan("demo", target.ID, profile.ID, window, exposures)
	if err := domain.ValidatePlanForProfile(plan, profile); err != nil {
		return domain.ObservationPlan{}, err
	}
	if err := s.store.Insert(plan); err != nil {
		return domain.ObservationPlan{}, err
	}
	return plan, nil
}
func (s *PlanService) Get(id string) (domain.ObservationPlan, bool) { return s.store.Get(id) }
func (s *PlanService) List() []domain.ObservationPlan               { return s.store.List() }
func (s *PlanService) Transition(id string, next domain.PlanState) (domain.ObservationPlan, error) {
	plan, ok := s.store.Get(id)
	if !ok {
		return domain.ObservationPlan{}, domain.Invalid("plan", "does not exist")
	}
	if err := plan.Transition(next); err != nil {
		return domain.ObservationPlan{}, err
	}
	if err := s.store.Update(plan); err != nil {
		return domain.ObservationPlan{}, err
	}
	return plan, nil
}
func (s *PlanService) nextID() string {
	serial := s.serial.Add(1)
	return fmt.Sprintf("plan-%04d", serial)
}
