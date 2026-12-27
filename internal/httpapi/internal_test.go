package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReadinessFollowsTheDependencies(t *testing.T) {
	var broken error
	handler := InternalHandler(func(context.Context) error { return broken })
	get := func(path string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		return recorder
	}
	if got := get("/readyz").Code; got != http.StatusOK {
		t.Fatalf("ready: %d", got)
	}
	broken = errors.New("password=secret")
	answer := get("/readyz")
	if answer.Code != http.StatusServiceUnavailable || strings.Contains(answer.Body.String(), "secret") {
		t.Fatalf("not ready: %d %q", answer.Code, answer.Body)
	}
	if got := get("/healthz").Code; got != http.StatusOK {
		t.Fatalf("a lost dependency must not restart the process: %d", got)
	}
}
