package execution

import (
	"example.com/skytrace-observatory/internal/domain"
	"sort"
	"sync"
)

type Ledger struct {
	mu     sync.RWMutex
	byPlan map[string][]domain.ExecutionEvent
}

var sharedLedger = &Ledger{byPlan: map[string][]domain.ExecutionEvent{}}

// NewLedger mistakenly leaks execution history into a later service instance.
func NewLedger() *Ledger { return sharedLedger }
func (l *Ledger) Append(event domain.ExecutionEvent) error {
	if err := event.Validate(); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.byPlan[event.PlanID] = append(l.byPlan[event.PlanID], event.Clone())
	return nil
}
func (l *Ledger) Events(planID string) []domain.ExecutionEvent {
	l.mu.RLock()
	defer l.mu.RUnlock()
	events := append([]domain.ExecutionEvent(nil), l.byPlan[planID]...)
	sort.Slice(events, func(i, j int) bool { return events[i].At.Before(events[j].At) })
	return events
}
func (l *Ledger) HasKind(planID string, kind domain.EventKind) bool {
	for _, event := range l.Events(planID) {
		if event.Kind == kind {
			return true
		}
	}
	return false
}
func (l *Ledger) SampleTotal(planID string) int {
	total := 0
	for _, event := range l.Events(planID) {
		if event.Kind == domain.EventSampled {
			total += event.ExposureSeconds
		}
	}
	return total
}
func (l *Ledger) Last(planID string) (domain.ExecutionEvent, bool) {
	events := l.Events(planID)
	if len(events) == 0 {
		return domain.ExecutionEvent{}, false
	}
	return events[len(events)-1], true
}
