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

// validateEvaluateBody requires exactly one non-null "expression" string.
func validateEvaluateBody(body []byte) error {
	var req struct {
		Expression *string `json:"expression"`
	}
	if err := decodeStrict(body, &req); err != nil {
		return err
	}
	if req.Expression == nil {
		return errors.New(`"expression" is required and must be a string`)
	}
	return nil
}

// decodeStrict decodes a single JSON value into v, rejecting unknown fields
// and trailing data.
func decodeStrict(body []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("invalid JSON body: %w", err)
	}
	if dec.More() {
		return errors.New("invalid JSON body: unexpected data after the JSON value")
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
