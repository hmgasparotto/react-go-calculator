package ops

import (
	"errors"
	"testing"
)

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

// TestPctRelative covers the relative form, base × x / 100 (ADR-0014).
func TestPctRelative(t *testing.T) {
	reg, err := Default(Settings{Precision: DefaultPrecision})
	if err != nil {
		t.Fatalf("Default() error = %v", err)
	}
	tests := []struct {
		name    string
		base, x string
		want    string
		wantErr error
	}{
		{name: "ten percent of 200", base: "200", x: "10", want: "20"},
		{name: "of a negative base", base: "-200", x: "10", want: "-20"},
		{name: "a negative percentage", base: "200", x: "-10", want: "-20"},
		{name: "fractional percentage (the inner % of 10%%)", base: "200", x: "0.1", want: "0.2"},
		{name: "of zero", base: "0", x: "10", want: "0"},
		{name: "zero percent", base: "200", x: "0", want: "0"},
		{name: "more than a hundred percent", base: "40", x: "250", want: "100"},
		{name: "of a running total", base: "110", x: "10", want: "11"},
		{name: "product rounded once", base: "0.6666666666666666666666666666666667", x: "50", want: "0.3333333333333333333333333333333334"},
		{name: "keeps every digit", base: "1234567890123456789012345678901234", x: "1", want: "12345678901234567890123456789012.34"},
		{name: "overflow", base: "9E+6144", x: "9E+6144", wantErr: ErrOverflow},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			base, err := reg.ParseNumber(tc.base)
			if err != nil {
				t.Fatalf("ParseNumber(%q) error = %v", tc.base, err)
			}
			x, err := reg.ParseNumber(tc.x)
			if err != nil {
				t.Fatalf("ParseNumber(%q) error = %v", tc.x, err)
			}
			got, err := reg.ApplyRelative("pct", base, x)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("ApplyRelative(pct, %s, %s) error = %v, want %v", tc.base, tc.x, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ApplyRelative(pct, %s, %s) error = %v", tc.base, tc.x, err)
			}
			if s := Format(got); s != tc.want {
				t.Errorf("ApplyRelative(pct, %s, %s) = %s, want %s", tc.base, tc.x, s, tc.want)
			}
		})
	}
}

// TestPctAfterAddAndSub composes the operations the way the evaluator does
// for a + b% and a - b%: a ± ApplyRelative(a, b) (ADR-0014).
func TestPctAfterAddAndSub(t *testing.T) {
	reg, err := Default(Settings{Precision: DefaultPrecision})
	if err != nil {
		t.Fatalf("Default() error = %v", err)
	}
	tests := []struct {
		name  string
		infix string
		a, b  string
		want  string
	}{
		{name: "200 + 10%", infix: "add", a: "200", b: "10", want: "220"},
		{name: "200 - 10%", infix: "sub", a: "200", b: "10", want: "180"},
		{name: "(100 + 10%) + 10%", infix: "add", a: "110", b: "10", want: "121"},
		{name: "(5 - 3) + 10%", infix: "add", a: "2", b: "10", want: "2.2"},
		{name: "-200 + 10%", infix: "add", a: "-200", b: "10", want: "-220"},
		{name: "200 + 10%% (b is 0.1)", infix: "add", a: "200", b: "0.1", want: "200.2"},
		{name: "4 + sqrt(16)%", infix: "add", a: "4", b: "4", want: "4.16"},
		{name: "0 + 10%", infix: "add", a: "0", b: "10", want: "0"},
		{name: "200 + 0%", infix: "add", a: "200", b: "0", want: "200"},
		{name: "200 - 100%", infix: "sub", a: "200", b: "100", want: "0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if !reg.RelativeTo(tc.infix, "pct") {
				t.Fatalf("RelativeTo(%s, pct) = false, want true", tc.infix)
			}
			a, _ := reg.ParseNumber(tc.a)
			b, _ := reg.ParseNumber(tc.b)
			p, err := reg.ApplyRelative("pct", a, b)
			if err != nil {
				t.Fatalf("ApplyRelative(pct, %s, %s) error = %v", tc.a, tc.b, err)
			}
			got, err := reg.Apply(tc.infix, a, p)
			if err != nil {
				t.Fatalf("Apply(%s) error = %v", tc.infix, err)
			}
			if s := Format(got); s != tc.want {
				t.Errorf("%s = %s, want %s", tc.name, s, tc.want)
			}
		})
	}
}

func TestRelativeTo(t *testing.T) {
	reg, err := Default(Settings{Precision: DefaultPrecision})
	if err != nil {
		t.Fatalf("Default() error = %v", err)
	}
	tests := []struct {
		infix, operand string
		want           bool
	}{
		{"add", "pct", true},
		{"sub", "pct", true},
		// Percent after × and ÷ is standalone: 50 × 10% = 5, 50 ÷ 10% = 500.
		{"mul", "pct", false},
		{"div", "pct", false},
		{"pow", "pct", false},
		// Only percent has a relative form.
		{"add", "neg", false},
		{"add", "sqrt", false},
		{"add", "add", false},
		// Not infix operations, or unknown ids.
		{"neg", "pct", false},
		{"pct", "pct", false},
		{"nope", "pct", false},
		{"add", "nope", false},
	}
	for _, tt := range tests {
		if got := reg.RelativeTo(tt.infix, tt.operand); got != tt.want {
			t.Errorf("RelativeTo(%s, %s) = %v, want %v", tt.infix, tt.operand, got, tt.want)
		}
	}
}

func TestApplyRelativeRejectsOperationsWithoutARelativeForm(t *testing.T) {
	reg, err := Default(Settings{Precision: DefaultPrecision})
	if err != nil {
		t.Fatalf("Default() error = %v", err)
	}
	one, _ := reg.ParseNumber("1")
	for _, id := range []string{"add", "neg", "nope"} {
		if _, err := reg.ApplyRelative(id, one, one); err == nil {
			t.Errorf("ApplyRelative(%s) error = nil, want error", id)
		}
	}
}
