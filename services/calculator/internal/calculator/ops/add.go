package ops

import "github.com/cockroachdb/apd/v3"

// Add returns the addition operation: a + b.
func Add() Operation {
	return Operation{
		ID:            "add",
		Kind:          Infix,
		Symbol:        "+",
		Label:         "+",
		Precedence:    1,
		Associativity: Left,
		Category:      "basic",
		Apply: func(ctx *apd.Context, args []*Value) (*Value, error) {
			var r Value
			if err := check(ctx.Add(&r, args[0], args[1])); err != nil {
				return nil, err
			}
			return &r, nil
		},
	}
}
