package parser

import (
	"errors"
	"testing"

	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/calcerr"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/lexer"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/ops"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/token"
)

// pow is a test-only right-associative operation, proving the parser handles
// operations beyond the v1 set without changes.
func pow() ops.Operation {
	op := ops.Mul()
	op.ID, op.Symbol, op.Label, op.Precedence, op.Associativity = "pow", "^", "^", 4, ops.Right
	return op
}

func testRegistry(t testing.TB) *ops.Registry {
	t.Helper()
	reg, err := ops.NewRegistry(ops.Settings{Precision: ops.DefaultPrecision},
		ops.Add(), ops.Sub(), ops.Mul(), ops.Div(), ops.Neg(), pow())
	if err != nil {
		t.Fatalf("NewRegistry() error = %v", err)
	}
	return reg
}

func parse(t testing.TB, reg *ops.Registry, in string, maxDepth int) (string, error) {
	t.Helper()
	toks, err := lexer.Lex(in, reg.Symbols())
	if err != nil {
		t.Fatalf("Lex(%q) error = %v", in, err)
	}
	node, err := Parse(toks, reg, maxDepth)
	if err != nil {
		return "", err
	}
	return node.String(), nil
}

func TestParse(t *testing.T) {
	reg := testRegistry(t)
	tests := []struct {
		in   string
		want string
	}{
		{"42", "42"},
		{"1 + 2", "(add 1 2)"},
		{"1 + 2 * 3", "(add 1 (mul 2 3))"},
		{"1 * 2 + 3", "(add (mul 1 2) 3)"},
		{"(1 + 2) * 3", "(mul (add 1 2) 3)"},
		{"10 - 4 - 3", "(sub (sub 10 4) 3)"},
		{"8 / 4 / 2", "(div (div 8 4) 2)"},
		{"-3", "(neg 3)"},
		{"--3", "(neg (neg 3))"},
		{"-2 * 3", "(mul (neg 2) 3)"},
		{"2 * -3", "(mul 2 (neg 3))"},
		{"1 - -1", "(sub 1 (neg 1))"},
		{"-(1 + 2)", "(neg (add 1 2))"},
		{"((((7))))", "7"},
		{"2 ^ 3 ^ 2", "(pow 2 (pow 3 2))"},
		{"-2 ^ 2", "(neg (pow 2 2))"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := parse(t, reg, tt.in, 100)
			if err != nil {
				t.Fatalf("Parse(%q) error = %v", tt.in, err)
			}
			if got != tt.want {
				t.Errorf("Parse(%q) = %s, want %s", tt.in, got, tt.want)
			}
		})
	}
}

func TestParseSpans(t *testing.T) {
	reg := testRegistry(t)
	toks, _ := lexer.Lex("1 / (2 - 2)", reg.Symbols())
	node, err := Parse(toks, reg, 100)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got, want := node.Span(), (token.Span{Start: 0, End: 11}); got != want {
		t.Errorf("root span = %+v, want %+v (including the closing parenthesis)", got, want)
	}
}

func TestParseErrors(t *testing.T) {
	reg := testRegistry(t)
	tests := []struct {
		in       string
		wantCode calcerr.Code
		wantSpan token.Span
	}{
		{"", calcerr.ParseError, token.Span{Start: 0, End: 0}},
		{"   ", calcerr.ParseError, token.Span{Start: 3, End: 3}},
		{"1 +", calcerr.ParseError, token.Span{Start: 3, End: 3}},
		{"* 2", calcerr.ParseError, token.Span{Start: 0, End: 1}},
		{"1 2", calcerr.ParseError, token.Span{Start: 2, End: 3}},
		{"(1 + 2", calcerr.ParseError, token.Span{Start: 0, End: 6}},
		{"1 + 2)", calcerr.ParseError, token.Span{Start: 5, End: 6}},
		{"()", calcerr.ParseError, token.Span{Start: 1, End: 2}},
		{"2 (3)", calcerr.ParseError, token.Span{Start: 2, End: 3}},
		{"1 * * 2", calcerr.ParseError, token.Span{Start: 4, End: 5}},
		{"((((1))))", calcerr.ExpressionTooDeep, token.Span{Start: 3, End: 4}},
		{"----1", calcerr.ExpressionTooDeep, token.Span{Start: 3, End: 4}},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			_, err := parse(t, reg, tt.in, 3)
			var cerr *calcerr.Error
			if !errors.As(err, &cerr) {
				t.Fatalf("Parse(%q) error = %v, want *calcerr.Error", tt.in, err)
			}
			if cerr.Code != tt.wantCode || cerr.Span != tt.wantSpan {
				t.Errorf("Parse(%q) = %s %+v (%s), want %s %+v", tt.in, cerr.Code, cerr.Span, cerr.Message, tt.wantCode, tt.wantSpan)
			}
		})
	}
}

func FuzzParse(f *testing.F) {
	for _, seed := range []string{"1+2*3", "-(1-(2/3))", "((1)", "1 2", "--1", "2^-3^2"} {
		f.Add(seed)
	}
	reg := testRegistry(f)
	f.Fuzz(func(t *testing.T, in string) {
		toks, err := lexer.Lex(in, reg.Symbols())
		if err != nil {
			return
		}
		n := len([]rune(in))
		node, err := Parse(toks, reg, 50)
		if err != nil {
			var cerr *calcerr.Error
			if !errors.As(err, &cerr) {
				t.Fatalf("Parse(%q) error %v is not *calcerr.Error", in, err)
			}
			if cerr.Span.Start < 0 || cerr.Span.Start > cerr.Span.End || cerr.Span.End > n {
				t.Fatalf("Parse(%q) error span %+v outside [0,%d]", in, cerr.Span, n)
			}
			return
		}
		if s := node.Span(); s.Start < 0 || s.End > n || s.Start >= s.End {
			t.Fatalf("Parse(%q) root span %+v invalid", in, s)
		}
	})
}
