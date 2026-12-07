package httpapi

import "net/http"

// withRouteProblems answers requests that match no route of mux with problem
// details, instead of the router's plain-text 404 and 405.
func withRouteProblems(mux *http.ServeMux) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fallback, pattern := mux.Handler(r)
			if pattern != "" {
				next.ServeHTTP(w, r)
				return
			}

			// Ask the router what it would answer, without sending it.
			probe := &probeWriter{header: http.Header{}}
			fallback.ServeHTTP(probe, r)
			switch probe.status {
			case http.StatusNotFound:
				writeProblem(w, newProblem(http.StatusNotFound, codeNotFound, "no such resource"))
			case http.StatusMethodNotAllowed:
				w.Header().Set("Allow", probe.header.Get("Allow"))
				writeProblem(w, newProblem(http.StatusMethodNotAllowed, codeMethodNotAllowed,
					"the method is not allowed for this resource"))
			default:
				next.ServeHTTP(w, r)
			}
		})
	}
}

// probeWriter records the status and headers of a response and drops the body.
type probeWriter struct {
	header http.Header
	status int
}

func (p *probeWriter) Header() http.Header         { return p.header }
func (p *probeWriter) WriteHeader(status int)      { p.status = status }
func (p *probeWriter) Write(b []byte) (int, error) { return len(b), nil }
