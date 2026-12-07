// Package calculator is the domain of the calculator service: it turns an
// expression string into a decimal result.
//
// It is pure: no HTTP, no I/O, no logging, no configuration loading. The
// pipeline is split into sub-packages that are tested independently:
//
//	token  → lexical token types
//	lexer  → expression string to tokens
//	ast    → syntax tree node types
//	parser → tokens to syntax tree (no math; looks operations up in ops)
//	eval   → walks the syntax tree (no math; delegates to ops)
//	ops    → operation registry; each operation is one file with its own tests
//
// Errors carry the position of the offending part of the expression.
package calculator
