package wait

import (
	"context"
	"errors"
	"fmt"

	runpod "github.com/runpod/go-sdk/v2"
	"github.com/runpod/go-sdk/v2/lib/serverless"
	"github.com/runpod/go-sdk/v2/lib/types"
)

// WorkerLister lists an endpoint's workers. client.Serverless from runpod.New
// implements it.
type WorkerLister interface {
	ListEndpointWorkersWithResponse(ctx context.Context, id string, reqEditors ...serverless.RequestEditorFn) (*serverless.ListEndpointWorkersResult, error)
}

// Endpoint waits until at least minWorkers workers of endpoint endpointID are
// up on the endpoint's current configuration. A worker counts when its status
// is RUNNING or IDLE, it is not stale and it reports an uptime above zero; the
// status alone also covers workers that are only scheduled, cached or
// restarting. With minWorkers <= 0 it returns as soon as the worker list
// answers for the endpoint, since no worker starts without a request.
//
// After an update that rolls the workers, the stale ones do not count, so the
// wait ends once enough workers run the new configuration.
//
// "Up" means the container runs. Whether the handler inside it serves requests
// is not visible without sending one, so an image that starts and never serves
// still passes.
//
// It returns the last worker list read, which on error can be nil.
func Endpoint(ctx context.Context, c WorkerLister, endpointID string, minWorkers int, opts ...Option) (*types.ListEndpointWorkersResponse, error) {
	cfg := newConfig(opts)
	seen := &presence{resource: "endpoint", id: endpointID}
	var list *types.ListEndpointWorkersResponse

	err := until(ctx, "endpoint", endpointID, cfg, func(ctx context.Context) (State, error) {
		res, err := c.ListEndpointWorkersWithResponse(ctx, endpointID)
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
			return State{}, errors.New("worker list returned no body")
		}
		seen.found()
		list = res.JSON200
		return workersState(list, minWorkers), nil
	})
	return list, err
}

func workersState(list *types.ListEndpointWorkersResponse, minWorkers int) State {
	if minWorkers <= 0 {
		return State{Ready: true, Detail: "endpoint ready, no minimum workers"}
	}
	up, stale := 0, 0
	for _, w := range list.Workers {
		switch {
		case w.IsStale:
			stale++
		case (w.Status == types.WorkerStatusRunning || w.Status == types.WorkerStatusIdle) &&
			w.UptimeSeconds != nil && *w.UptimeSeconds > 0:
			up++
		}
	}
	s := list.Summary
	detail := fmt.Sprintf("%d of %d workers up (running %d, idle %d, initializing %d, throttled %d, unhealthy %d, stale %d)",
		up, minWorkers, s.Running, s.Idle, s.Initializing, s.Throttled, s.Unhealthy, stale)
	return State{Ready: up >= minWorkers, Detail: detail}
}
