// Package ops holds the operation registry. Each operation (add, sub, mul,
// div, neg, ...) lives in its own file, declares its metadata (id, kind,
// symbol, label, precedence, associativity) and implements its arithmetic
// with arbitrary-precision decimals. This is the only package that does math.
package ops
