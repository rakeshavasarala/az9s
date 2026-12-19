package resource

import (
	"context"
	"fmt"
)

type ctxView struct{ b *Backend }

func NewCtx(b *Backend) Resource { return &ctxView{b: b} }

func (v *ctxView) Meta() Meta {
	return Meta{Name: "ctx", Title: "Contexts", Refresh: RefreshOnDemand}
}

func (v *ctxView) Columns(wide bool) []Column {
	return visibleCols([]Column{
		col("NAME", 22, "string"),
		col("TENANT ID", 38, "string"),
		col("CREDENTIAL", 12, "string"),
		col("SUBS", 8, "string"),
		col("READONLY", 10, "string"),
		col("SIGNED IN", 12, "string"),
	}, wide)
}

func (v *ctxView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	rows := make([]Row, 0, len(v.b.Contexts)+1)
	for _, c := range v.b.Contexts {
		ro := "no"
		if c.ReadOnly {
			ro = "yes"
		}
		subs := "all"
		if len(c.Subscriptions) > 0 {
			subs = fmt.Sprintf("%d", len(c.Subscriptions))
		}
		signed := c.SignedIn
		if signed == "" {
			signed = "unknown"
		}
		cred := c.Credential
		if cred == "" {
			cred = "cli"
		}
		rows = append(rows, Row{
			Key:    c.ID,
			Cells:  []string{c.ID, c.TenantID, cred, subs, ro, signed},
			Sort:   []any{c.ID, c.TenantID, cred, subs, ro, signed},
			Object: c,
		})
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}

func (v *ctxView) Describe(ctx context.Context, r Row) (Detail, error) {
	return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
}
func (v *ctxView) Raw(ctx context.Context, r Row) ([]byte, error) { return prettyJSON(r.Object), nil }
func (v *ctxView) Actions(r Row, caps Capabilities) []Action {
	return []Action{{Binding: "d", Name: "describe"}}
}
func (v *ctxView) Child(r Row) (string, Scope, bool) { return "", Scope{}, false }
