package domain

import (
	"math"
	"time"
)

type AltitudeSample struct {
	At       time.Time `json:"at"`
	Altitude float64   `json:"altitude"`
}

func EstimateAltitude(target Target, at time.Time, latitude float64) float64 {
	hourAngle := math.Mod((float64(at.Hour())+float64(at.Minute())/60)*15-target.RA+540, 360) - 180
	declination := target.Dec * math.Pi / 180
	observer := latitude * math.Pi / 180
	hour := hourAngle * math.Pi / 180
	value := math.Sin(observer)*math.Sin(declination) + math.Cos(observer)*math.Cos(declination)*math.Cos(hour)
	if value > 1 {
		value = 1
	}
	if value < -1 {
		value = -1
	}
	return math.Asin(value) * 180 / math.Pi
}

func SampleAltitude(target Target, window TimeWindow, latitude float64, count int) []AltitudeSample {
	if count < 1 {
		return nil
	}
	out := make([]AltitudeSample, 0, count)
	step := window.Duration() / time.Duration(count)
	for index := 0; index < count; index++ {
		at := window.Start.Add(time.Duration(index) * step)
		out = append(out, AltitudeSample{At: at, Altitude: EstimateAltitude(target, at, latitude)})
	}
	return out
}

func PeakAltitude(samples []AltitudeSample) AltitudeSample {
	best := AltitudeSample{}
	for index, sample := range samples {
		if index == 0 || sample.Altitude > best.Altitude {
			best = sample
		}
	}
	return best
}

func MeanAltitude(samples []AltitudeSample) float64 {
	if len(samples) == 0 {
		return 0
	}
	total := 0.0
	for _, sample := range samples {
		total += sample.Altitude
	}
	return total / float64(len(samples))
}

func AboveHorizon(samples []AltitudeSample, minimum float64) []AltitudeSample {
	out := make([]AltitudeSample, 0, len(samples))
	for _, sample := range samples {
		if sample.Altitude >= minimum {
			out = append(out, sample)
		}
	}
	return out
}

func LongestVisibleRun(samples []AltitudeSample, minimum float64) int {
	best := 0
	current := 0
	for _, sample := range samples {
		if sample.Altitude >= minimum {
			current++
			if current > best {
				best = current
			}
			continue
		}
		current = 0
	}
	return best
}

func IsObservable(target Target, window TimeWindow, latitude, minimum float64) bool {
	samples := SampleAltitude(target, window, latitude, 8)
	return len(AboveHorizon(samples, minimum)) >= 4
}

func VisibilityFraction(samples []AltitudeSample, minimum float64) float64 {
	if len(samples) == 0 {
		return 0
	}
	return float64(len(AboveHorizon(samples, minimum))) / float64(len(samples))
}

func BestObservationMoment(target Target, window TimeWindow, latitude float64) time.Time {
	samples := SampleAltitude(target, window, latitude, 24)
	return PeakAltitude(samples).At
}
