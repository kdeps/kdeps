package expression

import kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"

// NewParserForTesting creates a new expression parser for testing.
func NewParserForTesting() *Parser {
	kdeps_debug.Log("enter: NewParserForTesting")
	return &Parser{
		functions: make(map[string]Function),
	}
}
