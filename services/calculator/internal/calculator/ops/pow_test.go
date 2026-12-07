package ops

import (
	"strings"
	"testing"
	"time"
)

func TestPow(t *testing.T) {
	runOpCases(t, "pow", []opCase{
		{name: "integer", args: []string{"2", "10"}, want: "1024"},
		{name: "negative exponent", args: []string{"2", "-3"}, want: "0.125"},
		{name: "fractional base", args: []string{"1.5", "2"}, want: "2.25"},
		{name: "negative base odd", args: []string{"-2", "3"}, want: "-8"},
		{name: "negative base even", args: []string{"-2", "2"}, want: "4"},
		{name: "negative base integral exponent written with fraction", args: []string{"-2", "3.0"}, want: "-8"},
		{name: "square root of two", args: []string{"2", "0.5"}, want: "1.414213562373095048801688724209698"},
		{name: "exact fractional", args: []string{"4", "0.5"}, want: "2"},
		{name: "rounded to precision", args: []string{"2", "200"}, want: "1606938044258990275541962092341163" + strings.Repeat("0", 27)},
		{name: "zero to zero", args: []string{"0", "0"}, want: "1"},
		{name: "anything to zero", args: []string{"-7.5", "0"}, want: "1"},
		{name: "zero to positive", args: []string{"0", "5"}, want: "0"},
		{name: "one to huge", args: []string{"1", "1E40"}, want: "1"},
		{name: "minus one to huge even", args: []string{"-1", "1E40"}, want: "1"},
		{name: "minus one to huge odd", args: []string{"-1", "10000000000000000000001"}, want: "-1"},
		{name: "tiny result underflows to zero", args: []string{"10", "-7000"}, want: "0"},
		{name: "half to huge underflows to zero", args: []string{"0.5", "1E40"}, want: "0"},
		{name: "zero to negative", args: []string{"0", "-1"}, wantErr: ErrDivisionByZero},
		{name: "negative base fractional exponent", args: []string{"-8", "0.5"}, wantErr: ErrInvalidOperand},
		{name: "overflow", args: []string{"10", "7000"}, wantErr: ErrOverflow},
		{name: "overflow near the limit", args: []string{"10", "6145"}, wantErr: ErrOverflow},
		{name: "nine to nine to nine", args: []string{"9", "387420489"}, wantErr: ErrOverflow},
		{name: "huge exponent", args: []string{"2", "1E40"}, wantErr: ErrOverflow},
		{name: "huge negative base", args: []string{"-2", "1E40"}, wantErr: ErrOverflow},
	})
}

// TestPowIsFast checks that results far beyond the exponent range fail
// without long computations, since evaluation cannot be interrupted inside
// one operation.
func TestPowIsFast(t *testing.T) {
	reg, err := Default(Settings{Precision: DefaultPrecision})
	if err != nil {
		t.Fatalf("Default() error = %v", err)
	}
	for _, args := range [][2]string{
		{"9", "387420489"},
		{"1.000000000000000000000000000000001", "1E6000"},
		{"0.999999999999999999999999999999999", "1E6000"},
		{"9.999999999999999999999999999999999", "9999999999999999999999999999999999"},
		{"1.000000000000000000000000000000001", "9223372036854775807"},
		{"1E-6000", "-1E6000"},
	} {
		x, _ := reg.ParseNumber(args[0])
		y, _ := reg.ParseNumber(args[1])
		start := time.Now()
		_, _ = reg.Apply("pow", x, y)
		if d := time.Since(start); d > time.Second {
			t.Errorf("pow(%s, %s) took %v", args[0], args[1], d)
		}
	}
}
