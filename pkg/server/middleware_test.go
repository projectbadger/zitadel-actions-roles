package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetMiddlewareSigningKey(t *testing.T) {
	tests := map[string]struct {
		SigningKey string
		Expected   string
	}{
		"empty": {
			SigningKey: "",
			Expected:   "",
		},
		"set": {
			SigningKey: "testkey",
			Expected:   "testkey",
		},
	}
	for name, testData := range tests {
		t.Run(name, func(t *testing.T) {
			newR := httptest.NewRequest("GET", "/", nil)
			newW := httptest.NewRecorder()

			testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				valI := r.Context().Value(ctxSigningKey)
				val, ok := valI.(string)
				if !ok {
					t.Errorf("val not string")
					return
				}
				if val != testData.Expected {
					t.Errorf("expected: '%s', got: '%s'", testData.Expected, val)
					return
				}
			})
			withMW := getMiddlewareSigningKey(testData.SigningKey)
			withMW(testHandler).ServeHTTP(newW, newR)
		})
	}
}
