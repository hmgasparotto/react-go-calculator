package httpapi

import (
	"context"
	"net/http"
)

// Server implements the generated StrictServerInterface. It translates
// between HTTP models and the calculator domain; it contains no math.
type Server struct{}

var _ StrictServerInterface = (*Server)(nil)

// NewServer returns a Server.
func NewServer() *Server {
	return &Server{}
}

// Evaluate evaluates an expression.
// TODO: delegate to the calculator domain once it is implemented.
func (s *Server) Evaluate(_ context.Context, _ EvaluateRequestObject) (EvaluateResponseObject, error) {
	return EvaluatedefaultApplicationProblemPlusJSONResponse{
		StatusCode: http.StatusNotImplemented,
		Body:       newProblem(http.StatusNotImplemented, codeNotImplemented, "expression evaluation is not implemented yet"),
	}, nil
}

// ListOperations lists the supported operations.
// TODO: build the list from the operation registry once it is implemented.
func (s *Server) ListOperations(_ context.Context, _ ListOperationsRequestObject) (ListOperationsResponseObject, error) {
	return ListOperationsdefaultApplicationProblemPlusJSONResponse{
		StatusCode: http.StatusNotImplemented,
		Body:       newProblem(http.StatusNotImplemented, codeNotImplemented, "the operation registry is not implemented yet"),
	}, nil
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
