package arm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/rakeshavasarala/az9s/internal/client"
	"github.com/rakeshavasarala/az9s/internal/model"
)

type API struct {
	c *client.Client
}

func New(c *client.Client) *API { return &API{c: c} }

func (a *API) Subscriptions(ctx context.Context) ([]model.Subscription, error) {
	path := "/subscriptions?api-version=" + SubscriptionsAPIVersion
	var all []model.Subscription
	for path != "" {
		raw, _, err := a.c.Get(ctx, path)
		if err != nil {
			return nil, err
		}
		var page struct {
			Value    []model.Subscription `json:"value"`
			NextLink string               `json:"nextLink"`
		}
		if err := json.Unmarshal(raw, &page); err != nil {
			return nil, err
		}
		all = append(all, page.Value...)
		path = page.NextLink
	}
	return all, nil
}

type ActivityQuery struct {
	SubscriptionID string
	ResourceGroup  string
	ResourceURI    string
	Start          time.Time
	End            time.Time
}

func (a *API) Activity(ctx context.Context, q ActivityQuery) ([]model.ActivityEvent, error) {
	if q.End.IsZero() {
		q.End = time.Now().UTC()
	}
	if q.Start.IsZero() {
		q.Start = q.End.Add(-24 * time.Hour)
	}
	filter := fmt.Sprintf("eventTimestamp ge '%s' and eventTimestamp le '%s'", q.Start.UTC().Format(time.RFC3339), q.End.UTC().Format(time.RFC3339))
	switch {
	case q.ResourceURI != "":
		filter += " and resourceUri eq '" + q.ResourceURI + "'"
	case q.ResourceGroup != "":
		filter += " and resourceGroupName eq '" + q.ResourceGroup + "'"
	}
	path := fmt.Sprintf("/subscriptions/%s/providers/Microsoft.Insights/eventtypes/management/values?api-version=%s&$filter=%s",
		url.PathEscape(q.SubscriptionID), ActivityLogAPIVersion, url.QueryEscape(filter))
	var all []model.ActivityEvent
	for path != "" {
		raw, _, err := a.c.Get(ctx, path)
		if err != nil {
			return nil, err
		}
		var page struct {
			Value    []json.RawMessage `json:"value"`
			NextLink string            `json:"nextLink"`
		}
		if err := json.Unmarshal(raw, &page); err != nil {
			return nil, err
		}
		for _, item := range page.Value {
			var ev model.ActivityEvent
			if err := json.Unmarshal(item, &ev); err != nil {
				return nil, err
			}
			_ = json.Unmarshal(item, &ev.Raw)
			all = append(all, ev)
		}
		path = page.NextLink
	}
	return all, nil
}

func ParseRange(v string) time.Duration {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1h":
		return time.Hour
	case "7d":
		return 7 * 24 * time.Hour
	default:
		return 24 * time.Hour
	}
}
