// Package httpapi is the HTTP adapter of the calculator service: routing,
// middleware, request/response mapping and problem-details errors.
// api.gen.go is generated from api/openapi.yaml; never edit it by hand.
package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"time"
)

// Options configure the HTTP handler.
type Options struct {
	Logger          *slog.Logger
	RequestTimeout  time.Duration
	MaxRequestBytes int64
}

// NewHandler returns the service's complete HTTP handler: generated routes
// for the API contract, wrapped in the service middleware.
func NewHandler(server StrictServerInterface, opts Options) http.Handler {
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}

	strict := NewStrictHandlerWithOptions(server, nil, StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  requestErrorHandler,
		ResponseErrorHandlerFunc: responseErrorHandler(logger),
	})

	mux := http.NewServeMux()
	routes := HandlerWithOptions(strict, StdHTTPServerOptions{
		BaseRouter:       mux,
		ErrorHandlerFunc: requestErrorHandler,
	})

	// Middleware, outermost first.
	return chain(routes,
		withRequestID,
		withRecovery(logger),
		withAccessLog(logger),
		withTimeout(opts.RequestTimeout),
		withMaxBodyBytes(opts.MaxRequestBytes),
		withRouteProblems(mux),
		withJSONContentType,
		withBodyValidation,
	)
}

// requestErrorHandler maps request decoding errors to problem details.
func requestErrorHandler(w http.ResponseWriter, _ *http.Request, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeProblem(w, newProblem(http.StatusRequestEntityTooLarge, codeRequestTooLarge, "request body is too large"))
		return
	}
	writeProblem(w, newProblem(http.StatusBadRequest, codeInvalidRequest, err.Error()))
}

// responseErrorHandler handles unexpected handler errors: they are logged
// and reported to the client without internal details.
func responseErrorHandler(logger *slog.Logger) func(http.ResponseWriter, *http.Request, error) {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		logger.ErrorContext(r.Context(), "request failed", "error", err, "request_id", requestIDFrom(r.Context()))
		writeProblem(w, newProblem(http.StatusInternalServerError, codeInternal, ""))
	}
}
