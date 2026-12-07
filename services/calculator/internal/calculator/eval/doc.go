// Package eval evaluates a syntax tree by walking it bottom-up and
// delegating each operation node to the registry. It contains no
// arithmetic and enforces evaluation limits through the context.
package eval
