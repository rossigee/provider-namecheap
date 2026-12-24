package namecheap

import (
	"context"
	"testing"

	"github.com/go-logr/logr"
)

func TestWithRetryKeepsCallerContextAlive(t *testing.T) {
	c := NewClient(Config{
		APIUser:  "u",
		APIKey:   "k",
		Username: "u",
		ClientIP: "127.0.0.1",
		Logger:   logr.Discard(),
	})
	ctx := context.Background()
	err := c.WithRetry(ctx, "op", func(attemptCtx context.Context) error {
		if err := attemptCtx.Err(); err != nil {
			t.Fatalf("attempt context already cancelled: %v", err)
		}
		select {
		case <-attemptCtx.Done():
			t.Fatal("attempt context was done before the caller finished reading")
		default:
		}
		return nil
	})
	if err != nil {
		t.Fatalf("WithRetry: %v", err)
	}
}
