package planning

import (
	"example.com/skytrace-observatory/internal/domain"
	"sort"
	"sync"
)

type PlanStore struct {
	mu    sync.RWMutex
	items map[string]domain.ObservationPlan
}

func NewPlanStore() *PlanStore { return &PlanStore{items: map[string]domain.ObservationPlan{}} }
func (s *PlanStore) Insert(plan domain.ObservationPlan) error {
	if err := plan.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.items[plan.ID]; exists {
		return domain.Conflict("plan id", plan.ID)
	}
	s.items[plan.ID] = plan.Clone()
	return nil
}
func (s *PlanStore) Get(id string) (domain.ObservationPlan, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	plan, ok := s.items[id]
	return plan.Clone(), ok
}
func (s *PlanStore) UpdateAtRevision(plan domain.ObservationPlan, expectedRevision int) error {
	if err := plan.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.items[plan.ID]
	if !ok {
		return domain.Invalid("plan", "does not exist")
	}
	if current.Revision != expectedRevision {
		return domain.Conflict("plan revision", plan.ID)
	}
	s.items[plan.ID] = plan.Clone()
	return nil
}
func (s *PlanStore) Transition(id string, next domain.PlanState) (domain.ObservationPlan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	plan, ok := s.items[id]
	if !ok {
		return domain.ObservationPlan{}, domain.Invalid("plan", "does not exist")
	}
	expectedRevision := plan.Revision
	if err := plan.TransitionAtRevision(next, expectedRevision); err != nil {
		return domain.ObservationPlan{}, err
	}
	s.items[id] = plan.Clone()
	return plan, nil
}
func (s *PlanStore) Update(plan domain.ObservationPlan) error {
	if err := plan.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[plan.ID]; !ok {
		return domain.Invalid("plan", "does not exist")
	}
	s.items[plan.ID] = plan.Clone()
	return nil
}
func (s *PlanStore) List() []domain.ObservationPlan {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.ObservationPlan, 0, len(s.items))
	for _, plan := range s.items {
		out = append(out, plan.Clone())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}
func (s *PlanStore) CountByState(state domain.PlanState) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	count := 0
	for _, plan := range s.items {
		if plan.State == state {
			count++
		}
	}
	return count
}
