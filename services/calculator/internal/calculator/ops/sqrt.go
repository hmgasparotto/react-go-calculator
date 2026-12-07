package ops

import "github.com/cockroachdb/apd/v3"

// Sqrt returns the square root function: sqrt(a). The square root of a
// negative number is ErrInvalidOperand.
func Sqrt() Operation {
	return Operation{
		ID:       "sqrt",
		Kind:     Function,
		Symbol:   "sqrt",
		Label:    "√",
		Category: "advanced",
		Apply: func(ctx *apd.Context, args []*Value) (*Value, error) {
			if args[0].Negative && !args[0].IsZero() {
				return nil, ErrInvalidOperand
			}
			var r Value
			if err := check(ctx.Sqrt(&r, args[0])); err != nil {
				return nil, err
			}
			return &r, nil
		},
	}
}
