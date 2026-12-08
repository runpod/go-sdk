package libtest

import (
	"context"
	"testing"

	runpod "github.com/runpod/go-sdk/v2"
	"github.com/runpod/go-sdk/v2/lib/account"
)

func TestAccount(t *testing.T) {
	testOperations(t, accountOperations)
}

var accountOperations = []operation{
	{
		name: "GetAccount",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Account.GetAccountWithResponse(ctx)
		},
		reply:   reply{200, "application/json", `{"id":"u1","email":"user@example.com"}`},
		request: "GET /v2/account",
		success: "Headers200 JSON200",
		errors:  "401 403 429",
	},
	{
		name: "GetAccountLimits",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Account.GetAccountLimitsWithResponse(ctx)
		},
		reply:   reply{200, "application/json", `{"spendRate":{"current":1.5}}`},
		request: "GET /v2/account/limits",
		success: "Headers200 JSON200",
		errors:  "401 403 429",
	},
	{
		name: "ListSecrets",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Account.ListSecretsWithResponse(ctx, &account.ListSecretsParams{Name: runpod.Ptr("hf token")})
		},
		reply:   reply{200, "application/json", `{"secrets":[]}`},
		request: "GET /v2/account/secrets?name=hf+token",
		success: "Headers200 JSON200",
		errors:  "401 403 429",
	},
	{
		name: "CreateSecret",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Account.CreateSecretWithResponse(ctx, account.CreateSecretJSONRequestBody{
				Name:        "hf-token",
				Value:       "fake-secret-value",
				Description: runpod.Ptr("fake description"),
			})
		},
		reply:   reply{201, "application/json", `{"id":"s1","name":"hf-token","createdAt":"2026-01-02T03:04:05Z"}`},
		request: "POST /v2/account/secrets",
		body:    `{"description":"fake description","name":"hf-token","value":"fake-secret-value"}`,
		success: "Headers201 JSON201",
		errors:  "400 401 403 409 413 422 429",
	},
	{
		name: "DeleteSecret",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Account.DeleteSecretWithResponse(ctx, "s1")
		},
		reply:   reply{204, "", ""},
		request: "DELETE /v2/account/secrets/s1",
		success: "Headers204",
		errors:  "401 403 404 429",
	},
	{
		name: "GetSecret",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Account.GetSecretWithResponse(ctx, "s/1")
		},
		reply:   reply{200, "application/json", `{"id":"s1","name":"hf-token","createdAt":"2026-01-02T03:04:05Z"}`},
		request: "GET /v2/account/secrets/s%2F1",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "UpdateSecret",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Account.UpdateSecretWithResponse(ctx, "s1", account.UpdateSecretJSONRequestBody{
				Value:       runpod.Ptr("fake-new-value"),
				Description: runpod.Ptr(""),
			})
		},
		reply:   reply{200, "application/json", `{"id":"s1","name":"hf-token","createdAt":"2026-01-02T03:04:05Z"}`},
		request: "PATCH /v2/account/secrets/s1",
		body:    `{"description":"","value":"fake-new-value"}`,
		success: "Headers200 JSON200",
		errors:  "400 401 403 404 413 422 429",
	},
	{
		name: "GetSshKeys",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Account.GetSshKeysWithResponse(ctx)
		},
		reply:   reply{200, "application/json", `{"keys":[]}`},
		request: "GET /v2/account/ssh-keys",
		success: "Headers200 JSON200",
		errors:  "401 403 429",
	},
	{
		name: "UpdateSshKeys",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Account.UpdateSshKeysWithResponse(ctx, account.UpdateSshKeysJSONRequestBody{
				Keys: []string{"ssh-ed25519 AAAAFAKEKEYONE a@example.com", "ssh-ed25519 AAAAFAKEKEYTWO b@example.com"},
			})
		},
		reply:   reply{200, "application/json", `{"keys":[]}`},
		request: "PUT /v2/account/ssh-keys",
		body:    `{"keys":["ssh-ed25519 AAAAFAKEKEYONE a@example.com","ssh-ed25519 AAAAFAKEKEYTWO b@example.com"]}`,
		success: "Headers200 JSON200",
		errors:  "400 401 403 413 422 429",
	},
}
