package domain

import (
	"errors"
	"fmt"
)

type RuleError struct {
	Field   string
	Message string
}

func (e RuleError) Error() string { return fmt.Sprintf("%s: %s", e.Field, e.Message) }

// IsRuleError reports whether err is (or wraps) a RuleError. It follows the
// Unwrap chain so that business validation errors remain recognizable after
// callers annotate them with fmt.Errorf("...: %w", err). Without this,
// wrapped rule errors are mistaken for transport failures and surface as 500.
func IsRuleError(err error) bool {
	var re RuleError
	return errors.As(err, &re)
}
func Missing(field string) error          { return RuleError{Field: field, Message: "is required"} }
func Invalid(field, message string) error { return RuleError{Field: field, Message: message} }
func Conflict(field, value string) error {
	return RuleError{Field: field, Message: fmt.Sprintf("%s already exists", value)}
}
