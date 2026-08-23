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

func NewLedger() *Ledger { return &Ledger{byPlan: map[string][]domain.ExecutionEvent{}} }
func (l *Ledger) Append(event domain.ExecutionEvent) error {
	if err := event.Validate(); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if event.IsTerminal() {
		for _, existing := range l.byPlan[event.PlanID] {
			if existing.Kind == event.Kind {
				return domain.Invalid("execution", "terminal event already recorded")
			}
			if existing.IsTerminal() {
				return domain.Invalid("execution", "plan already reached terminal state")
			}
		}
	}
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
