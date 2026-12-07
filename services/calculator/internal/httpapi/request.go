package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
)

// Request validation that the generated code does not do: it decodes JSON
// leniently (missing fields become zero values, unknown fields are ignored)
// and does not check the Content-Type. These middlewares enforce what the
// contract says before the request reaches the generated handlers.

// withJSONContentType rejects requests with a body unless they are sent as
// application/json (any parameters, such as charset, are allowed).
func withJSONContentType(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch:
			mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil || mediaType != "application/json" {
				writeProblem(w, newProblem(http.StatusUnsupportedMediaType, codeUnsupportedMediaType,
					"the request body must be sent as application/json"))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// bodyRule validates the raw JSON body of one route.
type bodyRule func(body []byte) error

// bodyRules lists the routes whose request bodies are validated strictly,
// keyed by "METHOD path". Add an entry for every route that takes a body.
var bodyRules = map[string]bodyRule{
	http.MethodPost + " /v1/evaluate": validateEvaluateBody,
}

var (
	errInvalidJSON        = errors.New("the request body is not valid JSON")
	errExpressionRequired = errors.New(`"expression" is required and must be a string`)
)

// validateEvaluateBody requires exactly one non-null "expression" string.
// Its error messages are shown to clients.
func validateEvaluateBody(body []byte) error {
	// Valid rejects anything but one JSON value, including trailing data.
	if !json.Valid(body) {
		return errInvalidJSON
	}

	// Walk the object by hand: decoding into a struct would match field
	// names case-insensitively and accept repeated fields.
	dec := json.NewDecoder(bytes.NewReader(body))
	if start, err := dec.Token(); err != nil || start != json.Delim('{') {
		return errors.New("the request body must be a JSON object")
	}
	seen := false
	for dec.More() {
		name, err := dec.Token()
		if err != nil {
			return errInvalidJSON
		}
		if name != "expression" {
			return fmt.Errorf("unknown field %q", name)
		}
		if seen {
			return errors.New(`"expression" is given more than once`)
		}
		seen = true

		var value any
		if err := dec.Decode(&value); err != nil {
			return errExpressionRequired
		}
		if _, ok := value.(string); !ok {
			return errExpressionRequired
		}
	}
	if !seen {
		return errExpressionRequired
	}
	return nil
}

// withBodyValidation applies bodyRules. The body is read once, validated,
// and handed on unchanged to the next handler.
func withBodyValidation(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rule, ok := bodyRules[r.Method+" "+r.URL.Path]
		if !ok {
			next.ServeHTTP(w, r)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			requestErrorHandler(w, r, err)
			return
		}
		if err := rule(body); err != nil {
			writeProblem(w, newProblem(http.StatusBadRequest, codeInvalidRequest, err.Error()))
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		next.ServeHTTP(w, r)
	})
}
