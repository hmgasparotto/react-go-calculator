package lexer

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/calcerr"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/token"
)

var symbols = []string{"**", "+", "-", "*", "/"}

// describe renders tokens compactly: kind-initial:text@start-end.
func describe(toks []token.Token) string {
	parts := make([]string, len(toks))
	for i, t := range toks {
		parts[i] = fmt.Sprintf("%s@%d-%d", t.Text, t.Span.Start, t.Span.End)
		if t.Kind == token.EOF {
			parts[i] = fmt.Sprintf("EOF@%d", t.Span.Start)
		}
	}
	return strings.Join(parts, " ")
}

func TestLex(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"", "EOF@0"},
		{"42", "42@0-2 EOF@2"},
		{"3.25", "3.25@0-4 EOF@4"},
		{".5", ".5@0-2 EOF@2"},
		{"1+2", "1@0-1 +@1-2 2@2-3 EOF@3"},
		{" ( 1 - -2 ) ", "(@1-2 1@3-4 -@5-6 -@7-8 2@8-9 )@10-11 EOF@12"},
		{"2**3", "2@0-1 **@1-3 3@3-4 EOF@4"},
		{"2*/3", "2@0-1 *@1-2 /@2-3 3@3-4 EOF@4"},
		{"\t1\n* 2", "1@1-2 *@3-4 2@5-6 EOF@6"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			toks, err := Lex(tt.in, symbols)
			if err != nil {
				t.Fatalf("Lex(%q) error = %v", tt.in, err)
			}
			if got := describe(toks); got != tt.want {
				t.Errorf("Lex(%q) = %s, want %s", tt.in, got, tt.want)
			}
		})
	}
}

func TestLexErrors(t *testing.T) {
	tests := []struct {
		in       string
		wantSpan token.Span
	}{
		{"1.", token.Span{Start: 0, End: 2}},
		{".", token.Span{Start: 0, End: 1}},
		{"1 + 2.x", token.Span{Start: 4, End: 6}},
		{"2 % 3", token.Span{Start: 2, End: 3}},
		{"1e3", token.Span{Start: 1, End: 2}},
		{"√4", token.Span{Start: 0, End: 1}},
		{"é+x", token.Span{Start: 0, End: 1}},
		{"1+é", token.Span{Start: 2, End: 3}},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			_, err := Lex(tt.in, symbols)
			var cerr *calcerr.Error
			if !errors.As(err, &cerr) {
				t.Fatalf("Lex(%q) error = %v, want *calcerr.Error", tt.in, err)
			}
			if cerr.Code != calcerr.ParseError || cerr.Span != tt.wantSpan {
				t.Errorf("Lex(%q) = %s %+v, want parse_error %+v", tt.in, cerr.Code, cerr.Span, tt.wantSpan)
			}
		})
	}
}

func FuzzLex(f *testing.F) {
	for _, seed := range []string{"1+2", "(3.5 - .5) * 2", "1.", "√", "--1", ""} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, in string) {
		n := len([]rune(in))
		toks, err := Lex(in, symbols)
		if err != nil {
			var cerr *calcerr.Error
			if !errors.As(err, &cerr) {
				t.Fatalf("Lex(%q) error %v is not *calcerr.Error", in, err)
			}
			if cerr.Span.Start < 0 || cerr.Span.Start > cerr.Span.End || cerr.Span.End > n {
				t.Fatalf("Lex(%q) error span %+v outside [0,%d]", in, cerr.Span, n)
			}
			return
		}
		last := toks[len(toks)-1]
		if last.Kind != token.EOF || last.Span.Start != n {
			t.Fatalf("Lex(%q) does not end with EOF at %d: %+v", in, n, last)
		}
		prev := 0
		for _, tok := range toks {
			if tok.Span.Start < prev || tok.Span.End < tok.Span.Start || tok.Span.End > n {
				t.Fatalf("Lex(%q) token %+v has an invalid span", in, tok)
			}
			prev = tok.Span.End
		}
	})
}
