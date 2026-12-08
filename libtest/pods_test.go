package libtest

import (
	"context"
	"testing"
	"time"

	runpod "github.com/runpod/go-sdk/v2"
	"github.com/runpod/go-sdk/v2/lib/pods"
	"github.com/runpod/go-sdk/v2/lib/types"
)

func TestPods(t *testing.T) {
	testOperations(t, podsOperations)
}

func TestPodActionAlsoSucceedsWith204(t *testing.T) {
	// PodAction has two success statuses, 200 and 204; the row covers 200.
	client, received := stubWithHeaders(t, reply{204, "", ""}, responseHeaders())
	result, err := client.Pods.PodActionWithResponse(t.Context(), "p1", pods.PodActionJSONRequestBody{Action: types.PodActionStart})
	if err != nil {
		t.Fatal(err)
	}
	<-received
	if fields := populated(result); fields != "Headers204" {
		t.Errorf("204 fills %q, want Headers204", fields)
	}
	if bound := boundHeaders(t, result, 204); bound != "RateLimit RateLimitPolicy" {
		t.Errorf("204 binds headers %q, want RateLimit RateLimitPolicy", bound)
	}
}

func TestCreatePodAlsoSucceedsWith202(t *testing.T) {
	// CreatePod answers 201 for a pod and 202 for a queued pod; the row
	// covers 201.
	r := reply{202, "application/json", `{"id":"q1"}`}
	client, received := stubWithHeaders(t, r, responseHeaders())
	result, err := client.Pods.CreatePodWithResponse(t.Context(), pods.CreatePodJSONRequestBody{Name: "p"})
	if err != nil {
		t.Fatal(err)
	}
	<-received
	if fields := populated(result); fields != "Headers202 JSON202" {
		t.Errorf("202 fills %q, want Headers202 JSON202", fields)
	}
	if bound := boundHeaders(t, result, 202); bound != "Location RateLimit RateLimitPolicy" {
		t.Errorf("202 binds headers %q, want Location RateLimit RateLimitPolicy", bound)
	}
	if result.Headers202 == nil || result.Headers202.Location == nil {
		t.Fatal("202 binds no Location")
	}
	if location := *result.Headers202.Location; location != "/v2/queued-pods/q1" {
		t.Errorf("Location is %q, want /v2/queued-pods/q1", location)
	}
	if lost := decodedReply(t, result, r); lost != "" {
		t.Error(lost)
	}
}

var podsOperations = []operation{
	{
		name: "ListPods",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Pods.ListPodsWithResponse(ctx, &pods.ListPodsParams{
				IncludeClusterPods: runpod.Ptr(true),
				Filters: &types.ResourceFilters{Tags: &[]types.TagCondition{
					{Key: "env", Values: &[]string{"v1", "v2"}},
					{Key: "team"},
				}},
				Cursor: runpod.Ptr("abc=/+"),
				Limit:  runpod.Ptr(5),
			})
		},
		reply:   reply{200, "application/json", `{"pods":[],"pagination":{"hasNextPage":false}}`},
		request: "GET /v2/pods?cursor=abc%3D%2F%2B&filters=%7B%22tags%22%3A%5B%7B%22key%22%3A%22env%22%2C%22values%22%3A%5B%22v1%22%2C%22v2%22%5D%7D%2C%7B%22key%22%3A%22team%22%7D%5D%7D&includeClusterPods=true&limit=5",
		success: "Headers200 JSON200",
		errors:  "401 403 413 422 429",
	},
	{
		name: "CreatePod",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Pods.CreatePodWithResponse(ctx, pods.CreatePodJSONRequestBody{
				Name:  "p",
				Image: runpod.Ptr("img"),
				Gpu:   &types.CreateGpuConfig{Id: "NVIDIA GeForce RTX 4090", Count: runpod.Ptr(1)},
			})
		},
		reply:   reply{201, "application/json", `{"id":"p1"}`},
		request: "POST /v2/pods",
		body:    `{"gpu":{"count":1,"id":"NVIDIA GeForce RTX 4090"},"image":"img","name":"p"}`,
		success: "Headers201 JSON201",
		errors:  "400 401 403 404 409 413 422 429",
	},
	{
		name: "DeletePod",
		call: func(ctx context.Context, c *clients) (any, error) {
			// A slash in an id must stay one path segment.
			return c.Pods.DeletePodWithResponse(ctx, "p/1")
		},
		reply:   reply{204, "", ""},
		request: "DELETE /v2/pods/p%2F1",
		success: "Headers204",
		errors:  "401 403 404 409 429",
	},
	{
		name: "GetPod",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Pods.GetPodWithResponse(ctx, "p1")
		},
		reply:   reply{200, "application/json", `{"id":"p1"}`},
		request: "GET /v2/pods/p1",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "UpdatePod",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Pods.UpdatePodWithResponse(ctx, "p1", pods.UpdatePodJSONRequestBody{Disk: runpod.Ptr(50)})
		},
		reply:   reply{200, "application/json", `{"id":"p1"}`},
		request: "PATCH /v2/pods/p1",
		body:    `{"disk":50}`,
		success: "Headers200 JSON200",
		errors:  "400 401 403 404 409 413 422 429",
	},
	{
		name: "PodAction",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Pods.PodActionWithResponse(ctx, "p1", pods.PodActionJSONRequestBody{Action: types.PodActionStop})
		},
		reply:   reply{200, "application/json", `{"id":"p1"}`},
		request: "POST /v2/pods/p1/action",
		body:    `{"action":"stop"}`,
		success: "Headers200 JSON200",
		errors:  "400 401 403 404 409 413 422 429",
	},
	{
		name: "ExecPod",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Pods.ExecPodWithResponse(ctx, "p1", pods.ExecPodJSONRequestBody{
				Command:        []string{"sh", "-c", "echo hi"},
				TimeoutSeconds: runpod.Ptr(10),
			})
		},
		reply:              reply{200, "application/json", `{"durationMs":5,"stdout":"hi"}`},
		request:            "POST /v2/pods/p1/exec",
		body:               `{"command":["sh","-c","echo hi"],"timeoutSeconds":10}`,
		success:            "Headers200 JSON200",
		errors:             "400 401 403 404 409 413 422 429 502 503 504",
		retryAfterStatuses: "409 503",
	},
	{
		name: "GetPodLogs",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Pods.GetPodLogsWithResponse(ctx, "p1", &pods.GetPodLogsParams{
				Source:      runpod.Ptr(types.LogSourceContainer),
				Tail:        runpod.Ptr(0),
				Since:       runpod.Ptr(time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("", 2*3600))),
				LastEventID: runpod.Ptr(time.Date(2026, 1, 2, 3, 4, 6, 0, time.UTC)),
			})
		},
		// An event stream has no typed field: the result keeps the whole
		// stream in Body, so the stub has to end it.
		reply:          reply{200, "text/event-stream", "data: hello\n\n"},
		request:        "GET /v2/pods/p1/logs?since=2026-01-02T03%3A04%3A05%2B02%3A00&source=container&tail=0",
		headers:        "Last-Event-Id: 2026-01-02T03:04:06Z",
		success:        "Headers200",
		errors:         "401 403 404 429",
		successHeaders: "CacheControl Connection RateLimit RateLimitPolicy XAccelBuffering",
	},
	{
		name: "ListQueuedPods",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Pods.ListQueuedPodsWithResponse(ctx, &pods.ListQueuedPodsParams{
				Cursor: runpod.Ptr("abc=/+"),
				Limit:  runpod.Ptr(5),
			})
		},
		reply:   reply{200, "application/json", `{"queuedPods":[],"pagination":{"hasNextPage":false}}`},
		request: "GET /v2/queued-pods?cursor=abc%3D%2F%2B&limit=5",
		success: "Headers200 JSON200",
		errors:  "401 403 413 422 429",
	},
	{
		name: "DeleteQueuedPod",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Pods.DeleteQueuedPodWithResponse(ctx, "q1")
		},
		reply:   reply{204, "", ""},
		request: "DELETE /v2/queued-pods/q1",
		success: "Headers204",
		errors:  "401 403 404 429",
	},
	{
		name: "GetQueuedPod",
		call: func(ctx context.Context, c *clients) (any, error) {
			// A slash in an id must stay one path segment.
			return c.Pods.GetQueuedPodWithResponse(ctx, "q/1")
		},
		reply:   reply{200, "application/json", `{"id":"q1"}`},
		request: "GET /v2/queued-pods/q%2F1",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
}
