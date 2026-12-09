package validator

import kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"

// NewSchemaValidatorForTesting creates a new schema validator for testing.
func NewSchemaValidatorForTesting() (*SchemaValidator, error) {
	kdeps_debug.Log("enter: NewSchemaValidatorForTesting")
	return NewSchemaValidator()
}
