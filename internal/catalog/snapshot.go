package catalog

import (
	"sort"
	"time"

	"example.com/skytrace-observatory/internal/domain"
)

type CatalogSnapshot struct {
	CapturedAt time.Time                  `json:"captured_at"`
	Targets    []domain.Target            `json:"targets"`
	Profiles   []domain.InstrumentProfile `json:"profiles"`
	Labels     map[string]string          `json:"labels"`
}

func CaptureSnapshot(targets *TargetStore, profiles *ProfileStore) CatalogSnapshot {
	values := targets.List()
	configs := profiles.ListEnabled()
	labels := make(map[string]string, len(values))
	for _, target := range values {
		labels[target.ID] = target.Label()
	}
	return CatalogSnapshot{CapturedAt: time.Now().UTC(), Targets: values, Profiles: configs, Labels: labels}
}

func (s CatalogSnapshot) TargetByID(id string) (domain.Target, bool) {
	for _, target := range s.Targets {
		if target.ID == id {
			return target.Clone(), true
		}
	}
	return domain.Target{}, false
}

func (s CatalogSnapshot) ProfileByID(id string) (domain.InstrumentProfile, bool) {
	for _, profile := range s.Profiles {
		if profile.ID == id {
			return profile.Clone(), true
		}
	}
	return domain.InstrumentProfile{}, false
}

func (s CatalogSnapshot) TargetIDs() []string {
	out := make([]string, 0, len(s.Targets))
	for _, target := range s.Targets {
		out = append(out, target.ID)
	}
	sort.Strings(out)
	return out
}

func (s CatalogSnapshot) ProfileIDs() []string {
	out := make([]string, 0, len(s.Profiles))
	for _, profile := range s.Profiles {
		out = append(out, profile.ID)
	}
	sort.Strings(out)
	return out
}

func (s CatalogSnapshot) HasTarget(id string) bool {
	_, ok := s.TargetByID(id)
	return ok
}

func (s CatalogSnapshot) HasProfile(id string) bool {
	_, ok := s.ProfileByID(id)
	return ok
}

func (s CatalogSnapshot) IsFresh(maxAge time.Duration) bool {
	if s.CapturedAt.IsZero() {
		return false
	}
	return time.Since(s.CapturedAt) <= maxAge
}

func (s CatalogSnapshot) Summary() map[string]int {
	return map[string]int{"targets": len(s.Targets), "profiles": len(s.Profiles), "labels": len(s.Labels)}
}

func (s CatalogSnapshot) Clone() CatalogSnapshot {
	clone := CatalogSnapshot{CapturedAt: s.CapturedAt, Targets: make([]domain.Target, 0, len(s.Targets)), Profiles: make([]domain.InstrumentProfile, 0, len(s.Profiles)), Labels: map[string]string{}}
	for _, target := range s.Targets {
		clone.Targets = append(clone.Targets, target.Clone())
	}
	for _, profile := range s.Profiles {
		clone.Profiles = append(clone.Profiles, profile.Clone())
	}
	for key, value := range s.Labels {
		clone.Labels[key] = value
	}
	return clone
}
