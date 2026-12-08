package libtest

import (
	"context"
	"testing"

	runpod "github.com/runpod/go-sdk/v2"
	"github.com/runpod/go-sdk/v2/lib/tags"
	"github.com/runpod/go-sdk/v2/lib/types"
)

func TestTags(t *testing.T) {
	testOperations(t, tagsOperations)
}

var tagsOperations = []operation{
	{
		name: "ListTags",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Tags.ListTagsWithResponse(ctx, &tags.ListTagsParams{
				Cursor: runpod.Ptr("abc=/+"),
				Limit:  runpod.Ptr(5),
			})
		},
		reply:   reply{200, "application/json", `{"tags":[],"pagination":{"hasNextPage":false}}`},
		request: "GET /v2/tags?cursor=abc%3D%2F%2B&limit=5",
		success: "Headers200 JSON200",
		errors:  "401 403 413 422 429",
	},
	{
		name: "CreateTag",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Tags.CreateTagWithResponse(ctx, tags.CreateTagJSONRequestBody{
				Key:   "env",
				Value: "v1",
				Resources: &[]types.CostCenterResource{
					{Id: "r1", Type: types.ResourceTypePod},
					{Id: "r2", Type: types.ResourceTypeCluster},
				},
			})
		},
		reply:   reply{201, "application/json", `{"id":"t1","key":"env","value":"v1"}`},
		request: "POST /v2/tags",
		body:    `{"key":"env","resources":[{"id":"r1","type":"POD"},{"id":"r2","type":"CLUSTER"}],"value":"v1"}`,
		success: "Headers201 JSON201",
		errors:  "400 401 403 404 409 413 422 429",
	},
	{
		name: "DeleteTag",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Tags.DeleteTagWithResponse(ctx, "t1")
		},
		reply:   reply{204, "", ""},
		request: "DELETE /v2/tags/t1",
		success: "Headers204",
		errors:  "400 401 403 404 429",
	},
	{
		name: "GetTag",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Tags.GetTagWithResponse(ctx, "t1")
		},
		reply:   reply{200, "application/json", `{"id":"t1","key":"env","value":"v1"}`},
		request: "GET /v2/tags/t1",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "UpdateTag",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Tags.UpdateTagWithResponse(ctx, "t1", tags.UpdateTagJSONRequestBody{
				Key:   runpod.Ptr("team"),
				Value: runpod.Ptr("v2"),
			})
		},
		reply:   reply{200, "application/json", `{"id":"t1","key":"team","value":"v2"}`},
		request: "PATCH /v2/tags/t1",
		body:    `{"key":"team","value":"v2"}`,
		success: "Headers200 JSON200",
		errors:  "400 401 403 404 409 413 422 429",
	},
	{
		name: "ListTagResources",
		call: func(ctx context.Context, c *clients) (any, error) {
			// A slash in an id must stay one path segment.
			return c.Tags.ListTagResourcesWithResponse(ctx, "t/1", &tags.ListTagResourcesParams{
				Cursor: runpod.Ptr("c1"),
				Limit:  runpod.Ptr(5),
			})
		},
		reply:   reply{200, "application/json", `{"resources":[{"id":"r1","type":"POD"}],"pagination":{"hasNextPage":false}}`},
		request: "GET /v2/tags/t%2F1/resources?cursor=c1&limit=5",
		success: "Headers200 JSON200",
		errors:  "401 403 404 413 422 429",
	},
	{
		name: "DetachTagResource",
		call: func(ctx context.Context, c *clients) (any, error) {
			// A slash in an id must stay one path segment.
			return c.Tags.DetachTagResourceWithResponse(ctx, "t/1", types.ResourceTypeNetworkVolume, "r/1")
		},
		reply:   reply{204, "", ""},
		request: "DELETE /v2/tags/t%2F1/resources/NETWORK_VOLUME/r%2F1",
		success: "Headers204",
		errors:  "400 401 403 404 422 429",
	},
	{
		name: "AttachTagResource",
		call: func(ctx context.Context, c *clients) (any, error) {
			// A slash in an id must stay one path segment.
			return c.Tags.AttachTagResourceWithResponse(ctx, "t/1", types.ResourceTypeServerlessEndpoint, "r/1")
		},
		reply:   reply{204, "", ""},
		request: "PUT /v2/tags/t%2F1/resources/SERVERLESS_ENDPOINT/r%2F1",
		success: "Headers204",
		errors:  "400 401 403 404 409 413 422 429",
	},
}
