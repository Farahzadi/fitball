package store

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

var errRefused = errors.New("connection refused")

func TestWaitForPingSucceedsOnceTheDatabaseRecovers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		ping := func(context.Context) error {
			if time.Since(start) < 10*time.Second {
				return errRefused
			}
			return nil
		}
		if err := waitForPing(t.Context(), ping, "db:5432/fitball", time.Minute); err != nil {
			t.Fatal(err)
		}
		if waited := time.Since(start); waited > 15*time.Second {
			t.Errorf("waited %s for a database that recovered after 10s", waited)
		}
	})
}

func TestWaitForPingGivesUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		ping := func(context.Context) error { return errRefused }
		err := waitForPing(t.Context(), ping, "db:5432/fitball", time.Minute)
		if !errors.Is(err, errRefused) || !strings.HasPrefix(err.Error(), "database not reachable after 1m0s") {
			t.Errorf("error = %v", err)
		}
		if waited := time.Since(start); waited > time.Minute {
			t.Errorf("waited %s, want at most 1m", waited)
		}
	})
}

func TestWaitForPingBoundsAHangingAttempt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		attempts := 0
		ping := func(ctx context.Context) error {
			attempts++
			<-ctx.Done()
			return ctx.Err()
		}
		if err := waitForPing(t.Context(), ping, "db:5432/fitball", time.Minute); err == nil {
			t.Fatal("want an error")
		}
		if attempts < 2 {
			t.Errorf("made %d attempts, want several", attempts)
		}
	})
}

func TestWaitForPingStopsWhenCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()
		err := waitForPing(ctx, func(context.Context) error { return errRefused }, "db:5432/fitball", time.Minute)
		if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) != 3*time.Second {
			t.Errorf("error = %v after %s", err, time.Since(start))
		}
	})
}
