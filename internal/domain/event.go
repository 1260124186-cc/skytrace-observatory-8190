package domain

import (
	"strings"
	"time"
)

type EventKind string

const (
	EventStarted   EventKind = "started"
	EventSampled   EventKind = "sampled"
	EventCompleted EventKind = "completed"
	EventCancelled EventKind = "cancelled"
)

type ExecutionEvent struct {
	ID              string    `json:"id"`
	PlanID          string    `json:"plan_id"`
	Kind            EventKind `json:"kind"`
	At              time.Time `json:"at"`
	ExposureSeconds int       `json:"exposure_seconds,omitempty"`
	SkyQuality      float64   `json:"sky_quality,omitempty"`
	Note            string    `json:"note,omitempty"`
}

func NewEvent(id, planID string, kind EventKind, at time.Time) ExecutionEvent {
	return ExecutionEvent{ID: id, PlanID: planID, Kind: kind, At: at.UTC()}
}
func (e ExecutionEvent) Validate() error {
	if strings.TrimSpace(e.ID) == "" {
		return Missing("event id")
	}
	if strings.TrimSpace(e.PlanID) == "" {
		return Missing("event plan")
	}
	if e.At.IsZero() {
		return Missing("event time")
	}
	switch e.Kind {
	case EventStarted, EventSampled, EventCompleted, EventCancelled:
	default:
		return Invalid("event kind", "is unknown")
	}
	if e.Kind == EventSampled && (e.ExposureSeconds <= 0 || e.SkyQuality <= 0) {
		return Invalid("sample", "needs exposure and sky quality")
	}
	return nil
}
func (e ExecutionEvent) IsTerminal() bool {
	return e.Kind == EventCompleted || e.Kind == EventCancelled
}
func (e ExecutionEvent) Clone() ExecutionEvent { return e }
