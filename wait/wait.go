// Package wait blocks until a pod or a serverless endpoint is usable, not
// merely accepted.
//
// The API answers a create, a start or an update as soon as the change is
// scheduled: a pod reports status RUNNING before its image is pulled, and an
// endpoint lists workers before any container is up. Pod and Endpoint poll the
// API until the resource is usable, the budget runs out or ctx is cancelled.
//
// Failures are classified the same way for both:
//
//   - Any 4xx other than 404, 408 and 429 ends the wait at once: the request is
//     wrong and every retry would be answered the same.
//   - 404, 408, 429, 5xx and network errors are read as "not known yet" and the
//     wait goes on, because the resource exists and a transient failure must not
//     look like a verdict. A resource that keeps answering 404 ends the wait
//     with ErrNotFound: after 10 seconds of 404s once it has been seen, after
//     60 if it never was (a fresh id can take a moment to become readable). Both
//     are durations, not read counts, so WithInterval does not change them; at
//     least 2 consecutive reads are needed either way.
//   - A pod that can never become ready, because it is in a state it never comes
//     back from or because WithSSHProbe was asked of a pod that does not expose
//     22/tcp, ends the wait with ErrTerminal.
//
// Every failure is an *Error carrying the resource id and the last observed
// state.
package wait

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	runpod "github.com/runpod/go-sdk/v2"
)

// Defaults for the options.
const (
	DefaultTimeout  = 10 * time.Minute
	DefaultInterval = 5 * time.Second
)

// How long a run of 404s lasts before a wait reports ErrNotFound. A resource
// that was seen gets a short grace, so a single short read is not taken as a
// deletion; one that was never seen gets longer, since a fresh id can lag behind
// the create. Either way at least minMisses consecutive reads must have missed.
const (
	goneAfter    = 10 * time.Second
	unknownAfter = 60 * time.Second
	minMisses    = 2
)

var (
	// ErrTimeout means the wait budget, or the deadline of ctx, ran out. The
	// resource still exists. The error also matches context.DeadlineExceeded.
	ErrTimeout = errors.New("timed out")
	// ErrInterrupted means ctx was cancelled. The resource still exists. The
	// error also matches context.Canceled.
	ErrInterrupted = errors.New("interrupted")
	// ErrNotFound means the resource stopped being readable: it was deleted, or
	// it is not visible to this API key.
	ErrNotFound = errors.New("not found")
	// ErrTerminal means the resource exists but can never become ready, such
	// as a pod that is EXITED, TERMINATED or in ERROR, or a pod without 22/tcp
	// that WithSSHProbe was asked to wait on.
	ErrTerminal = errors.New("in a terminal state")
)

// State is the outcome of one poll.
type State struct {
	// Ready reports whether the resource is usable.
	Ready bool
	// Detail is a short note on the current state, e.g. "image pulling or
	// container starting" or "1 of 2 workers up".
	Detail string
	// Elapsed is the time since the wait started.
	Elapsed time.Duration
}

// Error is returned when a wait does not end ready. Use errors.Is with
// ErrTimeout, ErrInterrupted, ErrNotFound or ErrTerminal, or errors.As with
// *runpod.APIError for a request the API rejected.
type Error struct {
	// Resource is "pod" or "endpoint".
	Resource string
	ID       string
	// Last is the last observed state.
	Last State
	Err  error
}

// Error reads like "wait for pod abc123: timed out (after 10m0s); last state:
// image pulling or container starting".
func (e *Error) Error() string {
	msg := fmt.Sprintf("wait for %s %s: %v (after %s)", e.Resource, e.ID, e.Err, e.Last.Elapsed.Round(time.Second))
	if e.Last.Detail != "" {
		msg += "; last state: " + e.Last.Detail
	}
	return msg
}

func (e *Error) Unwrap() error { return e.Err }

// Option configures a wait.
type Option func(*config)

// WithTimeout sets the wait budget (DefaultTimeout when d <= 0). A deadline on
// ctx also ends the wait, whichever comes first.
func WithTimeout(d time.Duration) Option {
	return func(c *config) { c.timeout = d }
}

// WithInterval sets the delay between polls (DefaultInterval when d <= 0).
func WithInterval(d time.Duration) Option {
	return func(c *config) { c.interval = d }
}

// WithProgress calls fn after every poll, including the last one.
func WithProgress(fn func(State)) Option {
	return func(c *config) { c.progress = fn }
}

type config struct {
	timeout  time.Duration
	interval time.Duration
	progress func(State)

	// pod only
	startedAfter time.Time
	ssh          bool
	probe        func(ctx context.Context, addr string) error

	// test hooks
	now   func() time.Time
	sleep func(ctx context.Context, d time.Duration) error
}

func newConfig(opts []Option) *config {
	c := &config{now: time.Now, sleep: sleepCtx, probe: probeSSH}
	for _, opt := range opts {
		opt(c)
	}
	if c.timeout <= 0 {
		c.timeout = DefaultTimeout
	}
	if c.interval <= 0 {
		c.interval = DefaultInterval
	}
	return c
}

// until polls until poll reports ready, poll fails fatally, the budget runs out
// or ctx is done.
func until(ctx context.Context, resource, id string, c *config, poll func(context.Context) (State, error)) error {
	start := c.now()
	deadline := start.Add(c.timeout)
	pollCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	fail := func(last State, err error) error {
		return &Error{Resource: resource, ID: id, Last: last, Err: err}
	}
	timedOut := kindError{ErrTimeout, context.DeadlineExceeded}
	// ctxErr maps a done context to the wait's error: the caller cancelling is an
	// interruption, any deadline (ours or the caller's) is a timeout.
	ctxErr := func(last State) error {
		if errors.Is(ctx.Err(), context.Canceled) {
			return fail(last, kindError{ErrInterrupted, ctx.Err()})
		}
		return fail(last, timedOut)
	}
	report := func(s State) {
		if c.progress != nil {
			c.progress(s)
		}
	}

	var last State
	for {
		state, err := poll(pollCtx)
		state.Elapsed = c.now().Sub(start)
		if err != nil {
			if isFatal(err) {
				state.Ready = false
				report(state)
				return fail(state, err)
			}
			if pollCtx.Err() != nil {
				// The read was cut off by the deadline or a cancel: it says
				// nothing new, so keep the last known state with the real elapsed
				// time.
				last.Elapsed = state.Elapsed
				return ctxErr(last)
			}
			state = State{Detail: err.Error(), Elapsed: state.Elapsed}
		}
		last = state
		report(state)
		if state.Ready {
			return nil
		}

		remaining := deadline.Sub(c.now())
		if remaining <= 0 {
			return fail(last, timedOut)
		}
		if err := c.sleep(pollCtx, min(c.interval, remaining)); err != nil {
			// The sleep was cut off by the deadline or a cancel: report the
			// time actually waited, not the time of the last poll.
			last.Elapsed = c.now().Sub(start)
			return ctxErr(last)
		}
	}
}

// kindError reads as its kind ("timed out") and matches both the kind and the
// context error behind it.
type kindError struct{ kind, cause error }

func (e kindError) Error() string   { return e.kind.Error() }
func (e kindError) Unwrap() []error { return []error{e.kind, e.cause} }

func isFatal(err error) bool {
	if errors.Is(err, ErrNotFound) || errors.Is(err, ErrTerminal) {
		return true
	}
	var apiErr *runpod.APIError
	if errors.As(err, &apiErr) {
		code := apiErr.StatusCode
		if code < 400 || code >= 500 {
			return false
		}
		switch code {
		case http.StatusNotFound, http.StatusRequestTimeout, http.StatusTooManyRequests:
			return false
		}
		return true
	}
	return false
}

func isNotFound(err error) bool {
	var apiErr *runpod.APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}

// presence tracks a run of consecutive 404s for one resource.
type presence struct {
	resource, id string
	now          func() time.Time
	seen         bool
	missed       int
	firstMiss    time.Time
}

func newPresence(c *config, resource, id string) *presence {
	return &presence{resource: resource, id: id, now: c.now}
}

func (p *presence) found() { p.seen, p.missed = true, 0 }

// reset breaks a run of 404s: a read that failed otherwise says nothing about
// whether the resource exists.
func (p *presence) reset() { p.missed = 0 }

func (p *presence) miss() (State, error) {
	if p.missed == 0 {
		p.firstMiss = p.now()
	}
	p.missed++
	grace := unknownAfter
	if p.seen {
		grace = goneAfter
	}
	if p.missed >= minMisses && p.now().Sub(p.firstMiss) >= grace {
		if p.seen {
			return State{}, fmt.Errorf("%w: %s %s was deleted while waiting", ErrNotFound, p.resource, p.id)
		}
		return State{}, fmt.Errorf("%w: %s %s was not readable for %s", ErrNotFound, p.resource, p.id, p.now().Sub(p.firstMiss).Round(time.Second))
	}
	if p.seen {
		return State{Detail: p.resource + " not found in the last read"}, nil
	}
	return State{Detail: p.resource + " not readable yet"}, nil
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
