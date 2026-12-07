package ops

import "github.com/cockroachdb/apd/v3"

// Mul returns the multiplication operation: a * b.
func Mul() Operation {
	return Operation{
		ID:            "mul",
		Kind:          Infix,
		Symbol:        "*",
		Label:         "×",
		Precedence:    2,
		Associativity: Left,
		Category:      "basic",
		Apply: func(ctx *apd.Context, args []*Value) (*Value, error) {
			var r Value
			if err := check(ctx.Mul(&r, args[0], args[1])); err != nil {
				return nil, err
			}
			return &r, nil
		},
	}
}
