package domain

import "strings"

type ExposureSequence struct {
	Steps []Exposure `json:"steps"`
	Label string     `json:"label"`
}

func NewExposureSequence(label string, steps []Exposure) ExposureSequence {
	return ExposureSequence{Label: strings.TrimSpace(label), Steps: append([]Exposure(nil), steps...)}
}

func (s ExposureSequence) Validate(profile InstrumentProfile) error {
	if s.Label == "" {
		return Missing("sequence label")
	}
	if len(s.Steps) == 0 {
		return Invalid("sequence", "needs at least one step")
	}
	return ValidateExposures(profile, s.Steps, s.TotalSeconds())
}

func (s ExposureSequence) TotalSeconds() int {
	total := 0
	for _, step := range s.Steps {
		total += step.Seconds * step.Repeat
	}
	return total
}

func (s ExposureSequence) StepCount() int {
	count := 0
	for _, step := range s.Steps {
		count += step.Repeat
	}
	return count
}

func (s ExposureSequence) Bands() []string {
	seen := map[string]bool{}
	out := []string{}
	for _, step := range s.Steps {
		if !seen[step.Band] {
			seen[step.Band] = true
			out = append(out, step.Band)
		}
	}
	return out
}

func (s ExposureSequence) UsesBand(band string) bool {
	for _, candidate := range s.Steps {
		if strings.EqualFold(candidate.Band, band) {
			return true
		}
	}
	return false
}

func (s ExposureSequence) Shorten(seconds int) ExposureSequence {
	copySteps := append([]Exposure(nil), s.Steps...)
	remaining := seconds
	for index := len(copySteps) - 1; index >= 0 && remaining > 0; index-- {
		step := &copySteps[index]
		for step.Repeat > 0 && remaining >= step.Seconds {
			step.Repeat--
			remaining -= step.Seconds
		}
	}
	filtered := make([]Exposure, 0, len(copySteps))
	for _, step := range copySteps {
		if step.Repeat > 0 {
			filtered = append(filtered, step)
		}
	}
	return ExposureSequence{Label: s.Label, Steps: filtered}
}

func (s ExposureSequence) Clone() ExposureSequence {
	return ExposureSequence{Label: s.Label, Steps: append([]Exposure(nil), s.Steps...)}
}
