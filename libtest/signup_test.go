package libtest

import (
	"context"
	"testing"

	"github.com/runpod/go-sdk/v2/lib/signup"
)

func TestSignup(t *testing.T) {
	testOperations(t, signupOperations)
}

// Only 422 and 429 declare response headers; the other statuses and the
// default declare none, so they bind no header field.
var signupOperations = []operation{
	{
		name: "CreateAuthenticationAttempt",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Signup.CreateAuthenticationAttemptWithResponse(ctx,
				&signup.CreateAuthenticationAttemptParams{IdempotencyKey: "k1"},
				signup.CreateAuthenticationAttemptJSONRequestBody{
					CodeChallenge: "ch1",
					Email:         "user@example.com",
					KeyName:       "key1",
				})
		},
		anonymous:      true,
		reply:          reply{201, "application/json", `{"attemptId":"a1","expiresAt":"2026-01-02T03:04:05Z","resendAfter":"2026-01-02T03:04:35Z"}`},
		request:        "POST /v2/signup/authentication-attempts",
		headers:        "Idempotency-Key: k1",
		body:           `{"codeChallenge":"ch1","email":"user@example.com","keyName":"key1"}`,
		success:        "JSON201",
		errors:         "400 413 422 429",
		successHeaders: "-",
		bareStatuses:   "400 401 403 404 409 413 500 502 503 504",
	},
	{
		name: "ResendAuthenticationAttempt",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Signup.ResendAuthenticationAttemptWithResponse(ctx, "a/1", signup.ResendAuthenticationAttemptJSONRequestBody{
				CodeVerifier: "v1",
			})
		},
		anonymous:      true,
		reply:          reply{200, "application/json", `{"attemptId":"a1","expiresAt":"2026-01-02T03:04:05Z","resendAfter":"2026-01-02T03:04:35Z"}`},
		request:        "POST /v2/signup/authentication-attempts/a%2F1/resend",
		body:           `{"codeVerifier":"v1"}`,
		success:        "JSON200",
		errors:         "400 404 413 422 429",
		successHeaders: "-",
		bareStatuses:   "400 401 403 404 409 413 500 502 503 504",
	},
	{
		name: "VerifyAuthenticationAttempt",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Signup.VerifyAuthenticationAttemptWithResponse(ctx, "a/1", signup.VerifyAuthenticationAttemptJSONRequestBody{
				Code:         "c1",
				CodeVerifier: "v1",
			})
		},
		anonymous:      true,
		reply:          reply{200, "application/json", `{"userId":"u1","credential":{"id":"i1","apiKey":"k1"}}`},
		request:        "POST /v2/signup/authentication-attempts/a%2F1/verify",
		body:           `{"code":"c1","codeVerifier":"v1"}`,
		success:        "Headers200 JSON200",
		errors:         "400 403 404 413 422 429",
		successHeaders: "CacheControl",
		bareStatuses:   "400 401 403 404 409 413 500 502 503 504",
	},
}
