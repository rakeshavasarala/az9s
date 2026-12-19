package resource

import (
	"context"
)

type describeView struct{ b *Backend }

func NewDescribe(b *Backend) Resource { return &describeView{b: b} }

func (v *describeView) Meta() Meta {
	return Meta{Name: "describe", Title: "Describe", Refresh: RefreshOnDemand}
}

func (v *describeView) Columns(wide bool) []Column {
	return []Column{col("KEY", 20, "string"), col("VALUE", 60, "string")}
}

func (v *describeView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	id := s.Get("resource")
	if id == "" {
		return Page{}, nil
	}
	q := "resources | where id =~ '" + id + "' | project id, name, type, resourceGroup, subscriptionId, location, tags, properties"
	result, err := v.b.Query(ctx, q, "", s)
	if err != nil {
		return Page{}, err
	}
	if len(result.Data) == 0 {
		return Page{Rows: []Row{{Key: "id", Cells: []string{"id", id}, Sort: []any{"id", id}}}}, nil
	}
	item := result.Data[0]
	detail := describeMap(id, item)
	rows := make([]Row, 0, len(detail.Lines))
	for _, line := range detail.Lines {
		k, val, _ := cutLine(line)
		rows = append(rows, Row{Key: k, Cells: []string{k, val}, Sort: []any{k, val}, Object: item})
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}

func cutLine(line string) (string, string, bool) {
	for i := 0; i < len(line); i++ {
		if line[i] == ':' {
			return line[:i], trimSpace(line[i+1:]), true
		}
	}
	return line, "", false
}

func trimSpace(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t') {
		s = s[1:]
	}
	return s
}

func (v *describeView) Describe(ctx context.Context, r Row) (Detail, error) {
	return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
}
func (v *describeView) Raw(ctx context.Context, r Row) ([]byte, error) {
	return prettyJSON(r.Object), nil
}
func (v *describeView) Actions(r Row, caps Capabilities) []Action {
	return []Action{{Binding: "y", Name: "raw JSON"}, {Binding: "o", Name: "portal"}}
}
func (v *describeView) Child(r Row) (string, Scope, bool) { return "", Scope{}, false }
