package server

import "context"

const (
	ctxSigningKey ctxKey = "signing_key"
)

func getSigningKeyFromContext(ctx context.Context) (string, bool) {
	valI := ctx.Value(ctxSigningKey)
	if valI != nil {
		val, ok := valI.(string)
		if ok {
			return val, true
		}
	}
	return "", false
}
