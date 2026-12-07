package ops

import "github.com/cockroachdb/apd/v3"

// Neg returns unary minus: -a. It binds tighter than every infix operation
// defined so far, so -2*3 is (-2)*3.
func Neg() Operation {
	return Operation{
		ID:         "neg",
		Kind:       Prefix,
		Symbol:     "-",
		Label:      "−",
		Precedence: 3,
		Category:   "basic",
		Apply: func(ctx *apd.Context, args []*Value) (*Value, error) {
			var r Value
			if err := check(ctx.Neg(&r, args[0])); err != nil {
				return nil, err
			}
			return &r, nil
		},
	}
}
