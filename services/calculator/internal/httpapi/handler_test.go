package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator"
)

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	calc, err := calculator.New(calculator.Config{Precision: 34, MaxLength: 50, MaxDepth: 10})
	if err != nil {
		t.Fatalf("calculator.New() error = %v", err)
	}
	return NewHandler(NewServer(calc), Options{MaxRequestBytes: 1024})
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
	h := newTestHandler(t)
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

func TestEvaluate(t *testing.T) {
	h := newTestHandler(t)
	tests := []struct {
		expression string
		want       string
	}{
		{"2 + 3 * (4 - 1)", "11"},
		{"0.1 + 0.2", "0.3"},
		{"2 / 3", "0.6666666666666666666666666666666667"},
		{"sqrt(16) + 2 ^ 3 + 50%", "12.5"},
	}
	for _, tt := range tests {
		t.Run(tt.expression, func(t *testing.T) {
			body, _ := json.Marshal(EvaluateRequest{Expression: tt.expression})
			rec := do(t, h, http.MethodPost, "/v1/evaluate", string(body))
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body)
			}
			var got EvaluateResponse
			if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if got.Result != tt.want {
				t.Errorf("result = %q, want %q", got.Result, tt.want)
			}
		})
	}
}

func TestEvaluateProblems(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCode   string
		wantSpan   *Span
	}{
		{"division by zero", `{"expression":"1 / (2 - 2)"}`, http.StatusUnprocessableEntity, "division_by_zero", &Span{Start: 0, End: 11}},
		{"invalid operand", `{"expression":"1 + sqrt(-4)"}`, http.StatusUnprocessableEntity, "invalid_operand", &Span{Start: 4, End: 12}},
		{"overflow", `{"expression":"9 ^ 9 ^ 9"}`, http.StatusUnprocessableEntity, "overflow", &Span{Start: 0, End: 9}},
		{"syntax error", `{"expression":"1 +"}`, http.StatusUnprocessableEntity, "parse_error", &Span{Start: 3, End: 3}},
		{"empty expression", `{"expression":""}`, http.StatusUnprocessableEntity, "parse_error", &Span{Start: 0, End: 0}},
		{"too long", `{"expression":"` + strings.Repeat("1", 60) + `"}`, http.StatusUnprocessableEntity, "expression_too_long", &Span{Start: 50, End: 60}},
		{"malformed JSON", `{"expression":`, http.StatusBadRequest, codeInvalidRequest, nil},
		{"body too large", `{"expression":"` + strings.Repeat("1", 2048) + `"}`, http.StatusRequestEntityTooLarge, codeRequestTooLarge, nil},
	}
	h := newTestHandler(t)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, h, http.MethodPost, "/v1/evaluate", tt.body)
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
			switch {
			case tt.wantSpan == nil && p.Position != nil:
				t.Errorf("problem.position = %+v, want none", *p.Position)
			case tt.wantSpan != nil && (p.Position == nil || *p.Position != *tt.wantSpan):
				t.Errorf("problem.position = %v, want %+v", p.Position, *tt.wantSpan)
			}
		})
	}
}

func TestEvaluateRequestValidation(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		body        string
		wantStatus  int
		wantCode    string
	}{
		{"missing expression", "application/json", `{}`, http.StatusBadRequest, codeInvalidRequest},
		{"null expression", "application/json", `{"expression":null}`, http.StatusBadRequest, codeInvalidRequest},
		{"expression not a string", "application/json", `{"expression":5}`, http.StatusBadRequest, codeInvalidRequest},
		{"unknown field", "application/json", `{"expression":"1","foo":2}`, http.StatusBadRequest, codeInvalidRequest},
		{"trailing data", "application/json", `{"expression":"1"} {}`, http.StatusBadRequest, codeInvalidRequest},
		{"not an object", "application/json", `["1+1"]`, http.StatusBadRequest, codeInvalidRequest},
		{"null body", "application/json", `null`, http.StatusBadRequest, codeInvalidRequest},
		{"empty body", "application/json", ``, http.StatusBadRequest, codeInvalidRequest},
		{"trailing brace", "application/json", `{"expression":"1"}}`, http.StatusBadRequest, codeInvalidRequest},
		{"trailing bracket", "application/json", `{"expression":"1"}]`, http.StatusBadRequest, codeInvalidRequest},
		{"field in the wrong case", "application/json", `{"Expression":"1"}`, http.StatusBadRequest, codeInvalidRequest},
		{"repeated field", "application/json", `{"expression":"1","expression":"2"}`, http.StatusBadRequest, codeInvalidRequest},
		{"no content type", "", `{"expression":"1"}`, http.StatusUnsupportedMediaType, codeUnsupportedMediaType},
		{"text content type", "text/plain", `{"expression":"1"}`, http.StatusUnsupportedMediaType, codeUnsupportedMediaType},
		{"form content type", "application/x-www-form-urlencoded", `expression=1`, http.StatusUnsupportedMediaType, codeUnsupportedMediaType},
	}
	h := newTestHandler(t)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/v1/evaluate", strings.NewReader(tt.body))
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tt.wantStatus, rec.Body)
			}
			p := decodeProblem(t, rec)
			if p.Code == nil || *p.Code != tt.wantCode {
				t.Errorf("problem.code = %v, want %q", p.Code, tt.wantCode)
			}
			if p.Detail == nil || *p.Detail == "" {
				t.Error("problem.detail is empty, want an explanation")
			}
		})
	}
}

func TestUnknownRoutesReturnProblems(t *testing.T) {
	tests := []struct {
		method     string
		path       string
		wantStatus int
		wantCode   string
		wantAllow  string
	}{
		{http.MethodGet, "/v1/nope", http.StatusNotFound, codeNotFound, ""},
		{http.MethodDelete, "/v2/evaluate", http.StatusNotFound, codeNotFound, ""},
		{http.MethodGet, "/v1/evaluate", http.StatusMethodNotAllowed, codeMethodNotAllowed, "POST"},
		{http.MethodDelete, "/v1/operations", http.StatusMethodNotAllowed, codeMethodNotAllowed, "GET, HEAD"},
	}
	h := newTestHandler(t)
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := do(t, h, tt.method, tt.path, "")
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Header().Get("Allow"); got != tt.wantAllow {
				t.Errorf("Allow = %q, want %q", got, tt.wantAllow)
			}
			if p := decodeProblem(t, rec); p.Code == nil || *p.Code != tt.wantCode {
				t.Errorf("problem.code = %v, want %q", p.Code, tt.wantCode)
			}
		})
	}
}

func TestEvaluateAcceptsJSONWithCharset(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/v1/evaluate", strings.NewReader(`{"expression":"1 + 1"}`))
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	rec := httptest.NewRecorder()
	newTestHandler(t).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body)
	}
}

// stubCalculator returns fixed results, to test error mapping in isolation.
type stubCalculator struct{ err error }

func (s stubCalculator) Evaluate(context.Context, string) (string, error) { return "", s.err }
func (s stubCalculator) Operations() []calculator.Operation               { return nil }

func TestEvaluateErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"canceled maps to 503", &calculator.Error{Code: calculator.CodeCanceled}, http.StatusServiceUnavailable, "evaluation_canceled"},
		{"unexpected error maps to 500", errors.New("boom"), http.StatusInternalServerError, codeInternal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler(NewServer(stubCalculator{err: tt.err}), Options{})
			rec := do(t, h, http.MethodPost, "/v1/evaluate", `{"expression":"1"}`)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if p := decodeProblem(t, rec); p.Code == nil || *p.Code != tt.wantCode {
				t.Errorf("problem.code = %v, want %q", p.Code, tt.wantCode)
			}
		})
	}
}

func TestListOperations(t *testing.T) {
	rec := do(t, newTestHandler(t), http.MethodGet, "/v1/operations", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var got OperationsResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	byID := make(map[string]Operation)
	for _, op := range got.Operations {
		byID[op.Id] = op
	}
	if len(byID) != 8 {
		t.Fatalf("got %d operations, want 8: %+v", len(byID), got.Operations)
	}
	div := byID["div"]
	if div.Kind != OperationKindInfix || div.Symbol != "/" || div.Label != "÷" ||
		div.Precedence == nil || *div.Precedence != 2 ||
		div.Associativity == nil || *div.Associativity != OperationAssociativityLeft {
		t.Errorf("div = %+v, want infix / ÷ precedence 2 left", div)
	}
	neg := byID["neg"]
	if neg.Kind != OperationKindPrefix || neg.Symbol != "-" || neg.Associativity != nil {
		t.Errorf("neg = %+v, want prefix - without associativity", neg)
	}
	pow := byID["pow"]
	if pow.Kind != OperationKindInfix || pow.Symbol != "^" ||
		pow.Precedence == nil || *pow.Precedence != 4 ||
		pow.Associativity == nil || *pow.Associativity != OperationAssociativityRight {
		t.Errorf("pow = %+v, want infix ^ precedence 4 right", pow)
	}
	sqrt := byID["sqrt"]
	if sqrt.Kind != OperationKindFunction || sqrt.Symbol != "sqrt" || sqrt.Label != "√" ||
		sqrt.Arity == nil || *sqrt.Arity != 1 || sqrt.Precedence != nil {
		t.Errorf("sqrt = %+v, want function sqrt √ with arity 1 and no precedence", sqrt)
	}
	pct := byID["pct"]
	if pct.Kind != OperationKindPostfix || pct.Symbol != "%" || pct.Arity != nil ||
		pct.Precedence == nil || *pct.Precedence != 5 {
		t.Errorf("pct = %+v, want postfix %% precedence 5 without arity", pct)
	}
}

func TestRequestID(t *testing.T) {
	h := newTestHandler(t)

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
