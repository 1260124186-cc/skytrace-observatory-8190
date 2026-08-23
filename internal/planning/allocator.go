package planning

import "example.com/skytrace-observatory/internal/domain"

func AllocateExposures(profile domain.InstrumentProfile, window domain.TimeWindow, priority int) []domain.Exposure {
	slots := profile.ExposureSlots(window.Minutes())
	if slots < 1 {
		return nil
	}
	repeat := slots
	if repeat > 6 {
		repeat = 6
	}
	seconds := profile.MaxExposureSeconds
	if priority <= 2 {
		seconds /= 2
	}
	bands := profile.Bands
	out := make([]domain.Exposure, 0, len(bands))
	for index, band := range bands {
		count := repeat / len(bands)
		if index < repeat%len(bands) {
			count++
		}
		if count > 0 {
			out = append(out, domain.Exposure{Band: band, Seconds: seconds, Repeat: count})
		}
	}
	return out
}
func ExposureBudget(exposures []domain.Exposure) int {
	total := 0
	for _, ex := range exposures {
		total += ex.Seconds * ex.Repeat
	}
	return total
}
func TrimToBudget(exposures []domain.Exposure, budget int) []domain.Exposure {
	out := append([]domain.Exposure(nil), exposures...)
	for ExposureBudget(out) > budget && len(out) > 0 {
		last := len(out) - 1
		if out[last].Repeat > 1 {
			out[last].Repeat--
		} else {
			out = out[:last]
		}
	}
	return out
}
func HasBand(exposures []domain.Exposure, band string) bool {
	for _, ex := range exposures {
		if ex.Band == band {
			return true
		}
	}
	return false
}
