package ops

import (
	"errors"
	"fmt"
	"sort"

	"github.com/cockroachdb/apd/v3"
)

// Value is a calculator value: an arbitrary-precision decimal. Other
// packages hold values only through this type and never do arithmetic.
type Value = apd.Decimal

// Kind is the syntactic kind of an operation.
type Kind string

// Operation kinds supported by the parser.
const (
	// Infix operations sit between two operands: 1 + 2.
	Infix Kind = "infix"
	// Prefix operations precede their operand: -2.
	Prefix Kind = "prefix"
	// Postfix operations follow their operand: 50%.
	Postfix Kind = "postfix"
	// Function operations take one parenthesized argument: sqrt(2).
	Function Kind = "function"
)

// Associativity of an infix operation.
type Associativity string

// Associativities.
const (
	Left  Associativity = "left"
	Right Associativity = "right"
)

// ApplyFunc computes an operation's result. args has exactly Arity()
// elements. Implementations must return ErrDivisionByZero, ErrOverflow or
// ErrInvalidOperand (possibly via check) for domain errors.
type ApplyFunc func(ctx *apd.Context, args []*Value) (*Value, error)

// Operation describes one operation and implements it.
type Operation struct {
	// ID is the stable identifier clients use, e.g. "add".
	ID string
	// Kind is the syntactic kind.
	Kind Kind
	// Symbol is the text used in canonical expressions, e.g. "+".
	Symbol string
	// Label is the text for display, e.g. "×".
	Label string
	// Precedence: higher binds tighter (infix, prefix and postfix).
	Precedence int
	// Associativity applies to infix operations.
	Associativity Associativity
	// Category is a grouping hint for the UI, e.g. "basic".
	Category string
	// Apply computes the result.
	Apply ApplyFunc
	// TakesRelative applies to infix operations: when the right operand is
	// directly an operation with ApplyRelative (200 + 10%), that operand is
	// computed relative to the left operand (ADR-0014).
	TakesRelative bool
	// ApplyRelative applies to postfix operations: it computes the operation
	// relative to a base, args being [base, operand]. For percent it is
	// base × operand / 100.
	ApplyRelative ApplyFunc
}

// Arity is the number of operands the operation takes. Functions take one
// argument (the parser has no argument separator).
func (o Operation) Arity() int {
	if o.Kind == Infix {
		return 2
	}
	return 1
}

// Domain errors returned by operations.
var (
	ErrDivisionByZero = errors.New("division by zero")
	ErrOverflow       = errors.New("result is too large")
	ErrUndefined      = errors.New("result is undefined")
	// ErrInvalidOperand: an operand is outside the operation's domain, e.g.
	// the square root of a negative number.
	ErrInvalidOperand = errors.New("operand is outside the operation's domain")
)

// Settings configure decimal arithmetic.
type Settings struct {
	// Precision is the number of significant digits of every result.
	Precision uint32
}

// DefaultPrecision is the IEEE 754 decimal128 precision.
const DefaultPrecision = 34

// Registry holds the available operations and the decimal context they use.
// It is built once at startup and is safe for concurrent use.
type Registry struct {
	ctx      apd.Context
	ops      []Operation
	byID     map[string]Operation
	bySymbol map[symbolKey]Operation
}

type symbolKey struct {
	symbol string
	kind   Kind
}

// NewRegistry validates ops and returns a registry using settings.
func NewRegistry(settings Settings, ops ...Operation) (*Registry, error) {
	if settings.Precision == 0 {
		return nil, errors.New("precision must be positive")
	}
	r := &Registry{
		ctx: apd.Context{
			Precision:   settings.Precision,
			MaxExponent: 6144,
			MinExponent: -6143,
			Rounding:    apd.RoundHalfEven,
			// Underflow is not trapped: tiny results round towards zero.
			Traps: apd.SystemOverflow | apd.SystemUnderflow | apd.Overflow |
				apd.DivisionByZero | apd.DivisionImpossible | apd.DivisionUndefined |
				apd.InvalidOperation,
		},
		byID:     make(map[string]Operation, len(ops)),
		bySymbol: make(map[symbolKey]Operation, len(ops)),
	}
	for _, op := range ops {
		if err := validate(op); err != nil {
			return nil, err
		}
		if _, dup := r.byID[op.ID]; dup {
			return nil, fmt.Errorf("operation %q: duplicate id", op.ID)
		}
		key := symbolKey{op.Symbol, op.Kind}
		if _, dup := r.bySymbol[key]; dup {
			return nil, fmt.Errorf("operation %q: duplicate %s symbol %q", op.ID, op.Kind, op.Symbol)
		}
		r.byID[op.ID] = op
		r.bySymbol[key] = op
		r.ops = append(r.ops, op)
	}
	return r, nil
}

func validate(op Operation) error {
	switch {
	case op.ID == "":
		return errors.New("operation without id")
	case op.Symbol == "":
		return fmt.Errorf("operation %q: empty symbol", op.ID)
	case op.Label == "":
		return fmt.Errorf("operation %q: empty label", op.ID)
	case op.Apply == nil:
		return fmt.Errorf("operation %q: no Apply function", op.ID)
	case op.Kind != Infix && op.Kind != Prefix && op.Kind != Postfix && op.Kind != Function:
		return fmt.Errorf("operation %q: unsupported kind %q", op.ID, op.Kind)
	case op.Kind == Infix && op.Associativity != Left && op.Associativity != Right:
		return fmt.Errorf("operation %q: infix operation needs an associativity", op.ID)
	case op.TakesRelative && op.Kind != Infix:
		return fmt.Errorf("operation %q: only infix operations take relative operands", op.ID)
	case op.ApplyRelative != nil && op.Kind != Postfix:
		return fmt.Errorf("operation %q: only postfix operations have a relative form", op.ID)
	}
	return nil
}

// Default returns a registry with the standard operations (ADR-0008,
// ADR-0013, ADR-0014).
func Default(settings Settings) (*Registry, error) {
	return NewRegistry(settings, Add(), Sub(), Mul(), Div(), Neg(), Pow(), Sqrt(), Pct())
}

// All returns the operations in registration order.
func (r *Registry) All() []Operation {
	return append([]Operation(nil), r.ops...)
}

// Lookup finds an operation by symbol and kind.
func (r *Registry) Lookup(symbol string, kind Kind) (Operation, bool) {
	op, ok := r.bySymbol[symbolKey{symbol, kind}]
	return op, ok
}

// Symbols returns every distinct operation symbol, longest first, so a
// lexer can match multi-character symbols greedily.
func (r *Registry) Symbols() []string {
	seen := make(map[string]bool)
	var symbols []string
	for _, op := range r.ops {
		if !seen[op.Symbol] {
			seen[op.Symbol] = true
			symbols = append(symbols, op.Symbol)
		}
	}
	sort.SliceStable(symbols, func(i, j int) bool { return len(symbols[i]) > len(symbols[j]) })
	return symbols
}

// Apply runs the operation with the given id on args.
func (r *Registry) Apply(id string, args ...*Value) (*Value, error) {
	op, ok := r.byID[id]
	if !ok {
		return nil, fmt.Errorf("unknown operation %q", id)
	}
	if len(args) != op.Arity() {
		return nil, fmt.Errorf("operation %q takes %d operands, got %d", id, op.Arity(), len(args))
	}
	ctx := r.ctx // copy: apd.Context methods do not mutate it, but keep each call independent
	return op.Apply(&ctx, args)
}

// RelativeTo reports whether the operation operandID, written directly as
// the right operand of the infix operation infixID, is computed relative to
// the left operand, as 10% is in 200 + 10% (ADR-0014).
func (r *Registry) RelativeTo(infixID, operandID string) bool {
	infix, ok := r.byID[infixID]
	if !ok || infix.Kind != Infix || !infix.TakesRelative {
		return false
	}
	operand, ok := r.byID[operandID]
	return ok && operand.ApplyRelative != nil
}

// ApplyRelative runs the relative form of the operation with the given id:
// for percent, base × x / 100.
func (r *Registry) ApplyRelative(id string, base, x *Value) (*Value, error) {
	op, ok := r.byID[id]
	if !ok {
		return nil, fmt.Errorf("unknown operation %q", id)
	}
	if op.ApplyRelative == nil {
		return nil, fmt.Errorf("operation %q has no relative form", id)
	}
	ctx := r.ctx
	return op.ApplyRelative(&ctx, []*Value{base, x})
}

// ParseNumber converts a number literal to a Value rounded to the
// registry's precision. The literal must already be valid number syntax.
func (r *Registry) ParseNumber(text string) (*Value, error) {
	d, _, err := apd.NewFromString(text)
	if err != nil {
		return nil, fmt.Errorf("invalid number %q: %w", text, err)
	}
	ctx := r.ctx
	if err := check(ctx.Round(d, d)); err != nil {
		return nil, err
	}
	return d, nil
}

// Format renders v as a normalized plain decimal (ADR-0011): no exponent,
// no trailing fractional zeros, and no negative zero.
func Format(v *Value) string {
	var d apd.Decimal
	d.Reduce(v)
	if d.IsZero() {
		return "0"
	}
	return d.Text('f')
}

// check converts an apd result into the package's domain errors.
func check(cond apd.Condition, err error) error {
	switch {
	case cond.DivisionByZero():
		return ErrDivisionByZero
	case cond.Overflow():
		return ErrOverflow
	case err != nil:
		return fmt.Errorf("%w: %v", ErrUndefined, err)
	}
	return nil
}
