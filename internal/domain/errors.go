package domain

import "fmt"

type RuleError struct {
	Field   string
	Message string
}

func (e RuleError) Error() string         { return fmt.Sprintf("%s: %s", e.Field, e.Message) }
func IsRuleError(err error) bool          { _, ok := err.(RuleError); return ok }
func Missing(field string) error          { return RuleError{Field: field, Message: "is required"} }
func Invalid(field, message string) error { return RuleError{Field: field, Message: message} }
func Conflict(field, value string) error {
	return RuleError{Field: field, Message: fmt.Sprintf("%s already exists", value)}
}
