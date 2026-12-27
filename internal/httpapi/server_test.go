package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mecanoc/postier/internal/openapi"
)

func TestEveryOperationIsRouted(t *testing.T) {
	spec, err := openapi.GetSpec()
	if err != nil {
		t.Fatal(err)
	}
	handler := Handler(&Server{}, slog.New(slog.DiscardHandler))
	values := strings.NewReplacer(
		"{emailId}", "0197a3c0-0000-7000-8000-000000000000",
		"{suppressionId}", "0197a3c0-0000-7000-8000-000000000000",
		"{apiKeyId}", "0197a3c0-0000-7000-8000-000000000000",
		"{version}", "1", "{name}", "welcome", "{domain}", "example.com",
	)
	for path, item := range spec.Paths.Map() {
		for method := range item.Operations() {
			t.Run(method+" "+path, func(t *testing.T) {
				recorder := httptest.NewRecorder()
				handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), method, values.Replace(path), strings.NewReader("{}")))
				if recorder.Code == http.StatusNotFound || recorder.Code == http.StatusMethodNotAllowed {
					t.Fatalf("not routed: %d", recorder.Code)
				}
			})
		}
	}
}

func TestErrorsAreProblems(t *testing.T) {
	handler := Handler(&Server{}, slog.New(slog.DiscardHandler))
	for name, test := range map[string]struct {
		method, path, body string
		status             int
	}{
		"unknown path":    {http.MethodGet, "/v1/unknown", "", http.StatusNotFound},
		"invalid id":      {http.MethodGet, "/v1/emails/not-a-uuid", "", http.StatusBadRequest},
		"invalid JSON":    {http.MethodPost, "/v1/emails", "{", http.StatusBadRequest},
		"not implemented": {http.MethodPost, "/v1/suppressions", `{"address":"jane@example.com"}`, http.StatusNotImplemented},
	} {
		t.Run(name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), test.method, test.path, strings.NewReader(test.body)))
			var problem openapi.Problem
			if err := json.Unmarshal(recorder.Body.Bytes(), &problem); err != nil {
				t.Fatalf("not JSON: %q", recorder.Body)
			}
			if recorder.Code != test.status || problem.Status != test.status || problem.Type == "" {
				t.Fatalf("got %d %+v, want %d", recorder.Code, problem, test.status)
			}
			if got := recorder.Header().Get("Content-Type"); got != "application/problem+json" {
				t.Fatalf("content type %q", got)
			}
		})
	}
}
