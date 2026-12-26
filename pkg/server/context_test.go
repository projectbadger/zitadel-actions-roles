package server

import (
	"context"
	"testing"
)

func TestGetSigningKeyFromContext(t *testing.T) {
	ctx := context.WithValue(context.TODO(), ctxSigningKey, "val")
	val, ok := getSigningKeyFromContext(ctx)
	if !ok {
		t.Errorf("error getting val from ctx")
	}
	if val != "val" {
		t.Errorf("val does not match")
	}
	if val, ok := getSigningKeyFromContext(context.TODO()); ok || val != "" {
		t.Error("val shoul be empty")
	}

}
