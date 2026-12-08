package libtest

import (
	"context"
	"testing"

	runpod "github.com/runpod/go-sdk/v2"
	"github.com/runpod/go-sdk/v2/lib/clusters"
	"github.com/runpod/go-sdk/v2/lib/types"
)

func TestClusters(t *testing.T) {
	testOperations(t, clustersOperations)
}

var clustersOperations = []operation{
	{
		name: "ListClusters",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Clusters.ListClustersWithResponse(ctx, &clusters.ListClustersParams{
				Filters: &types.ResourceFilters{Tags: &[]types.TagCondition{
					{Key: "env", Values: &[]string{"v1", "v2"}},
					{Key: "team"},
				}},
				Cursor: runpod.Ptr("abc=/+"),
				Limit:  runpod.Ptr(5),
			})
		},
		reply:          reply{200, "application/json", `{"clusters":[]}`},
		request:        "GET /v2/clusters?cursor=abc%3D%2F%2B&filters=%7B%22tags%22%3A%5B%7B%22key%22%3A%22env%22%2C%22values%22%3A%5B%22v1%22%2C%22v2%22%5D%7D%2C%7B%22key%22%3A%22team%22%7D%5D%7D&limit=5",
		success:        "JSON200",
		errors:         "401 403 413 422 429",
		successHeaders: "-",
		bareStatuses:   "400 401 404 409 500 502 503 504",
	},
	{
		name: "CreateCluster",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Clusters.CreateClusterWithResponse(ctx, clusters.CreateClusterJSONRequestBody{
				Name: "c",
				Type: types.ClusterTypeTraining,
				Compute: types.ClusterCompute{
					GpuTypeId:      "NVIDIA H100 80GB HBM3",
					GpuCountPerPod: 8,
					PodCount:       4,
				},
				Image:         runpod.Ptr("img"),
				DataCenterIds: &[]string{"US-TX-3", "EU-RO-1"},
			})
		},
		reply:          reply{201, "application/json", `{"id":"c1"}`},
		request:        "POST /v2/clusters",
		body:           `{"compute":{"gpuCountPerPod":8,"gpuTypeId":"NVIDIA H100 80GB HBM3","podCount":4},"dataCenterIds":["US-TX-3","EU-RO-1"],"image":"img","name":"c","type":"TRAINING"}`,
		success:        "JSON201",
		errors:         "400 401 403 409 413 422 429",
		successHeaders: "-",
		bareStatuses:   "401 404 409 500 502 503 504",
	},
	{
		name: "DeleteCluster",
		call: func(ctx context.Context, c *clients) (any, error) {
			// A slash in an id must stay one path segment.
			return c.Clusters.DeleteClusterWithResponse(ctx, "c/1")
		},
		reply:          reply{204, "", ""},
		request:        "DELETE /v2/clusters/c%2F1",
		success:        "",
		errors:         "401 403 404 429",
		successHeaders: "-",
		bareStatuses:   "400 401 404 409 413 422 500 502 503 504",
	},
	{
		name: "GetCluster",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Clusters.GetClusterWithResponse(ctx, "c1")
		},
		reply:          reply{200, "application/json", `{"id":"c1"}`},
		request:        "GET /v2/clusters/c1",
		success:        "JSON200",
		errors:         "401 403 404 429",
		successHeaders: "-",
		bareStatuses:   "400 401 404 409 413 422 500 502 503 504",
	},
	{
		name: "UpdateCluster",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Clusters.UpdateClusterWithResponse(ctx, "c1", clusters.UpdateClusterJSONRequestBody{Name: runpod.Ptr("renamed")})
		},
		reply:          reply{200, "application/json", `{"id":"c1"}`},
		request:        "PATCH /v2/clusters/c1",
		body:           `{"name":"renamed"}`,
		success:        "JSON200",
		errors:         "400 401 403 404 413 422 429",
		successHeaders: "-",
		bareStatuses:   "401 404 409 500 502 503 504",
	},
	{
		name: "ListClusterPods",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Clusters.ListClusterPodsWithResponse(ctx, "c1")
		},
		reply:          reply{200, "application/json", `{"pods":[]}`},
		request:        "GET /v2/clusters/c1/pods",
		success:        "JSON200",
		errors:         "401 403 404 429",
		successHeaders: "-",
		bareStatuses:   "400 401 404 409 413 422 500 502 503 504",
	},
}
