package domain

import (
	"strings"
	"time"
)

type InstrumentProfile struct {
	ID                 string    `json:"id"`
	Name               string    `json:"name"`
	Bands              []string  `json:"bands"`
	MaxExposureSeconds int       `json:"max_exposure_seconds"`
	SetupSeconds       int       `json:"setup_seconds"`
	Enabled            bool      `json:"enabled"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func NewWideFieldProfile() InstrumentProfile {
	return InstrumentProfile{ID: "wide-field", Name: "Wide Field Imager", Bands: []string{"g", "r", "i"}, MaxExposureSeconds: 180, SetupSeconds: 90, Enabled: true, UpdatedAt: time.Now().UTC()}
}
func (p InstrumentProfile) Validate() error {
	if strings.TrimSpace(p.ID) == "" {
		return Missing("profile id")
	}
	if strings.TrimSpace(p.Name) == "" {
		return Missing("profile name")
	}
	if len(p.Bands) == 0 {
		return Invalid("bands", "must not be empty")
	}
	if p.MaxExposureSeconds < 10 {
		return Invalid("max exposure", "must be at least 10 seconds")
	}
	if p.SetupSeconds < 0 {
		return Invalid("setup", "cannot be negative")
	}
	return nil
}
func (p InstrumentProfile) Supports(band string) bool {
	for _, candidate := range p.Bands {
		if strings.EqualFold(candidate, band) {
			return true
		}
	}
	return false
}
func (p InstrumentProfile) ExposureSlots(minutes int) int {
	usable := minutes*60 - p.SetupSeconds
	if usable <= 0 {
		return 0
	}
	return usable / p.MaxExposureSeconds
}
func (p InstrumentProfile) Clone() InstrumentProfile {
	p.Bands = append([]string(nil), p.Bands...)
	return p
}
