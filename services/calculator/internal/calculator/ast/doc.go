// Package ast defines the syntax tree produced by the parser: number
// literals and operation nodes referencing operations by id, each with the
// span of the expression it covers.
package ast

import (
	"fmt"

	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/token"
)

// Node is a syntax tree node.
type Node interface {
	// Span is the part of the expression the node covers.
	Span() token.Span
	// String renders the node in prefix notation, e.g. (add 1 (mul 2 3)).
	String() string
}

// Number is a number literal, kept as source text; converting it to a
// value is the job of the operation registry.
type Number struct {
	Text string
	Pos  token.Span
}

// Unary applies a one-operand operation: prefix (-2), postfix (50%) or a
// function call (sqrt(2)).
type Unary struct {
	// Op is the operation id, e.g. "neg".
	Op      string
	OpSpan  token.Span
	Operand Node
	Pos     token.Span
}

// Binary applies an infix operation.
type Binary struct {
	// Op is the operation id, e.g. "add".
	Op     string
	OpSpan token.Span
	Left   Node
	Right  Node
	Pos    token.Span
}

// Paren is a parenthesized expression. It only affects grouping and spans.
type Paren struct {
	Inner Node
	Pos   token.Span
}

func (n *Number) Span() token.Span { return n.Pos }
func (n *Unary) Span() token.Span  { return n.Pos }
func (n *Binary) Span() token.Span { return n.Pos }
func (n *Paren) Span() token.Span  { return n.Pos }

func (n *Number) String() string { return n.Text }
func (n *Unary) String() string  { return fmt.Sprintf("(%s %s)", n.Op, n.Operand) }
func (n *Binary) String() string { return fmt.Sprintf("(%s %s %s)", n.Op, n.Left, n.Right) }
func (n *Paren) String() string  { return n.Inner.String() }
