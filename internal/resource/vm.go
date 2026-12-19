package resource

import (
	"context"

	"github.com/rakeshavasarala/az9s/internal/client/arg"
)

type vmView struct{ b *Backend }

func NewVM(b *Backend) Resource { return &vmView{b: b} }

func (v *vmView) Meta() Meta {
	return Meta{Name: "vm", Aliases: []string{"vms"}, Title: "Virtual machines", Refresh: RefreshTimed, IntervalSec: 30}
}

func (v *vmView) Columns(wide bool) []Column {
	return visibleCols([]Column{
		col("NAME", 22, "string"),
		col("RG", 16, "string"),
		col("SIZE", 16, "string"),
		col("POWER", 16, "string"),
		col("OS", 10, "string"),
		col("PRIVATE IP", 14, "string"),
		col("PUBLIC IP", 14, "string"),
		col("ZONE", 8, "string"),
	}, wide)
}

func (v *vmView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	q := arg.VMQuery(pinSub(v.b, s), pinRG(v.b, s), tagFromScope(v.b, s))
	result, err := v.b.Query(ctx, q, cursor, s)
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(result.Data))
	for _, item := range result.Data {
		id := AsString(item["id"])
		power := applyPower(v.b, id, AsString(item["powerState"]))
		rows = append(rows, Row{
			Key: id,
			Cells: []string{
				AsString(item["name"]),
				AsString(item["resourceGroup"]),
				AsString(item["vmSize"]),
				power,
				AsString(item["osType"]),
				AsString(item["privateIP"]),
				AsString(item["publicIpAddress"]),
				joinAny(item["zones"]),
			},
			Sort: []any{
				AsString(item["name"]),
				AsString(item["resourceGroup"]),
				AsString(item["vmSize"]),
				power,
				AsString(item["osType"]),
				AsString(item["privateIP"]),
				AsString(item["publicIpAddress"]),
				joinAny(item["zones"]),
			},
			Object: item,
		})
	}
	return Page{Rows: rows, Next: result.SkipToken, Total: int(result.TotalRecords)}, nil
}

func (v *vmView) Describe(ctx context.Context, r Row) (Detail, error) {
	item := itemMap(r)
	if item == nil {
		return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
	}
	return describeMap(r.Key, item), nil
}
func (v *vmView) Raw(ctx context.Context, r Row) ([]byte, error) { return prettyJSON(r.Object), nil }
func (v *vmView) Actions(r Row, caps Capabilities) []Action {
	return FilterActions(append(commonActions(), vmPowerActions(v.b)...), caps)
}
func (v *vmView) Child(r Row) (string, Scope, bool) {
	item := itemMap(r)
	return "vmdisk", AZScope(map[string]string{
		"subscription":  AsString(item["subscriptionId"]),
		"resourceGroup": AsString(item["resourceGroup"]),
		"resource":      r.Key,
	}), true
}

type vmDiskView struct{ b *Backend }

func NewVMDisk(b *Backend) Resource { return &vmDiskView{b: b} }

func (v *vmDiskView) Meta() Meta {
	return Meta{Name: "vmdisk", Title: "Disks and NICs", Refresh: RefreshOnDemand}
}

func (v *vmDiskView) Columns(wide bool) []Column {
	return []Column{
		col("NAME", 28, "string"),
		col("KIND", 12, "string"),
		col("DETAIL", 36, "string"),
	}
}

func (v *vmDiskView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	id := s.Get("resource")
	if id == "" {
		return Page{}, nil
	}
	result, err := v.b.Query(ctx, arg.VMChildrenQuery(id), "", s)
	if err != nil {
		return Page{}, err
	}
	if len(result.Data) == 0 {
		return Page{}, nil
	}
	item := result.Data[0]
	var rows []Row
	if disk := asMap(item["osDisk"]); disk != nil {
		name := AsString(disk["name"])
		rows = append(rows, Row{Key: name, Cells: []string{name, "os disk", AsString(disk["diskSizeGB"]) + " GB"}, Sort: []any{name, "os disk", AsString(disk["diskSizeGB"])}, Object: disk})
	}
	for _, d := range asSlice(item["dataDisks"]) {
		disk := asMap(d)
		name := AsString(disk["name"])
		rows = append(rows, Row{Key: name, Cells: []string{name, "data disk", AsString(disk["diskSizeGB"]) + " GB"}, Sort: []any{name, "data disk", AsString(disk["diskSizeGB"])}, Object: disk})
	}
	for _, n := range asSlice(item["nics"]) {
		nic := asMap(n)
		nid := AsString(nic["id"])
		name := nid
		if i := lastSlash(nid); i >= 0 {
			name = nid[i+1:]
		}
		rows = append(rows, Row{Key: nid, Cells: []string{name, "nic", nid}, Sort: []any{name, "nic", nid}, Object: nic})
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}

func lastSlash(s string) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '/' {
			return i
		}
	}
	return -1
}

func (v *vmDiskView) Describe(ctx context.Context, r Row) (Detail, error) {
	return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
}
func (v *vmDiskView) Raw(ctx context.Context, r Row) ([]byte, error) {
	return prettyJSON(r.Object), nil
}
func (v *vmDiskView) Actions(r Row, caps Capabilities) []Action {
	return []Action{{Binding: "d", Name: "describe"}, {Binding: "y", Name: "yaml/json"}, {Binding: "o", Name: "portal"}}
}
func (v *vmDiskView) Child(r Row) (string, Scope, bool) {
	if stringsHasPrefix(r.Key, "/") {
		return "describe", AZScope(map[string]string{"resource": r.Key}), true
	}
	return "", Scope{}, false
}

func stringsHasPrefix(s, p string) bool {
	return len(s) >= len(p) && s[:len(p)] == p
}
