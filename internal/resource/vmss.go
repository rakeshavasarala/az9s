package resource

import (
	"context"

	"github.com/rakeshavasarala/az9s/internal/client/arg"
	"github.com/rakeshavasarala/az9s/internal/client/arm"
)

type vmssView struct{ b *Backend }

func NewVMSS(b *Backend) Resource { return &vmssView{b: b} }

func (v *vmssView) Meta() Meta {
	return Meta{Name: "vmss", Title: "Scale sets", Refresh: RefreshTimed, IntervalSec: 30}
}

func (v *vmssView) Columns(wide bool) []Column {
	return visibleCols([]Column{
		col("NAME", 22, "string"),
		col("RG", 16, "string"),
		col("SIZE", 16, "string"),
		col("CAPACITY", 10, "int"),
		col("ORCHESTRATION", 14, "string"),
		col("UPGRADE POLICY", 16, "string"),
	}, wide)
}

func (v *vmssView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	q := arg.VMSSQuery(pinSub(v.b, s), pinRG(v.b, s), tagFromScope(v.b, s))
	result, err := v.b.Query(ctx, q, cursor, s)
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(result.Data))
	for _, item := range result.Data {
		cap := AsString(item["capacity"])
		rows = append(rows, Row{
			Key: AsString(item["id"]),
			Cells: []string{
				AsString(item["name"]),
				AsString(item["resourceGroup"]),
				AsString(item["size"]),
				cap,
				AsString(item["orchestration"]),
				AsString(item["upgradePolicy"]),
			},
			Sort: []any{
				AsString(item["name"]),
				AsString(item["resourceGroup"]),
				AsString(item["size"]),
				cap,
				AsString(item["orchestration"]),
				AsString(item["upgradePolicy"]),
			},
			Object: item,
		})
	}
	return Page{Rows: rows, Next: result.SkipToken, Total: int(result.TotalRecords)}, nil
}

func (v *vmssView) Describe(ctx context.Context, r Row) (Detail, error) {
	item := itemMap(r)
	if item == nil {
		return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
	}
	return describeMap(r.Key, item), nil
}
func (v *vmssView) Raw(ctx context.Context, r Row) ([]byte, error) { return prettyJSON(r.Object), nil }
func (v *vmssView) Actions(r Row, caps Capabilities) []Action      { return commonActions() }
func (v *vmssView) Child(r Row) (string, Scope, bool) {
	item := itemMap(r)
	return "vmssinst", AZScope(map[string]string{
		"subscription":  AsString(item["subscriptionId"]),
		"resourceGroup": AsString(item["resourceGroup"]),
		"resource":      r.Key,
		"orchestration": AsString(item["orchestration"]),
	}), true
}

type vmssInstView struct{ b *Backend }

func NewVMSSInst(b *Backend) Resource { return &vmssInstView{b: b} }

func (v *vmssInstView) Meta() Meta {
	return Meta{Name: "vmssinst", Title: "Scale set instances", Refresh: RefreshTimed, IntervalSec: 30}
}

func (v *vmssInstView) Columns(wide bool) []Column {
	return []Column{
		col("NAME", 24, "string"),
		col("POWER", 14, "string"),
		col("LATEST MODEL", 14, "string"),
		col("ZONE", 8, "string"),
	}
}

func (v *vmssInstView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	id := s.Get("resource")
	if id == "" {
		return Page{}, nil
	}
	orch := s.Get("orchestration")
	var q string
	if orch == "Flexible" {
		q = arg.VMSSFlexibleInstancesQuery(id)
	} else {
		q = arg.VMSSUniformInstancesQuery(id)
	}
	result, err := v.b.Query(ctx, q, cursor, s)
	if err != nil || len(result.Data) == 0 {
		return v.listARM(ctx, id)
	}
	rows := make([]Row, 0, len(result.Data))
	for _, item := range result.Data {
		power := powerLabel(AsString(item["powerState"]))
		rows = append(rows, Row{
			Key:    AsString(item["id"]),
			Cells:  []string{AsString(item["name"]), power, AsString(item["latestModel"]), joinAny(item["zones"])},
			Sort:   []any{AsString(item["name"]), power, AsString(item["latestModel"]), joinAny(item["zones"])},
			Object: item,
		})
	}
	return Page{Rows: rows, Next: result.SkipToken, Total: int(result.TotalRecords)}, nil
}

func (v *vmssInstView) listARM(ctx context.Context, id string) (Page, error) {
	sess := v.b.Session()
	if sess.ARM == nil {
		return Page{}, nil
	}
	items, err := sess.ARM.VMSSInstances(ctx, id)
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(items))
	for _, item := range items {
		power := powerLabel(arm.PowerFromInstanceView(item))
		latest := AsString(asMap(item["properties"])["latestModelApplied"])
		rows = append(rows, Row{
			Key:    AsString(item["id"]),
			Cells:  []string{AsString(item["name"]), power, latest, joinAny(item["zones"])},
			Sort:   []any{AsString(item["name"]), power, latest, joinAny(item["zones"])},
			Object: item,
		})
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}

func (v *vmssInstView) Describe(ctx context.Context, r Row) (Detail, error) {
	item := itemMap(r)
	if item == nil {
		return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
	}
	return describeMap(r.Key, item), nil
}
func (v *vmssInstView) Raw(ctx context.Context, r Row) ([]byte, error) {
	return prettyJSON(r.Object), nil
}
func (v *vmssInstView) Actions(r Row, caps Capabilities) []Action { return commonActions() }
func (v *vmssInstView) Child(r Row) (string, Scope, bool) {
	return "describe", AZScope(map[string]string{"resource": r.Key}), true
}
