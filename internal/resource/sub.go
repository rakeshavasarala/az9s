package resource

import (
	"context"
)

type subView struct{ b *Backend }

func NewSub(b *Backend) Resource { return &subView{b: b} }

func (v *subView) Meta() Meta {
	return Meta{Name: "sub", Aliases: []string{"subscriptions"}, Title: "Subscriptions", Refresh: RefreshTimed, IntervalSec: 60}
}

func (v *subView) Columns(wide bool) []Column {
	return visibleCols([]Column{
		col("NAME", 24, "string"),
		wideCol("ID", 38, "string"),
		col("HOME TENANT", 38, "string"),
		col("VIA", 12, "string"),
		col("STATE", 10, "string"),
	}, wide)
}

func (v *subView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	subs, err := v.b.Subscriptions(ctx)
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(subs))
	for _, sub := range subs {
		rows = append(rows, Row{
			Key:    sub.SubscriptionID,
			Cells:  []string{sub.DisplayName, sub.SubscriptionID, sub.TenantID, sub.Via(), sub.State},
			Sort:   []any{sub.DisplayName, sub.SubscriptionID, sub.TenantID, sub.Via(), sub.State},
			Object: sub,
		})
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}

func (v *subView) Describe(ctx context.Context, r Row) (Detail, error) {
	return Detail{Title: r.Key, Lines: []string{
		"name: " + cell(r, 0),
		"id: " + cell(r, 1),
		"home tenant: " + cell(r, 2),
		"via: " + cell(r, 3),
		"state: " + cell(r, 4),
	}, Raw: prettyJSON(r.Object)}, nil
}
func (v *subView) Raw(ctx context.Context, r Row) ([]byte, error) { return prettyJSON(r.Object), nil }
func (v *subView) Actions(r Row, caps Capabilities) []Action {
	return []Action{
		{Binding: "d", Name: "describe"},
		{Binding: "y", Name: "yaml/json"},
		{Binding: "o", Name: "portal"},
		{Binding: "a", Name: "activity"},
	}
}
func (v *subView) Child(r Row) (string, Scope, bool) {
	return "rg", AZScope(map[string]string{"subscription": r.Key}), true
}

func cell(r Row, i int) string {
	if i < len(r.Cells) {
		return r.Cells[i]
	}
	return ""
}
