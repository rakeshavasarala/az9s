package resource

import (
	"context"
	"strings"

	"github.com/rakeshavasarala/az9s/internal/client/arg"
)

type resView struct{ b *Backend }

func NewRes(b *Backend) Resource { return &resView{b: b} }

func (v *resView) Meta() Meta {
	return Meta{Name: "res", Aliases: []string{"resources"}, Title: "Resources", Refresh: RefreshTimed, IntervalSec: 30}
}

func (v *resView) Columns(wide bool) []Column {
	return visibleCols([]Column{
		col("NAME", 24, "string"),
		col("TYPE", 32, "string"),
		col("RESOURCE GROUP", 18, "string"),
		col("SUBSCRIPTION", 18, "string"),
		col("LOCATION", 12, "string"),
		col("TAGS", 24, "string"),
	}, wide)
}

func (v *resView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	q := arg.ResourcesQuery(pinSub(v.b, s), pinRG(v.b, s), s.Get("type"), tagFromScope(v.b, s))
	result, err := v.b.Query(ctx, q, cursor, s)
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(result.Data))
	for _, item := range result.Data {
		subName := AsString(item["subscriptionName"])
		if subName == "" {
			subName = v.b.SubName(AsString(item["subscriptionId"]))
		}
		rows = append(rows, Row{
			Key: AsString(item["id"]),
			Cells: []string{
				AsString(item["name"]),
				AsString(item["type"]),
				AsString(item["resourceGroup"]),
				subName,
				AsString(item["location"]),
				formatTags(item["tags"]),
			},
			Sort: []any{
				AsString(item["name"]),
				AsString(item["type"]),
				AsString(item["resourceGroup"]),
				subName,
				AsString(item["location"]),
				formatTags(item["tags"]),
			},
			Object: item,
		})
	}
	return Page{Rows: rows, Next: result.SkipToken, Total: int(result.TotalRecords)}, nil
}

func (v *resView) Describe(ctx context.Context, r Row) (Detail, error) {
	item, _ := r.Object.(map[string]any)
	if item == nil {
		return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
	}
	return describeMap(r.Key, item), nil
}
func (v *resView) Raw(ctx context.Context, r Row) ([]byte, error) { return prettyJSON(r.Object), nil }
func (v *resView) Actions(r Row, caps Capabilities) []Action {
	return []Action{
		{Binding: "d", Name: "describe"},
		{Binding: "y", Name: "yaml/json"},
		{Binding: "o", Name: "portal"},
		{Binding: "u", Name: "url"},
		{Binding: "a", Name: "activity"},
	}
}
func (v *resView) Child(r Row) (string, Scope, bool) {
	item, _ := r.Object.(map[string]any)
	view := DedicatedView(AsString(item["type"]))
	scope := AZScope(map[string]string{
		"subscription":  AsString(item["subscriptionId"]),
		"resourceGroup": AsString(item["resourceGroup"]),
		"resource":      AsString(item["id"]),
		"type":          AsString(item["type"]),
	})
	if view == "" || v.b.Views[view] == nil {
		return "describe", scope, true
	}
	return view, scope, true
}

func DedicatedView(typ string) string {
	switch strings.ToLower(typ) {
	case "microsoft.compute/virtualmachines":
		return "vm"
	case "microsoft.compute/virtualmachinescalesets":
		return "vmss"
	case "microsoft.containerservice/managedclusters":
		return "aks"
	case "microsoft.containerregistry/registries":
		return "acr"
	case "microsoft.storage/storageaccounts":
		return "storage"
	case "microsoft.keyvault/vaults":
		return "keyvault"
	case "microsoft.sql/servers":
		return "sql"
	case "microsoft.dbforpostgresql/flexibleservers", "microsoft.dbforpostgresql/servers":
		return "pg"
	case "microsoft.dbformysql/flexibleservers", "microsoft.dbformysql/servers":
		return "mysql"
	case "microsoft.network/virtualnetworks":
		return "vnet"
	case "microsoft.network/networksecuritygroups":
		return "nsg"
	case "microsoft.network/publicipaddresses":
		return "pip"
	case "microsoft.network/privateendpoints":
		return "pe"
	case "microsoft.network/loadbalancers":
		return "lb"
	case "microsoft.network/applicationgateways":
		return "agw"
	default:
		return ""
	}
}
