package ops

import "testing"

func TestDiv(t *testing.T) {
	runOpCases(t, "div", []opCase{
		{name: "exact", args: []string{"10", "4"}, want: "2.5"},
		{name: "two thirds rounds half even", args: []string{"2", "3"}, want: "0.6666666666666666666666666666666667"},
		{name: "one third", args: []string{"1", "3"}, want: "0.3333333333333333333333333333333333"},
		{name: "negative", args: []string{"-9", "3"}, want: "-3"},
		{name: "small result", args: []string{"1", "1000"}, want: "0.001"},
		{name: "by zero", args: []string{"1", "0"}, wantErr: ErrDivisionByZero},
		{name: "zero by zero", args: []string{"0", "0"}, wantErr: ErrDivisionByZero},
		{name: "overflow", args: []string{"1E6144", "1E-6000"}, wantErr: ErrOverflow},
	})
}
