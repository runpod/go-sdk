package libtest

import (
	"context"
	"testing"
	"time"

	runpod "github.com/runpod/go-sdk/v2"
	"github.com/runpod/go-sdk/v2/lib/billing"
	"github.com/runpod/go-sdk/v2/lib/types"
)

func TestBilling(t *testing.T) {
	testOperations(t, billingOperations)
}

var billingOperations = []operation{
	{
		name: "ListBilling",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Billing.ListBillingWithResponse(ctx, &billing.ListBillingParams{
				StartTime:  runpod.Ptr(time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("", 2*3600))),
				EndTime:    runpod.Ptr(time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)),
				BucketSize: runpod.Ptr(types.BillingBucketSizeDay),
				LastN:      runpod.Ptr(7),
			})
		},
		reply:   reply{200, "application/json", `{"metadata":{},"records":[]}`},
		request: "GET /v2/billing?bucketSize=day&endTime=2026-02-03T04%3A05%3A06Z&lastN=7&startTime=2026-01-02T03%3A04%3A05%2B02%3A00",
		success: "Headers200 JSON200",
		errors:  "401 403 429",
	},
	{
		name: "GetBalance",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Billing.GetBalanceWithResponse(ctx)
		},
		reply:   reply{200, "application/json", `{"balanceAmount":12.5}`},
		request: "GET /v2/billing/balance",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "ListClusterBilling",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Billing.ListClusterBillingWithResponse(ctx, &billing.ListClusterBillingParams{
				StartTime:  runpod.Ptr(time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("", 2*3600))),
				EndTime:    runpod.Ptr(time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)),
				BucketSize: runpod.Ptr(types.BillingBucketSizeHour),
				LastN:      runpod.Ptr(7),
				ClusterId:  runpod.Ptr("c1"),
			})
		},
		reply:   reply{200, "application/json", `{"metadata":{},"records":[]}`},
		request: "GET /v2/billing/clusters?bucketSize=hour&clusterId=c1&endTime=2026-02-03T04%3A05%3A06Z&lastN=7&startTime=2026-01-02T03%3A04%3A05%2B02%3A00",
		success: "Headers200 JSON200",
		errors:  "401 403 429",
	},
	{
		name: "ListEndpointBilling",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Billing.ListEndpointBillingWithResponse(ctx, &billing.ListEndpointBillingParams{
				StartTime:  runpod.Ptr(time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("", 2*3600))),
				EndTime:    runpod.Ptr(time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)),
				BucketSize: runpod.Ptr(types.BillingBucketSizeWeek),
				LastN:      runpod.Ptr(7),
			})
		},
		reply:   reply{200, "application/json", `{"metadata":{},"records":[]}`},
		request: "GET /v2/billing/endpoints?bucketSize=week&endTime=2026-02-03T04%3A05%3A06Z&lastN=7&startTime=2026-01-02T03%3A04%3A05%2B02%3A00",
		success: "Headers200 JSON200",
		errors:  "401 403 429",
	},
	{
		name: "ListNetworkVolumeBilling",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Billing.ListNetworkVolumeBillingWithResponse(ctx, &billing.ListNetworkVolumeBillingParams{
				StartTime:       runpod.Ptr(time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("", 2*3600))),
				EndTime:         runpod.Ptr(time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)),
				BucketSize:      runpod.Ptr(types.BillingBucketSizeMonth),
				LastN:           runpod.Ptr(7),
				NetworkVolumeId: runpod.Ptr("nv1"),
			})
		},
		reply:   reply{200, "application/json", `{"metadata":{},"records":[]}`},
		request: "GET /v2/billing/network-volumes?bucketSize=month&endTime=2026-02-03T04%3A05%3A06Z&lastN=7&networkVolumeId=nv1&startTime=2026-01-02T03%3A04%3A05%2B02%3A00",
		success: "Headers200 JSON200",
		errors:  "401 403 429",
	},
	{
		name: "ListPodBilling",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Billing.ListPodBillingWithResponse(ctx, &billing.ListPodBillingParams{
				StartTime:  runpod.Ptr(time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("", 2*3600))),
				EndTime:    runpod.Ptr(time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)),
				BucketSize: runpod.Ptr(types.BillingBucketSizeYear),
				LastN:      runpod.Ptr(7),
				PodId:      runpod.Ptr("p1"),
			})
		},
		reply:   reply{200, "application/json", `{"metadata":{},"records":[]}`},
		request: "GET /v2/billing/pods?bucketSize=year&endTime=2026-02-03T04%3A05%3A06Z&lastN=7&podId=p1&startTime=2026-01-02T03%3A04%3A05%2B02%3A00",
		success: "Headers200 JSON200",
		errors:  "401 403 429",
	},
	{
		name: "ListServerlessBilling",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Billing.ListServerlessBillingWithResponse(ctx, &billing.ListServerlessBillingParams{
				StartTime:    runpod.Ptr(time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("", 2*3600))),
				EndTime:      runpod.Ptr(time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)),
				BucketSize:   runpod.Ptr(types.BillingBucketSizeDay),
				LastN:        runpod.Ptr(7),
				ServerlessId: runpod.Ptr("s1"),
			})
		},
		reply:   reply{200, "application/json", `{"metadata":{},"records":[]}`},
		request: "GET /v2/billing/serverless?bucketSize=day&endTime=2026-02-03T04%3A05%3A06Z&lastN=7&serverlessId=s1&startTime=2026-01-02T03%3A04%3A05%2B02%3A00",
		success: "Headers200 JSON200",
		errors:  "401 403 429",
	},
}
