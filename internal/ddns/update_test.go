package ddns

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRunUpdatesSurvivesFailures(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ticks := make(chan time.Time)
	attempts := make(chan int)
	done := make(chan struct{})
	go func() {
		defer close(done)
		calls := 0
		runUpdates(ctx, ticks, func() error {
			calls++
			attempts <- calls
			if calls <= 2 {
				return errors.New("connection reset by peer")
			}
			return nil
		})
	}()

	// The initial failure and a scheduled failure must both allow later updates.
	for want := 1; want <= 4; want++ {
		if want > 1 {
			select {
			case ticks <- time.Now():
			case <-time.After(time.Second):
				t.Fatal("update loop stopped after an error")
			}
		}
		select {
		case got := <-attempts:
			if got != want {
				t.Fatalf("attempt = %d, want %d", got, want)
			}
		case <-time.After(time.Second):
			t.Fatal("missing update attempt")
		}
		select {
		case <-attempts:
			t.Fatal("retried without waiting for the schedule")
		default:
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("update loop did not stop")
	}
}

func TestRunUpdatesCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	runUpdates(ctx, nil, func() error {
		t.Fatal("unexpected update after cancellation")
		return nil
	})
}
