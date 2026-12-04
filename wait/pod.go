package wait

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"

	runpod "github.com/runpod/go-sdk/v2"
	"github.com/runpod/go-sdk/v2/lib/pods"
	"github.com/runpod/go-sdk/v2/lib/types"
)

// PodGetter reads one pod. client.Pods from runpod.New implements it.
type PodGetter interface {
	GetPodWithResponse(ctx context.Context, id string, reqEditors ...pods.RequestEditorFn) (*pods.GetPodResult, error)
}

// StartedAfter makes Pod accept only a container that started after t. Pass the
// time just before a start or restart call: for a while afterwards the pod
// reports status RUNNING together with the runtime of the container it had
// before, which would otherwise read as ready. Not needed after a create.
// Endpoint ignores it.
func StartedAfter(t time.Time) Option {
	return func(c *config) { c.startedAfter = t }
}

// WithSSHProbe makes Pod also wait until an SSH server answers on the pod's
// direct SSH address. A port being allocated does not mean anything listens on
// it: an image that runs no SSH server never passes. A pod that does not expose
// 22/tcp has no direct address, so the wait ends at once with ErrTerminal; an
// SSH server on any other port is not probed. The probe reads the server's
// identification banner and never authenticates. Endpoint ignores it.
func WithSSHProbe() Option {
	return func(c *config) { c.ssh = true }
}

// Pod waits until pod podID is usable: status RUNNING and its container up.
// The container counts as up once the API reports its runtime, which it does
// only after the image is pulled and the container started.
//
// It returns the last pod read, which on error can be nil.
func Pod(ctx context.Context, c PodGetter, podID string, opts ...Option) (*types.Pod, error) {
	cfg := newConfig(opts)
	seen := newPresence(cfg, "pod", podID)
	var pod *types.Pod

	err := until(ctx, "pod", podID, cfg, func(ctx context.Context) (State, error) {
		res, err := c.GetPodWithResponse(ctx, podID)
		if err != nil {
			seen.reset()
			return State{}, err
		}
		if err := runpod.CheckResponse(res.HTTPResponse, res.Body); err != nil {
			if isNotFound(err) {
				return seen.miss()
			}
			seen.reset()
			return State{}, err
		}
		if res.JSON200 == nil {
			seen.reset()
			return State{}, errors.New("pod read returned no pod")
		}
		seen.found()
		pod = res.JSON200
		return podState(ctx, cfg, pod)
	})
	return pod, err
}

func podState(ctx context.Context, cfg *config, pod *types.Pod) (State, error) {
	switch pod.Status {
	case types.PodStatusExited, types.PodStatusTerminated, types.PodStatusError:
		status := strings.ToLower(string(pod.Status))
		return State{Detail: "pod " + status}, fmt.Errorf("%w: pod %s is %s", ErrTerminal, pod.Id, status)
	}
	// The direct SSH address exists only for a pod that exposes 22/tcp, and the
	// ports are fixed when the pod is created, so waiting would never end.
	if cfg.ssh && !exposesSSH(pod.Ports) {
		return State{Detail: "pod does not expose 22/tcp"}, fmt.Errorf("%w: pod %s does not expose 22/tcp, so it has no direct ssh address to probe", ErrTerminal, pod.Id)
	}
	if pod.Status != types.PodStatusRunning {
		return State{Detail: "pod " + strings.ToLower(string(pod.Status))}, nil
	}

	if pod.Runtime == nil {
		return State{Detail: "image pulling or container starting"}, nil
	}
	if !cfg.startedAfter.IsZero() {
		if pod.Runtime.Uptime == nil {
			return State{Detail: "container uptime not reported yet"}, nil
		}
		// The uptime is whole seconds, so allow one second of rounding.
		uptime := time.Duration(*pod.Runtime.Uptime) * time.Second
		if uptime > cfg.now().Sub(cfg.startedAfter)+time.Second {
			return State{Detail: "previous container still reported"}, nil
		}
	}

	if !cfg.ssh {
		return State{Ready: true, Detail: "container up"}, nil
	}
	if pod.Ssh.Direct == nil || pod.Ssh.Direct.Host == "" || pod.Ssh.Direct.Port == 0 {
		return State{Detail: "container up, ssh address not assigned yet"}, nil
	}
	addr := net.JoinHostPort(pod.Ssh.Direct.Host, strconv.Itoa(pod.Ssh.Direct.Port))
	if err := cfg.probe(ctx, addr); err != nil {
		return State{Detail: "container up, ssh not answering: " + err.Error()}, nil
	}
	return State{Ready: true, Detail: "ssh answering at " + addr}, nil
}

func exposesSSH(ports []string) bool {
	for _, p := range ports {
		if strings.EqualFold(strings.TrimSpace(p), "22/tcp") {
			return true
		}
	}
	return false
}

const probeTimeout = 5 * time.Second

// probeSSH reports whether an SSH server answers at addr, by reading the
// identification banner the server sends first (RFC 4253, section 4.2).
func probeSSH(ctx context.Context, addr string) error {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	defer conn.Close() //nolint:errcheck
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetReadDeadline(deadline)
	}
	banner := make([]byte, len("SSH-"))
	if _, err := io.ReadFull(conn, banner); err != nil {
		return fmt.Errorf("no ssh banner: %w", err)
	}
	if !bytes.Equal(banner, []byte("SSH-")) {
		return errors.New("not an ssh server")
	}
	return nil
}
