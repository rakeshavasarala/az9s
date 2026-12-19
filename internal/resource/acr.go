package resource

import (
	"context"
	"fmt"

	"github.com/rakeshavasarala/az9s/internal/client/arg"
	"github.com/rakeshavasarala/az9s/internal/client/dataplane"
)

type acrView struct{ b *Backend }

func NewACR(b *Backend) Resource { return &acrView{b: b} }

func (v *acrView) Meta() Meta {
	return Meta{Name: "acr", Title: "Container registries", Refresh: RefreshTimed, IntervalSec: 30}
}

func (v *acrView) Columns(wide bool) []Column {
	return visibleCols([]Column{
		col("NAME", 22, "string"),
		col("RG", 16, "string"),
		col("SKU", 12, "string"),
		col("ADMIN USER", 12, "string"),
		col("PUBLIC ACCESS", 14, "string"),
	}, wide)
}

func (v *acrView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	q := arg.ACRQuery(pinSub(v.b, s), pinRG(v.b, s), tagFromScope(v.b, s))
	result, err := v.b.Query(ctx, q, cursor, s)
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(result.Data))
	for _, item := range result.Data {
		rows = append(rows, Row{
			Key: AsString(item["id"]),
			Cells: []string{
				AsString(item["name"]),
				AsString(item["resourceGroup"]),
				AsString(item["sku"]),
				boolLabel(item["adminUser"]),
				AsString(item["publicAccess"]),
			},
			Sort: []any{
				AsString(item["name"]),
				AsString(item["resourceGroup"]),
				AsString(item["sku"]),
				boolLabel(item["adminUser"]),
				AsString(item["publicAccess"]),
			},
			Object: item,
		})
	}
	return Page{Rows: rows, Next: result.SkipToken, Total: int(result.TotalRecords)}, nil
}

func (v *acrView) Describe(ctx context.Context, r Row) (Detail, error) {
	item := itemMap(r)
	if item == nil {
		return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
	}
	return describeMap(r.Key, item), nil
}
func (v *acrView) Raw(ctx context.Context, r Row) ([]byte, error) { return prettyJSON(r.Object), nil }
func (v *acrView) Actions(r Row, caps Capabilities) []Action      { return commonActions() }
func (v *acrView) Child(r Row) (string, Scope, bool) {
	item := itemMap(r)
	return "acrrepo", AZScope(map[string]string{
		"subscription":  AsString(item["subscriptionId"]),
		"resourceGroup": AsString(item["resourceGroup"]),
		"resource":      r.Key,
		"loginServer":   AsString(item["loginServer"]),
		"registry":      AsString(item["name"]),
	}), true
}

type acrRepoView struct{ b *Backend }

func NewACRRepo(b *Backend) Resource { return &acrRepoView{b: b} }

func (v *acrRepoView) Meta() Meta {
	return Meta{Name: "acrrepo", Title: "Repositories", Refresh: RefreshOnDemand}
}

func (v *acrRepoView) Columns(wide bool) []Column {
	return []Column{col("NAME", 40, "string")}
}

func (v *acrRepoView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	cli, msg, err := acrClient(ctx, v.b, s)
	if err != nil {
		return Page{}, err
	}
	if msg != "" {
		return Page{Rows: []Row{{Key: "lighthouse", Cells: []string{msg}, Sort: []any{msg}}}}, nil
	}
	repos, err := cli.Repositories(ctx)
	if err != nil {
		if dataplane.IsAuthError(err) {
			home := v.b.HomeTenant(s.Get("subscription"))
			if home != "" && home != v.b.Current.TenantID {
				msg := dataplane.LighthouseMessage(home)
				return Page{Rows: []Row{{Key: "lighthouse", Cells: []string{msg}, Sort: []any{msg}}}}, nil
			}
		}
		return Page{}, err
	}
	rows := make([]Row, 0, len(repos))
	for _, name := range repos {
		rows = append(rows, Row{Key: name, Cells: []string{name}, Sort: []any{name}, Object: map[string]any{"name": name, "loginServer": s.Get("loginServer")}})
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}

func (v *acrRepoView) Describe(ctx context.Context, r Row) (Detail, error) {
	return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
}
func (v *acrRepoView) Raw(ctx context.Context, r Row) ([]byte, error) {
	return prettyJSON(r.Object), nil
}
func (v *acrRepoView) Actions(r Row, caps Capabilities) []Action {
	return []Action{{Binding: "d", Name: "describe"}, {Binding: "u", Name: "pull ref"}}
}
func (v *acrRepoView) Child(r Row) (string, Scope, bool) {
	if r.Key == "lighthouse" {
		return "", Scope{}, false
	}
	return "acrtag", AZScope(map[string]string{"repository": r.Key}), true
}

type acrTagView struct{ b *Backend }

func NewACRTag(b *Backend) Resource { return &acrTagView{b: b} }

func (v *acrTagView) Meta() Meta {
	return Meta{Name: "acrtag", Title: "Tags", Refresh: RefreshOnDemand}
}

func (v *acrTagView) Columns(wide bool) []Column {
	return []Column{
		col("TAG", 20, "string"),
		col("DIGEST", 24, "string"),
		col("SIZE", 12, "size"),
		col("CREATED", 22, "time"),
		col("UPDATED", 22, "time"),
	}
}

func (v *acrTagView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	cli, msg, err := acrClient(ctx, v.b, s)
	if err != nil {
		return Page{}, err
	}
	if msg != "" {
		return Page{Rows: []Row{{Key: "lighthouse", Cells: []string{msg, "", "", "", ""}, Sort: []any{msg}}}}, nil
	}
	repo := s.Get("repository")
	tags, err := cli.Tags(ctx, repo)
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(tags))
	for _, tag := range tags {
		digest := tag.Digest
		if len(digest) > 19 {
			digest = digest[:19]
		}
		rows = append(rows, Row{
			Key:    tag.Name,
			Cells:  []string{tag.Name, digest, formatSize(tag.Size), tag.CreatedTime, tag.LastUpdateTime},
			Sort:   []any{tag.Name, tag.Digest, tag.Size, tag.CreatedTime, tag.LastUpdateTime},
			Object: map[string]any{"name": tag.Name, "digest": tag.Digest, "loginServer": s.Get("loginServer"), "repository": repo, "pull": PullRef(s.Get("loginServer"), repo, tag.Name)},
		})
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}

func (v *acrTagView) Describe(ctx context.Context, r Row) (Detail, error) {
	item := itemMap(r)
	if item == nil {
		return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
	}
	return describeMap(r.Key, item), nil
}
func (v *acrTagView) Raw(ctx context.Context, r Row) ([]byte, error) {
	return prettyJSON(r.Object), nil
}
func (v *acrTagView) Actions(r Row, caps Capabilities) []Action {
	return []Action{{Binding: "d", Name: "describe"}, {Binding: "u", Name: "pull ref"}}
}
func (v *acrTagView) Child(r Row) (string, Scope, bool) { return "", Scope{}, false }

func PullRef(login, repo, tag string) string {
	if tag == "" {
		return login + "/" + repo
	}
	return fmt.Sprintf("%s/%s:%s", login, repo, tag)
}

func acrClient(ctx context.Context, b *Backend, s Scope) (*dataplane.ACR, string, error) {
	login := s.Get("loginServer")
	if login == "" {
		return nil, "", fmt.Errorf("registry login server missing")
	}
	_, _ = b.Subscriptions(ctx)
	subID := s.Get("subscription")
	home := b.HomeTenant(subID)
	if b.Lighthouse(subID) {
		if _, ok := b.SessionForTenant(home); !ok {
			return nil, dataplane.LighthouseMessage(home), nil
		}
	}
	sess := b.Session()
	if home != "" {
		if s2, ok := b.SessionForTenant(home); ok {
			sess = s2
		}
	}
	if sess.Client == nil {
		return nil, "", fmt.Errorf("not signed in")
	}
	endpoint := login
	if override := acrEndpointOverride(); override != "" {
		endpoint = override
	}
	return dataplane.NewACR(sess.Client, endpoint), "", nil
}
