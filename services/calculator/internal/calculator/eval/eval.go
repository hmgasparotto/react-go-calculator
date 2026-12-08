package eval

import (
	"context"
	"errors"
	"fmt"

	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/ast"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/calcerr"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/ops"
)

// Arithmetic performs every computation the evaluator needs.
type Arithmetic interface {
	ParseNumber(text string) (*ops.Value, error)
	Apply(id string, args ...*ops.Value) (*ops.Value, error)
	// RelativeTo reports whether the operation operandID, written directly
	// as the right operand of infixID, is computed relative to the left
	// operand (200 + 10%, ADR-0014).
	RelativeTo(infixID, operandID string) bool
	// ApplyRelative computes operation id relative to base, e.g. 10% of 200.
	ApplyRelative(id string, base, x *ops.Value) (*ops.Value, error)
}

// Eval computes the value of node. It stops with a Canceled error when ctx
// ends. Domain errors (division by zero, overflow) are reported with the
// span of the operation that caused them.
func Eval(ctx context.Context, node ast.Node, arith Arithmetic) (*ops.Value, error) {
	if err := ctx.Err(); err != nil {
		return nil, calcerr.New(calcerr.Canceled, node.Span(), "evaluation stopped: %v", err)
	}

	switch n := node.(type) {
	case *ast.Number:
		v, err := arith.ParseNumber(n.Text)
		if err != nil {
			return nil, domainError(err, n)
		}
		return v, nil

	case *ast.Paren:
		return Eval(ctx, n.Inner, arith)

	case *ast.Unary:
		operand, err := Eval(ctx, n.Operand, arith)
		if err != nil {
			return nil, err
		}
		v, err := arith.Apply(n.Op, operand)
		if err != nil {
			return nil, domainError(err, n)
		}
		return v, nil

	case *ast.Binary:
		left, err := Eval(ctx, n.Left, arith)
		if err != nil {
			return nil, err
		}
		right, err := evalRight(ctx, n, left, arith)
		if err != nil {
			return nil, err
		}
		v, err := arith.Apply(n.Op, left, right)
		if err != nil {
			return nil, domainError(err, n)
		}
		return v, nil

	default:
		return nil, fmt.Errorf("unknown node type %T", node)
	}
}

// evalRight evaluates the right operand of n. When that operand is directly
// an operation the registry computes relative to the left operand, as 10% in
// 200 + 10%, it is computed from left (ADR-0014). Parentheses or any other
// wrapping make it an ordinary operand: 200 + (10%) is 200.1.
func evalRight(ctx context.Context, n *ast.Binary, left *ops.Value, arith Arithmetic) (*ops.Value, error) {
	u, ok := n.Right.(*ast.Unary)
	if !ok || !arith.RelativeTo(n.Op, u.Op) {
		return Eval(ctx, n.Right, arith)
	}
	x, err := Eval(ctx, u.Operand, arith)
	if err != nil {
		return nil, err
	}
	v, err := arith.ApplyRelative(u.Op, left, x)
	if err != nil {
		return nil, domainError(err, u)
	}
	return v, nil
}

// domainError attaches the node's position to known domain errors. Other
// errors are internal and returned as they are.
func domainError(err error, node ast.Node) error {
	switch {
	case errors.Is(err, ops.ErrDivisionByZero):
		return calcerr.New(calcerr.DivisionByZero, node.Span(), "division by zero")
	case errors.Is(err, ops.ErrOverflow):
		return calcerr.New(calcerr.Overflow, node.Span(), "the result is too large")
	case errors.Is(err, ops.ErrInvalidOperand):
		return calcerr.New(calcerr.InvalidOperand, node.Span(), "the operation is undefined for this value")
	default:
		return fmt.Errorf("evaluating %s: %w", node, err)
	}
}
