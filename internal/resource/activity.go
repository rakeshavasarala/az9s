package resource

import (
	"context"
	"sort"
	"time"

	"github.com/rakeshavasarala/az9s/internal/client/arm"
	"github.com/rakeshavasarala/az9s/internal/model"
)

type activityView struct{ b *Backend }

func NewActivity(b *Backend) Resource { return &activityView{b: b} }

func (v *activityView) Meta() Meta {
	return Meta{Name: "activity", Aliases: []string{"a"}, Title: "Activity", Refresh: RefreshOnDemand}
}

func (v *activityView) Columns(wide bool) []Column {
	return visibleCols([]Column{
		col("TIME", 22, "time"),
		col("OPERATION", 36, "string"),
		col("STATUS", 12, "string"),
		col("CALLER", 28, "string"),
		col("RESOURCE", 36, "string"),
	}, wide)
}

func (v *activityView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	subs, err := v.b.Subscriptions(ctx)
	if err != nil {
		return Page{}, err
	}
	if pin := pinSub(v.b, s); pin != "" {
		if sub, ok := v.b.FindSub(ctx, pin); ok {
			subs = []model.Subscription{sub}
		}
	}
	window := arm.ParseRange(s.FilterValue("range"))
	end := time.Now().UTC()
	start := end.Add(-window)
	var events []model.ActivityEvent
	for _, sess := range v.b.SessionsForScope() {
		for _, sub := range subs {
			part, err := sess.ARM.Activity(ctx, arm.ActivityQuery{
				SubscriptionID: sub.SubscriptionID,
				ResourceGroup:  pinRG(v.b, s),
				ResourceURI:    s.Get("resource"),
				Start:          start,
				End:            end,
			})
			if err != nil {
				return Page{}, err
			}
			events = append(events, part...)
		}
	}
	sort.Slice(events, func(i, j int) bool { return events[i].EventTimestamp > events[j].EventTimestamp })
	rows := make([]Row, 0, len(events))
	for _, ev := range events {
		resource := ev.ResourceID
		if resource == "" {
			resource = ev.ResourceGroupName
		}
		rows = append(rows, Row{
			Key:    ev.ID,
			Cells:  []string{ev.EventTimestamp, ev.OperationName.String(), ev.Status.String(), ev.Caller, resource},
			Sort:   []any{ev.EventTimestamp, ev.OperationName.String(), ev.Status.String(), ev.Caller, resource},
			Object: ev,
		})
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}

func (v *activityView) Describe(ctx context.Context, r Row) (Detail, error) {
	ev, _ := r.Object.(model.ActivityEvent)
	if ev.Raw != nil {
		return describeMap(r.Key, ev.Raw), nil
	}
	return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
}
func (v *activityView) Raw(ctx context.Context, r Row) ([]byte, error) {
	return prettyJSON(r.Object), nil
}
func (v *activityView) Actions(r Row, caps Capabilities) []Action {
	return []Action{
		{Binding: "d", Name: "describe"},
		{Binding: "y", Name: "yaml/json"},
		{Binding: "o", Name: "portal"},
	}
}
func (v *activityView) Child(r Row) (string, Scope, bool) {
	return "describe", AZScope(map[string]string{"resource": r.Key}), true
}
