package libtest

import (
	"maps"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"

	runpod "github.com/runpod/go-sdk/v2"
	"github.com/runpod/go-sdk/v2/lib/signup"
)

// areas maps each runpod.Client field, and Signup, to its table. A new area
// file adds its line here.
var areas = map[string][]operation{
	"Account":        accountOperations,
	"AuditLogs":      auditlogsOperations,
	"Billing":        billingOperations,
	"Catalog":        catalogOperations,
	"Clusters":       clustersOperations,
	"CostCenters":    costcentersOperations,
	"GlobalVolumes":  globalvolumesOperations,
	"NetworkVolumes": networkVolumesOperations,
	"Organization":   organizationOperations,
	"Pods":           podsOperations,
	"Registries":     registriesOperations,
	"Serverless":     serverlessOperations,
	"Signup":         signupOperations,
	"Tags":           tagsOperations,
	"Templates":      templatesOperations,
}

// TestOperations runs every table in areas, one subtest per area, so that
// registering a table is what runs it. TestEveryOperationHasARow checks that
// each table is complete; this is what makes each one execute.
func TestOperations(t *testing.T) {
	for _, name := range slices.Sorted(maps.Keys(areas)) {
		t.Run(name, func(t *testing.T) {
			testOperations(t, areas[name])
		})
	}
}

// TestEveryOperationHasARow is what makes the tables a gate rather than a
// sample: a regeneration that adds an operation fails here until the
// operation has a row, and one that removes or renames an operation fails
// here as well as at compile time.
func TestEveryOperationHasARow(t *testing.T) {
	client := reflect.TypeOf(runpod.Client{})
	type areaClient struct {
		name string
		typ  reflect.Type
	}
	var areaClients []areaClient
	for i := range client.NumField() {
		areaClients = append(areaClients, areaClient{client.Field(i).Name, client.Field(i).Type})
	}
	// signup is not a runpod.Client field: its operations declare no
	// security, so it is built on its own.
	areaClients = append(areaClients, areaClient{"Signup", reflect.TypeOf(&signup.ClientWithResponses{})})

	for _, area := range areaClients {
		operations, covered := areas[area.name]
		if !covered {
			if area.name == "Signup" {
				t.Errorf("Signup has no table: add one to areas")
			} else {
				t.Errorf("Client.%s has no table: add one to areas", area.name)
			}
			continue
		}

		want := clientOperations(area.typ)
		var got []string
		for _, op := range operations {
			if slices.Contains(got, op.name) {
				t.Errorf("%s.%s has two rows", area.name, op.name)
			}
			got = append(got, op.name)
		}
		for _, name := range want {
			if !slices.Contains(got, name) {
				t.Errorf("%s.%s has no row", area.name, name)
			}
		}
		for _, name := range got {
			if !slices.Contains(want, name) {
				t.Errorf("%s.%s has a row but the client has no %sWithResponse", area.name, name, name)
			}
		}
	}
	for area := range areas {
		if _, ok := client.FieldByName(area); !ok && area != "Signup" {
			t.Errorf("areas has %s, which is not a runpod.Client field", area)
		}
	}
}

// clientOperations lists the operations an area client serves, one per
// <Operation>WithResponse method. The <Operation>WithBodyWithResponse
// variants take a raw body and content type and build the same request, so
// they get no row of their own.
func clientOperations(area reflect.Type) []string {
	var names []string
	for i := range area.NumMethod() {
		name := area.Method(i).Name
		if strings.HasSuffix(name, "WithBodyWithResponse") {
			continue
		}
		if operation, ok := strings.CutSuffix(name, "WithResponse"); ok {
			names = append(names, operation)
		}
	}
	sort.Strings(names)
	return names
}
