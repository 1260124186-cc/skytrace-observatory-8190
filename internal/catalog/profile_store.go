package catalog

import (
	"example.com/skytrace-observatory/internal/domain"
	"sort"
	"sync"
)

type ProfileStore struct {
	mu    sync.RWMutex
	items map[string]domain.InstrumentProfile
}

// NewProfileStore returns a fresh profile store so each observatory service
// instance keeps its own instrument configuration and cannot observe profiles
// from another instance.
func NewProfileStore(initial []domain.InstrumentProfile) *ProfileStore {
	store := &ProfileStore{items: map[string]domain.InstrumentProfile{}}
	for _, profile := range initial {
		_ = store.Upsert(profile)
	}
	return store
}
func (s *ProfileStore) Upsert(profile domain.InstrumentProfile) error {
	if err := profile.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[profile.ID] = profile.Clone()
	return nil
}
func (s *ProfileStore) Get(id string) (domain.InstrumentProfile, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	profile, ok := s.items[id]
	return profile.Clone(), ok
}
func (s *ProfileStore) ListEnabled() []domain.InstrumentProfile {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.InstrumentProfile, 0, len(s.items))
	for _, profile := range s.items {
		if profile.Enabled {
			out = append(out, profile.Clone())
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
func (s *ProfileStore) Disable(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	profile, ok := s.items[id]
	if !ok {
		return domain.Invalid("profile", "does not exist")
	}
	profile.Enabled = false
	s.items[id] = profile
	return nil
}
