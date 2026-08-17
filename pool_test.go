package permitpool

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestAcquireReturnsWhenCapacityWaitIsCanceled(t *testing.T) {
	pool, err := NewPool(1)
	if err != nil {
		t.Fatal(err)
	}
	first := Request{ID: "holding", OwnerID: "team", Host: "files.example", Size: 10, Range: &ByteRange{Start: 0, End: 10}}
	if _, err := pool.Acquire(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	defer pool.Release(first.ID)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan error, 1)
	go func() {
		_, err := pool.Acquire(ctx, Request{ID: "waiting", OwnerID: "team", Host: "files.example", Size: 10, Range: &ByteRange{Start: 0, End: 10}})
		done <- err
	}()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("capacity wait remained blocked after cancellation")
	}
}
