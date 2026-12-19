// Package health runs readiness checks concurrently with a per-check timeout.
package health

import (
	"context"
	"math"
	"sync"
	"time"
)

// Status is the outcome of one dependency check.
type Status string

const (
	// StatusOK means the dependency check passed.
	StatusOK Status = "ok"
	// StatusError means the dependency check failed or timed out.
	StatusError Status = "error"
)

// Result is the JSON representation of one readiness check.
type Result struct {
	Status    Status  `json:"status"`
	LatencyMS float64 `json:"latency_ms"`
	Error     string  `json:"error,omitempty"`
}

// Check verifies one dependency. Returning nil means ready.
type Check func(ctx context.Context) error

type registeredCheck struct {
	name  string
	check Check
}

// Checker holds named readiness checks and executes them with a shared timeout.
type Checker struct {
	timeout time.Duration
	checks  []registeredCheck
}

// New returns a Checker whose individual checks time out after timeout. Non-positive values default to 2s.
func New(timeout time.Duration) *Checker {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	return &Checker{timeout: timeout}
}

// Register adds a named check. Duplicate names replace the earlier check.
func (c *Checker) Register(name string, check Check) {
	for i := range c.checks {
		if c.checks[i].name == name {
			c.checks[i].check = check
			return
		}
	}
	c.checks = append(c.checks, registeredCheck{name: name, check: check})
}

// Run executes every registered check concurrently. It reports whether all checks passed.
func (c *Checker) Run(ctx context.Context) (bool, map[string]Result) {
	results := make(map[string]Result, len(c.checks))
	if len(c.checks) == 0 {
		return true, results
	}

	var (
		mu  sync.Mutex
		wg  sync.WaitGroup
		all = true
	)

	for _, rc := range c.checks {
		wg.Add(1)
		go func(rc registeredCheck) {
			defer wg.Done()
			result := runOne(ctx, c.timeout, rc.check)
			mu.Lock()
			results[rc.name] = result
			if result.Status != StatusOK {
				all = false
			}
			mu.Unlock()
		}(rc)
	}
	wg.Wait()

	if ctx.Err() != nil {
		all = false
	}
	return all, results
}

func runOne(ctx context.Context, timeout time.Duration, check Check) Result {
	checkCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start := time.Now()
	done := make(chan error, 1)
	go func() {
		defer func() {
			if recover() != nil {
				done <- context.Canceled
			}
		}()
		done <- check(checkCtx)
	}()

	var err error
	select {
	case err = <-done:
	case <-checkCtx.Done():
		err = checkCtx.Err()
	}

	latency := math.Round(float64(time.Since(start).Microseconds())/1000*1000) / 1000
	if err != nil {
		return Result{Status: StatusError, LatencyMS: latency, Error: err.Error()}
	}
	return Result{Status: StatusOK, LatencyMS: latency}
}
