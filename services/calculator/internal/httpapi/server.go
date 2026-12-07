package httpapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/hmgasparotto/react-go-calculator/services/calculator/internal/calculator"
)

// Calculator is what the HTTP adapter needs from the domain.
type Calculator interface {
	Evaluate(ctx context.Context, expr string) (string, error)
	Operations() []calculator.Operation
}

// Server implements the generated StrictServerInterface. It translates
// between HTTP models and the calculator domain; it contains no math.
type Server struct {
	calc Calculator
}

var _ StrictServerInterface = (*Server)(nil)

// NewServer returns a Server backed by calc.
func NewServer(calc Calculator) *Server {
	return &Server{calc: calc}
}

// Evaluate evaluates an expression.
func (s *Server) Evaluate(ctx context.Context, req EvaluateRequestObject) (EvaluateResponseObject, error) {
	result, err := s.calc.Evaluate(ctx, req.Body.Expression)
	if err == nil {
		return Evaluate200JSONResponse{Result: result}, nil
	}

	var cerr *calculator.Error
	if !errors.As(err, &cerr) {
		return nil, err // internal fault: logged and reported as 500
	}
	status := http.StatusUnprocessableEntity
	if cerr.Code == calculator.CodeCanceled {
		status = http.StatusServiceUnavailable
	}
	return EvaluatedefaultApplicationProblemPlusJSONResponse{
		StatusCode: status,
		Body:       calculatorProblem(status, cerr),
	}, nil
}

// ListOperations lists the supported operations.
func (s *Server) ListOperations(_ context.Context, _ ListOperationsRequestObject) (ListOperationsResponseObject, error) {
	domainOps := s.calc.Operations()
	out := make([]Operation, 0, len(domainOps))
	for _, op := range domainOps {
		out = append(out, toAPIOperation(op))
	}
	return ListOperations200JSONResponse{Operations: out}, nil
}

// GetHealth reports that the process is alive.
func (s *Server) GetHealth(_ context.Context, _ GetHealthRequestObject) (GetHealthResponseObject, error) {
	return GetHealth200JSONResponse{Status: HealthStatusOk}, nil
}

// GetReadiness reports that the service can accept traffic. The service is
// stateless with no dependencies, so it is ready as soon as it is serving.
func (s *Server) GetReadiness(_ context.Context, _ GetReadinessRequestObject) (GetReadinessResponseObject, error) {
	return GetReadiness200JSONResponse{Status: HealthStatusOk}, nil
}

func toAPIOperation(op calculator.Operation) Operation {
	out := Operation{
		Id:     op.ID,
		Kind:   OperationKind(op.Kind),
		Symbol: op.Symbol,
		Label:  op.Label,
	}
	if op.Category != "" {
		category := op.Category
		out.Category = &category
	}
	if op.Kind == calculator.KindFunction {
		arity := op.Arity()
		out.Arity = &arity
	} else {
		precedence := op.Precedence
		out.Precedence = &precedence
	}
	if op.Associativity != "" {
		assoc := OperationAssociativity(op.Associativity)
		out.Associativity = &assoc
	}
	return out
}
