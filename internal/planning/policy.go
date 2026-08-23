package planning

import (
	"example.com/skytrace-observatory/internal/domain"
	"fmt"
	"strings"
)

type Policy struct {
	MinimumMinutes  int
	MaximumMinutes  int
	ReservedMinutes int
	PreferredBands  []string
}

func DefaultPolicy() Policy {
	return Policy{MinimumMinutes: 12, MaximumMinutes: 180, ReservedMinutes: 3, PreferredBands: []string{"r", "g", "i"}}
}
func (p Policy) Validate() error {
	if p.MinimumMinutes < 1 {
		return domain.Invalid("policy minimum", "must be positive")
	}
	if p.MaximumMinutes < p.MinimumMinutes {
		return domain.Invalid("policy maximum", "must not precede minimum")
	}
	if p.ReservedMinutes < 0 {
		return domain.Invalid("policy reserve", "cannot be negative")
	}
	if len(p.PreferredBands) == 0 {
		return domain.Invalid("policy bands", "must not be empty")
	}
	return nil
}
func (p Policy) ClampMinutes(minutes int) int {
	if minutes < p.MinimumMinutes {
		return p.MinimumMinutes
	}
	if minutes > p.MaximumMinutes {
		return p.MaximumMinutes
	}
	return minutes
}
func (p Policy) UsableMinutes(minutes int) int {
	usable := p.ClampMinutes(minutes) - p.ReservedMinutes
	if usable < 0 {
		return 0
	}
	return usable
}
func (p Policy) IsPreferred(band string) bool {
	needle := strings.ToLower(strings.TrimSpace(band))
	for index := range p.PreferredBands {
		if strings.ToLower(p.PreferredBands[index]) == needle {
			return true
		}
	}
	return false
}
func (p Policy) FilterPreferred(exposures []domain.Exposure) []domain.Exposure {
	out := make([]domain.Exposure, 0, len(exposures))
	for _, exposure := range exposures {
		if p.IsPreferred(exposure.Band) {
			out = append(out, exposure)
		}
	}
	return out
}
func (p Policy) Describe() string {
	return strings.Join(p.PreferredBands, ",") + " bands with " + itoa(p.ReservedMinutes) + " minute reserve"
}
func itoa(value int) string { return fmt.Sprintf("%d", value) }
