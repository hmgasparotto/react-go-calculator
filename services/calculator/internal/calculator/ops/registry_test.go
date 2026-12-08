package ops

import (
	"slices"
	"testing"
)

func TestDefaultRegistry(t *testing.T) {
	reg, err := Default(Settings{Precision: DefaultPrecision})
	if err != nil {
		t.Fatalf("Default() error = %v", err)
	}

	var ids []string
	for _, op := range reg.All() {
		ids = append(ids, op.ID)
	}
	if want := []string{"add", "sub", "mul", "div", "neg", "pow", "sqrt", "pct"}; !slices.Equal(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}

	// "-" is both an infix and a prefix operation.
	if op, ok := reg.Lookup("-", Infix); !ok || op.ID != "sub" {
		t.Errorf(`Lookup("-", Infix) = %q, %v; want sub`, op.ID, ok)
	}
	if op, ok := reg.Lookup("-", Prefix); !ok || op.ID != "neg" {
		t.Errorf(`Lookup("-", Prefix) = %q, %v; want neg`, op.ID, ok)
	}
	if _, ok := reg.Lookup("+", Prefix); ok {
		t.Error(`Lookup("+", Prefix) found an operation, want none`)
	}
	if op, ok := reg.Lookup("%", Postfix); !ok || op.ID != "pct" || op.Arity() != 1 {
		t.Errorf(`Lookup("%%", Postfix) = %q, %v; want pct with arity 1`, op.ID, ok)
	}
	if op, ok := reg.Lookup("sqrt", Function); !ok || op.ID != "sqrt" || op.Arity() != 1 {
		t.Errorf(`Lookup("sqrt", Function) = %q, %v; want sqrt with arity 1`, op.ID, ok)
	}
}

func TestSymbolsLongestFirst(t *testing.T) {
	long := Add()
	long.ID, long.Symbol = "long", "**"
	reg, err := NewRegistry(Settings{Precision: 10}, Add(), long, Neg())
	if err != nil {
		t.Fatalf("NewRegistry() error = %v", err)
	}
	if got := reg.Symbols(); got[0] != "**" || len(got) != 3 {
		t.Errorf("Symbols() = %v, want ** first and 3 distinct symbols", got)
	}
}

func TestNewRegistryRejectsInvalid(t *testing.T) {
	noAssoc := Add()
	noAssoc.Associativity = ""
	noApply := Add()
	noApply.Apply = nil
	constant := Add()
	constant.Kind = "constant"
	sameSymbol := Mul()
	sameSymbol.ID, sameSymbol.Symbol = "times", "+"
	relativePrefix := Neg()
	relativePrefix.TakesRelative = true
	relativeInfix := Mul()
	relativeInfix.ApplyRelative = Pct().ApplyRelative

	tests := []struct {
		name     string
		settings Settings
		ops      []Operation
	}{
		{"zero precision", Settings{}, []Operation{Add()}},
		{"duplicate id", Settings{Precision: 10}, []Operation{Add(), Add()}},
		{"duplicate symbol and kind", Settings{Precision: 10}, []Operation{Add(), sameSymbol}},
		{"infix without associativity", Settings{Precision: 10}, []Operation{noAssoc}},
		{"missing Apply", Settings{Precision: 10}, []Operation{noApply}},
		{"unsupported kind", Settings{Precision: 10}, []Operation{constant}},
		{"relative operand on a non-infix operation", Settings{Precision: 10}, []Operation{relativePrefix}},
		{"relative form on a non-postfix operation", Settings{Precision: 10}, []Operation{relativeInfix}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewRegistry(tt.settings, tt.ops...); err == nil {
				t.Error("NewRegistry() error = nil, want error")
			}
		})
	}
}

func TestApplyRejectsWrongArity(t *testing.T) {
	reg, _ := Default(Settings{Precision: DefaultPrecision})
	one, _ := reg.ParseNumber("1")
	if _, err := reg.Apply("add", one); err == nil {
		t.Error("Apply(add, one operand) error = nil, want error")
	}
	if _, err := reg.Apply("unknown", one); err == nil {
		t.Error("Apply(unknown) error = nil, want error")
	}
}

func TestParseNumberRoundsToPrecision(t *testing.T) {
	reg, _ := Default(Settings{Precision: 5})
	v, err := reg.ParseNumber("1.234567")
	if err != nil {
		t.Fatalf("ParseNumber() error = %v", err)
	}
	if got := Format(v); got != "1.2346" {
		t.Errorf("ParseNumber(1.234567) with precision 5 = %s, want 1.2346", got)
	}
}

func TestFormat(t *testing.T) {
	reg, _ := Default(Settings{Precision: DefaultPrecision})
	tests := map[string]string{
		"2.50":     "2.5",
		"4.0":      "4",
		"100":      "100",
		"-0":       "0",
		"0.000":    "0",
		"1E+3":     "1000",
		"1.5E-5":   "0.000015",
		"-12.3400": "-12.34",
	}
	for in, want := range tests {
		v, err := reg.ParseNumber(in)
		if err != nil {
			t.Fatalf("ParseNumber(%q) error = %v", in, err)
		}
		if got := Format(v); got != want {
			t.Errorf("Format(%s) = %s, want %s", in, got, want)
		}
	}
}
