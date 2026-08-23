package planning

import (
	"example.com/skytrace-observatory/internal/domain"
	"time"
)

type WindowAdvisor struct {
	minimum time.Duration
	lead    time.Duration
}

func NewWindowAdvisor() WindowAdvisor {
	return WindowAdvisor{minimum: 12 * time.Minute, lead: time.Minute}
}
func (a WindowAdvisor) Normalize(start time.Time, minutes int) (domain.TimeWindow, error) {
	if start.IsZero() {
		start = time.Now().UTC().Add(a.lead)
	}
	if minutes < int(a.minimum.Minutes()) {
		minutes = int(a.minimum.Minutes())
	}
	return domain.NewWindow(start.UTC(), minutes)
}
func (a WindowAdvisor) IsPractical(window domain.TimeWindow) bool {
	// A window is practical as long as it still has usable time left, which
	// includes both windows that are already open and windows that will open
	// in the future. Only a closed window is rejected, so a plan whose
	// execution time has already begun can still be created.
	now := time.Now().UTC()
	return window.Duration() >= a.minimum && !window.IsClosed(now)
}

func (a WindowAdvisor) ValidateLifecycle(window domain.TimeWindow) error {
	if err := window.Validate(); err != nil {
		return err
	}
	if window.Duration() < a.minimum {
		return domain.Invalid("window", "is shorter than the minimum duration")
	}
	return nil
}
func (a WindowAdvisor) SuggestedMinutes(priority int) int {
	switch priority {
	case 5:
		return 42
	case 4:
		return 32
	case 3:
		return 25
	default:
		return 18
	}
}
func (a WindowAdvisor) Split(window domain.TimeWindow, parts int) []domain.TimeWindow {
	if parts < 1 {
		return nil
	}
	duration := window.Duration() / time.Duration(parts)
	out := make([]domain.TimeWindow, 0, parts)
	for i := 0; i < parts; i++ {
		start := window.Start.Add(time.Duration(i) * duration)
		out = append(out, domain.TimeWindow{Start: start, End: start.Add(duration)})
	}
	return out
}
