package planning

import "example.com/skytrace-observatory/internal/domain"

type SequenceTemplate struct {
	Name            string
	Bands           []string
	ExposureSeconds int
	Repeats         int
}

func StandardTemplates() []SequenceTemplate {
	return []SequenceTemplate{{Name: "broadband survey", Bands: []string{"g", "r", "i"}, ExposureSeconds: 120, Repeats: 2}, {Name: "rapid confirmation", Bands: []string{"r"}, ExposureSeconds: 45, Repeats: 4}, {Name: "deep field", Bands: []string{"i", "r"}, ExposureSeconds: 180, Repeats: 3}}
}
func (t SequenceTemplate) Build(profile domain.InstrumentProfile) []domain.Exposure {
	out := []domain.Exposure{}
	for _, band := range t.Bands {
		if profile.Supports(band) {
			seconds := t.ExposureSeconds
			if seconds > profile.MaxExposureSeconds {
				seconds = profile.MaxExposureSeconds
			}
			out = append(out, domain.Exposure{Band: band, Seconds: seconds, Repeat: t.Repeats})
		}
	}
	return out
}
func (t SequenceTemplate) Fits(profile domain.InstrumentProfile, window domain.TimeWindow) bool {
	return domain.FitsWindow(profile, window, t.Build(profile))
}
func (t SequenceTemplate) Budget(profile domain.InstrumentProfile) int {
	return ExposureBudget(t.Build(profile))
}
func (t SequenceTemplate) Select(profile domain.InstrumentProfile, window domain.TimeWindow) []domain.Exposure {
	built := t.Build(profile)
	if domain.FitsWindow(profile, window, built) {
		return built
	}
	return TrimToBudget(built, int(window.Duration().Seconds())-profile.SetupSeconds)
}
func FindTemplate(templates []SequenceTemplate, name string) (SequenceTemplate, bool) {
	for _, template := range templates {
		if template.Name == name {
			return template, true
		}
	}
	return SequenceTemplate{}, false
}
func RecommendedTemplate(priority int) string {
	if priority >= 5 {
		return "deep field"
	}
	if priority >= 3 {
		return "broadband survey"
	}
	return "rapid confirmation"
}
