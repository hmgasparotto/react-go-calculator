package lexer

import (
	"unicode"

	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/calcerr"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/token"
)

// Lex splits input into tokens, ending with an EOF token. symbols are the
// operator symbols to recognise, longest first. Positions are counted in
// Unicode code points.
//
// Numbers are plain decimals (ADR-0011): digits with an optional fraction,
// such as 12, 3.5 or .5. A decimal point must be followed by digits.
func Lex(input string, symbols []string) ([]token.Token, error) {
	src := []rune(input)
	symbolRunes := make([][]rune, len(symbols))
	for i, s := range symbols {
		symbolRunes[i] = []rune(s)
	}

	var toks []token.Token
	for i := 0; i < len(src); {
		r := src[i]
		switch {
		case unicode.IsSpace(r):
			i++

		case r == '(':
			toks = append(toks, token.Token{Kind: token.LParen, Text: "(", Span: token.Span{Start: i, End: i + 1}})
			i++

		case r == ')':
			toks = append(toks, token.Token{Kind: token.RParen, Text: ")", Span: token.Span{Start: i, End: i + 1}})
			i++

		case isDigit(r) || r == '.':
			start := i
			for i < len(src) && isDigit(src[i]) {
				i++
			}
			if i < len(src) && src[i] == '.' {
				i++
				fraction := i
				for i < len(src) && isDigit(src[i]) {
					i++
				}
				if i == fraction {
					return nil, calcerr.New(calcerr.ParseError, token.Span{Start: start, End: i},
						"a decimal point must be followed by digits")
				}
			}
			toks = append(toks, token.Token{Kind: token.Number, Text: string(src[start:i]), Span: token.Span{Start: start, End: i}})

		default:
			n := matchSymbol(src[i:], symbolRunes)
			if n == 0 {
				return nil, calcerr.New(calcerr.ParseError, token.Span{Start: i, End: i + 1},
					"unexpected character %q", r)
			}
			toks = append(toks, token.Token{Kind: token.Operator, Text: string(src[i : i+n]), Span: token.Span{Start: i, End: i + n}})
			i += n
		}
	}
	return append(toks, token.Token{Kind: token.EOF, Span: token.Span{Start: len(src), End: len(src)}}), nil
}

func isDigit(r rune) bool { return r >= '0' && r <= '9' }

// matchSymbol returns the length of the first symbol that prefixes src, or 0.
func matchSymbol(src []rune, symbols [][]rune) int {
	for _, s := range symbols {
		if len(s) > 0 && len(s) <= len(src) && equal(src[:len(s)], s) {
			return len(s)
		}
	}
	return 0
}

func equal(a, b []rune) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
