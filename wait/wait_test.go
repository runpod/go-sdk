package wait

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	runpod "github.com/runpod/go-sdk/v2"
	"github.com/runpod/go-sdk/v2/lib/pods"
	"github.com/runpod/go-sdk/v2/lib/serverless"
	"github.com/runpod/go-sdk/v2/lib/types"
)

// fakeClock advances only when the wait sleeps, so tests never sleep for real.
type fakeClock struct{ t time.Time }

func (c *fakeClock) option() Option {
	return func(cfg *config) {
		cfg.now = func() time.Time { return c.t }
		cfg.sleep = func(ctx context.Context, d time.Duration) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			c.t = c.t.Add(d)
			return nil
		}
	}
}

func newClock() *fakeClock { return &fakeClock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)} }

// reply is one scripted API answer: an HTTP status with a body, or a transport error.
type reply struct {
	status int
	body   any
	err    error
	// block holds the read until its context is done, like a request still in
	// flight at the deadline.
	block bool
}

func replyBody(t *testing.T, r reply) []byte {
	t.Helper()
	if r.body == nil {
		return []byte(`{"title":"` + http.StatusText(r.status) + `","status":` + strconv.Itoa(r.status) + `}`)
	}
	b, err := json.Marshal(r.body)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// script replays replies in order and repeats the last one.
type script struct {
	t       *testing.T
	replies []reply
	calls   int
}

func (s *script) next() reply {
	r := s.replies[min(s.calls, len(s.replies)-1)]
	s.calls++
	return r
}

type fakePods struct{ script }

func (f *fakePods) GetPodWithResponse(ctx context.Context, _ string, _ ...pods.RequestEditorFn) (*pods.GetPodResult, error) {
	r := f.next()
	if r.block {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if r.err != nil {
		return nil, r.err
	}
	res := &pods.GetPodResult{HTTPResponse: &http.Response{StatusCode: r.status}, Body: replyBody(f.t, r)}
	if r.status == http.StatusOK {
		res.JSON200 = r.body.(*types.Pod)
	}
	return res, nil
}

type fakeWorkers struct{ script }

func (f *fakeWorkers) ListEndpointWorkersWithResponse(context.Context, string, ...serverless.RequestEditorFn) (*serverless.ListEndpointWorkersResult, error) {
	r := f.next()
	if r.err != nil {
		return nil, r.err
	}
	res := &serverless.ListEndpointWorkersResult{HTTPResponse: &http.Response{StatusCode: r.status}, Body: replyBody(f.t, r)}
	if r.status == http.StatusOK {
		res.JSON200 = r.body.(*types.ListEndpointWorkersResponse)
	}
	return res, nil
}

func pod(status types.PodStatus, uptime *int) reply {
	p := &types.Pod{Id: "pod1", Status: status}
	if uptime != nil {
		p.Runtime = &types.PodRuntime{Uptime: uptime}
	}
	return reply{status: http.StatusOK, body: p}
}

func status(code int) reply { return reply{status: code} }

func podsOf(t *testing.T, replies ...reply) *fakePods {
	return &fakePods{script{t: t, replies: replies}}
}

func waitErr(t *testing.T, err error) *Error {
	t.Helper()
	var we *Error
	if !errors.As(err, &we) {
		t.Fatalf("err = %v, want *wait.Error", err)
	}
	return we
}

func TestPod_ReadyOnceRuntimeReported(t *testing.T) {
	c := podsOf(t, pod(types.PodStatusRunning, nil), pod(types.PodStatusRunning, nil), pod(types.PodStatusRunning, runpod.Ptr(0)))
	got, err := Pod(context.Background(), c, "pod1", newClock().option())
	if err != nil {
		t.Fatal(err)
	}
	if c.calls != 3 || got == nil || got.Runtime == nil {
		t.Fatalf("calls = %d, pod = %+v", c.calls, got)
	}
}

func TestPod_NotReadyWhileProvisioning(t *testing.T) {
	c := podsOf(t, pod(types.PodStatusProvisioning, nil), pod(types.PodStatusStarting, nil), pod(types.PodStatusRunning, runpod.Ptr(4)))
	if _, err := Pod(context.Background(), c, "pod1", newClock().option()); err != nil {
		t.Fatal(err)
	}
	if c.calls != 3 {
		t.Fatalf("calls = %d, want 3", c.calls)
	}
}

func TestPod_StartedAfterRejectsPreviousContainer(t *testing.T) {
	clk := newClock()
	// The previous container (uptime 72s, then 100s) is still reported after
	// the start; the new one appears at uptime 3s.
	c := podsOf(t,
		pod(types.PodStatusRunning, runpod.Ptr(72)),
		pod(types.PodStatusRunning, runpod.Ptr(100)),
		pod(types.PodStatusRunning, runpod.Ptr(3)),
	)
	var details []string
	_, err := Pod(context.Background(), c, "pod1", clk.option(), StartedAfter(clk.t),
		WithProgress(func(s State) { details = append(details, s.Detail) }))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"previous container still reported", "previous container still reported", "container up"}
	if strings.Join(details, "|") != strings.Join(want, "|") {
		t.Fatalf("details = %q, want %q", details, want)
	}
}

func TestPod_StartedAfterWaitsForUptime(t *testing.T) {
	clk := newClock()
	c := podsOf(t,
		reply{status: http.StatusOK, body: &types.Pod{Id: "pod1", Status: types.PodStatusRunning, Runtime: &types.PodRuntime{}}},
		pod(types.PodStatusRunning, runpod.Ptr(2)),
	)
	if _, err := Pod(context.Background(), c, "pod1", clk.option(), StartedAfter(clk.t)); err != nil {
		t.Fatal(err)
	}
	if c.calls != 2 {
		t.Fatalf("calls = %d, want 2", c.calls)
	}
}

func TestPod_TerminalStatus(t *testing.T) {
	for _, s := range []types.PodStatus{types.PodStatusExited, types.PodStatusTerminated, types.PodStatusError} {
		t.Run(string(s), func(t *testing.T) {
			c := podsOf(t, pod(s, nil))
			var progress []string
			_, err := Pod(context.Background(), c, "pod1", newClock().option(),
				WithProgress(func(st State) { progress = append(progress, st.Detail) }))
			if !errors.Is(err, ErrTerminal) {
				t.Fatalf("err = %v, want ErrTerminal", err)
			}
			if we := waitErr(t, err); we.Last.Detail != "pod "+strings.ToLower(string(s)) || we.Resource != "pod" || we.ID != "pod1" {
				t.Fatalf("error = %+v", we)
			}
			if c.calls != 1 || len(progress) != 1 || progress[0] != "pod "+strings.ToLower(string(s)) {
				t.Fatalf("calls = %d, progress = %q", c.calls, progress)
			}
		})
	}
}

func TestPod_NotFound(t *testing.T) {
	t.Run("never readable", func(t *testing.T) {
		c := podsOf(t, status(http.StatusNotFound))
		_, err := Pod(context.Background(), c, "pod1", newClock().option())
		// Reads every DefaultInterval: the 60s grace is spent after 13 of them.
		if !errors.Is(err, ErrNotFound) || c.calls != 13 {
			t.Fatalf("err = %v, calls = %d", err, c.calls)
		}
	})
	t.Run("grace does not depend on the interval", func(t *testing.T) {
		for _, interval := range []time.Duration{500 * time.Millisecond, time.Minute} {
			c := podsOf(t, status(http.StatusNotFound))
			clock := newClock()
			start := clock.t
			_, err := Pod(context.Background(), c, "pod1", clock.option(), WithInterval(interval), WithTimeout(time.Hour))
			if !errors.Is(err, ErrNotFound) {
				t.Fatalf("interval %s: err = %v, want ErrNotFound", interval, err)
			}
			if got := clock.t.Sub(start); got < unknownAfter || got >= unknownAfter+interval {
				t.Fatalf("interval %s: gave up after %s, want %s", interval, got, unknownAfter)
			}
		}
	})
	t.Run("deleted while waiting is quick at a long interval", func(t *testing.T) {
		c := podsOf(t, pod(types.PodStatusRunning, nil), status(http.StatusNotFound))
		_, err := Pod(context.Background(), c, "pod1", newClock().option(), WithInterval(time.Minute), WithTimeout(time.Hour))
		if !errors.Is(err, ErrNotFound) || c.calls != 3 {
			t.Fatalf("err = %v, calls = %d", err, c.calls)
		}
	})
	t.Run("deleted while waiting", func(t *testing.T) {
		// 404s at 5s, 10s and 15s: the third is 10s after the first.
		c := podsOf(t, pod(types.PodStatusRunning, nil), status(http.StatusNotFound))
		_, err := Pod(context.Background(), c, "pod1", newClock().option())
		if !errors.Is(err, ErrNotFound) || c.calls != 4 {
			t.Fatalf("err = %v, calls = %d", err, c.calls)
		}
	})
	t.Run("other failure breaks the run", func(t *testing.T) {
		c := podsOf(t,
			pod(types.PodStatusRunning, nil),
			status(http.StatusNotFound),
			status(http.StatusServiceUnavailable),
			status(http.StatusNotFound),
			pod(types.PodStatusRunning, runpod.Ptr(1)),
		)
		if _, err := Pod(context.Background(), c, "pod1", newClock().option()); err != nil {
			t.Fatal(err)
		}
	})
}

func TestPod_FatalStatuses(t *testing.T) {
	for _, code := range []int{
		http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden,
		http.StatusMethodNotAllowed, http.StatusConflict, http.StatusUnprocessableEntity,
	} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			c := podsOf(t, status(code))
			progress := 0
			_, err := Pod(context.Background(), c, "pod1", newClock().option(), WithProgress(func(State) { progress++ }))
			var apiErr *runpod.APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != code {
				t.Fatalf("err = %v, want APIError %d", err, code)
			}
			if c.calls != 1 || progress != 1 {
				t.Fatalf("calls = %d, progress calls = %d, want 1 and 1", c.calls, progress)
			}
		})
	}
}

func TestPod_TransientFailuresKeepWaiting(t *testing.T) {
	c := podsOf(t,
		status(http.StatusRequestTimeout),
		status(http.StatusTooManyRequests),
		status(http.StatusInternalServerError),
		status(http.StatusServiceUnavailable),
		reply{err: &net.OpError{Op: "dial", Err: errors.New("connection refused")}},
		pod(types.PodStatusRunning, runpod.Ptr(1)),
	)
	if _, err := Pod(context.Background(), c, "pod1", newClock().option()); err != nil {
		t.Fatal(err)
	}
	if c.calls != 6 {
		t.Fatalf("calls = %d, want 6", c.calls)
	}
}

func TestPod_Timeout(t *testing.T) {
	c := podsOf(t, pod(types.PodStatusRunning, nil))
	var progress []State
	_, err := Pod(context.Background(), c, "pod1", newClock().option(),
		WithTimeout(30*time.Second), WithInterval(5*time.Second),
		WithProgress(func(s State) { progress = append(progress, s) }))
	if !errors.Is(err, ErrTimeout) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want ErrTimeout and context.DeadlineExceeded", err)
	}
	we := waitErr(t, err)
	if we.Last.Detail != "image pulling or container starting" || we.Last.Elapsed != 30*time.Second {
		t.Fatalf("last = %+v", we.Last)
	}
	want := "wait for pod pod1: timed out (after 30s); last state: image pulling or container starting"
	if err.Error() != want {
		t.Fatalf("Error() = %q, want %q", err.Error(), want)
	}
	if c.calls != 7 || len(progress) != 7 || progress[6].Elapsed != 30*time.Second {
		t.Fatalf("calls = %d, progress = %+v", c.calls, progress)
	}
}

func TestPod_Interrupted(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := podsOf(t, pod(types.PodStatusRunning, nil))
	_, err := Pod(ctx, c, "pod1", newClock().option(), WithProgress(func(State) {
		if c.calls == 2 {
			cancel()
		}
	}))
	if !errors.Is(err, ErrInterrupted) || !errors.Is(err, context.Canceled) || err.Error() != "wait for pod pod1: interrupted (after 5s); last state: image pulling or container starting" {
		t.Fatalf("err = %v, want ErrInterrupted and context.Canceled", err)
	}
	if c.calls != 2 {
		t.Fatalf("calls = %d, want 2", c.calls)
	}
}

func TestPod_CallerDeadlineIsATimeout(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	c := podsOf(t, pod(types.PodStatusRunning, nil))
	_, err := Pod(ctx, c, "pod1", newClock().option())
	if !errors.Is(err, ErrTimeout) || !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ErrInterrupted) {
		t.Fatalf("err = %v, want ErrTimeout and context.DeadlineExceeded", err)
	}
}

func TestPod_DeadlineDuringReadKeepsLastState(t *testing.T) {
	// The second read is still in flight when the (real) 50ms budget runs out.
	c := podsOf(t, pod(types.PodStatusRunning, nil), reply{block: true})
	_, err := Pod(context.Background(), c, "pod1", newClock().option(), WithTimeout(50*time.Millisecond))
	if !errors.Is(err, ErrTimeout) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want ErrTimeout", err)
	}
	we := waitErr(t, err)
	if we.Last.Detail != "image pulling or container starting" || we.Last.Elapsed != 50*time.Millisecond {
		t.Fatalf("last = %+v, want the first read's detail with the elapsed time of the second", we.Last)
	}
	if c.calls != 2 {
		t.Fatalf("calls = %d, want 2", c.calls)
	}
}

func TestPod_DeadlineDuringSleepReportsElapsed(t *testing.T) {
	// The budget runs out while the wait sleeps between polls: the error says
	// how long it waited, not how long it had waited at the last poll.
	clock := newClock()
	cutSleep := func(cfg *config) {
		cfg.sleep = func(_ context.Context, d time.Duration) error {
			clock.t = clock.t.Add(d)
			return context.DeadlineExceeded
		}
	}
	c := podsOf(t, pod(types.PodStatusRunning, nil))
	_, err := Pod(context.Background(), c, "pod1", clock.option(), cutSleep,
		WithTimeout(time.Second), WithInterval(5*time.Second))
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("err = %v, want ErrTimeout", err)
	}
	want := "wait for pod pod1: timed out (after 1s); last state: image pulling or container starting"
	if err.Error() != want {
		t.Fatalf("Error() = %q, want %q", err.Error(), want)
	}
}

func TestPod_SSHProbe(t *testing.T) {
	withSSH := func(up int) reply {
		r := pod(types.PodStatusRunning, runpod.Ptr(up))
		r.body.(*types.Pod).Ports = []string{"8888/http", "22/tcp"}
		r.body.(*types.Pod).Ssh.Direct = &types.PodSshEndpoint{Host: "203.0.113.10", Port: 22022}
		return r
	}
	probes := 0
	probe := func(_ context.Context, addr string) error {
		probes++
		if addr != "203.0.113.10:22022" {
			t.Errorf("probed %q", addr)
		}
		if probes == 1 {
			return errors.New("connection refused")
		}
		return nil
	}
	withPort := func(up int) reply {
		r := pod(types.PodStatusRunning, runpod.Ptr(up))
		r.body.(*types.Pod).Ports = []string{"22/tcp"}
		return r
	}
	c := podsOf(t, withPort(1), withSSH(2), withSSH(3))
	var details []string
	_, err := Pod(context.Background(), c, "pod1", newClock().option(), WithSSHProbe(),
		func(cfg *config) { cfg.probe = probe },
		WithProgress(func(s State) { details = append(details, s.Detail) }))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"container up, ssh address not assigned yet",
		"container up, ssh not answering: connection refused",
		"ssh answering at 203.0.113.10:22022",
	}
	if strings.Join(details, "|") != strings.Join(want, "|") {
		t.Fatalf("details = %q, want %q", details, want)
	}
}

func TestPod_SSHProbeNeedsPort22(t *testing.T) {
	for _, ports := range [][]string{nil, {"8888/http"}, {"22/udp"}} {
		for _, status := range []types.PodStatus{types.PodStatusProvisioning, types.PodStatusRunning} {
			r := pod(status, runpod.Ptr(5))
			r.body.(*types.Pod).Ports = ports
			c := podsOf(t, r)
			_, err := Pod(context.Background(), c, "pod1", newClock().option(), WithSSHProbe())
			if !errors.Is(err, ErrTerminal) || c.calls != 1 || !strings.Contains(err.Error(), "22/tcp") {
				t.Fatalf("ports %v, status %s: err = %v, calls = %d", ports, status, err, c.calls)
			}
		}
	}
	// Without the probe, ports do not matter.
	c := podsOf(t, pod(types.PodStatusRunning, runpod.Ptr(5)))
	if _, err := Pod(context.Background(), c, "pod1", newClock().option()); err != nil {
		t.Fatal(err)
	}
}

func TestProbeSSH(t *testing.T) {
	serve := func(t *testing.T, greeting string) string {
		t.Helper()
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = ln.Close() })
		go func() {
			for {
				conn, err := ln.Accept()
				if err != nil {
					return
				}
				_, _ = io.WriteString(conn, greeting)
				_ = conn.Close()
			}
		}()
		return ln.Addr().String()
	}

	if err := probeSSH(context.Background(), serve(t, "SSH-2.0-OpenSSH_9.6\r\n")); err != nil {
		t.Fatalf("ssh server: %v", err)
	}
	if err := probeSSH(context.Background(), serve(t, "HTTP/1.1 400 Bad Request\r\n")); err == nil {
		t.Fatal("http server: want an error")
	}
	if err := probeSSH(context.Background(), serve(t, "")); err == nil {
		t.Fatal("silent server: want an error")
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closed := ln.Addr().String()
	_ = ln.Close()
	if err := probeSSH(context.Background(), closed); err == nil {
		t.Fatal("closed port: want an error")
	}
}

func worker(status types.WorkerStatus, uptime *int, stale bool) types.Worker {
	return types.Worker{Id: "w", Status: status, UptimeSeconds: uptime, IsStale: stale}
}

func workers(ws ...types.Worker) reply {
	return reply{status: http.StatusOK, body: &types.ListEndpointWorkersResponse{Workers: ws}}
}

func TestWorkersState(t *testing.T) {
	tests := []struct {
		name    string
		min     int
		workers []types.Worker
		ready   bool
	}{
		{"no minimum, no workers", 0, nil, true},
		{"running with uptime", 1, []types.Worker{worker(types.WorkerStatusRunning, runpod.Ptr(5), false)}, true},
		{"idle with uptime", 1, []types.Worker{worker(types.WorkerStatusIdle, runpod.Ptr(52), false)}, true},
		{"idle cached worker without uptime", 1, []types.Worker{worker(types.WorkerStatusIdle, nil, false)}, false},
		{"running at uptime zero (restarting)", 1, []types.Worker{worker(types.WorkerStatusRunning, runpod.Ptr(0), false)}, false},
		{"stale worker", 1, []types.Worker{worker(types.WorkerStatusRunning, runpod.Ptr(200), true)}, false},
		{"initializing", 1, []types.Worker{worker(types.WorkerStatusInitializing, nil, false)}, false},
		{"one of two up", 2, []types.Worker{
			worker(types.WorkerStatusRunning, runpod.Ptr(5), false),
			worker(types.WorkerStatusInitializing, nil, false),
		}, false},
		{"two of two up, stale one ignored", 2, []types.Worker{
			worker(types.WorkerStatusRunning, runpod.Ptr(5), false),
			worker(types.WorkerStatusIdle, runpod.Ptr(9), false),
			worker(types.WorkerStatusRunning, runpod.Ptr(300), true),
		}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := workersState(&types.ListEndpointWorkersResponse{Workers: tt.workers}, tt.min)
			if got.Ready != tt.ready {
				t.Fatalf("ready = %v, want %v (%s)", got.Ready, tt.ready, got.Detail)
			}
		})
	}
}

func TestEndpoint_WaitsForWorkers(t *testing.T) {
	c := &fakeWorkers{script{t: t, replies: []reply{
		status(http.StatusNotFound),
		workers(worker(types.WorkerStatusInitializing, nil, false)),
		workers(worker(types.WorkerStatusRunning, runpod.Ptr(12), false)),
	}}}
	got, err := Endpoint(context.Background(), c, "ep1", 1, newClock().option())
	if err != nil {
		t.Fatal(err)
	}
	if c.calls != 3 || got == nil || len(got.Workers) != 1 {
		t.Fatalf("calls = %d, list = %+v", c.calls, got)
	}
}

func TestEndpoint_ErrorsNameTheEndpoint(t *testing.T) {
	c := &fakeWorkers{script{t: t, replies: []reply{workers(worker(types.WorkerStatusRunning, runpod.Ptr(0), false))}}}
	_, err := Endpoint(context.Background(), c, "ep1", 1, newClock().option(), WithTimeout(10*time.Second))
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("err = %v, want ErrTimeout", err)
	}
	if we := waitErr(t, err); we.Resource != "endpoint" || we.ID != "ep1" ||
		we.Last.Detail != "0 of 1 workers up (running 0, idle 0, initializing 0, throttled 0, unhealthy 0, stale 0)" {
		t.Fatalf("error = %+v", we)
	}
}

func TestEndpoint_DeletedWhileWaiting(t *testing.T) {
	c := &fakeWorkers{script{t: t, replies: []reply{
		workers(),
		status(http.StatusNotFound),
	}}}
	_, err := Endpoint(context.Background(), c, "ep1", 1, newClock().option())
	if !errors.Is(err, ErrNotFound) || c.calls != 4 {
		t.Fatalf("err = %v, calls = %d", err, c.calls)
	}
}
