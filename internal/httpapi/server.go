// Package httpapi serves the contract of api/openapi.yaml.
package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/mecanoc/postier/internal/openapi"
)

// Server implements the operations of the contract, one file per resource (emails.go, domains.go...).
// The operations it does not define yet come from Unimplemented and answer 501.
type Server struct {
	Unimplemented
}

// Handler routes the public API.
func Handler(server *Server, logger *slog.Logger) http.Handler {
	badRequest := func(w http.ResponseWriter, _ *http.Request, err error) {
		writeProblem(w, openapi.Problem{
			Type: "urn:postier:problem:bad-request", Title: "Bad request", Status: http.StatusBadRequest, Detail: new(err.Error()),
		})
	}
	strict := openapi.NewStrictHandlerWithOptions(server, nil, openapi.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: badRequest,
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			if errors.Is(err, errNotImplemented) {
				writeProblem(w, openapi.Problem{
					Type: "urn:postier:problem:not-implemented", Title: "Not implemented", Status: http.StatusNotImplemented,
				})
				return
			}
			logger.ErrorContext(r.Context(), "request failed", "method", r.Method, "route", r.Pattern, "error", err)
			writeProblem(w, openapi.Problem{
				Type: "urn:postier:problem:internal", Title: "Internal error", Status: http.StatusInternalServerError,
			})
		},
	})

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		writeProblem(w, openapi.Problem{
			Type: "urn:postier:problem:not-found", Title: "Not found", Status: http.StatusNotFound,
		})
	})
	return openapi.HandlerWithOptions(strict, openapi.StdHTTPServerOptions{BaseRouter: mux, ErrorHandlerFunc: badRequest})
}

func writeProblem(w http.ResponseWriter, problem openapi.Problem) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}
