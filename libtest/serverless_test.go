package libtest

import (
	"context"
	"testing"
	"time"

	runpod "github.com/runpod/go-sdk/v2"
	"github.com/runpod/go-sdk/v2/lib/serverless"
	"github.com/runpod/go-sdk/v2/lib/types"
)

func TestServerless(t *testing.T) {
	testOperations(t, serverlessOperations)
}

var serverlessOperations = []operation{
	{
		name: "ListEndpoints",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Serverless.ListEndpointsWithResponse(ctx, &serverless.ListEndpointsParams{
				Filters: &types.ResourceFilters{Tags: &[]types.TagCondition{
					{Key: "env", Values: &[]string{"v1", "v2"}},
					{Key: "team"},
				}},
				Cursor: runpod.Ptr("abc=/+"),
				Limit:  runpod.Ptr(5),
			})
		},
		reply:   reply{200, "application/json", `{"endpoints":[],"pagination":{"hasNextPage":false}}`},
		request: "GET /v2/serverless?cursor=abc%3D%2F%2B&filters=%7B%22tags%22%3A%5B%7B%22key%22%3A%22env%22%2C%22values%22%3A%5B%22v1%22%2C%22v2%22%5D%7D%2C%7B%22key%22%3A%22team%22%7D%5D%7D&limit=5",
		success: "Headers200 JSON200",
		errors:  "401 403 413 422 429",
	},
	{
		name: "CreateEndpoint",
		call: func(ctx context.Context, c *clients) (any, error) {
			var scaling types.EndpointScaling
			if err := scaling.FromRequestCountScaling(types.RequestCountScaling{RequestCount: 3}); err != nil {
				return nil, err
			}
			return c.Serverless.CreateEndpointWithResponse(ctx, serverless.CreateEndpointJSONRequestBody{
				Name:          "e",
				Type:          types.EndpointTypeQueue,
				Scaling:       scaling,
				Image:         runpod.Ptr("img"),
				Flashboot:     runpod.Ptr(types.FlashBootEnabled),
				DataCenterIds: &[]string{"EU-RO-1", "US-CA-2"},
				Gpu:           &types.CreateEndpointGpuConfig{Pools: []string{"AMPERE_80"}, Count: runpod.Ptr(1)},
			})
		},
		reply:   reply{201, "application/json", `{"id":"e1"}`},
		request: "POST /v2/serverless",
		body:    `{"dataCenterIds":["EU-RO-1","US-CA-2"],"flashboot":"FLASHBOOT","gpu":{"count":1,"pools":["AMPERE_80"]},"image":"img","name":"e","scaling":{"requestCount":3,"type":"REQUEST_COUNT"},"type":"QUEUE"}`,
		success: "Headers201 JSON201",
		errors:  "400 401 403 404 409 413 422 429",
	},
	{
		name: "DeleteEndpoint",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Serverless.DeleteEndpointWithResponse(ctx, "e1")
		},
		reply:   reply{204, "", ""},
		request: "DELETE /v2/serverless/e1",
		success: "Headers204",
		errors:  "401 403 404 429",
	},
	{
		name: "GetEndpoint",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Serverless.GetEndpointWithResponse(ctx, "e1")
		},
		reply:   reply{200, "application/json", `{"id":"e1"}`},
		request: "GET /v2/serverless/e1",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "UpdateEndpoint",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Serverless.UpdateEndpointWithResponse(ctx, "e1", serverless.UpdateEndpointJSONRequestBody{
				Name:    runpod.Ptr("e2"),
				Timeout: runpod.Ptr(30),
				Workers: &types.EndpointWorkers{Min: runpod.Ptr(0), Max: runpod.Ptr(5)},
				Gpu: &types.UpdateEndpointGpuConfig{
					Count:               runpod.Ptr(2),
					AllowedCudaVersions: &[]string{"12.8", "12.6"},
				},
			})
		},
		reply:   reply{200, "application/json", `{"id":"e1"}`},
		request: "PATCH /v2/serverless/e1",
		body:    `{"gpu":{"allowedCudaVersions":["12.8","12.6"],"count":2},"name":"e2","timeout":30,"workers":{"max":5,"min":0}}`,
		success: "Headers200 JSON200",
		errors:  "400 401 403 404 409 413 422 429",
	},
	{
		name: "ListEndpointBuilds",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Serverless.ListEndpointBuildsWithResponse(ctx, "e1", &serverless.ListEndpointBuildsParams{
				Cursor: runpod.Ptr("abc=/+"),
				Limit:  runpod.Ptr(5),
			})
		},
		reply:   reply{200, "application/json", `{"builds":[],"pagination":{"hasNextPage":false}}`},
		request: "GET /v2/serverless/e1/builds?cursor=abc%3D%2F%2B&limit=5",
		success: "Headers200 JSON200",
		errors:  "401 403 404 413 429",
	},
	{
		name: "GetEndpointBuild",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Serverless.GetEndpointBuildWithResponse(ctx, "e1", "b1")
		},
		reply:   reply{200, "application/json", `{"id":"b1"}`},
		request: "GET /v2/serverless/e1/builds/b1",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "GetEndpointColdStartMetrics",
		call: func(ctx context.Context, c *clients) (any, error) {
			// A slash in an id must stay one path segment.
			return c.Serverless.GetEndpointColdStartMetricsWithResponse(ctx, "e/1", &serverless.GetEndpointColdStartMetricsParams{
				StartTime: runpod.Ptr(time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("", 2*3600))),
				EndTime:   runpod.Ptr(time.Date(2026, 1, 3, 4, 5, 6, 0, time.UTC)),
				Interval:  runpod.Ptr(types.EndpointMetricsInterval15Minutes),
				Cursor:    runpod.Ptr("c1"),
				Limit:     runpod.Ptr(5),
			})
		},
		reply:   reply{200, "application/json", `{"interval":"15m","records":[],"pagination":{"hasNextPage":false}}`},
		request: "GET /v2/serverless/e%2F1/metrics/cold-starts?cursor=c1&endTime=2026-01-03T04%3A05%3A06Z&interval=15m&limit=5&startTime=2026-01-02T03%3A04%3A05%2B02%3A00",
		success: "Headers200 JSON200",
		errors:  "400 401 403 404 413 422 429",
	},
	{
		name: "GetEndpointRequestMetrics",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Serverless.GetEndpointRequestMetricsWithResponse(ctx, "e1", &serverless.GetEndpointRequestMetricsParams{
				StartTime: runpod.Ptr(time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("", 2*3600))),
				EndTime:   runpod.Ptr(time.Date(2026, 1, 3, 4, 5, 6, 0, time.UTC)),
				Interval:  runpod.Ptr(types.EndpointMetricsInterval15Minutes),
				Cursor:    runpod.Ptr("c1"),
				Limit:     runpod.Ptr(5),
			})
		},
		reply:   reply{200, "application/json", `{"interval":"15m","records":[],"pagination":{"hasNextPage":false}}`},
		request: "GET /v2/serverless/e1/metrics/requests?cursor=c1&endTime=2026-01-03T04%3A05%3A06Z&interval=15m&limit=5&startTime=2026-01-02T03%3A04%3A05%2B02%3A00",
		success: "Headers200 JSON200",
		errors:  "400 401 403 404 413 422 429",
	},
	{
		name: "GetEndpointWorkerMetrics",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Serverless.GetEndpointWorkerMetricsWithResponse(ctx, "e1", &serverless.GetEndpointWorkerMetricsParams{
				StartTime: runpod.Ptr(time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("", 2*3600))),
				EndTime:   runpod.Ptr(time.Date(2026, 1, 3, 4, 5, 6, 0, time.UTC)),
				Interval:  runpod.Ptr(types.EndpointMetricsInterval15Minutes),
				Cursor:    runpod.Ptr("c1"),
				Limit:     runpod.Ptr(5),
			})
		},
		reply:   reply{200, "application/json", `{"interval":"15m","records":[],"pagination":{"hasNextPage":false}}`},
		request: "GET /v2/serverless/e1/metrics/workers?cursor=c1&endTime=2026-01-03T04%3A05%3A06Z&interval=15m&limit=5&startTime=2026-01-02T03%3A04%3A05%2B02%3A00",
		success: "Headers200 JSON200",
		errors:  "400 401 403 404 413 422 429",
	},
	{
		name: "ListEndpointReleases",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Serverless.ListEndpointReleasesWithResponse(ctx, "e1", &serverless.ListEndpointReleasesParams{
				Cursor: runpod.Ptr("abc=/+"),
				Limit:  runpod.Ptr(5),
			})
		},
		reply:   reply{200, "application/json", `{"releases":[],"pagination":{"hasNextPage":false}}`},
		request: "GET /v2/serverless/e1/releases?cursor=abc%3D%2F%2B&limit=5",
		success: "Headers200 JSON200",
		errors:  "401 403 404 413 429",
	},
	{
		name: "ListEndpointWorkers",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Serverless.ListEndpointWorkersWithResponse(ctx, "e1")
		},
		reply:   reply{200, "application/json", `{"workers":[]}`},
		request: "GET /v2/serverless/e1/workers",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "GetWorkerLogs",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Serverless.GetWorkerLogsWithResponse(ctx, "e1", "w1", &serverless.GetWorkerLogsParams{
				Source:      runpod.Ptr(types.LogSourceSystem),
				Tail:        runpod.Ptr(10),
				Since:       runpod.Ptr(time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("", 2*3600))),
				LastEventID: runpod.Ptr(time.Date(2026, 1, 2, 3, 4, 6, 0, time.UTC)),
			})
		},
		// An event stream has no typed field: the result keeps the whole
		// stream in Body, so the stub has to end it.
		reply:          reply{200, "text/event-stream", "data: hello\n\n"},
		request:        "GET /v2/serverless/e1/workers/w1/logs?since=2026-01-02T03%3A04%3A05%2B02%3A00&source=system&tail=10",
		headers:        "Last-Event-Id: 2026-01-02T03:04:06Z",
		success:        "Headers200",
		errors:         "401 403 404 429",
		successHeaders: "CacheControl Connection RateLimit RateLimitPolicy XAccelBuffering",
	},
}
