package resource

import (
	"context"

	"github.com/rakeshavasarala/az9s/internal/client/arg"
)

type rgView struct{ b *Backend }

func NewRG(b *Backend) Resource { return &rgView{b: b} }

func (v *rgView) Meta() Meta {
	return Meta{Name: "rg", Aliases: []string{"resourcegroups"}, Title: "Resource groups", Refresh: RefreshTimed, IntervalSec: 30}
}

func (v *rgView) Columns(wide bool) []Column {
	return visibleCols([]Column{
		col("NAME", 24, "string"),
		col("SUBSCRIPTION", 20, "string"),
		col("LOCATION", 14, "string"),
		col("RESOURCES", 10, "int"),
		col("TAGS", 28, "string"),
	}, wide)
}

func (v *rgView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	q := arg.ResourceGroupsQuery(pinSub(v.b, s), pinRG(v.b, s), tagFromScope(v.b, s))
	result, err := v.b.Query(ctx, q, cursor, s)
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(result.Data))
	for _, item := range result.Data {
		name := AsString(item["name"])
		subName := AsString(item["subscriptionName"])
		if subName == "" {
			subName = v.b.SubName(AsString(item["subscriptionId"]))
		}
		count := AsString(item["resourceCount"])
		if count == "" {
			count = "0"
		}
		rows = append(rows, Row{
			Key:    AsString(item["id"]),
			Cells:  []string{name, subName, AsString(item["location"]), count, formatTags(item["tags"])},
			Sort:   []any{name, subName, AsString(item["location"]), count, formatTags(item["tags"])},
			Object: item,
		})
	}
	return Page{Rows: rows, Next: result.SkipToken, Total: int(result.TotalRecords)}, nil
}

func (v *rgView) Describe(ctx context.Context, r Row) (Detail, error) {
	item, _ := r.Object.(map[string]any)
	if item == nil {
		return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
	}
	return describeMap(r.Key, item), nil
}
func (v *rgView) Raw(ctx context.Context, r Row) ([]byte, error) { return prettyJSON(r.Object), nil }
func (v *rgView) Actions(r Row, caps Capabilities) []Action {
	return []Action{
		{Binding: "d", Name: "describe"},
		{Binding: "y", Name: "yaml/json"},
		{Binding: "o", Name: "portal"},
		{Binding: "a", Name: "activity"},
	}
}
func (v *rgView) Child(r Row) (string, Scope, bool) {
	item, _ := r.Object.(map[string]any)
	return "res", AZScope(map[string]string{
		"subscription":  AsString(item["subscriptionId"]),
		"resourceGroup": AsString(item["name"]),
	}), true
}
