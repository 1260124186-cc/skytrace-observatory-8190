package domain

import "fmt"

// BudgetAllows reports whether an execution may reserve more exposure.
// The check accounts for the incoming sample so the reserved total never
// exceeds the budget. The check is intentionally kept in the domain layer so
// callers share the same budget rule.
func BudgetAllows(used, incoming, budget int) bool {
	return used+incoming <= budget
}

func ValidateExposures(profile InstrumentProfile, exposures []Exposure, budget int) error {
	total := 0
	for index, ex := range exposures {
		if !profile.Supports(ex.Band) {
			return Invalid("exposure band", fmt.Sprintf("%s is unavailable", ex.Band))
		}
		if ex.Seconds < 10 || ex.Seconds > profile.MaxExposureSeconds {
			return Invalid("exposure seconds", fmt.Sprintf("entry %d exceeds profile range", index))
		}
		if ex.Repeat < 1 || ex.Repeat > 20 {
			return Invalid("exposure repeat", fmt.Sprintf("entry %d is outside range", index))
		}
		total += ex.Seconds * ex.Repeat
	}
	if total > budget {
		return Invalid("exposure budget", "sequence exceeds reserved budget")
	}
	return nil
}
func FitsWindow(profile InstrumentProfile, window TimeWindow, exposures []Exposure) bool {
	reserved := profile.SetupSeconds
	for _, ex := range exposures {
		reserved += ex.Seconds * ex.Repeat
	}
	return reserved <= int(window.Duration().Seconds())
}
func EstimateReadoutSeconds(exposures []Exposure) int {
	total := 0
	for _, ex := range exposures {
		total += ex.Repeat * 4
	}
	return total
}
func ValidatePlanForProfile(plan ObservationPlan, profile InstrumentProfile) error {
	if err := plan.Validate(); err != nil {
		return err
	}
	if !profile.Enabled {
		return Invalid("profile", "is disabled")
	}
	if !FitsWindow(profile, plan.Window, plan.Exposures) {
		return Invalid("window", "does not fit planned exposures")
	}
	return ValidateExposures(profile, plan.Exposures, plan.BudgetSeconds)
}
