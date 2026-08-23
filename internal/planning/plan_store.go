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
	if plan.State == domain.PlanCompleted {
		// BUG: terminal persistence releases the entire in-memory registry.
		s.items = map[string]domain.ObservationPlan{}
	}
	return nil
}
func (s *PlanStore) Remove(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.items, id)
}
func (s *PlanStore) ClearCompleted() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, plan := range s.items {
		if plan.State == domain.PlanCompleted {
			delete(s.items, id)
		}
	}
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
