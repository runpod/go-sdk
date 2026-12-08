package libtest

import (
	"context"
	"testing"

	runpod "github.com/runpod/go-sdk/v2"
	"github.com/runpod/go-sdk/v2/lib/networkvolumes"
	"github.com/runpod/go-sdk/v2/lib/types"
)

func TestNetworkVolumes(t *testing.T) {
	testOperations(t, networkVolumesOperations)
}

var networkVolumesOperations = []operation{
	{
		name: "ListNetworkVolumes",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.NetworkVolumes.ListNetworkVolumesWithResponse(ctx, &networkvolumes.ListNetworkVolumesParams{
				Filters: &types.ResourceFilters{Tags: &[]types.TagCondition{
					{Key: "env", Values: &[]string{"v1", "v2"}},
					{Key: "team"},
				}},
				Cursor: runpod.Ptr("abc=/+"),
				Limit:  runpod.Ptr(5),
			})
		},
		reply:   reply{200, "application/json", `{"networkVolumes":[]}`},
		request: "GET /v2/network-volumes?cursor=abc%3D%2F%2B&filters=%7B%22tags%22%3A%5B%7B%22key%22%3A%22env%22%2C%22values%22%3A%5B%22v1%22%2C%22v2%22%5D%7D%2C%7B%22key%22%3A%22team%22%7D%5D%7D&limit=5",
		success: "Headers200 JSON200",
		errors:  "401 403 413 422 429",
	},
	{
		name: "CreateNetworkVolume",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.NetworkVolumes.CreateNetworkVolumeWithResponse(ctx, networkvolumes.CreateNetworkVolumeJSONRequestBody{
				Name:       "v",
				Size:       50,
				DataCenter: "EU-RO-1",
				Type:       runpod.Ptr(types.VolumeTypeHighPerformance),
			})
		},
		reply:   reply{201, "application/json", `{"id":"v1"}`},
		request: "POST /v2/network-volumes",
		body:    `{"dataCenter":"EU-RO-1","name":"v","size":50,"type":"HIGH_PERFORMANCE"}`,
		success: "Headers201 JSON201",
		errors:  "400 401 403 409 413 422 429",
	},
	{
		name: "DeleteNetworkVolume",
		call: func(ctx context.Context, c *clients) (any, error) {
			// A slash in an id must stay one path segment.
			return c.NetworkVolumes.DeleteNetworkVolumeWithResponse(ctx, "v/1")
		},
		reply:   reply{204, "", ""},
		request: "DELETE /v2/network-volumes/v%2F1",
		success: "Headers204",
		errors:  "401 403 404 409 429",
	},
	{
		name: "GetNetworkVolume",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.NetworkVolumes.GetNetworkVolumeWithResponse(ctx, "v1")
		},
		reply:   reply{200, "application/json", `{"id":"v1"}`},
		request: "GET /v2/network-volumes/v1",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "UpdateNetworkVolume",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.NetworkVolumes.UpdateNetworkVolumeWithResponse(ctx, "v1", networkvolumes.UpdateNetworkVolumeJSONRequestBody{
				Name: runpod.Ptr("renamed"),
				Size: runpod.Ptr(100),
			})
		},
		reply:   reply{200, "application/json", `{"id":"v1"}`},
		request: "PATCH /v2/network-volumes/v1",
		body:    `{"name":"renamed","size":100}`,
		success: "Headers200 JSON200",
		errors:  "400 401 403 404 409 413 422 429",
	},
}
