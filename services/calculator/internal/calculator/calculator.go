package calculator

import (
	"context"
	"errors"
	"unicode/utf8"

	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/calcerr"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/eval"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/lexer"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/ops"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/parser"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/token"
)

// Re-exported so adapters depend only on this package.
type (
	// Error is a calculator error with its code and position.
	Error = calcerr.Error
	// Code is a machine-readable error code.
	Code = calcerr.Code
	// Span is a part of the expression, in Unicode code points.
	Span = token.Span
	// Operation describes a supported operation.
	Operation = ops.Operation
)

// Error codes, re-exported from calcerr.
const (
	CodeParse             = calcerr.ParseError
	CodeDivisionByZero    = calcerr.DivisionByZero
	CodeOverflow          = calcerr.Overflow
	CodeInvalidOperand    = calcerr.InvalidOperand
	CodeExpressionTooLong = calcerr.ExpressionTooLong
	CodeExpressionTooDeep = calcerr.ExpressionTooDeep
	CodeCanceled          = calcerr.Canceled
)

// KindFunction is the kind of function operations, such as sqrt.
const KindFunction = ops.Function

// Config holds the calculator's limits and numeric settings.
type Config struct {
	// Precision is the number of significant digits of results.
	Precision uint32
	// MaxLength is the maximum expression length in Unicode code points.
	MaxLength int
	// MaxDepth is the maximum nesting of parentheses and operators.
	MaxDepth int
}

// DefaultConfig returns the default limits and precision (ADR-0011).
func DefaultConfig() Config {
	return Config{Precision: ops.DefaultPrecision, MaxLength: 1000, MaxDepth: 100}
}

// Calculator evaluates expressions. It is safe for concurrent use.
type Calculator struct {
	cfg     Config
	reg     *ops.Registry
	symbols []string
}

// New returns a Calculator with the standard operations.
func New(cfg Config) (*Calculator, error) {
	if cfg.MaxLength < 1 || cfg.MaxDepth < 1 {
		return nil, errors.New("calculator: MaxLength and MaxDepth must be positive")
	}
	reg, err := ops.Default(ops.Settings{Precision: cfg.Precision})
	if err != nil {
		return nil, err
	}
	return &Calculator{cfg: cfg, reg: reg, symbols: reg.Symbols()}, nil
}

// Evaluate computes expr and returns the result as a normalized plain
// decimal string. User-facing failures are returned as *Error; any other
// error is an internal fault.
func (c *Calculator) Evaluate(ctx context.Context, expr string) (string, error) {
	if n := utf8.RuneCountInString(expr); n > c.cfg.MaxLength {
		return "", calcerr.New(calcerr.ExpressionTooLong, Span{Start: c.cfg.MaxLength, End: n},
			"the expression is longer than %d characters", c.cfg.MaxLength)
	}
	toks, err := lexer.Lex(expr, c.symbols)
	if err != nil {
		return "", err
	}
	tree, err := parser.Parse(toks, c.reg, c.cfg.MaxDepth)
	if err != nil {
		return "", err
	}
	v, err := eval.Eval(ctx, tree, c.reg)
	if err != nil {
		return "", err
	}
	return ops.Format(v), nil
}

// Operations returns the supported operations in a stable order.
func (c *Calculator) Operations() []Operation {
	return c.reg.All()
}
