package domain

import (
	"fmt"
	"strings"
	"time"
)

type PlanState string

const (
	PlanDraft     PlanState = "draft"
	PlanActive    PlanState = "active"
	PlanCompleted PlanState = "completed"
	PlanCancelled PlanState = "cancelled"
)

type Exposure struct {
	Band    string `json:"band"`
	Seconds int    `json:"seconds"`
	Repeat  int    `json:"repeat"`
}
type ObservationPlan struct {
	ID            string     `json:"id"`
	TargetID      string     `json:"target_id"`
	ProfileID     string     `json:"profile_id"`
	Window        TimeWindow `json:"window"`
	Exposures     []Exposure `json:"exposures"`
	State         PlanState  `json:"state"`
	BudgetSeconds int        `json:"budget_seconds"`
	CreatedAt     time.Time  `json:"created_at"`
	Revision      int        `json:"revision"`
}

func NewPlan(id, targetID, profileID string, window TimeWindow, exposures []Exposure) ObservationPlan {
	budget := 0
	for _, ex := range exposures {
		budget += ex.Seconds * ex.Repeat
	}
	return ObservationPlan{ID: id, TargetID: targetID, ProfileID: profileID, Window: window, Exposures: append([]Exposure(nil), exposures...), State: PlanDraft, BudgetSeconds: budget, CreatedAt: time.Now().UTC(), Revision: 1}
}
func (p ObservationPlan) Validate() error {
	if strings.TrimSpace(p.ID) == "" {
		return Missing("plan id")
	}
	if strings.TrimSpace(p.TargetID) == "" {
		return Missing("plan target")
	}
	if strings.TrimSpace(p.ProfileID) == "" {
		return Missing("plan profile")
	}
	if err := p.Window.Validate(); err != nil {
		return err
	}
	if len(p.Exposures) == 0 {
		return Invalid("exposures", "must not be empty")
	}
	if p.BudgetSeconds <= 0 {
		return Invalid("budget", "must be positive")
	}
	return nil
}
func (p ObservationPlan) CanTransition(next PlanState) bool {
	switch p.State {
	case PlanDraft:
		return next == PlanActive || next == PlanCancelled
	case PlanActive:
		return next == PlanCompleted || next == PlanCancelled
	default:
		return false
	}
}
func (p *ObservationPlan) TransitionAtRevision(next PlanState, expectedRevision int) error {
	if p.Revision != expectedRevision {
		return Invalid("plan", "was modified concurrently")
	}
	return p.Transition(next)
}
func (p *ObservationPlan) Transition(next PlanState) error {
	if !p.CanTransition(next) {
		return Invalid("plan state", fmt.Sprintf("cannot move from %s to %s", p.State, next))
	}
	p.State = next
	p.Revision++
	return nil
}
func (p ObservationPlan) TotalExposureSeconds() int {
	total := 0
	for _, ex := range p.Exposures {
		total += ex.Seconds * ex.Repeat
	}
	return total
}
func (p ObservationPlan) Clone() ObservationPlan {
	p.Exposures = append([]Exposure(nil), p.Exposures...)
	return p
}
