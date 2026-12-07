// Package token defines the lexical tokens of the expression language
// (numbers, operator symbols, parentheses) and their positions.
package token

// Span is a part of the expression, as 0-based offsets in Unicode code
// points. End is exclusive.
type Span struct {
	Start int
	End   int
}

// Join returns the smallest span covering both a and b.
func Join(a, b Span) Span {
	return Span{Start: min(a.Start, b.Start), End: max(a.End, b.End)}
}

// Kind classifies a token.
type Kind int

// Token kinds.
const (
	EOF Kind = iota
	Number
	Operator
	LParen
	RParen
)

func (k Kind) String() string {
	switch k {
	case EOF:
		return "end of expression"
	case Number:
		return "number"
	case Operator:
		return "operator"
	case LParen:
		return "'('"
	case RParen:
		return "')'"
	default:
		return "unknown token"
	}
}

// Token is one lexical unit of an expression.
type Token struct {
	Kind Kind
	// Text is the token's source text (empty for EOF).
	Text string
	Span Span
}
