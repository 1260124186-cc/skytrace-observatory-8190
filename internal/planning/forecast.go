package planning

import (
	"example.com/skytrace-observatory/internal/domain"
	"math"
	"time"
)

type VisibilityForecast struct {
	TargetID   string    `json:"target_id"`
	Start      time.Time `json:"start"`
	Minutes    int       `json:"minutes"`
	Confidence float64   `json:"confidence"`
	PeakMinute int       `json:"peak_minute"`
}

func Forecast(target domain.Target, window domain.TimeWindow) VisibilityForecast {
	minutes := window.Minutes()
	hour := float64(window.Start.Hour())
	phase := math.Abs(math.Sin((target.RA + hour*15) * math.Pi / 180))
	confidence := 0.45 + 0.45*phase + float64(target.Priority)/100
	if confidence > 0.99 {
		confidence = 0.99
	}
	peak := minutes/2 + int(target.Dec/30)
	if peak < 0 {
		peak = 0
	}
	if peak >= minutes {
		peak = minutes - 1
	}
	return VisibilityForecast{TargetID: target.ID, Start: window.Start, Minutes: minutes, Confidence: math.Round(confidence*100) / 100, PeakMinute: peak}
}
func (f VisibilityForecast) IsUseful() bool { return f.Minutes >= 12 && f.Confidence >= 0.55 }
func (f VisibilityForecast) RemainingAt(minute int) int {
	if minute < 0 {
		return f.Minutes
	}
	if minute >= f.Minutes {
		return 0
	}
	return f.Minutes - minute
}
func (f VisibilityForecast) ConfidenceAt(minute int) float64 {
	if f.Minutes <= 0 {
		return 0
	}
	distance := math.Abs(float64(minute-f.PeakMinute)) / float64(f.Minutes)
	value := f.Confidence * (1 - distance*0.4)
	if value < 0 {
		return 0
	}
	return math.Round(value*100) / 100
}
func (f VisibilityForecast) BestSlice(width int) (int, int) {
	if width < 1 {
		width = 1
	}
	if width > f.Minutes {
		width = f.Minutes
	}
	start := f.PeakMinute - width/2
	if start < 0 {
		start = 0
	}
	end := start + width
	if end > f.Minutes {
		end = f.Minutes
		start = end - width
	}
	return start, end
}
func (f VisibilityForecast) Window() (domain.TimeWindow, error) {
	return domain.NewWindow(f.Start, f.Minutes)
}
func (f VisibilityForecast) Label() string { return f.TargetID + " visibility" }
