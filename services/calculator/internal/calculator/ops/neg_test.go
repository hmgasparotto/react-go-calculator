package ops

import "testing"

func TestNeg(t *testing.T) {
	runOpCases(t, "neg", []opCase{
		{name: "positive", args: []string{"3"}, want: "-3"},
		{name: "negative", args: []string{"-2.5"}, want: "2.5"},
		{name: "zero stays zero", args: []string{"0"}, want: "0"},
	})
}
