package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"accountable/internal/api"
)

// TestSearchEmptyQueryReturnsNonNullArrays checks that an empty or missing q
// returns status 200 and all three category arrays as [] rather than null.
func TestSearchEmptyQueryReturnsNonNullArrays(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{name: "empty q", url: "/api/search?q="},
		{name: "missing q", url: "/api/search"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			api.RegisterRoutes(mux)
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			var body struct {
				Organizations []json.RawMessage `json:"organizations"`
				Contacts      []json.RawMessage `json:"contacts"`
				Deals         []json.RawMessage `json:"deals"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if body.Organizations == nil || body.Contacts == nil || body.Deals == nil {
				t.Fatalf("expected non-null arrays, got %s", rec.Body.String())
			}
		})
	}
}
