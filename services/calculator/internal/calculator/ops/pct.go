package ops

import "github.com/cockroachdb/apd/v3"

// onePercent is 0.01.
var onePercent = apd.New(1, -2)

// Pct returns the percent operation (ADR-0014). Standalone, a% = a / 100:
// 50% is 0.5, 50 * 10% is 5. Written directly as the right operand of + or
// -, it is a percentage of the left operand: in 200 + 10% the evaluator
// uses ApplyRelative(200, 10) = 20, so the result is 220. It binds tighter
// than every other operation: 2^50% is 2^0.5.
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
		// base × x / 100. The product is rounded once; scaling by 0.01 is
		// exact unless it leaves the exponent range.
		ApplyRelative: func(ctx *apd.Context, args []*Value) (*Value, error) {
			var r Value
			if err := check(ctx.Mul(&r, args[0], args[1])); err != nil {
				return nil, err
			}
			if err := check(ctx.Mul(&r, &r, onePercent)); err != nil {
				return nil, err
			}
			return &r, nil
		},
	}
}
