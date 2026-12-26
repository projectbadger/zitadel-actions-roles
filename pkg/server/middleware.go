package server

import (
	"context"
	"net/http"
)

func getMiddlewareSigningKey(signingKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			newCtx := context.WithValue(r.Context(), ctxSigningKey, signingKey)
			newReq := r.WithContext(newCtx)
			next.ServeHTTP(w, newReq)
		})
	}
}
