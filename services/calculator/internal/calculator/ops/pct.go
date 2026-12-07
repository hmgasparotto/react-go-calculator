package ops

import "github.com/cockroachdb/apd/v3"

// onePercent is 0.01.
var onePercent = apd.New(1, -2)

// Pct returns the percent operation: a% = a / 100 (ADR-0013), wherever it
// appears, so 200 + 10% is 200.1. It binds tighter than every other
// operation: 2^50% is 2^0.5.
func Pct() Operation {
	return Operation{
		ID:         "pct",
		Kind:       Postfix,
		Symbol:     "%",
		Label:      "%",
		Precedence: 5,
		Category:   "advanced",
		Apply: func(ctx *apd.Context, args []*Value) (*Value, error) {
			var r Value
			if err := check(ctx.Mul(&r, args[0], onePercent)); err != nil {
				return nil, err
			}
			return &r, nil
		},
	}
}
