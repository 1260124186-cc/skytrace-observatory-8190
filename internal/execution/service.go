package execution

import (
	"example.com/skytrace-observatory/internal/domain"
	"example.com/skytrace-observatory/internal/planning"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type Service struct {
	plans  *planning.PlanService
	ledger *Ledger
	serial atomic.Uint64
	locks  sync.Map // map[string]*sync.Mutex
}

func NewService(plans *planning.PlanService) *Service {
	return &Service{plans: plans, ledger: NewLedger()}
}
func (s *Service) lockFor(planID string) *sync.Mutex {
	v, _ := s.locks.LoadOrStore(planID, &sync.Mutex{})
	return v.(*sync.Mutex)
}
func (s *Service) Start(planID string) (domain.ObservationPlan, error) {
	mu := s.lockFor(planID)
	mu.Lock()
	defer mu.Unlock()

	plan, ok := s.plans.Get(planID)
	if !ok {
		return domain.ObservationPlan{}, domain.Invalid("plan", "does not exist")
	}
	if err := CanStart(plan, s.ledger); err != nil {
		return domain.ObservationPlan{}, err
	}
	updated, err := s.plans.Transition(planID, domain.PlanActive)
	if err != nil {
		return domain.ObservationPlan{}, err
	}
	if err := s.ledger.AppendStarted(domain.NewEvent(s.nextID(), planID, domain.EventStarted, time.Now())); err != nil {
		return domain.ObservationPlan{}, err
	}
	return updated, nil
}
func (s *Service) Sample(planID string, seconds int, quality float64, note string) (domain.ExecutionEvent, error) {
	mu := s.lockFor(planID)
	mu.Lock()
	defer mu.Unlock()

	plan, ok := s.plans.Get(planID)
	if !ok {
		return domain.ExecutionEvent{}, domain.Invalid("plan", "does not exist")
	}
	if err := CanSample(plan, s.ledger, seconds, quality); err != nil {
		return domain.ExecutionEvent{}, err
	}
	event := domain.NewEvent(s.nextID(), planID, domain.EventSampled, time.Now())
	event.ExposureSeconds = seconds
	event.SkyQuality = quality
	event.Note = note
	if err := s.ledger.Append(event); err != nil {
		return domain.ExecutionEvent{}, err
	}
	return event, nil
}
func (s *Service) Complete(planID string) (domain.ObservationPlan, error) {
	mu := s.lockFor(planID)
	mu.Lock()
	defer mu.Unlock()

	plan, ok := s.plans.Get(planID)
	if !ok {
		return domain.ObservationPlan{}, domain.Invalid("plan", "does not exist")
	}
	if err := CanComplete(plan, s.ledger); err != nil {
		return domain.ObservationPlan{}, err
	}
	updated, err := s.plans.Transition(planID, domain.PlanCompleted)
	if err != nil {
		return domain.ObservationPlan{}, err
	}
	if err := s.ledger.Append(domain.NewEvent(s.nextID(), planID, domain.EventCompleted, time.Now())); err != nil {
		return domain.ObservationPlan{}, err
	}
	return updated, nil
}
func (s *Service) Events(planID string) []domain.ExecutionEvent { return s.ledger.Events(planID) }
func (s *Service) RunDemo() (domain.ObservationPlan, error) {
	plan, ok := s.plans.Get("demo")
	if !ok {
		return domain.ObservationPlan{}, domain.Invalid("demo", "is not initialized")
	}
	if plan.State == domain.PlanDraft {
		if _, err := s.Start(plan.ID); err != nil {
			return domain.ObservationPlan{}, err
		}
	}
	if !s.ledger.HasKind(plan.ID, domain.EventSampled) {
		if _, err := s.Sample(plan.ID, 60, 1.3, "demo sample"); err != nil {
			return domain.ObservationPlan{}, err
		}
	}
	return s.Complete(plan.ID)
}
func (s *Service) nextID() string { return fmt.Sprintf("event-%04d", s.serial.Add(1)) }
