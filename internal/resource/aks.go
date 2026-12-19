package resource

import (
	"context"
	"fmt"
	"strings"

	"github.com/rakeshavasarala/az9s/internal/client/arg"
)

type aksView struct{ b *Backend }

func NewAKS(b *Backend) Resource { return &aksView{b: b} }

func (v *aksView) Meta() Meta {
	return Meta{Name: "aks", Aliases: []string{"kubernetes"}, Title: "AKS clusters", Refresh: RefreshTimed, IntervalSec: 30}
}

func (v *aksView) Columns(wide bool) []Column {
	return visibleCols([]Column{
		col("NAME", 20, "string"),
		col("RG", 16, "string"),
		col("VERSION", 10, "string"),
		col("POWER", 10, "string"),
		col("NODES", 8, "int"),
		col("POOLS", 8, "int"),
		col("NETWORK", 10, "string"),
		col("PRIVATE", 8, "string"),
		col("UPGRADE", 10, "string"),
	}, wide)
}

func (v *aksView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	q := arg.AKSQuery(pinSub(v.b, s), pinRG(v.b, s), tagFromScope(v.b, s))
	result, err := v.b.Query(ctx, q, cursor, s)
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(result.Data))
	for _, item := range result.Data {
		id := AsString(item["id"])
		pools := asSlice(item["pools"])
		nodes := 0
		for _, p := range pools {
			nodes += atoi(AsString(asMap(p)["count"]))
		}
		power := applyPower(v.b, id, AsString(item["powerState"]))
		rows = append(rows, Row{
			Key: id,
			Cells: []string{
				AsString(item["name"]),
				AsString(item["resourceGroup"]),
				AsString(item["version"]),
				power,
				fmt.Sprintf("%d", nodes),
				fmt.Sprintf("%d", len(pools)),
				AsString(item["network"]),
				boolLabel(item["private"]),
				AsString(item["upgrade"]),
			},
			Sort: []any{
				AsString(item["name"]),
				AsString(item["resourceGroup"]),
				AsString(item["version"]),
				power,
				nodes,
				len(pools),
				AsString(item["network"]),
				boolLabel(item["private"]),
				AsString(item["upgrade"]),
			},
			Object: item,
		})
	}
	return Page{Rows: rows, Next: result.SkipToken, Total: int(result.TotalRecords)}, nil
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return n
		}
		n = n*10 + int(c-'0')
	}
	return n
}

func (v *aksView) Describe(ctx context.Context, r Row) (Detail, error) {
	item := itemMap(r)
	if item == nil {
		return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
	}
	return describeMap(r.Key, item), nil
}
func (v *aksView) Raw(ctx context.Context, r Row) ([]byte, error) { return prettyJSON(r.Object), nil }
func (v *aksView) Actions(r Row, caps Capabilities) []Action {
	acts := append(commonActions(), Action{Binding: "s", Name: "k9s"})
	return FilterActions(append(acts, aksPowerActions(v.b)...), caps)
}
func (v *aksView) Child(r Row) (string, Scope, bool) {
	item := itemMap(r)
	return "akspool", AZScope(map[string]string{
		"subscription":  AsString(item["subscriptionId"]),
		"resourceGroup": AsString(item["resourceGroup"]),
		"resource":      r.Key,
	}), true
}

type aksPoolView struct{ b *Backend }

func NewAKSPool(b *Backend) Resource { return &aksPoolView{b: b} }

func (v *aksPoolView) Meta() Meta {
	return Meta{Name: "akspool", Title: "Node pools", Refresh: RefreshOnDemand}
}

func (v *aksPoolView) Columns(wide bool) []Column {
	return []Column{
		col("NAME", 16, "string"),
		col("MODE", 10, "string"),
		col("SIZE", 16, "string"),
		col("COUNT", 8, "int"),
		col("MIN–MAX", 10, "string"),
		col("VERSION", 10, "string"),
		col("OS", 10, "string"),
		col("ZONES", 10, "string"),
	}
}

func (v *aksPoolView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	id := s.Get("resource")
	if id == "" {
		return Page{}, nil
	}
	q := arg.AKSQuery(pinSub(v.b, s), pinRG(v.b, s), "")
	result, err := v.b.Query(ctx, q, "", s)
	if err != nil {
		return Page{}, err
	}
	var pools []any
	for _, item := range result.Data {
		if AsString(item["id"]) == id {
			pools = asSlice(item["pools"])
			break
		}
	}
	rows := make([]Row, 0, len(pools))
	for _, p := range pools {
		pool := asMap(p)
		minMax := AsString(pool["minCount"]) + "–" + AsString(pool["maxCount"])
		if AsString(pool["minCount"]) == "" && AsString(pool["maxCount"]) == "" {
			minMax = ""
		}
		name := AsString(pool["name"])
		rows = append(rows, Row{
			Key: name,
			Cells: []string{
				name,
				AsString(pool["mode"]),
				AsString(pool["vmSize"]),
				AsString(pool["count"]),
				minMax,
				AsString(pool["orchestratorVersion"]),
				AsString(pool["osType"]),
				joinAny(pool["availabilityZones"]),
			},
			Sort: []any{
				name,
				AsString(pool["mode"]),
				AsString(pool["vmSize"]),
				AsString(pool["count"]),
				minMax,
				AsString(pool["orchestratorVersion"]),
				AsString(pool["osType"]),
				joinAny(pool["availabilityZones"]),
			},
			Object: pool,
		})
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}

func (v *aksPoolView) Describe(ctx context.Context, r Row) (Detail, error) {
	item := itemMap(r)
	if item == nil {
		return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
	}
	return describeMap(r.Key, item), nil
}
func (v *aksPoolView) Raw(ctx context.Context, r Row) ([]byte, error) {
	return prettyJSON(r.Object), nil
}
func (v *aksPoolView) Actions(r Row, caps Capabilities) []Action {
	return []Action{{Binding: "d", Name: "describe"}, {Binding: "y", Name: "yaml/json"}}
}
func (v *aksPoolView) Child(r Row) (string, Scope, bool) { return "", Scope{}, false }

func ClusterNeedsKubeLogin(item map[string]any, kubeconfig []byte) bool {
	if item != nil {
		if _, ok := item["aadProfile"].(map[string]any); ok {
			return true
		}
	}
	return strings.Contains(strings.ToLower(string(kubeconfig)), "kubelogin")
}
