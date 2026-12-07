package ops

import "testing"

func TestAdd(t *testing.T) {
	runOpCases(t, "add", []opCase{
		{name: "integers", args: []string{"2", "3"}, want: "5"},
		{name: "exact decimals", args: []string{"0.1", "0.2"}, want: "0.3"},
		{name: "negative result", args: []string{"1", "-3.5"}, want: "-2.5"},
		{name: "to zero", args: []string{"-4", "4"}, want: "0"},
		{name: "rounds to 34 digits", args: []string{"1", "0.0000000000000000000000000000000001"}, want: "1"},
		{name: "overflow", args: []string{"9E6144", "9E6144"}, wantErr: ErrOverflow},
	})
}
