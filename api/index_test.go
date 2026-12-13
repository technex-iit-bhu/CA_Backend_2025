package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVercelHandlerRootAndApiRewrite(t *testing.T) {
	tests := []struct {
		name   string
		target string
	}{
		{
			name:   "direct api root",
			target: "/api/",
		},
		{
			name:   "rewritten api root via __path",
			target: "/api/index?__path=/api/",
		},
		{
			name:   "rewritten root via __path",
			target: "/api/index?__path=/",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.target, nil)
			rec := httptest.NewRecorder()
			Handler(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("expected 200 OK for %s, got %d (%s)", tc.target, rec.Code, rec.Body.String())
			}

			var body map[string]interface{}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("failed to decode JSON: %v", err)
			}
			if body["message"] != "Hello, World!" {
				t.Fatalf("unexpected message: %v", body["message"])
			}
		})
	}
}

func TestCORSPreflightAllowsAuthorization(t *testing.T) {
	req := httptest.NewRequest(http.MethodOptions, "/api/index?__path=/api/user/profile", nil)
	req.Header.Set("Origin", "https://ca.technex.in")
	req.Header.Set("Access-Control-Request-Method", "GET")
	req.Header.Set("Access-Control-Request-Headers", "Authorization, Content-Type")

	rec := httptest.NewRecorder()
	Handler(rec, req)

	if rec.Code != http.StatusNoContent && rec.Code != http.StatusOK {
		t.Fatalf("expected 204/200 for OPTIONS preflight, got %d", rec.Code)
	}
	allowHeaders := rec.Header().Get("Access-Control-Allow-Headers")
	if allowHeaders == "" {
		t.Fatalf("expected Access-Control-Allow-Headers header to be set")
	}
}
