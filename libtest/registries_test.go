package libtest

import (
	"context"
	"testing"

	runpod "github.com/runpod/go-sdk/v2"
	"github.com/runpod/go-sdk/v2/lib/registries"
)

func TestRegistries(t *testing.T) {
	testOperations(t, registriesOperations)
}

var registriesOperations = []operation{
	{
		name: "ListRegistries",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Registries.ListRegistriesWithResponse(ctx)
		},
		reply:   reply{200, "application/json", `{"registries":[]}`},
		request: "GET /v2/registries",
		success: "Headers200 JSON200",
		errors:  "401 403 429",
	},
	{
		name: "CreateRegistry",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Registries.CreateRegistryWithResponse(ctx, registries.CreateRegistryJSONRequestBody{
				Name:     "my-private-registry",
				Username: "fake-user",
				Password: "fake-password",
			})
		},
		reply:   reply{201, "application/json", `{"id":"r1","name":"my-private-registry"}`},
		request: "POST /v2/registries",
		body:    `{"name":"my-private-registry","password":"fake-password","username":"fake-user"}`,
		success: "Headers201 JSON201",
		errors:  "400 401 403 413 422 429",
	},
	{
		name: "ListDelegations",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Registries.ListDelegationsWithResponse(ctx)
		},
		reply:   reply{200, "application/json", `{"delegations":[]}`},
		request: "GET /v2/registries/delegations",
		success: "Headers200 JSON200",
		errors:  "401 403 429",
	},
	{
		name: "CreateDelegation",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Registries.CreateDelegationWithResponse(ctx, registries.CreateDelegationJSONRequestBody{
				Resource: "arn:aws:ecr:us-east-2:123456789012:repository/fake/repo",
				Name:     runpod.Ptr("my-delegation"),
			})
		},
		reply:   reply{201, "application/json", `{"awsRegion":"us-east-2","awsUser":"u","createdAt":"2026-01-02T03:04:05Z","delegatorUserId":"d"}`},
		request: "POST /v2/registries/delegations",
		body:    `{"name":"my-delegation","resource":"arn:aws:ecr:us-east-2:123456789012:repository/fake/repo"}`,
		success: "Headers201 JSON201",
		errors:  "400 401 403 413 429",
	},
	{
		name: "RevokeDelegation",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Registries.RevokeDelegationWithResponse(ctx, "d1")
		},
		reply:   reply{204, "", ""},
		request: "DELETE /v2/registries/delegations/d1",
		success: "Headers204",
		errors:  "401 403 404 429",
	},
	{
		name: "DeleteRegistry",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Registries.DeleteRegistryWithResponse(ctx, "r1")
		},
		reply:   reply{204, "", ""},
		request: "DELETE /v2/registries/r1",
		success: "Headers204",
		errors:  "400 401 403 404 429",
	},
	{
		name: "GetRegistry",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Registries.GetRegistryWithResponse(ctx, "r1")
		},
		reply:   reply{200, "application/json", `{"id":"r1","name":"my-private-registry"}`},
		request: "GET /v2/registries/r1",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "UpdateRegistry",
		call: func(ctx context.Context, c *clients) (any, error) {
			// A slash in an id must stay one path segment.
			return c.Registries.UpdateRegistryWithResponse(ctx, "r/1", registries.UpdateRegistryJSONRequestBody{
				Username: "fake-user",
				Password: "fake-password",
			})
		},
		reply:   reply{200, "application/json", `{"id":"r1","name":"my-private-registry"}`},
		request: "PATCH /v2/registries/r%2F1",
		body:    `{"password":"fake-password","username":"fake-user"}`,
		success: "Headers200 JSON200",
		errors:  "400 401 403 404 413 422 429",
	},
}
