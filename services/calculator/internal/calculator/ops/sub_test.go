package ops

import "testing"

func TestSub(t *testing.T) {
	runOpCases(t, "sub", []opCase{
		{name: "integers", args: []string{"5", "3"}, want: "2"},
		{name: "negative result", args: []string{"3", "5"}, want: "-2"},
		{name: "exact decimals", args: []string{"0.3", "0.1"}, want: "0.2"},
		{name: "equal operands", args: []string{"1.5", "1.5"}, want: "0"},
		{name: "overflow", args: []string{"-9E6144", "9E6144"}, wantErr: ErrOverflow},
	})
}
