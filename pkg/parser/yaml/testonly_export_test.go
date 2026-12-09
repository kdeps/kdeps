package yaml

import kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"

// NewParserForTesting creates a new YAML parser with testing access.
func NewParserForTesting(schemaValidator SchemaValidator, exprParser ExpressionParser) *Parser {
	kdeps_debug.Log("enter: NewParserForTesting")
	return &Parser{
		schemaValidator: schemaValidator,
		exprParser:      exprParser,
	}
}

// GetSchemaValidatorForTesting returns the schema validator for testing.
func (p *Parser) GetSchemaValidatorForTesting() SchemaValidator {
	kdeps_debug.Log("enter: GetSchemaValidatorForTesting")
	return p.schemaValidator
}

// GetExpressionParserForTesting returns the expression parser for testing.
func (p *Parser) GetExpressionParserForTesting() ExpressionParser {
	kdeps_debug.Log("enter: GetExpressionParserForTesting")
	return p.exprParser
}
