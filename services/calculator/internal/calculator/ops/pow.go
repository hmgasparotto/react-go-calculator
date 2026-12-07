package ops

import "github.com/cockroachdb/apd/v3"

// Pow returns exponentiation: a ^ b (ADR-0013). It is right-associative
// and binds tighter than unary minus, so 2^3^2 is 2^9 and -2^2 is -4.
//
//   - 0^0 is 1; 0 to a negative power is ErrDivisionByZero.
//   - A negative base needs an integer exponent; otherwise the result is
//     ErrInvalidOperand.
//   - Results clearly beyond the exponent range are ErrOverflow (or 0 when
//     they are too small) without being computed, so 9^9^9 fails at once.
func Pow() Operation {
	return Operation{
		ID:            "pow",
		Kind:          Infix,
		Symbol:        "^",
		Label:         "^",
		Precedence:    4,
		Associativity: Right,
		Category:      "advanced",
		Apply:         pow,
	}
}

func pow(ctx *apd.Context, args []*Value) (*Value, error) {
	x, y := args[0], args[1]
	switch {
	case y.IsZero():
		return apd.New(1, 0), nil
	case x.IsZero():
		if y.Negative {
			return nil, ErrDivisionByZero
		}
		return apd.New(0, 0), nil
	}

	// A negative base is raised as |x| and the sign restored for odd
	// exponents, so integer exponents too large for apd's integer path
	// (which would take a logarithm of the negative base) still work.
	base, negate := x, false
	if x.Negative {
		var exp Value
		exp.Reduce(y)
		if exp.Exponent < 0 {
			return nil, ErrInvalidOperand
		}
		var abs Value
		abs.Abs(x)
		base = &abs
		negate = exp.Exponent == 0 && exp.Coeff.Bit(0) == 1
	}

	switch estimate(ctx, base, y) {
	case tooLarge:
		return nil, ErrOverflow
	case tooSmall:
		return apd.New(0, 0), nil
	}

	var r Value
	cond, err := ctx.Pow(&r, base, y)
	switch {
	case cond.SystemOverflow():
		return nil, ErrOverflow
	case cond.SystemUnderflow():
		return apd.New(0, 0), nil
	}
	if err := check(cond, err); err != nil {
		return nil, err
	}
	if negate {
		r.Neg(&r)
	}
	return &r, nil
}

type magnitude int

const (
	inRange magnitude = iota
	tooLarge
	tooSmall
)

// estimate reports whether base^y (base > 0) is certainly beyond the
// context's exponent range. With adj the adjusted exponent of base,
// adj <= log10(base) < adj+1, so |y|·|bound| is a lower bound of
// |log10(base^y)|. Bases between 0.1 and 10 give no useful bound and are
// left to apd.
func estimate(ctx *apd.Context, base, y *Value) magnitude {
	adj := int64(base.NumDigits()) + int64(base.Exponent) - 1
	var bound int64
	var grows bool // whether |log10(base^y)| grows with base^y > 1
	switch {
	case adj >= 1:
		bound, grows = adj, !y.Negative
	case adj <= -2:
		bound, grows = -(adj + 1), y.Negative
	default:
		return inRange
	}

	// Few digits, rounded towards zero: the product is a lower bound.
	bc := apd.BaseContext.WithPrecision(16)
	bc.Rounding = apd.RoundDown
	var absY, product Value
	absY.Abs(y)
	if _, err := bc.Mul(&product, &absY, apd.New(bound, 0)); err != nil {
		return inRange
	}
	if grows {
		if product.Cmp(apd.New(int64(ctx.MaxExponent)+2, 0)) >= 0 {
			return tooLarge
		}
		return inRange
	}
	// Below the smallest subnormal the result rounds to zero (ADR-0011).
	if product.Cmp(apd.New(-int64(ctx.MinExponent)+int64(ctx.Precision)+2, 0)) >= 0 {
		return tooSmall
	}
	return inRange
}
