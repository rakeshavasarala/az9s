package resource

import (
	"context"
	"sort"
	"strings"
)

type argView struct{ b *Backend }

func NewARG(b *Backend) Resource { return &argView{b: b} }

func (v *argView) Meta() Meta {
	return Meta{Name: "arg", Title: "Resource Graph", Refresh: RefreshOnDemand}
}

func (v *argView) Columns(wide bool) []Column {
	return []Column{col("RESULT", 80, "string")}
}

func (v *argView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	query := strings.TrimSpace(s.Get("query"))
	if query == "" {
		return Page{}, nil
	}
	result, err := v.b.Query(ctx, query, cursor, s)
	if err != nil {
		return Page{}, err
	}
	keys := queryKeys(result.Data)
	rows := make([]Row, 0, len(result.Data))
	for i, item := range result.Data {
		cells := make([]string, len(keys))
		sortv := make([]any, len(keys))
		for j, k := range keys {
			if k == "tags" {
				cells[j] = formatTags(item[k])
			} else {
				cells[j] = AsString(item[k])
			}
			sortv[j] = cells[j]
		}
		key := AsString(item["id"])
		if key == "" {
			key = AsString(item["name"])
		}
		if key == "" {
			key = strings.Join(cells, "/")
		}
		if key == "" {
			key = string(rune('a' + i))
		}
		rows = append(rows, Row{Key: key, Cells: cells, Sort: sortv, Object: item})
	}
	return Page{Rows: rows, Next: result.SkipToken, Total: int(result.TotalRecords)}, nil
}

func queryKeys(data []map[string]any) []string {
	seen := map[string]bool{}
	var keys []string
	preferred := []string{"name", "type", "id", "resourceGroup", "subscriptionId", "location", "tags"}
	for _, k := range preferred {
		for _, item := range data {
			if _, ok := item[k]; ok {
				keys = append(keys, k)
				seen[k] = true
				break
			}
		}
	}
	var extra []string
	for _, item := range data {
		for k := range item {
			if !seen[k] {
				seen[k] = true
				extra = append(extra, k)
			}
		}
	}
	sort.Strings(extra)
	return append(keys, extra...)
}

func ARGColumns(page Page) []Column {
	if len(page.Rows) == 0 {
		return []Column{col("RESULT", 80, "string")}
	}
	item, _ := page.Rows[0].Object.(map[string]any)
	keys := queryKeys([]map[string]any{item})
	cols := make([]Column, len(keys))
	for i, k := range keys {
		cols[i] = col(strings.ToUpper(k), 16, "string")
	}
	return cols
}

func (v *argView) Describe(ctx context.Context, r Row) (Detail, error) {
	item, _ := r.Object.(map[string]any)
	if item == nil {
		return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
	}
	return describeMap(r.Key, item), nil
}
func (v *argView) Raw(ctx context.Context, r Row) ([]byte, error) { return prettyJSON(r.Object), nil }
func (v *argView) Actions(r Row, caps Capabilities) []Action {
	return []Action{
		{Binding: "d", Name: "describe"},
		{Binding: "y", Name: "yaml/json"},
		{Binding: "s", Name: "save query"},
		{Binding: "o", Name: "portal"},
	}
}
func (v *argView) Child(r Row) (string, Scope, bool) {
	item, _ := r.Object.(map[string]any)
	id := AsString(item["id"])
	if id == "" {
		return "", Scope{}, false
	}
	return "describe", AZScope(map[string]string{"resource": id}), true
}
