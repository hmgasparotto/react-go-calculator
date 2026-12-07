package httpapi

import (
	"encoding/json"
	"net/http"
)

// Problem codes returned in the `code` extension of problem details.
const (
	codeInvalidRequest  = "invalid_request"
	codeRequestTooLarge = "request_too_large"
	codeNotImplemented  = "not_implemented"
	codeInternal        = "internal_error"
)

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
