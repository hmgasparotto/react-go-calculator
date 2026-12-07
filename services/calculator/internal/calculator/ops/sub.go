package ops

import "github.com/cockroachdb/apd/v3"

// Sub returns the subtraction operation: a - b.
func Sub() Operation {
	return Operation{
		ID:            "sub",
		Kind:          Infix,
		Symbol:        "-",
		Label:         "−",
		Precedence:    1,
		Associativity: Left,
		Category:      "basic",
		Apply: func(ctx *apd.Context, args []*Value) (*Value, error) {
			var r Value
			if err := check(ctx.Sub(&r, args[0], args[1])); err != nil {
				return nil, err
			}
			return &r, nil
		},
	}
}
