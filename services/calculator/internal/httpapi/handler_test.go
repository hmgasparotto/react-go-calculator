package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestHandler() http.Handler {
	return NewHandler(NewServer(), Options{MaxRequestBytes: 1024})
}

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeProblem(t *testing.T, rec *httptest.ResponseRecorder) Problem {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
		t.Fatalf("Content-Type = %q, want application/problem+json", ct)
	}
	var p Problem
	if err := json.NewDecoder(rec.Body).Decode(&p); err != nil {
		t.Fatalf("decode problem: %v", err)
	}
	return p
}

func TestHealthEndpoints(t *testing.T) {
	h := newTestHandler()
	for _, path := range []string{"/healthz", "/readyz"} {
		t.Run(path, func(t *testing.T) {
			rec := do(t, h, http.MethodGet, path, "")
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			var got Health
			if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if got.Status != HealthStatusOk {
				t.Errorf("status field = %q, want ok", got.Status)
			}
		})
	}
}

func TestProblemResponses(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
		wantCode   string
	}{
		{"evaluate not implemented", http.MethodPost, "/v1/evaluate", `{"expression":"1 + 1"}`, http.StatusNotImplemented, codeNotImplemented},
		{"operations not implemented", http.MethodGet, "/v1/operations", "", http.StatusNotImplemented, codeNotImplemented},
		{"malformed JSON", http.MethodPost, "/v1/evaluate", `{"expression":`, http.StatusBadRequest, codeInvalidRequest},
		{"body too large", http.MethodPost, "/v1/evaluate", `{"expression":"` + strings.Repeat("1", 2048) + `"}`, http.StatusRequestEntityTooLarge, codeRequestTooLarge},
	}
	h := newTestHandler()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, h, tt.method, tt.path, tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			p := decodeProblem(t, rec)
			if p.Status != tt.wantStatus {
				t.Errorf("problem.status = %d, want %d", p.Status, tt.wantStatus)
			}
			if p.Code == nil || *p.Code != tt.wantCode {
				t.Errorf("problem.code = %v, want %q", p.Code, tt.wantCode)
			}
		})
	}
}

func TestRequestID(t *testing.T) {
	h := newTestHandler()

	t.Run("propagates a valid incoming ID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		req.Header.Set(requestIDHeader, "abc-123")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if got := rec.Header().Get(requestIDHeader); got != "abc-123" {
			t.Errorf("X-Request-ID = %q, want abc-123", got)
		}
	})

	t.Run("replaces an invalid incoming ID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		req.Header.Set(requestIDHeader, "bad id\n")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if got := rec.Header().Get(requestIDHeader); got == "" || got == "bad id\n" {
			t.Errorf("X-Request-ID = %q, want a generated ID", got)
		}
	})
}

func TestRecoveryReturnsProblem(t *testing.T) {
	panicking := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })
	h := chain(panicking, withRequestID, withRecovery(slog.New(slog.DiscardHandler)))
	rec := do(t, h, http.MethodGet, "/", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if p := decodeProblem(t, rec); p.Code == nil || *p.Code != codeInternal {
		t.Errorf("problem.code = %v, want %q", p.Code, codeInternal)
	}
}
