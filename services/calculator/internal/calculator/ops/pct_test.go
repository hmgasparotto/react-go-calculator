package ops

import "testing"

func TestPct(t *testing.T) {
	runOpCases(t, "pct", []opCase{
		{name: "whole", args: []string{"50"}, want: "0.5"},
		{name: "fraction", args: []string{"12.5"}, want: "0.125"},
		{name: "negative", args: []string{"-200"}, want: "-2"},
		{name: "zero", args: []string{"0"}, want: "0"},
		{name: "keeps every digit", args: []string{"1234567890123456789012345678901234"}, want: "12345678901234567890123456789012.34"},
		{name: "below the smallest subnormal rounds to zero", args: []string{"1E-6176"}, want: "0"},
	})
}
