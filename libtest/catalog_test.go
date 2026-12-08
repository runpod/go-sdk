package libtest

import (
	"context"
	"testing"

	runpod "github.com/runpod/go-sdk/v2"
	"github.com/runpod/go-sdk/v2/lib/catalog"
	"github.com/runpod/go-sdk/v2/lib/types"
)

func TestCatalog(t *testing.T) {
	testOperations(t, catalogOperations)
}

var catalogOperations = []operation{
	{
		name: "ListCpuTypes",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Catalog.ListCpuTypesWithResponse(ctx, &catalog.ListCpuTypesParams{
				// The spec allows one include value (maxItems 1), and only one exists.
				Include:   &[]types.CatalogInclude{types.CatalogIncludeAvailability},
				Product:   &[]types.CpuProduct{types.CpuProductPod, types.CpuProductServerless},
				VcpuCount: runpod.Ptr(4),
			})
		},
		reply:   reply{200, "application/json", `{"cpus":[]}`},
		request: "GET /v2/catalog/cpus?include=AVAILABILITY&product=POD,SERVERLESS&vcpuCount=4",
		success: "Headers200 JSON200",
		errors:  "401 403 429",
	},
	{
		name: "GetCpuType",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Catalog.GetCpuTypeWithResponse(ctx, "cpu3c-2-4", &catalog.GetCpuTypeParams{
				Include:   &[]types.CatalogInclude{types.CatalogIncludeAvailability},
				Product:   &[]types.CpuProduct{types.CpuProductPod, types.CpuProductServerless},
				VcpuCount: runpod.Ptr(4),
			})
		},
		reply:   reply{200, "application/json", `{"id":"cpu3c-2-4"}`},
		request: "GET /v2/catalog/cpus/cpu3c-2-4?include=AVAILABILITY&product=POD,SERVERLESS&vcpuCount=4",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "ListDataCenters",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Catalog.ListDataCentersWithResponse(ctx, &catalog.ListDataCentersParams{
				Include:            &[]types.DataCenterInclude{types.DataCenterIncludeGpuAvailability, types.DataCenterIncludeCpuAvailability},
				Regions:            &[]types.DataCenterRegion{types.DataCenterRegionEurope, types.DataCenterRegionAsia},
				NetworkVolumeTypes: &[]types.VolumeType{types.VolumeTypeStandard, types.VolumeTypeHighPerformance},
				Compliance:         &[]types.Compliance{types.ComplianceGDPR, types.ComplianceHIPAA},
				GlobalNetwork:      runpod.Ptr(true),
			})
		},
		reply:   reply{200, "application/json", `{"dataCenters":[]}`},
		request: "GET /v2/catalog/datacenters?compliance=GDPR,HIPAA&globalNetwork=true&include=GPU_AVAILABILITY,CPU_AVAILABILITY&networkVolumeTypes=STANDARD,HIGH_PERFORMANCE&regions=EUROPE,ASIA",
		success: "Headers200 JSON200",
		errors:  "401 403 429",
	},
	{
		name: "GetDataCenter",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Catalog.GetDataCenterWithResponse(ctx, "US-KS-2", &catalog.GetDataCenterParams{
				Include: &[]types.DataCenterInclude{types.DataCenterIncludeGpuAvailability, types.DataCenterIncludeCpuAvailability},
			})
		},
		reply:   reply{200, "application/json", `{"id":"US-KS-2"}`},
		request: "GET /v2/catalog/datacenters/US-KS-2?include=GPU_AVAILABILITY,CPU_AVAILABILITY",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "ListGpuTypes",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Catalog.ListGpuTypesWithResponse(ctx, &catalog.ListGpuTypesParams{
				Include:            &[]types.CatalogInclude{types.CatalogIncludeAvailability},
				Product:            &[]types.Product{types.ProductPod, types.ProductServerless},
				Count:              runpod.Ptr(2),
				Cloud:              runpod.Ptr(types.GpuCloudFilterCommunity),
				CountryCodes:       &[]string{"FR", "DE"},
				CudaVersions:       &[]string{"12.8", "12.6"},
				MinCudaVersion:     runpod.Ptr("12.1"),
				MinRamPerGpu:       runpod.Ptr(48),
				MinVcpuCountPerGpu: runpod.Ptr(8),
			})
		},
		reply:   reply{200, "application/json", `{"gpus":[]}`},
		request: "GET /v2/catalog/gpus?cloud=COMMUNITY&count=2&countryCodes=FR,DE&cudaVersions=12.8,12.6&include=AVAILABILITY&minCudaVersion=12.1&minRamPerGpu=48&minVcpuCountPerGpu=8&product=POD,SERVERLESS",
		success: "Headers200 JSON200",
		errors:  "401 403 429",
	},
	{
		name: "GetGpuType",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Catalog.GetGpuTypeWithResponse(ctx, "NVIDIA GeForce RTX 4090", &catalog.GetGpuTypeParams{
				Include:            &[]types.CatalogInclude{types.CatalogIncludeAvailability},
				Product:            &[]types.Product{types.ProductPod, types.ProductServerless},
				Count:              runpod.Ptr(2),
				Cloud:              runpod.Ptr(types.GpuCloudFilterCommunity),
				CountryCodes:       &[]string{"FR", "DE"},
				CudaVersions:       &[]string{"12.8", "12.6"},
				MinCudaVersion:     runpod.Ptr("12.1"),
				MinRamPerGpu:       runpod.Ptr(48),
				MinVcpuCountPerGpu: runpod.Ptr(8),
			})
		},
		reply:   reply{200, "application/json", `{"id":"NVIDIA GeForce RTX 4090"}`},
		request: "GET /v2/catalog/gpus/NVIDIA%20GeForce%20RTX%204090?cloud=COMMUNITY&count=2&countryCodes=FR,DE&cudaVersions=12.8,12.6&include=AVAILABILITY&minCudaVersion=12.1&minRamPerGpu=48&minVcpuCountPerGpu=8&product=POD,SERVERLESS",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "ListCatalogRepos",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Catalog.ListCatalogReposWithResponse(ctx, &catalog.ListCatalogReposParams{
				Search:         runpod.Ptr("my repo"),
				Product:        &[]types.HubProduct{types.HubProductPod, types.HubProductServerless},
				MinReliability: runpod.Ptr(0.9),
				Category:       runpod.Ptr("image"),
				Tags:           &[]string{"t1", "t2"},
				Source:         runpod.Ptr(catalog.CatalogRepoSourceOfficial),
				Owner:          runpod.Ptr("o1"),
				OrderBy:        runpod.Ptr(types.CatalogOrderByName),
				OrderDirection: runpod.Ptr(types.CatalogOrderDirectionDesc),
				Cursor:         runpod.Ptr("c1"),
				Limit:          runpod.Ptr(5),
			})
		},
		reply:   reply{200, "application/json", `{"repos":[],"pagination":{"hasNextPage":false}}`},
		request: "GET /v2/catalog/repos?category=image&cursor=c1&limit=5&minReliability=0.9&orderBy=NAME&orderDirection=DESC&owner=o1&product=POD,SERVERLESS&search=my+repo&source=official&tags=t1,t2",
		success: "Headers200 JSON200",
		errors:  "400 401 403 413 422 429",
	},
	{
		name: "GetCatalogRepo",
		call: func(ctx context.Context, c *clients) (any, error) {
			// A slash in an id must stay one path segment.
			return c.Catalog.GetCatalogRepoWithResponse(ctx, "r/1")
		},
		reply:   reply{200, "application/json", `{"id":"r1"}`},
		request: "GET /v2/catalog/repos/r%2F1",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "GetCatalogRepoReadme",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Catalog.GetCatalogRepoReadmeWithResponse(ctx, "r1")
		},
		reply:   reply{200, "text/markdown; charset=utf-8", "# readme\n"},
		request: "GET /v2/catalog/repos/r1/readme",
		success: "Headers200",
		errors:  "401 403 404 429",
	},
	{
		name: "ListCatalogSkills",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Catalog.ListCatalogSkillsWithResponse(ctx, &catalog.ListCatalogSkillsParams{
				Search:         runpod.Ptr("my skill"),
				Tags:           &[]string{"t1", "t2"},
				McpSupport:     &[]types.CatalogSkillMcpSupport{types.CatalogSkillMcpSupportFull, types.CatalogSkillMcpSupportPartial},
				OrderBy:        runpod.Ptr(types.CatalogSkillOrderByName),
				OrderDirection: runpod.Ptr(types.CatalogOrderDirectionDesc),
				Cursor:         runpod.Ptr("c1"),
				Limit:          runpod.Ptr(5),
			})
		},
		reply:   reply{200, "application/json", `{"skills":[],"pagination":{"hasNextPage":false}}`},
		request: "GET /v2/catalog/skills?cursor=c1&limit=5&mcpSupport=FULL,PARTIAL&orderBy=NAME&orderDirection=DESC&search=my+skill&tags=t1,t2",
		success: "Headers200 JSON200",
		errors:  "400 401 403 413 422 429",
	},
	{
		name: "GetCatalogSkill",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Catalog.GetCatalogSkillWithResponse(ctx, "s1")
		},
		reply:   reply{200, "application/json", `{"id":"s1"}`},
		request: "GET /v2/catalog/skills/s1",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "GetCatalogSkillReadme",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Catalog.GetCatalogSkillReadmeWithResponse(ctx, "s1")
		},
		reply:   reply{200, "text/markdown; charset=utf-8", "# readme\n"},
		request: "GET /v2/catalog/skills/s1/readme",
		success: "Headers200",
		errors:  "401 403 404 429",
	},
	{
		name: "GetCatalogSkillVariant",
		call: func(ctx context.Context, c *clients) (any, error) {
			// A slash in either id must stay one path segment.
			return c.Catalog.GetCatalogSkillVariantWithResponse(ctx, "s/1", "v/1")
		},
		reply:   reply{200, "text/markdown; charset=utf-8", "# readme\n"},
		request: "GET /v2/catalog/skills/s%2F1/variants/v%2F1",
		success: "Headers200",
		errors:  "401 403 404 429",
	},
	{
		name: "ListPublicTemplates",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Catalog.ListPublicTemplatesWithResponse(ctx, &catalog.ListPublicTemplatesParams{
				Source:         runpod.Ptr(catalog.CatalogTemplateSourceCommunity),
				Search:         runpod.Ptr("my tmpl"),
				Type:           runpod.Ptr(types.CatalogTemplateTypeVersioned),
				Product:        &[]types.HubProduct{types.HubProductPod, types.HubProductServerless},
				MinReliability: runpod.Ptr(0.9),
				Category:       runpod.Ptr(types.TemplateCategoryNVIDIA),
				OrderBy:        runpod.Ptr(types.CatalogOrderByName),
				OrderDirection: runpod.Ptr(types.CatalogOrderDirectionDesc),
				Cursor:         runpod.Ptr("c1"),
				Limit:          runpod.Ptr(5),
			})
		},
		reply:   reply{200, "application/json", `{"templates":[]}`},
		request: "GET /v2/catalog/templates?category=NVIDIA&cursor=c1&limit=5&minReliability=0.9&orderBy=NAME&orderDirection=DESC&product=POD,SERVERLESS&search=my+tmpl&source=community&type=VERSIONED",
		success: "Headers200 JSON200",
		errors:  "400 401 403 413 422 429",
	},
	{
		name: "GetCatalogTemplate",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Catalog.GetCatalogTemplateWithResponse(ctx, "t1")
		},
		reply:   reply{200, "application/json", `{"id":"t1"}`},
		request: "GET /v2/catalog/templates/t1",
		success: "Headers200 JSON200",
		errors:  "401 403 404 429",
	},
	{
		name: "GetPublicTemplateReadme",
		call: func(ctx context.Context, c *clients) (any, error) {
			return c.Catalog.GetPublicTemplateReadmeWithResponse(ctx, "t1")
		},
		reply:   reply{200, "text/markdown; charset=utf-8", "# readme\n"},
		request: "GET /v2/catalog/templates/t1/readme",
		success: "Headers200",
		errors:  "401 403 404 429",
	},
}
