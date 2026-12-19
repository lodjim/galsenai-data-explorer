package health

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCheckerWithoutChecksIsReady(t *testing.T) {
	t.Parallel()

	ready, results := New(time.Second).Run(context.Background())
	if !ready {
		t.Fatal("ready = false, want true")
	}
	if len(results) != 0 {
		t.Fatalf("results = %v, want empty", results)
	}
}

func TestCheckerReportsPassAndFailure(t *testing.T) {
	t.Parallel()

	checker := New(time.Second)
	checker.Register("postgres", func(context.Context) error { return nil })
	checker.Register("cache", func(context.Context) error { return errors.New("connection refused") })

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// Use a fresh context: the cancelled one above only verifies Run stays safe when the parent is done.
	ready, results := checker.Run(context.Background())
	if ready {
		t.Fatal("ready = true, want false")
	}
	if results["postgres"].Status != StatusOK {
		t.Errorf("postgres status = %q, want ok", results["postgres"].Status)
	}
	if results["cache"].Status != StatusError || results["cache"].Error != "connection refused" {
		t.Errorf("cache result = %+v, want error with message", results["cache"])
	}

	ready, _ = checker.Run(ctx)
	if ready {
		t.Fatal("ready = true with cancelled context, want false")
	}
}

func TestCheckerTimesOutSlowChecks(t *testing.T) {
	t.Parallel()

	checker := New(10 * time.Millisecond)
	checker.Register("slow", func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	})

	start := time.Now()
	ready, results := checker.Run(context.Background())
	if ready {
		t.Fatal("ready = true, want false for timed out check")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("Run took %v, want prompt timeout", elapsed)
	}
	if results["slow"].Status != StatusError {
		t.Errorf("slow status = %q, want error", results["slow"].Status)
	}
}

func TestCheckerReplacesDuplicateName(t *testing.T) {
	t.Parallel()

	checker := New(time.Second)
	checker.Register("db", func(context.Context) error { return errors.New("down") })
	checker.Register("db", func(context.Context) error { return nil })

	ready, results := checker.Run(context.Background())
	if !ready || len(results) != 1 || results["db"].Status != StatusOK {
		t.Fatalf("ready = %v, results = %+v; want single passing db check", ready, results)
	}
}

func TestCheckerRecoversFromPanic(t *testing.T) {
	t.Parallel()

	checker := New(time.Second)
	checker.Register("panics", func(context.Context) error { panic("boom") })

	ready, results := checker.Run(context.Background())
	if ready {
		t.Fatal("ready = true, want false after panic")
	}
	if results["panics"].Status != StatusError {
		t.Errorf("status = %q, want error", results["panics"].Status)
	}
}
