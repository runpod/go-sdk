package libtest

import (
	"context"
	"testing"

	runpod "github.com/runpod/go-sdk/v2"
	"github.com/runpod/go-sdk/v2/lib/globalvolumes"
)

func TestGlobalVolumes(t *testing.T) {
	testOperations(t, globalvolumesOperations)
}

var globalvolumesOperations = []operation{
	{
		name: "ListGlobalVolumes",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.GlobalVolumes.ListGlobalVolumesWithResponse(ctx, &globalvolumes.ListGlobalVolumesParams{
				Cursor: runpod.Ptr("abc=/+"),
				Limit:  runpod.Ptr(5),
			})
		},
		reply:   reply{200, "application/json", `{"globalVolumes":[],"pagination":{"hasNextPage":false}}`},
		request: "GET /v2/global-volumes?cursor=abc%3D%2F%2B&limit=5",
		success: "Headers200 JSON200",
		errors:  "401 403 413 422 429",
	},
	{
		name: "CreateGlobalVolume",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.GlobalVolumes.CreateGlobalVolumeWithResponse(ctx, globalvolumes.CreateGlobalVolumeJSONRequestBody{
				Name: "v",
			})
		},
		reply:   reply{201, "application/json", `{"id":"g1","name":"v"}`},
		request: "POST /v2/global-volumes",
		body:    `{"name":"v"}`,
		success: "Headers201 JSON201",
		errors:  "400 401 403 413 422 429",
	},
	{
		name: "DeleteGlobalVolume",
		call: func(ctx context.Context, c *clients) (any, error) {
			// A slash in an id must stay one path segment.
			return c.GlobalVolumes.DeleteGlobalVolumeWithResponse(ctx, "g/1")
		},
		reply:   reply{204, "", ""},
		request: "DELETE /v2/global-volumes/g%2F1",
		success: "Headers204",
		errors:  "401 403 404 409 429",
	},
	{
		name: "GetGlobalVolume",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.GlobalVolumes.GetGlobalVolumeWithResponse(ctx, "g1")
		},
		reply:   reply{200, "application/json", `{"id":"g1","name":"v"}`},
		request: "GET /v2/global-volumes/g1",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "UpdateGlobalVolume",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.GlobalVolumes.UpdateGlobalVolumeWithResponse(ctx, "g1", globalvolumes.UpdateGlobalVolumeJSONRequestBody{
				Name: runpod.Ptr("renamed"),
			})
		},
		reply:   reply{200, "application/json", `{"id":"g1","name":"renamed"}`},
		request: "PATCH /v2/global-volumes/g1",
		body:    `{"name":"renamed"}`,
		success: "Headers200 JSON200",
		errors:  "400 401 403 404 413 422 429",
	},
}
