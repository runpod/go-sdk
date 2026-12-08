package libtest

import (
	"context"
	"testing"
	"time"

	runpod "github.com/runpod/go-sdk/v2"
	"github.com/runpod/go-sdk/v2/lib/auditlogs"
)

func TestAuditLogs(t *testing.T) {
	testOperations(t, auditlogsOperations)
}

var auditlogsOperations = []operation{
	{
		name: "ListAuditLogs",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.AuditLogs.ListAuditLogsWithResponse(ctx, &auditlogs.ListAuditLogsParams{
				Actions:   runpod.Ptr([]string{"create", "delete"}),
				ActorIds:  runpod.Ptr([]string{"u1", "u2"}),
				StartTime: runpod.Ptr(time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("", 2*3600))),
				EndTime:   runpod.Ptr(time.Date(2026, 1, 3, 4, 5, 6, 0, time.UTC)),
				Search:    runpod.Ptr("abc=/+"),
				Cursor:    runpod.Ptr("c1"),
				Limit:     runpod.Ptr(5),
			})
		},
		reply:   reply{200, "application/json", `{"auditLogs":[],"pagination":{"hasNextPage":false}}`},
		request: "GET /v2/audit-logs?actions=create,delete&actorIds=u1,u2&cursor=c1&endTime=2026-01-03T04%3A05%3A06Z&limit=5&search=abc%3D%2F%2B&startTime=2026-01-02T03%3A04%3A05%2B02%3A00",
		success: "Headers200 JSON200",
		errors:  "400 401 403 413 422 429",
	},
}
