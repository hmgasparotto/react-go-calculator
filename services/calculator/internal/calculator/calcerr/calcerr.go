// Package calcerr defines the error type shared by the calculator pipeline
// (lexer, parser, evaluator). Every error carries a machine-readable code and
// the span of the expression it refers to. It is a leaf package so every
// stage can use it without import cycles.
package calcerr

import (
	"fmt"

	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/token"
)

// Code is a machine-readable error code, exposed to API clients.
type Code string

// Error codes.
const (
	// ParseError: the expression is not valid syntax.
	ParseError Code = "parse_error"
	// DivisionByZero: a division by zero was attempted.
	DivisionByZero Code = "division_by_zero"
	// Overflow: a result exceeds the supported exponent range.
	Overflow Code = "overflow"
	// InvalidOperand: an operand is outside the operation's domain, e.g.
	// the square root of a negative number.
	InvalidOperand Code = "invalid_operand"
	// ExpressionTooLong: the expression exceeds the configured length.
	ExpressionTooLong Code = "expression_too_long"
	// ExpressionTooDeep: the expression nests deeper than configured.
	ExpressionTooDeep Code = "expression_too_deep"
	// Canceled: evaluation stopped because its context ended (e.g. timeout).
	Canceled Code = "evaluation_canceled"
)

// Error is a calculator error with its position in the expression.
type Error struct {
	Code    Code
	Message string
	Span    token.Span
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s at %d-%d: %s", e.Code, e.Span.Start, e.Span.End, e.Message)
}

// New returns an *Error.
func New(code Code, span token.Span, format string, args ...any) *Error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...), Span: span}
}
