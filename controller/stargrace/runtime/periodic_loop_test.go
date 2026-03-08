package runtime

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestPeriodicLoopRunsUntilCancelled(t *testing.T) {
	loop := NewPeriodicLoop(2 * time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var count int32
	done := make(chan error, 1)

	go func() {
		done <- loop.Run(ctx, func() error {
			next := atomic.AddInt32(&count, 1)
			if next >= 3 {
				cancel()
			}
			return nil
		})
	}()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("unexpected loop result: %v", err)
		}
	case <-time.After(300 * time.Millisecond):
		t.Fatal("periodic loop timed out")
	}

	if atomic.LoadInt32(&count) < 3 {
		t.Fatalf("loop did not run enough times: %d", count)
	}
}

func TestPeriodicLoopReturnsTickError(t *testing.T) {
	loop := NewPeriodicLoop(1 * time.Millisecond)
	expectedErr := errors.New("tick failed")

	err := loop.Run(context.Background(), func() error {
		return expectedErr
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("unexpected error: %v", err)
	}
}
