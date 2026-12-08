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
		// 200 - 10% is 200 - 20 (ADR-0014).
		TakesRelative: true,
		Apply: func(ctx *apd.Context, args []*Value) (*Value, error) {
			var r Value
			if err := check(ctx.Sub(&r, args[0], args[1])); err != nil {
				return nil, err
			}
			return &r, nil
		},
	}
}
