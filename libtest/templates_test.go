package libtest

import (
	"context"
	"testing"

	runpod "github.com/runpod/go-sdk/v2"
	"github.com/runpod/go-sdk/v2/lib/templates"
	"github.com/runpod/go-sdk/v2/lib/types"
)

func TestTemplates(t *testing.T) {
	testOperations(t, templatesOperations)
}

var templatesOperations = []operation{
	{
		name: "ListTemplates",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Templates.ListTemplatesWithResponse(ctx, &templates.ListTemplatesParams{
				Cursor: runpod.Ptr("abc=/+"),
				Limit:  runpod.Ptr(5),
			})
		},
		reply:   reply{200, "application/json", `{"templates":[],"pagination":{"hasNextPage":false}}`},
		request: "GET /v2/templates?cursor=abc%3D%2F%2B&limit=5",
		success: "Headers200 JSON200",
		errors:  "401 403 413 429",
	},
	{
		name: "CreateTemplate",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Templates.CreateTemplateWithResponse(ctx, templates.CreateTemplateJSONRequestBody{
				Name:         "t",
				Image:        "img",
				Category:     runpod.Ptr(types.TemplateCategoryCPU),
				StartJupyter: runpod.Ptr(false),
				Mounts: &types.TemplateMounts{
					Persistent: &types.PersistentMount{Path: "/workspace", Size: 20},
				},
			})
		},
		reply:   reply{201, "application/json", `{"id":"t1"}`},
		request: "POST /v2/templates",
		body:    `{"category":"CPU","image":"img","mounts":{"persistent":{"path":"/workspace","size":20}},"name":"t","startJupyter":false}`,
		success: "Headers201 JSON201",
		errors:  "400 401 403 413 422 429",
	},
	{
		name: "DeleteTemplate",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Templates.DeleteTemplateWithResponse(ctx, "t1")
		},
		reply:   reply{204, "", ""},
		request: "DELETE /v2/templates/t1",
		success: "Headers204",
		errors:  "400 401 403 404 429",
	},
	{
		name: "GetTemplate",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Templates.GetTemplateWithResponse(ctx, "t1")
		},
		reply:   reply{200, "application/json", `{"id":"t1"}`},
		request: "GET /v2/templates/t1",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "UpdateTemplate",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Templates.UpdateTemplateWithResponse(ctx, "t1", templates.UpdateTemplateJSONRequestBody{
				Name:                runpod.Ptr("t2"),
				Public:              runpod.Ptr(true),
				AllowedCudaVersions: &[]string{"12.8", "12.6"},
			})
		},
		reply:   reply{200, "application/json", `{"id":"t1"}`},
		request: "PATCH /v2/templates/t1",
		body:    `{"allowedCudaVersions":["12.8","12.6"],"name":"t2","public":true}`,
		success: "Headers200 JSON200",
		errors:  "400 401 403 404 413 422 429",
	},
	{
		name: "GetTemplateReadme",
		call: func(ctx context.Context, c *clients) (any, error) {
			// A slash in an id must stay one path segment.
			return c.Templates.GetTemplateReadmeWithResponse(ctx, "t/1")
		},
		reply:   reply{200, "text/markdown; charset=utf-8", "# readme\n"},
		request: "GET /v2/templates/t%2F1/readme",
		success: "Headers200",
		errors:  "401 403 404 429",
	},
}
