package domain

import (
	"time"
)

type TimeWindow struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

func NewWindow(start time.Time, minutes int) (TimeWindow, error) {
	if minutes <= 0 {
		return TimeWindow{}, Invalid("minutes", "must be positive")
	}
	end := start.Add(time.Duration(minutes) * time.Minute)
	window := TimeWindow{Start: start.UTC(), End: end.UTC()}
	return window, window.Validate()
}
func (w TimeWindow) Validate() error {
	if w.Start.IsZero() {
		return Missing("window start")
	}
	if !w.End.After(w.Start) {
		return Invalid("window", "end must be after start")
	}
	if w.Duration() > 12*time.Hour {
		return Invalid("window", "cannot exceed twelve hours")
	}
	return nil
}

type WindowPhase string

const (
	WindowFuture WindowPhase = "future"
	WindowOpen   WindowPhase = "open"
	WindowClosed WindowPhase = "closed"
)

func (w TimeWindow) Phase(at time.Time) WindowPhase {
	switch {
	case at.Before(w.Start):
		return WindowFuture
	case !at.Before(w.End):
		return WindowClosed
	default:
		return WindowOpen
	}
}

func (w TimeWindow) IsFuture(at time.Time) bool { return w.Phase(at) == WindowFuture }
func (w TimeWindow) IsOpen(at time.Time) bool   { return w.Phase(at) == WindowOpen }
func (w TimeWindow) IsClosed(at time.Time) bool { return w.Phase(at) == WindowClosed }
func (w TimeWindow) Duration() time.Duration    { return w.End.Sub(w.Start) }
func (w TimeWindow) Minutes() int               { return int(w.Duration().Minutes()) }
func (w TimeWindow) Contains(at time.Time) bool { return !at.Before(w.Start) && !at.After(w.End) }
func (w TimeWindow) Overlaps(other TimeWindow) bool {
	return w.Start.Before(other.End) && other.Start.Before(w.End)
}
