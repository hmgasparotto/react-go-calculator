package ops

import "testing"

func TestMul(t *testing.T) {
	runOpCases(t, "mul", []opCase{
		{name: "integers", args: []string{"6", "7"}, want: "42"},
		{name: "decimals", args: []string{"1.5", "0.2"}, want: "0.3"},
		{name: "negative", args: []string{"-2", "3"}, want: "-6"},
		{name: "by zero", args: []string{"123.45", "0"}, want: "0"},
		{name: "negative zero normalized", args: []string{"-5", "0"}, want: "0"},
		{name: "trailing zeros removed", args: []string{"2.5", "2"}, want: "5"},
		{name: "overflow", args: []string{"1E6000", "1E6000"}, wantErr: ErrOverflow},
	})
}
