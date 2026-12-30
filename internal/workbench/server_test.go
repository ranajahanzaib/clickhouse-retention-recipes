package workbench

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoutes(t *testing.T) {
	for _, path := range []string{"/", "/api/v1/recipes", "/api/v1/recipes/balanced-retention", "/api/v1/verification", "/healthz"} {
		w := httptest.NewRecorder()
		Handler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatalf("%s %d", path, w.Code)
		}
	}
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/plan", strings.NewReader(`{"events":-1}`)))
	if w.Code != 400 {
		t.Fatal(w.Code)
	}
}
