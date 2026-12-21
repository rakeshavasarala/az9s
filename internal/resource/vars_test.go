package resource

import (
	"testing"

	"github.com/rakeshavasarala/az9s/internal/model"
	"github.com/stretchr/testify/require"
)

func TestVMVarsUseDisplayNameAndARMID(t *testing.T) {
	view := NewVM(&Backend{})
	id := "/subscriptions/sub-1/resourceGroups/rg1/providers/Microsoft.Compute/virtualMachines/web"
	row := Row{
		Key:   id,
		Cells: []string{"web", "rg1"},
		Object: map[string]any{
			"name": "web", "id": id, "type": "Microsoft.Compute/virtualMachines",
			"location": "westeurope", "resourceGroup": "rg1", "subscriptionId": "sub-1", "subscriptionName": "Prod",
		},
	}
	vars := view.(interface {
		Vars(Scope, *Row) map[string]string
	}).Vars(AZScope(map[string]string{}), &row)
	require.Equal(t, "web", vars["NAME"])
	require.Equal(t, id, vars["RESOURCE_ID"])
	require.Equal(t, "rg1", vars["RESOURCE_GROUP"])
	require.Equal(t, "sub-1", vars["SUBSCRIPTION_ID"])
}

func TestSubVars(t *testing.T) {
	view := NewSub(&Backend{})
	row := Row{Key: "sub-1", Object: model.Subscription{SubscriptionID: "sub-1", DisplayName: "Prod"}}
	vars := view.(interface {
		Vars(Scope, *Row) map[string]string
	}).Vars(Scope{}, &row)
	require.Equal(t, "sub-1", vars["SUBSCRIPTION_ID"])
	require.Equal(t, "Prod", vars["SUBSCRIPTION"])
}
