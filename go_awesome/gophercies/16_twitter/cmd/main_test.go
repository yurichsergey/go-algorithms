package main

import (
	"context"
	"testing"
	"time"
)

func TestPollLoopPollsImmediately(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0

	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	pollLoop(ctx, time.Hour, func(context.Context) {
		calls++
	})

	if calls != 1 {
		t.Fatalf("poll count = %d; want 1", calls)
	}

}
