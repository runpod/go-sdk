package libtest

import (
	"context"
	"testing"

	runpod "github.com/runpod/go-sdk/v2"
	"github.com/runpod/go-sdk/v2/lib/organization"
	"github.com/runpod/go-sdk/v2/lib/types"
)

func TestOrganization(t *testing.T) {
	testOperations(t, organizationOperations)
}

const (
	organizationRoleRef = `{"id":"builtin:dev","name":"Developer","type":"builtin"}`
	organizationRole    = `{"capabilities":["POD:VIEW"],"id":"builtin:dev","name":"Developer","type":"builtin"}`
	organizationUser    = `{"email":"user@example.com","groups":[{"id":"g1","name":"Engineering"}],"id":"u1","role":` + organizationRoleRef + `}`
	organizationInvite  = `{"email":"user@example.com","id":"i1","role":` + organizationRoleRef + `}`
	organizationGroup   = `{"id":"g1","memberCount":1,"name":"Engineering"}`
)

var organizationOperations = []operation{
	{
		name: "GetOrganization",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Organization.GetOrganizationWithResponse(ctx)
		},
		reply:   reply{200, "application/json", `{"groups":[{"id":"g1","name":"Engineering"}],"id":"o1","name":"my-org","role":` + organizationRoleRef + `}`},
		request: "GET /v2/organization",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "ListOrganizationGroups",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Organization.ListOrganizationGroupsWithResponse(ctx, &organization.ListOrganizationGroupsParams{
				Name:   runpod.Ptr("Eng"),
				Cursor: runpod.Ptr("abc=/+"),
				Limit:  runpod.Ptr(50),
			})
		},
		reply:   reply{200, "application/json", `{"groups":[` + organizationGroup + `],"pagination":{"hasNextPage":false}}`},
		request: "GET /v2/organization/groups?cursor=abc%3D%2F%2B&limit=50&name=Eng",
		success: "Headers200 JSON200",
		errors:  "401 403 404 413 422 429",
	},
	{
		name: "CreateOrganizationGroup",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Organization.CreateOrganizationGroupWithResponse(ctx, organization.CreateOrganizationGroupJSONRequestBody{
				Name: "Engineering",
			})
		},
		reply:   reply{201, "application/json", organizationGroup},
		request: "POST /v2/organization/groups",
		body:    `{"name":"Engineering"}`,
		success: "Headers201 JSON201",
		errors:  "400 401 403 409 413 422 429",
	},
	{
		name: "DeleteOrganizationGroup",
		call: func(ctx context.Context, c *clients) (any, error) {
			// A slash in an id must stay one path segment.
			return c.Organization.DeleteOrganizationGroupWithResponse(ctx, "g/1")
		},
		reply:   reply{204, "", ""},
		request: "DELETE /v2/organization/groups/g%2F1",
		success: "Headers204",
		errors:  "400 401 403 404 422 429",
	},
	{
		name: "GetOrganizationGroup",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Organization.GetOrganizationGroupWithResponse(ctx, "g1")
		},
		reply:   reply{200, "application/json", organizationGroup},
		request: "GET /v2/organization/groups/g1",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "UpdateOrganizationGroup",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Organization.UpdateOrganizationGroupWithResponse(ctx, "g1", organization.UpdateOrganizationGroupJSONRequestBody{
				Name: "Research",
			})
		},
		reply:   reply{200, "application/json", organizationGroup},
		request: "PATCH /v2/organization/groups/g1",
		body:    `{"name":"Research"}`,
		success: "Headers200 JSON200",
		errors:  "400 401 403 404 409 413 422 429",
	},
	{
		name: "ListOrganizationGroupMembers",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Organization.ListOrganizationGroupMembersWithResponse(ctx, "g1", &organization.ListOrganizationGroupMembersParams{
				Cursor: runpod.Ptr("abc=/+"),
				Limit:  runpod.Ptr(50),
			})
		},
		reply:   reply{200, "application/json", `{"members":[{"email":"user@example.com","id":"u1"}],"pagination":{"hasNextPage":false}}`},
		request: "GET /v2/organization/groups/g1/members?cursor=abc%3D%2F%2B&limit=50",
		success: "Headers200 JSON200",
		errors:  "401 403 404 413 422 429",
	},
	{
		name: "RemoveOrganizationGroupMember",
		call: func(ctx context.Context, c *clients) (any, error) {
			// A slash in an id must stay one path segment.
			return c.Organization.RemoveOrganizationGroupMemberWithResponse(ctx, "g1", "u/1")
		},
		reply:   reply{204, "", ""},
		request: "DELETE /v2/organization/groups/g1/members/u%2F1",
		success: "Headers204",
		errors:  "400 401 403 404 422 429",
	},
	{
		name: "AddOrganizationGroupMember",
		call: func(ctx context.Context, c *clients) (any, error) {
			// A slash in an id must stay one path segment.
			return c.Organization.AddOrganizationGroupMemberWithResponse(ctx, "g1", "u/1")
		},
		reply:   reply{204, "", ""},
		request: "PUT /v2/organization/groups/g1/members/u%2F1",
		success: "Headers204",
		errors:  "400 401 403 404 413 422 429",
	},
	{
		name: "ListOrganizationInvites",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Organization.ListOrganizationInvitesWithResponse(ctx)
		},
		reply:   reply{200, "application/json", `{"invites":[` + organizationInvite + `]}`},
		request: "GET /v2/organization/invites",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "CreateOrganizationInvite",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Organization.CreateOrganizationInviteWithResponse(ctx, organization.CreateOrganizationInviteJSONRequestBody{
				Email: "user@example.com",
				Role:  types.OrganizationRoleInput{Id: "builtin:dev"},
			})
		},
		reply:   reply{201, "application/json", organizationInvite},
		request: "POST /v2/organization/invites",
		body:    `{"email":"user@example.com","role":{"id":"builtin:dev"}}`,
		success: "Headers201 JSON201",
		errors:  "400 401 403 404 409 413 422 429",
	},
	{
		name: "DeleteOrganizationInvite",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Organization.DeleteOrganizationInviteWithResponse(ctx, "i1")
		},
		reply:   reply{204, "", ""},
		request: "DELETE /v2/organization/invites/i1",
		success: "Headers204",
		errors:  "401 403 404 429",
	},
	{
		name: "GetOrganizationInvite",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Organization.GetOrganizationInviteWithResponse(ctx, "i1")
		},
		reply:   reply{200, "application/json", organizationInvite},
		request: "GET /v2/organization/invites/i1",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "ListOrganizationRoles",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Organization.ListOrganizationRolesWithResponse(ctx)
		},
		reply:   reply{200, "application/json", `{"roles":[` + organizationRole + `]}`},
		request: "GET /v2/organization/roles",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "CreateOrganizationRole",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Organization.CreateOrganizationRoleWithResponse(ctx, organization.CreateOrganizationRoleJSONRequestBody{
				Name:         "Pod viewer",
				Capabilities: []string{"POD:VIEW", "ENDPOINT:VIEW"},
			})
		},
		reply:   reply{201, "application/json", organizationRole},
		request: "POST /v2/organization/roles",
		body:    `{"capabilities":["POD:VIEW","ENDPOINT:VIEW"],"name":"Pod viewer"}`,
		success: "Headers201 JSON201",
		errors:  "400 401 403 404 409 413 422 429",
	},
	{
		name: "GetOrganizationRoleCapabilities",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Organization.GetOrganizationRoleCapabilitiesWithResponse(ctx, &organization.GetOrganizationRoleCapabilitiesParams{
				Family: &[]string{"POD", "ENDPOINT"},
				Verb:   &[]string{"VIEW", "USE"},
			})
		},
		reply:   reply{200, "application/json", `{"families":[{"family":"POD","verbs":["VIEW","USE"]}],"version":1}`},
		request: "GET /v2/organization/roles/capabilities?family=POD,ENDPOINT&verb=VIEW,USE",
		success: "Headers200 JSON200",
		errors:  "401 403 429",
	},
	{
		name: "DeleteOrganizationRole",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Organization.DeleteOrganizationRoleWithResponse(ctx, "r1")
		},
		reply:   reply{204, "", ""},
		request: "DELETE /v2/organization/roles/r1",
		success: "Headers204",
		errors:  "400 401 403 404 409 429",
	},
	{
		name: "GetOrganizationRole",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Organization.GetOrganizationRoleWithResponse(ctx, "r1")
		},
		reply:   reply{200, "application/json", organizationRole},
		request: "GET /v2/organization/roles/r1",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "UpdateOrganizationRole",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Organization.UpdateOrganizationRoleWithResponse(ctx, "r1", organization.UpdateOrganizationRoleJSONRequestBody{
				Name:         runpod.Ptr("Pod operator"),
				Capabilities: &[]string{"POD:VIEW", "POD:USE"},
			})
		},
		reply:   reply{200, "application/json", organizationRole},
		request: "PATCH /v2/organization/roles/r1",
		body:    `{"capabilities":["POD:VIEW","POD:USE"],"name":"Pod operator"}`,
		success: "Headers200 JSON200",
		errors:  "400 401 403 404 409 413 422 429",
	},
	{
		name: "ListOrganizationUsers",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Organization.ListOrganizationUsersWithResponse(ctx)
		},
		reply:   reply{200, "application/json", `{"users":[` + organizationUser + `]}`},
		request: "GET /v2/organization/users",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "DeleteOrganizationUser",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Organization.DeleteOrganizationUserWithResponse(ctx, "u1")
		},
		reply:   reply{204, "", ""},
		request: "DELETE /v2/organization/users/u1",
		success: "Headers204",
		errors:  "401 403 404 409 429",
	},
	{
		name: "GetOrganizationUser",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Organization.GetOrganizationUserWithResponse(ctx, "u1")
		},
		reply:   reply{200, "application/json", organizationUser},
		request: "GET /v2/organization/users/u1",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "UpdateOrganizationUser",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Organization.UpdateOrganizationUserWithResponse(ctx, "u1", organization.UpdateOrganizationUserJSONRequestBody{
				Role:   &types.OrganizationRoleInput{Id: "builtin:dev"},
				Groups: &[]types.OrganizationGroupInput{{Id: "g1"}, {Id: "g2"}},
			})
		},
		reply:   reply{200, "application/json", organizationUser},
		request: "PATCH /v2/organization/users/u1",
		body:    `{"groups":[{"id":"g1"},{"id":"g2"}],"role":{"id":"builtin:dev"}}`,
		success: "Headers200 JSON200",
		errors:  "400 401 403 404 409 413 422 429",
	},
}
