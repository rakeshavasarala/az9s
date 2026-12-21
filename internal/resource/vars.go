package resource

import (
	"strings"

	"github.com/rakeshavasarala/az9s/internal/model"
)

func subVars(b *Backend, s Scope, r *Row) (id, name string) {
	if v := s.Get("subscription"); v != "" {
		id = v
		if b != nil {
			name = b.SubName(v)
		}
		if name == "" {
			name = v
		}
		return id, name
	}
	if b != nil && b.PinnedSub != "" {
		id = b.PinnedSub
		name = b.SubName(id)
		if name == "" {
			name = id
		}
		return id, name
	}
	if r == nil {
		return "", ""
	}
	if sub, ok := r.Object.(model.Subscription); ok {
		return sub.SubscriptionID, sub.DisplayName
	}
	item := itemMap(*r)
	if item != nil {
		id = AsString(item["subscriptionId"])
		name = AsString(item["subscriptionName"])
		if name == "" && b != nil {
			name = b.SubName(id)
		}
	}
	if id == "" && s.Get("subscription") == "" && r.Key != "" && !strings.Contains(r.Key, "/") {
		id = r.Key
	}
	return id, name
}

func rgVar(s Scope, r *Row) string {
	if v := s.Get("resourceGroup"); v != "" {
		return v
	}
	if r == nil {
		return ""
	}
	item := itemMap(*r)
	if item != nil {
		if n := AsString(item["resourceGroup"]); n != "" {
			return n
		}
		if n := AsString(item["name"]); n != "" && strings.Contains(strings.ToLower(AsString(item["type"])), "resourcegroups") {
			return n
		}
	}
	return ""
}

func resourceVars(b *Backend, s Scope, r *Row) map[string]string {
	id, name := subVars(b, s, r)
	out := map[string]string{
		"SUBSCRIPTION_ID": id,
		"SUBSCRIPTION":    name,
		"RESOURCE_GROUP":  rgVar(s, r),
		"NAME":            "",
		"RESOURCE_ID":     "",
		"TYPE":            "",
		"LOCATION":        "",
	}
	if r == nil {
		return out
	}
	out["RESOURCE_ID"] = r.Key
	out["NAME"] = rowName(*r)
	item := itemMap(*r)
	if item != nil {
		out["TYPE"] = AsString(item["type"])
		out["LOCATION"] = AsString(item["location"])
		if out["RESOURCE_GROUP"] == "" {
			out["RESOURCE_GROUP"] = AsString(item["resourceGroup"])
		}
	}
	if out["NAME"] == "" && len(r.Cells) > 0 {
		out["NAME"] = r.Cells[0]
	}
	return out
}

func (v *subView) VarNames() []string { return []string{"SUBSCRIPTION_ID", "SUBSCRIPTION"} }
func (v *subView) Vars(s Scope, r *Row) map[string]string {
	id, name := subVars(v.b, s, r)
	if r != nil {
		if sub, ok := r.Object.(model.Subscription); ok {
			id, name = sub.SubscriptionID, sub.DisplayName
		}
	}
	return map[string]string{"SUBSCRIPTION_ID": id, "SUBSCRIPTION": name}
}

func (v *rgView) VarNames() []string {
	return []string{"SUBSCRIPTION_ID", "SUBSCRIPTION", "RESOURCE_GROUP"}
}
func (v *rgView) ScopeVarNames() []string {
	return []string{"SUBSCRIPTION_ID", "SUBSCRIPTION"}
}
func (v *rgView) Vars(s Scope, r *Row) map[string]string {
	id, name := subVars(v.b, s, r)
	rg := ""
	if r != nil {
		rg = rowName(*r)
	}
	if rg == "" {
		rg = s.Get("resourceGroup")
	}
	return map[string]string{"SUBSCRIPTION_ID": id, "SUBSCRIPTION": name, "RESOURCE_GROUP": rg}
}

func (v *resView) VarNames() []string {
	return []string{"SUBSCRIPTION_ID", "SUBSCRIPTION", "RESOURCE_GROUP", "NAME", "RESOURCE_ID", "TYPE", "LOCATION"}
}
func (v *resView) ScopeVarNames() []string { return []string{"SUBSCRIPTION_ID", "SUBSCRIPTION"} }
func (v *resView) Vars(s Scope, r *Row) map[string]string {
	return resourceVars(v.b, s, r)
}

func (v *vmView) VarNames() []string {
	return []string{"SUBSCRIPTION_ID", "SUBSCRIPTION", "RESOURCE_GROUP", "NAME", "RESOURCE_ID", "TYPE", "LOCATION"}
}
func (v *vmView) ScopeVarNames() []string { return []string{"SUBSCRIPTION_ID", "SUBSCRIPTION"} }
func (v *vmView) Vars(s Scope, r *Row) map[string]string {
	return resourceVars(v.b, s, r)
}

func (v *vmssView) VarNames() []string {
	return []string{"SUBSCRIPTION_ID", "SUBSCRIPTION", "RESOURCE_GROUP", "NAME", "RESOURCE_ID", "TYPE", "LOCATION"}
}
func (v *vmssView) ScopeVarNames() []string { return []string{"SUBSCRIPTION_ID", "SUBSCRIPTION"} }
func (v *vmssView) Vars(s Scope, r *Row) map[string]string {
	return resourceVars(v.b, s, r)
}

func (v *aksView) VarNames() []string {
	return []string{"SUBSCRIPTION_ID", "SUBSCRIPTION", "RESOURCE_GROUP", "NAME", "RESOURCE_ID", "TYPE", "LOCATION"}
}
func (v *aksView) ScopeVarNames() []string { return []string{"SUBSCRIPTION_ID", "SUBSCRIPTION"} }
func (v *aksView) Vars(s Scope, r *Row) map[string]string {
	return resourceVars(v.b, s, r)
}

func (v *acrView) VarNames() []string {
	return []string{"SUBSCRIPTION_ID", "SUBSCRIPTION", "RESOURCE_GROUP", "NAME", "RESOURCE_ID", "TYPE", "LOCATION"}
}
func (v *acrView) ScopeVarNames() []string { return []string{"SUBSCRIPTION_ID", "SUBSCRIPTION"} }
func (v *acrView) Vars(s Scope, r *Row) map[string]string {
	return resourceVars(v.b, s, r)
}

func (v *aksPoolView) VarNames() []string {
	return []string{"SUBSCRIPTION_ID", "SUBSCRIPTION", "RESOURCE_GROUP", "CLUSTER", "NODE_POOL"}
}
func (v *aksPoolView) ScopeVarNames() []string {
	return []string{"SUBSCRIPTION_ID", "SUBSCRIPTION", "RESOURCE_GROUP", "CLUSTER"}
}
func (v *aksPoolView) Vars(s Scope, r *Row) map[string]string {
	id, name := subVars(v.b, s, r)
	cluster := s.Get("resource")
	if i := strings.LastIndex(cluster, "/"); i >= 0 {
		cluster = cluster[i+1:]
	}
	pool := ""
	if r != nil {
		pool = r.Key
	}
	return map[string]string{
		"SUBSCRIPTION_ID": id, "SUBSCRIPTION": name, "RESOURCE_GROUP": s.Get("resourceGroup"),
		"CLUSTER": cluster, "NODE_POOL": pool,
	}
}

func (v *acrRepoView) VarNames() []string {
	return []string{"SUBSCRIPTION_ID", "SUBSCRIPTION", "RESOURCE_GROUP", "REGISTRY", "REPOSITORY"}
}
func (v *acrRepoView) ScopeVarNames() []string {
	return []string{"SUBSCRIPTION_ID", "SUBSCRIPTION", "RESOURCE_GROUP", "REGISTRY"}
}
func (v *acrRepoView) Vars(s Scope, r *Row) map[string]string {
	id, name := subVars(v.b, s, r)
	repo := ""
	if r != nil {
		repo = r.Key
	}
	return map[string]string{
		"SUBSCRIPTION_ID": id, "SUBSCRIPTION": name, "RESOURCE_GROUP": s.Get("resourceGroup"),
		"REGISTRY": s.Get("registry"), "REPOSITORY": repo,
	}
}

func (v *acrTagView) VarNames() []string {
	return []string{"SUBSCRIPTION_ID", "SUBSCRIPTION", "RESOURCE_GROUP", "REGISTRY", "REPOSITORY", "TAG", "DIGEST"}
}
func (v *acrTagView) ScopeVarNames() []string {
	return []string{"SUBSCRIPTION_ID", "SUBSCRIPTION", "RESOURCE_GROUP", "REGISTRY", "REPOSITORY"}
}
func (v *acrTagView) Vars(s Scope, r *Row) map[string]string {
	id, name := subVars(v.b, s, r)
	tag, digest := "", ""
	if r != nil {
		tag = r.Key
		if item := itemMap(*r); item != nil {
			digest = AsString(item["digest"])
		}
	}
	return map[string]string{
		"SUBSCRIPTION_ID": id, "SUBSCRIPTION": name, "RESOURCE_GROUP": s.Get("resourceGroup"),
		"REGISTRY": s.Get("registry"), "REPOSITORY": s.Get("repository"), "TAG": tag, "DIGEST": digest,
	}
}
