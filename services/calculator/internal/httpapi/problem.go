package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator"
)

// Problem codes returned in the `code` extension of problem details, besides
// the calculator's own codes (parse_error, division_by_zero, ...).
const (
	codeInvalidRequest       = "invalid_request"
	codeRequestTooLarge      = "request_too_large"
	codeUnsupportedMediaType = "unsupported_media_type"
	codeInternal             = "internal_error"
	codeNotFound             = "not_found"
	codeMethodNotAllowed     = "method_not_allowed"
)

// calculatorProblem maps a calculator error to problem details, including
// the code and the position in the expression.
func calculatorProblem(status int, err *calculator.Error) Problem {
	p := newProblem(status, string(err.Code), err.Message)
	p.Position = &Span{Start: err.Span.Start, End: err.Span.End}
	return p
}

// newProblem builds an RFC 9457 problem with the standard title for status.
func newProblem(status int, code, detail string) Problem {
	p := Problem{
		Type:   "about:blank",
		Title:  http.StatusText(status),
		Status: status,
		Code:   &code,
	}
	if detail != "" {
		p.Detail = &detail
	}
	return p
}

// writeProblem writes p as application/problem+json. It is used outside the
// generated strict handlers (middleware and error hooks).
func writeProblem(w http.ResponseWriter, p Problem) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(p)
}
