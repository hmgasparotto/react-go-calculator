package parser

import (
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/ast"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/calcerr"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/ops"
	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator/token"
)

// Operations is the operation metadata the parser needs.
type Operations interface {
	Lookup(symbol string, kind ops.Kind) (ops.Operation, bool)
}

// Parse builds a syntax tree from toks (which must end with EOF) using a
// precedence-climbing (Pratt) parser driven by the operations' precedence
// and associativity. maxDepth bounds nesting of parentheses and operators.
func Parse(toks []token.Token, operations Operations, maxDepth int) (ast.Node, error) {
	p := &parser{toks: toks, ops: operations, maxDepth: maxDepth}
	if p.peek().Kind == token.EOF {
		return nil, calcerr.New(calcerr.ParseError, p.peek().Span, "the expression is empty")
	}
	node, err := p.expression(0, 1)
	if err != nil {
		return nil, err
	}
	if tok := p.peek(); tok.Kind != token.EOF {
		return nil, unexpected(tok)
	}
	return node, nil
}

type parser struct {
	toks     []token.Token
	pos      int
	ops      Operations
	maxDepth int
}

func (p *parser) peek() token.Token { return p.toks[p.pos] }

func (p *parser) next() token.Token {
	tok := p.toks[p.pos]
	if tok.Kind != token.EOF {
		p.pos++
	}
	return tok
}

// expression parses operands joined by infix operations and followed by
// postfix operations whose precedence is at least minPrec.
func (p *parser) expression(minPrec, depth int) (ast.Node, error) {
	left, err := p.operand(depth)
	if err != nil {
		return nil, err
	}
	for {
		tok := p.peek()
		if tok.Kind != token.Operator {
			return left, nil
		}
		if op, ok := p.ops.Lookup(tok.Text, ops.Postfix); ok {
			if op.Precedence < minPrec {
				return left, nil
			}
			p.next()
			left = &ast.Unary{Op: op.ID, OpSpan: tok.Span, Operand: left, Pos: token.Join(left.Span(), tok.Span)}
			continue
		}
		op, ok := p.ops.Lookup(tok.Text, ops.Infix)
		if !ok {
			return nil, calcerr.New(calcerr.ParseError, tok.Span, "%q cannot be used between two values", tok.Text)
		}
		if op.Precedence < minPrec {
			return left, nil
		}
		p.next()
		nextMin := op.Precedence + 1
		if op.Associativity == ops.Right {
			nextMin = op.Precedence
		}
		right, err := p.expression(nextMin, depth+1)
		if err != nil {
			return nil, err
		}
		left = &ast.Binary{
			Op: op.ID, OpSpan: tok.Span, Left: left, Right: right,
			Pos: token.Join(left.Span(), right.Span()),
		}
	}
}

// operand parses a number, a parenthesized expression, a prefix operation
// or a function call.
func (p *parser) operand(depth int) (ast.Node, error) {
	tok := p.peek()
	if depth > p.maxDepth {
		return nil, calcerr.New(calcerr.ExpressionTooDeep, tok.Span,
			"the expression is nested too deeply (maximum depth %d)", p.maxDepth)
	}

	switch tok.Kind {
	case token.Number:
		p.next()
		return &ast.Number{Text: tok.Text, Pos: tok.Span}, nil

	case token.LParen:
		p.next()
		inner, err := p.expression(0, depth+1)
		if err != nil {
			return nil, err
		}
		closing := p.peek()
		if closing.Kind != token.RParen {
			return nil, calcerr.New(calcerr.ParseError, token.Join(tok.Span, inner.Span()),
				"missing closing parenthesis")
		}
		p.next()
		return &ast.Paren{Inner: inner, Pos: token.Join(tok.Span, closing.Span)}, nil

	case token.Operator:
		if fn, ok := p.ops.Lookup(tok.Text, ops.Function); ok {
			return p.call(fn, depth)
		}
		op, ok := p.ops.Lookup(tok.Text, ops.Prefix)
		if !ok {
			return nil, calcerr.New(calcerr.ParseError, tok.Span, "expected a number before %q", tok.Text)
		}
		p.next()
		operand, err := p.expression(op.Precedence, depth+1)
		if err != nil {
			return nil, err
		}
		return &ast.Unary{Op: op.ID, OpSpan: tok.Span, Operand: operand, Pos: token.Join(tok.Span, operand.Span())}, nil

	case token.EOF:
		return nil, calcerr.New(calcerr.ParseError, tok.Span, "the expression ends unexpectedly")

	default:
		return nil, unexpected(tok)
	}
}

// call parses a function applied to its parenthesized argument, e.g.
// sqrt(2). The current token is the function's name.
func (p *parser) call(fn ops.Operation, depth int) (ast.Node, error) {
	name := p.next()
	if p.peek().Kind != token.LParen {
		return nil, calcerr.New(calcerr.ParseError, name.Span, "%q must be followed by '('", name.Text)
	}
	arg, err := p.operand(depth + 1)
	if err != nil {
		return nil, err
	}
	return &ast.Unary{Op: fn.ID, OpSpan: name.Span, Operand: arg, Pos: token.Join(name.Span, arg.Span())}, nil
}

func unexpected(tok token.Token) error {
	switch tok.Kind {
	case token.RParen:
		return calcerr.New(calcerr.ParseError, tok.Span, "unexpected closing parenthesis")
	case token.LParen:
		return calcerr.New(calcerr.ParseError, tok.Span, "expected an operator before '('")
	case token.Number:
		return calcerr.New(calcerr.ParseError, tok.Span, "expected an operator before %s", tok.Text)
	default:
		return calcerr.New(calcerr.ParseError, tok.Span, "unexpected %s", tok.Kind)
	}
}
