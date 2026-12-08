package eval

import (
	"context"
	"errors"
	"testing"

	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/ast"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/calcerr"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/lexer"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/ops"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/parser"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/token"
)

func tree(t *testing.T, reg *ops.Registry, in string) ast.Node {
	t.Helper()
	toks, err := lexer.Lex(in, reg.Symbols())
	if err != nil {
		t.Fatalf("Lex(%q) error = %v", in, err)
	}
	node, err := parser.Parse(toks, reg, 100)
	if err != nil {
		t.Fatalf("Parse(%q) error = %v", in, err)
	}
	return node
}

func TestEval(t *testing.T) {
	reg, _ := ops.Default(ops.Settings{Precision: ops.DefaultPrecision})
	tests := []struct {
		in   string
		want string
	}{
		{"7", "7"},
		{"1 + 2 * 3", "7"},
		{"(1 + 2) * 3", "9"},
		{"10 - 4 - 3", "3"},
		{"-(2 - 5)", "3"},
		{"(((4)))", "4"},
		{"sqrt(16) + 50%", "6"},
		// Percent (ADR-0014): relative directly after + and -, standalone
		// everywhere else.
		{"200 + 10%", "220"},
		{"200 - 10%", "180"},
		{"50 * 10%", "5"},
		{"50 / 10%", "500"},
		{"100 + 10% + 10%", "121"},
		{"2 * 100 + 10%", "220"},
		{"200 + (10%)", "200.1"},
		{"200 + -10%", "199.9"},
		{"200 + 10%%", "200.2"},
		{"200 + (1 + 1)%", "204"},
		{"2 ^ 3 ^ 2", "512"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			v, err := Eval(context.Background(), tree(t, reg, tt.in), reg)
			if err != nil {
				t.Fatalf("Eval(%q) error = %v", tt.in, err)
			}
			if got := ops.Format(v); got != tt.want {
				t.Errorf("Eval(%q) = %s, want %s", tt.in, got, tt.want)
			}
		})
	}
}

func TestEvalDomainErrorsCarryTheOperationSpan(t *testing.T) {
	reg, _ := ops.Default(ops.Settings{Precision: ops.DefaultPrecision})
	tests := []struct {
		in       string
		wantCode calcerr.Code
		wantSpan token.Span
	}{
		{"1 + 4 / (2 - 2)", calcerr.DivisionByZero, token.Span{Start: 4, End: 15}},
		{"5 / 0 * 2", calcerr.DivisionByZero, token.Span{Start: 0, End: 5}},
		{"1 + sqrt(-4)", calcerr.InvalidOperand, token.Span{Start: 4, End: 12}},
		{"1 + (-8) ^ 0.5", calcerr.InvalidOperand, token.Span{Start: 4, End: 14}},
		{"0 ^ -1", calcerr.DivisionByZero, token.Span{Start: 0, End: 6}},
		{"2 ^ 99999", calcerr.Overflow, token.Span{Start: 0, End: 9}},
		// A relative percent: errors in its operand keep their own span, an
		// error computing the percentage has the span of b%.
		{"200 + (1/0)%", calcerr.DivisionByZero, token.Span{Start: 7, End: 10}},
		{"10^6000 + (10^6000)%", calcerr.Overflow, token.Span{Start: 10, End: 20}},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			_, err := Eval(context.Background(), tree(t, reg, tt.in), reg)
			var cerr *calcerr.Error
			if !errors.As(err, &cerr) {
				t.Fatalf("Eval(%q) error = %v, want *calcerr.Error", tt.in, err)
			}
			if cerr.Code != tt.wantCode || cerr.Span != tt.wantSpan {
				t.Errorf("Eval(%q) = %s %+v, want %s %+v", tt.in, cerr.Code, cerr.Span, tt.wantCode, tt.wantSpan)
			}
		})
	}
}

func TestEvalStopsWhenContextEnds(t *testing.T) {
	reg, _ := ops.Default(ops.Settings{Precision: ops.DefaultPrecision})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Eval(ctx, tree(t, reg, "1 + 2"), reg)
	var cerr *calcerr.Error
	if !errors.As(err, &cerr) || cerr.Code != calcerr.Canceled {
		t.Errorf("Eval() with canceled context error = %v, want %s", err, calcerr.Canceled)
	}
}
