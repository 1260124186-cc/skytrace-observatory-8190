package catalog

import (
	"example.com/skytrace-observatory/internal/domain"
	"sort"
	"sync"
	"time"
)

type TargetStore struct {
	mu     sync.RWMutex
	byID   map[string]domain.Target
	byName map[string]string
}

// NewTargetStore returns a fresh target store so each observatory service
// instance keeps its own catalog and cannot observe targets from another
// instance.
func NewTargetStore(initial []domain.Target) *TargetStore {
	store := &TargetStore{byID: map[string]domain.Target{}, byName: map[string]string{}}
	for _, target := range initial {
		_ = store.Insert(target)
	}
	return store
}
func (s *TargetStore) Insert(target domain.Target) error {
	if err := target.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.byID[target.ID]; exists {
		return domain.Conflict("target id", target.ID)
	}
	key := target.NormalizedName()
	if _, exists := s.byName[key]; exists {
		return domain.Conflict("target name", target.Name)
	}
	if target.CreatedAt.IsZero() {
		target.CreatedAt = time.Now().UTC()
	}
	s.byID[target.ID] = target.Clone()
	s.byName[key] = target.ID
	return nil
}
func (s *TargetStore) Get(id string) (domain.Target, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.byID[id]
	return value.Clone(), ok
}
func (s *TargetStore) List() []domain.Target {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]domain.Target, 0, len(s.byID))
	for _, value := range s.byID {
		values = append(values, value.Clone())
	}
	sort.Slice(values, func(i, j int) bool { return values[i].Name < values[j].Name })
	return values
}
func (s *TargetStore) Count() int { s.mu.RLock(); defer s.mu.RUnlock(); return len(s.byID) }
func (s *TargetStore) HasName(name string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.byName[domain.Target{Name: name}.NormalizedName()]
	return ok
}
