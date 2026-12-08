package libtest

import (
	"context"
	"testing"

	runpod "github.com/runpod/go-sdk/v2"
	"github.com/runpod/go-sdk/v2/lib/costcenters"
	"github.com/runpod/go-sdk/v2/lib/types"
)

func TestCostCenters(t *testing.T) {
	testOperations(t, costcentersOperations)
}

var costcentersOperations = []operation{
	{
		name: "ListCostCenters",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.CostCenters.ListCostCentersWithResponse(ctx, &costcenters.ListCostCentersParams{
				Search: runpod.Ptr("abc=/+"),
				Cursor: runpod.Ptr("c1"),
				Limit:  runpod.Ptr(5),
			})
		},
		reply:   reply{200, "application/json", `{"costCenters":[],"pagination":{"hasNextPage":false}}`},
		request: "GET /v2/cost-centers?cursor=c1&limit=5&search=abc%3D%2F%2B",
		success: "Headers200 JSON200",
		errors:  "401 403 413 422 429",
	},
	{
		name: "CreateCostCenter",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.CostCenters.CreateCostCenterWithResponse(ctx, costcenters.CreateCostCenterJSONRequestBody{
				Value: "cc",
				Resources: &[]types.CostCenterResource{
					{Id: "r1", Type: types.ResourceTypePod},
					{Id: "r2", Type: types.ResourceTypeCluster},
				},
			})
		},
		reply:   reply{201, "application/json", `{"id":"cc1","value":"cc"}`},
		request: "POST /v2/cost-centers",
		body:    `{"resources":[{"id":"r1","type":"POD"},{"id":"r2","type":"CLUSTER"}],"value":"cc"}`,
		success: "Headers201 JSON201",
		errors:  "400 401 403 404 409 413 422 429",
	},
	{
		name: "DeleteCostCenter",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.CostCenters.DeleteCostCenterWithResponse(ctx, "cc1")
		},
		reply:   reply{204, "", ""},
		request: "DELETE /v2/cost-centers/cc1",
		success: "Headers204",
		errors:  "400 401 403 404 409 429",
	},
	{
		name: "GetCostCenter",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.CostCenters.GetCostCenterWithResponse(ctx, "cc1")
		},
		reply:   reply{200, "application/json", `{"id":"cc1","value":"cc"}`},
		request: "GET /v2/cost-centers/cc1",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "UpdateCostCenter",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.CostCenters.UpdateCostCenterWithResponse(ctx, "cc1", costcenters.UpdateCostCenterJSONRequestBody{
				Value: "renamed",
			})
		},
		reply:   reply{200, "application/json", `{"id":"cc1","value":"renamed"}`},
		request: "PATCH /v2/cost-centers/cc1",
		body:    `{"value":"renamed"}`,
		success: "Headers200 JSON200",
		errors:  "400 401 403 404 413 422 429",
	},
	{
		name: "ListCostCenterResources",
		call: func(ctx context.Context, c *clients) (any, error) {
			// A slash in an id must stay one path segment.
			return c.CostCenters.ListCostCenterResourcesWithResponse(ctx, "cc/1", &costcenters.ListCostCenterResourcesParams{
				Cursor: runpod.Ptr("c1"),
				Limit:  runpod.Ptr(5),
			})
		},
		reply:   reply{200, "application/json", `{"resources":[{"id":"r1","type":"POD"}],"pagination":{"hasNextPage":false}}`},
		request: "GET /v2/cost-centers/cc%2F1/resources?cursor=c1&limit=5",
		success: "Headers200 JSON200",
		errors:  "401 403 404 413 422 429",
	},
	{
		name: "DetachCostCenterResource",
		call: func(ctx context.Context, c *clients) (any, error) {
			// A slash in an id must stay one path segment.
			return c.CostCenters.DetachCostCenterResourceWithResponse(ctx, "cc/1", types.ResourceTypeNetworkVolume, "r/1")
		},
		reply:   reply{204, "", ""},
		request: "DELETE /v2/cost-centers/cc%2F1/NETWORK_VOLUME/r%2F1",
		success: "Headers204",
		errors:  "401 403 404 422 429",
	},
	{
		name: "AttachCostCenterResource",
		call: func(ctx context.Context, c *clients) (any, error) {
			// A slash in an id must stay one path segment.
			return c.CostCenters.AttachCostCenterResourceWithResponse(ctx, "cc/1", types.ResourceTypeServerlessEndpoint, "r/1")
		},
		reply:   reply{204, "", ""},
		request: "PUT /v2/cost-centers/cc%2F1/SERVERLESS_ENDPOINT/r%2F1",
		success: "Headers204",
		errors:  "400 401 403 404 409 413 422 429",
	},
}
