package ops

import "github.com/cockroachdb/apd/v3"

// Div returns the division operation: a / b. Dividing by zero is
// ErrDivisionByZero (including 0 / 0).
func Div() Operation {
	return Operation{
		ID:            "div",
		Kind:          Infix,
		Symbol:        "/",
		Label:         "÷",
		Precedence:    2,
		Associativity: Left,
		Category:      "basic",
		Apply: func(ctx *apd.Context, args []*Value) (*Value, error) {
			if args[1].IsZero() {
				return nil, ErrDivisionByZero
			}
			var r Value
			if err := check(ctx.Quo(&r, args[0], args[1])); err != nil {
				return nil, err
			}
			return &r, nil
		},
	}
}
