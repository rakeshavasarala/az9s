package resource

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/rakeshavasarala/az9s/internal/client"
	"github.com/rakeshavasarala/az9s/internal/client/arg"
	"github.com/rakeshavasarala/az9s/internal/client/arm"
	"github.com/rakeshavasarala/az9s/internal/config"
	"github.com/rakeshavasarala/az9s/internal/model"
)

type Session struct {
	Context config.Context
	Client  *client.Client
	ARG     *arg.API
	ARM     *arm.API
}

type Backend struct {
	Sessions  []Session
	Current   config.Context
	Contexts  []config.Context
	Caps      Capabilities
	All       bool
	Cloud     model.Cloud
	PinnedSub string
	PinnedRG  string
	TagFilter string
	SavedARG  map[string]string
	Views     map[string]Resource
	OnSwitch  func(id string) error
	OnFlash   func(msg string)
	OnRefresh func()
	mu        sync.Mutex
	subs      []model.Subscription
	subsAt    time.Time
	subNames  map[string]string
	armRows   map[string]ARMOverlay
}

type ARMOverlay struct {
	Power  string
	Source string
	Busy   string
}

func (b *Backend) SessionsForScope() []Session {
	if b.All {
		return b.Sessions
	}
	if len(b.Sessions) == 0 {
		return nil
	}
	return b.Sessions[:1]
}

func (b *Backend) Subscriptions(ctx context.Context) ([]model.Subscription, error) {
	b.mu.Lock()
	if time.Since(b.subsAt) < 10*time.Minute && len(b.subs) > 0 {
		out := append([]model.Subscription{}, b.subs...)
		b.mu.Unlock()
		return b.filterSubs(out), nil
	}
	b.mu.Unlock()

	var all []model.Subscription
	seen := map[string]bool{}
	for _, s := range b.SessionsForScope() {
		list, err := s.ARM.Subscriptions(ctx)
		if err != nil {
			return nil, err
		}
		for _, sub := range list {
			if seen[sub.SubscriptionID] {
				continue
			}
			if !config.MatchSubscription(sub, s.Context.Subscriptions) {
				continue
			}
			seen[sub.SubscriptionID] = true
			all = append(all, sub)
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].DisplayName < all[j].DisplayName })
	b.mu.Lock()
	b.subs = all
	b.subsAt = time.Now()
	b.subNames = map[string]string{}
	for _, sub := range all {
		b.subNames[sub.SubscriptionID] = sub.DisplayName
	}
	b.mu.Unlock()
	return b.filterSubs(all), nil
}

func (b *Backend) filterSubs(in []model.Subscription) []model.Subscription {
	if b.PinnedSub == "" {
		return in
	}
	var out []model.Subscription
	for _, s := range in {
		if s.SubscriptionID == b.PinnedSub || strings.EqualFold(s.DisplayName, b.PinnedSub) {
			out = append(out, s)
		}
	}
	return out
}

func (b *Backend) SubscriptionIDs(ctx context.Context) ([]string, error) {
	subs, err := b.Subscriptions(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(subs))
	for _, s := range subs {
		ids = append(ids, s.SubscriptionID)
	}
	return ids, nil
}

func (b *Backend) SubName(id string) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.subNames == nil {
		return id
	}
	if n := b.subNames[id]; n != "" {
		return n
	}
	return id
}

func (b *Backend) FindSub(ctx context.Context, nameOrID string) (model.Subscription, bool) {
	subs, err := b.Subscriptions(ctx)
	if err != nil {
		return model.Subscription{}, false
	}
	for _, s := range subs {
		if s.SubscriptionID == nameOrID || strings.EqualFold(s.DisplayName, nameOrID) {
			return s, true
		}
	}
	return model.Subscription{}, false
}

func (b *Backend) Query(ctx context.Context, text, skip string, scope Scope) (model.QueryResult, error) {
	ids, err := b.SubscriptionIDs(ctx)
	if err != nil {
		return model.QueryResult{}, err
	}
	if pin := scope.Get("subscription"); pin != "" {
		if sub, ok := b.FindSub(ctx, pin); ok {
			ids = []string{sub.SubscriptionID}
		} else {
			ids = []string{pin}
		}
	}
	var merged model.QueryResult
	for _, sess := range b.SessionsForScope() {
		part, err := sess.ARG.Query(ctx, arg.Query{Text: text, Subscriptions: ids, SkipToken: skip, Top: 1000})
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

func (b *Backend) Invalidate() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs = nil
	b.subsAt = time.Time{}
}

func (b *Backend) Session() Session {
	if len(b.Sessions) == 0 {
		return Session{}
	}
	return b.Sessions[0]
}

func (b *Backend) SessionForTenant(tenantID string) (Session, bool) {
	for _, s := range b.Sessions {
		if s.Context.TenantID == tenantID {
			return s, true
		}
	}
	if tenantID == "" || tenantID == b.Current.TenantID {
		if len(b.Sessions) > 0 {
			return b.Sessions[0], true
		}
	}
	return Session{}, false
}

func (b *Backend) HomeTenant(subID string) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, s := range b.subs {
		if s.SubscriptionID == subID {
			return s.TenantID
		}
	}
	return ""
}

func (b *Backend) Overlay(id string) ARMOverlay {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.armRows == nil {
		return ARMOverlay{}
	}
	return b.armRows[id]
}

func (b *Backend) SetOverlay(id string, o ARMOverlay) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.armRows == nil {
		b.armRows = map[string]ARMOverlay{}
	}
	b.armRows[id] = o
}

func (b *Backend) Flash(msg string) {
	if b.OnFlash != nil {
		b.OnFlash(msg)
	}
}

func (b *Backend) Refresh() {
	if b.OnRefresh != nil {
		b.OnRefresh()
	}
}

func (b *Backend) Lighthouse(subID string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, s := range b.subs {
		if s.SubscriptionID == subID {
			return s.Via() == "lighthouse"
		}
	}
	return false
}

func prettyJSON(v any) []byte {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return []byte("{}")
	}
	return b
}

func formatTags(v any) string {
	switch t := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, k+"="+AsString(t[k]))
		}
		return strings.Join(parts, ",")
	case map[string]string:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, k+"="+t[k])
		}
		return strings.Join(parts, ",")
	default:
		return AsString(v)
	}
}

func describeMap(title string, item map[string]any) Detail {
	keys := make([]string, 0, len(item))
	for k := range item {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	for _, k := range keys {
		if k == "tags" {
			lines = append(lines, fmt.Sprintf("%s: %s", k, formatTags(item[k])))
			continue
		}
		lines = append(lines, fmt.Sprintf("%s: %s", k, AsString(item[k])))
	}
	return Detail{Title: title, Lines: lines, Raw: prettyJSON(item)}
}

func tagFromScope(b *Backend, s Scope) string {
	if v := s.FilterValue("tag"); v != "" {
		return v
	}
	return b.TagFilter
}

func pinSub(b *Backend, s Scope) string {
	if v := s.Get("subscription"); v != "" {
		return v
	}
	return b.PinnedSub
}

func pinRG(b *Backend, s Scope) string {
	if v := s.Get("resourceGroup"); v != "" {
		return v
	}
	return b.PinnedRG
}
