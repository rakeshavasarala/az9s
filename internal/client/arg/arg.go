package arg

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/rakeshavasarala/az9s/internal/client"
	"github.com/rakeshavasarala/az9s/internal/client/arm"
	"github.com/rakeshavasarala/az9s/internal/model"
)

const batchSize = 1000

type API struct {
	c *client.Client
}

func New(c *client.Client) *API { return &API{c: c} }

type Query struct {
	Text          string
	Subscriptions []string
	SkipToken     string
	Top           int
}

func (a *API) Query(ctx context.Context, q Query) (model.QueryResult, error) {
	if len(q.Subscriptions) == 0 {
		return a.queryOnce(ctx, q, nil)
	}
	var merged model.QueryResult
	for _, batch := range Batches(q.Subscriptions, batchSize) {
		part, err := a.queryOnce(ctx, q, batch)
		if err != nil {
			return model.QueryResult{}, err
		}
		merged.Data = append(merged.Data, part.Data...)
		merged.Count += part.Count
		merged.TotalRecords += part.TotalRecords
		if part.SkipToken != "" {
			merged.SkipToken = part.SkipToken
		}
	}
	return merged, nil
}

func (a *API) QueryAll(ctx context.Context, q Query, cap int) (model.QueryResult, error) {
	if cap <= 0 {
		cap = 50000
	}
	var merged model.QueryResult
	for {
		page, err := a.Query(ctx, q)
		if err != nil {
			return model.QueryResult{}, err
		}
		merged.Data = append(merged.Data, page.Data...)
		merged.TotalRecords = page.TotalRecords
		merged.Count = int64(len(merged.Data))
		if page.SkipToken == "" || len(merged.Data) >= cap {
			merged.SkipToken = page.SkipToken
			return merged, nil
		}
		q.SkipToken = page.SkipToken
	}
}

func (a *API) queryOnce(ctx context.Context, q Query, subs []string) (model.QueryResult, error) {
	body := map[string]any{
		"query": q.Text,
		"options": map[string]any{
			"resultFormat": "objectArray",
		},
	}
	if len(subs) > 0 {
		body["subscriptions"] = subs
	}
	opts := body["options"].(map[string]any)
	if q.SkipToken != "" {
		opts["$skipToken"] = q.SkipToken
	}
	if q.Top > 0 {
		opts["$top"] = q.Top
	}
	path := "/providers/Microsoft.ResourceGraph/resources?api-version=" + arm.ResourceGraphAPIVersion
	raw, _, err := a.c.PostJSON(ctx, path, body)
	if err != nil {
		return model.QueryResult{}, err
	}
	var result model.QueryResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return model.QueryResult{}, err
	}
	if result.Data == nil {
		result.Data = []map[string]any{}
	}
	return result, nil
}

func Batches(ids []string, size int) [][]string {
	if size <= 0 {
		size = batchSize
	}
	if len(ids) == 0 {
		return nil
	}
	var out [][]string
	for i := 0; i < len(ids); i += size {
		end := i + size
		if end > len(ids) {
			end = len(ids)
		}
		out = append(out, ids[i:end])
	}
	return out
}

func ResourceGroupsQuery(subscription, resourceGroup, tag string) string {
	var b strings.Builder
	b.WriteString("resourcecontainers | where type =~ 'microsoft.resources/subscriptions/resourcegroups'")
	if subscription != "" {
		fmt.Fprintf(&b, " | where subscriptionId =~ '%s'", escape(subscription))
	}
	if resourceGroup != "" {
		fmt.Fprintf(&b, " | where name =~ '%s'", escape(resourceGroup))
	}
	if key, val, ok := splitTag(tag); ok {
		fmt.Fprintf(&b, " | where tags['%s'] =~ '%s'", escape(key), escape(val))
	}
	b.WriteString(" | project id, name, subscriptionId, location, tags")
	b.WriteString(" | join kind=leftouter (resourcecontainers | where type =~ 'microsoft.resources/subscriptions' | project subscriptionId, subscriptionName=name) on subscriptionId")
	b.WriteString(" | join kind=leftouter (resources | summarize resourceCount=count() by subscriptionId, resourceGroup) on subscriptionId, $left.name == $right.resourceGroup")
	b.WriteString(" | project id, name, subscriptionId, subscriptionName, location, tags, resourceCount")
	return b.String()
}

func ResourcesQuery(subscription, resourceGroup, typ, tag string) string {
	var b strings.Builder
	b.WriteString("resources")
	var filters []string
	if subscription != "" {
		filters = append(filters, fmt.Sprintf("subscriptionId =~ '%s'", escape(subscription)))
	}
	if resourceGroup != "" {
		filters = append(filters, fmt.Sprintf("resourceGroup =~ '%s'", escape(resourceGroup)))
	}
	if typ != "" {
		filters = append(filters, fmt.Sprintf("type =~ '%s'", escape(typ)))
	}
	if key, val, ok := splitTag(tag); ok {
		filters = append(filters, fmt.Sprintf("tags['%s'] =~ '%s'", escape(key), escape(val)))
	}
	if len(filters) > 0 {
		b.WriteString(" | where ")
		b.WriteString(strings.Join(filters, " and "))
	}
	b.WriteString(" | project id, name, type, resourceGroup, subscriptionId, location, tags")
	b.WriteString(" | join kind=leftouter (resourcecontainers | where type =~ 'microsoft.resources/subscriptions' | project subscriptionId, subscriptionName=name) on subscriptionId")
	b.WriteString(" | project id, name, type, resourceGroup, subscriptionId, subscriptionName, location, tags")
	return b.String()
}

func splitTag(tag string) (string, string, bool) {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return "", "", false
	}
	tag = strings.TrimPrefix(tag, "-t ")
	key, val, ok := strings.Cut(tag, "=")
	if !ok {
		return tag, "", true
	}
	return strings.TrimSpace(key), strings.TrimSpace(val), true
}

func escape(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}
