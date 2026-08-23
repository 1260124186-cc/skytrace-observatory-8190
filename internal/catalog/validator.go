package catalog

import (
	"example.com/skytrace-observatory/internal/domain"
	"strings"
	"unicode"
)

func ValidateTargetDraft(target domain.Target) error {
	if err := target.Validate(); err != nil {
		return err
	}
	if len([]rune(strings.TrimSpace(target.Name))) < 3 {
		return domain.Invalid("target name", "must have at least three characters")
	}
	for _, r := range target.Name {
		if unicode.IsControl(r) {
			return domain.Invalid("target name", "contains control characters")
		}
	}
	return nil
}
func ValidateProfileDraft(profile domain.InstrumentProfile) error {
	if err := profile.Validate(); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, band := range profile.Bands {
		key := strings.ToLower(strings.TrimSpace(band))
		if key == "" {
			return domain.Invalid("band", "cannot be blank")
		}
		if seen[key] {
			return domain.Invalid("band", "cannot repeat")
		}
		seen[key] = true
	}
	return nil
}
func SuggestTargetID(name string) string {
	cleaned := strings.ToLower(strings.TrimSpace(name))
	cleaned = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return '-'
	}, cleaned)
	cleaned = strings.Trim(cleaned, "-")
	if cleaned == "" {
		return "target"
	}
	return cleaned
}
func TagTarget(target *domain.Target, tag string) {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return
	}
	for _, existing := range target.Tags {
		if strings.EqualFold(existing, tag) {
			return
		}
	}
	target.Tags = append(target.Tags, tag)
}
