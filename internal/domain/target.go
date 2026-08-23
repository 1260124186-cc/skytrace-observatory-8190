package domain

import (
	"math"
	"strings"
	"time"
)

type Target struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	RA        float64   `json:"ra"`
	Dec       float64   `json:"dec"`
	Priority  int       `json:"priority"`
	Tags      []string  `json:"tags"`
	CreatedAt time.Time `json:"created_at"`
}

func NewSeedTarget(id, name string, ra, dec float64, priority int) Target {
	return Target{ID: id, Name: name, RA: ra, Dec: dec, Priority: priority, Tags: []string{"seed"}, CreatedAt: time.Now().UTC()}
}
func (t Target) Validate() error {
	if strings.TrimSpace(t.ID) == "" {
		return Missing("target id")
	}
	if strings.TrimSpace(t.Name) == "" {
		return Missing("target name")
	}
	if math.IsNaN(t.RA) || t.RA < 0 || t.RA >= 360 {
		return Invalid("ra", "must be within [0, 360)")
	}
	if math.IsNaN(t.Dec) || t.Dec < -90 || t.Dec > 90 {
		return Invalid("dec", "must be within [-90, 90]")
	}
	if t.Priority < 1 || t.Priority > 5 {
		return Invalid("priority", "must be between 1 and 5")
	}
	return nil
}
func (t Target) NormalizedName() string {
	return strings.ToLower(strings.Join(strings.Fields(t.Name), " "))
}
func (t Target) ScoreWeight() float64 { return float64(t.Priority)*10 + (90-math.Abs(t.Dec))/18 }
func (t Target) IsNorthern() bool     { return t.Dec >= 0 }
func (t Target) Label() string        { return t.Name + " (" + t.ID + ")" }
func (t Target) Clone() Target {
	copyTags := append([]string(nil), t.Tags...)
	t.Tags = copyTags
	return t
}
