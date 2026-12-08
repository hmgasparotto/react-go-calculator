package calculator

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/calcerr"
)

func newCalculator(t testing.TB, cfg Config) *Calculator {
	t.Helper()
	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return c
}

func TestEvaluate(t *testing.T) {
	c := newCalculator(t, DefaultConfig())
	tests := []struct {
		in   string
		want string
	}{
		{"1 + 2", "3"},
		{"2 + 3 * (4 - 1)", "11"},
		{"0.1 + 0.2", "0.3"},
		{"2 / 3", "0.6666666666666666666666666666666667"},
		{"1 / 3 * 3", "0.9999999999999999999999999999999999"},
		{"10 / 4", "2.5"},
		{"2.50 * 2", "5"},
		{"-(3 - 3)", "0"},
		{".5 + .5", "1"},
		{"-2 * -3", "6"},
		// The exact product has 40 digits; results keep 34 significant digits.
		{"12345678901234567890 * 98765432109876543210", "1219326311370217952237463801111264000000"},
		{"  7  ", "7"},
		{"2 ^ 10", "1024"},
		{"-2 ^ 2", "-4"},
		{"(-2) ^ 2", "4"},
		{"2 ^ -3", "0.125"},
		{"2 ^ 3 ^ 2", "512"},
		{"0 ^ 0", "1"},
		{"2 ^ 0.5", "1.414213562373095048801688724209698"},
		{"sqrt(2)", "1.414213562373095048801688724209698"},
		{"sqrt(16) * 2", "8"},
		{"50%", "0.5"},
		{"200 * 10%", "20"},
		{"4 ^ 50%", "2"},
		// Every edge case of ADR-0014: a percent directly after + or - is
		// a percentage of the left operand; elsewhere b% is b / 100.
		{"200 + 10%", "220"},
		{"200 - 10%", "180"},
		{"50 * 10%", "5"},
		{"50 / 10%", "500"},
		{"10%", "0.1"},
		{"100 + 10% + 10%", "121"},
		{"5 - 3 + 10%", "2.2"},
		{"2 * 100 + 10%", "220"},
		{"100 + 2 * 10%", "100.2"},
		{"200 + 10% * 3", "200.3"},
		{"(200 + 10%)", "220"},
		{"200 + (10%)", "200.1"},
		{"200 + (50 + 10%)", "255"},
		{"10%%", "0.001"},
		{"200 + 10%%", "200.2"},
		{"-200 + 10%", "-220"},
		{"200 + -10%", "199.9"},
		{"200 - -10%", "200.1"},
		{"sqrt(10%)", "0.3162277660168379331998893544432719"},
		{"4 + sqrt(16)%", "4.16"},
		{"2 ^ 50%", "1.414213562373095048801688724209698"},
		{"0 + 10%", "0"},
		{"200 + 0%", "200"},
		// Continuing from a result: the UI sends the previous result.
		{"220 + 10%", "242"},
		{"0.6666666666666666666666666666666667 + 50%", "1"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := c.Evaluate(context.Background(), tt.in)
			if err != nil {
				t.Fatalf("Evaluate(%q) error = %v", tt.in, err)
			}
			if got != tt.want {
				t.Errorf("Evaluate(%q) = %s, want %s", tt.in, got, tt.want)
			}
		})
	}
}

func TestEvaluateErrors(t *testing.T) {
	c := newCalculator(t, Config{Precision: 34, MaxLength: 20, MaxDepth: 5})
	tests := []struct {
		in       string
		wantCode Code
		wantSpan Span
	}{
		{"1 / 0", calcerr.DivisionByZero, Span{Start: 0, End: 5}},
		{"1 +", calcerr.ParseError, Span{Start: 3, End: 3}},
		{"1e3", calcerr.ParseError, Span{Start: 1, End: 2}},
		{"2(3)", calcerr.ParseError, Span{Start: 1, End: 2}},
		{strings.Repeat("1", 25), calcerr.ExpressionTooLong, Span{Start: 20, End: 25}},
		// MaxDepth 5: the sixth opening parenthesis is the first one too deep.
		{"((((((1))))))", calcerr.ExpressionTooDeep, Span{Start: 5, End: 6}},
		{"sqrt(-1)", calcerr.InvalidOperand, Span{Start: 0, End: 8}},
		{"(-8) ^ 0.5", calcerr.InvalidOperand, Span{Start: 0, End: 10}},
		{"0 ^ -1", calcerr.DivisionByZero, Span{Start: 0, End: 6}},
		{"9 ^ 9 ^ 9", calcerr.Overflow, Span{Start: 0, End: 9}},
		{"sqrt 2", calcerr.ParseError, Span{Start: 0, End: 4}},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			_, err := c.Evaluate(context.Background(), tt.in)
			var cerr *Error
			if !errors.As(err, &cerr) {
				t.Fatalf("Evaluate(%q) error = %v, want *Error", tt.in, err)
			}
			if cerr.Code != tt.wantCode || cerr.Span != tt.wantSpan {
				t.Errorf("Evaluate(%q) = %s %+v, want %s %+v", tt.in, cerr.Code, cerr.Span, tt.wantCode, tt.wantSpan)
			}
		})
	}
}

func TestEvaluateOverflow(t *testing.T) {
	c := newCalculator(t, DefaultConfig())
	// 10^24 multiplied by itself 256 times exceeds the decimal128 range.
	expr := "1" + strings.Repeat("0", 24) + strings.Repeat(" * 1"+strings.Repeat("0", 24), 256)
	c.cfg.MaxLength = len(expr)
	_, err := c.Evaluate(context.Background(), expr)
	var cerr *Error
	if !errors.As(err, &cerr) || cerr.Code != calcerr.Overflow {
		t.Errorf("Evaluate(huge product) error = %v, want %s", err, calcerr.Overflow)
	}
}

func TestNewRejectsInvalidConfig(t *testing.T) {
	for _, cfg := range []Config{
		{Precision: 0, MaxLength: 10, MaxDepth: 10},
		{Precision: 34, MaxLength: 0, MaxDepth: 10},
		{Precision: 34, MaxLength: 10, MaxDepth: 0},
	} {
		if _, err := New(cfg); err == nil {
			t.Errorf("New(%+v) error = nil, want error", cfg)
		}
	}
}

func TestOperations(t *testing.T) {
	c := newCalculator(t, DefaultConfig())
	var ids []string
	for _, op := range c.Operations() {
		ids = append(ids, op.ID)
	}
	if got, want := strings.Join(ids, ","), "add,sub,mul,div,neg,pow,sqrt,pct"; got != want {
		t.Errorf("Operations() ids = %s, want %s", got, want)
	}
}

// decimalResult matches the API's DecimalString without exponent (ADR-0011).
var decimalResult = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]*[1-9])?$`)

func FuzzEvaluate(f *testing.F) {
	for _, seed := range []string{"1+2*3", "2/3", "-(1-(2/3))", "1/0", "((1)", ".5*-.5", "9999999999*9999999999", "9^9^9", "sqrt(2)%", "(-8)^.5", "0^-1", ".5^-999^9"} {
		f.Add(seed)
	}
	c := newCalculator(f, Config{Precision: 34, MaxLength: 200, MaxDepth: 20})
	f.Fuzz(func(t *testing.T, in string) {
		got, err := c.Evaluate(context.Background(), in)
		if err != nil {
			var cerr *Error
			if !errors.As(err, &cerr) {
				t.Fatalf("Evaluate(%q) returned a non-calculator error: %v", in, err)
			}
			if n := utf8.RuneCountInString(in); cerr.Span.Start < 0 || cerr.Span.Start > cerr.Span.End || cerr.Span.End > n {
				t.Fatalf("Evaluate(%q) error span %+v outside [0,%d]", in, cerr.Span, n)
			}
			return
		}
		if !decimalResult.MatchString(got) {
			t.Fatalf("Evaluate(%q) = %q, not a normalized plain decimal", in, got)
		}
	})
}
