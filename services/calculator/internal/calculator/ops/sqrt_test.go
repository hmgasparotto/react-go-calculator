package ops

import (
	"strings"
	"testing"
)

func TestSqrt(t *testing.T) {
	runOpCases(t, "sqrt", []opCase{
		{name: "perfect square", args: []string{"16"}, want: "4"},
		{name: "fraction", args: []string{"0.25"}, want: "0.5"},
		{name: "two rounds half even", args: []string{"2"}, want: "1.414213562373095048801688724209698"},
		{name: "zero", args: []string{"0"}, want: "0"},
		{name: "negative zero", args: []string{"-0"}, want: "0"},
		{name: "large", args: []string{"1E6000"}, want: "1" + strings.Repeat("0", 3000)},
		{name: "negative", args: []string{"-4"}, wantErr: ErrInvalidOperand},
		{name: "tiny negative", args: []string{"-0.000001"}, wantErr: ErrInvalidOperand},
	})
}
