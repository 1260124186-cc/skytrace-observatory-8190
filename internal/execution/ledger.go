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
func (l *Ledger) AppendStarted(event domain.ExecutionEvent) error {
	if err := event.Validate(); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.hasKindLocked(event.PlanID, domain.EventStarted) {
		return domain.Invalid("execution", "already started")
	}
	l.byPlan[event.PlanID] = append(l.byPlan[event.PlanID], event.Clone())
	return nil
}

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
	return l.eventsLocked(planID)
}
func (l *Ledger) HasKind(planID string, kind domain.EventKind) bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.hasKindLocked(planID, kind)
}
func (l *Ledger) hasKindLocked(planID string, kind domain.EventKind) bool {
	for _, event := range l.byPlan[planID] {
		if event.Kind == kind {
			return true
		}
	}
	return false
}
func (l *Ledger) eventsLocked(planID string) []domain.ExecutionEvent {
	events := append([]domain.ExecutionEvent(nil), l.byPlan[planID]...)
	sort.Slice(events, func(i, j int) bool { return events[i].At.Before(events[j].At) })
	return events
}
func (l *Ledger) SampleTotal(planID string) int {
	l.mu.RLock()
	defer l.mu.RUnlock()
	total := 0
	for _, event := range l.byPlan[planID] {
		if event.Kind == domain.EventSampled {
			total += event.ExposureSeconds
		}
	}
	return total
}
func (l *Ledger) Last(planID string) (domain.ExecutionEvent, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	events := l.eventsLocked(planID)
	if len(events) == 0 {
		return domain.ExecutionEvent{}, false
	}
	return events[len(events)-1], true
}
