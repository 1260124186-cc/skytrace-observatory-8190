package catalog

import (
	"example.com/skytrace-observatory/internal/domain"
	"fmt"
)

type Catalog struct {
	Targets  *TargetStore
	Profiles *ProfileStore
}

func NewCatalog(targets *TargetStore, profiles *ProfileStore) Catalog {
	return Catalog{Targets: targets, Profiles: profiles}
}
func (c Catalog) ReadyForPlanning(targetID, profileID string) error {
	target, ok := c.Targets.Get(targetID)
	if !ok {
		return fmt.Errorf("catalog lookup: %w", domain.Invalid("target", "does not exist"))
	}
	if err := target.Validate(); err != nil {
		return err
	}
	profile, ok := c.Profiles.Get(profileID)
	if !ok {
		return domain.Invalid("profile", "does not exist")
	}
	if !profile.Enabled {
		return domain.Invalid("profile", "is disabled")
	}
	return nil
}
func (c Catalog) TargetLabels() []string {
	targets := c.Targets.List()
	out := make([]string, 0, len(targets))
	for _, target := range targets {
		out = append(out, target.Label())
	}
	return out
}
func (c Catalog) EnabledProfileCount() int { return len(c.Profiles.ListEnabled()) }
