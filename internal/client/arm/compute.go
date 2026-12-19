package arm

import (
	"context"
	"encoding/json"
	"strings"
)

func (a *API) VMPower(ctx context.Context, id, action string) error {
	path := strings.TrimRight(ResourcePath(id), "/") + "/" + action + "?api-version=" + ComputeAPIVersion
	_, hdr, err := a.c.PostWrite(ctx, path)
	if err != nil {
		return err
	}
	return a.c.PollAsync(ctx, hdr)
}

func (a *API) VMInstanceView(ctx context.Context, id string) (map[string]any, string, error) {
	path := strings.TrimRight(ResourcePath(id), "/") + "?$expand=instanceView&api-version=" + ComputeAPIVersion
	raw, _, err := a.c.Get(ctx, path)
	if err != nil {
		return nil, "", err
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, "", err
	}
	return obj, powerFromInstanceView(obj), nil
}

func (a *API) VMSSInstances(ctx context.Context, id string) ([]map[string]any, error) {
	path := strings.TrimRight(ResourcePath(id), "/") + "/virtualMachines?$expand=instanceView&api-version=" + ComputeAPIVersion
	raw, _, err := a.c.Get(ctx, path)
	if err != nil {
		return nil, err
	}
	var page struct {
		Value []map[string]any `json:"value"`
	}
	if err := json.Unmarshal(raw, &page); err != nil {
		return nil, err
	}
	return page.Value, nil
}

func PowerFromInstanceView(obj map[string]any) string {
	return powerFromInstanceView(obj)
}

func powerFromInstanceView(obj map[string]any) string {
	props, _ := obj["properties"].(map[string]any)
	iv, _ := props["instanceView"].(map[string]any)
	statuses, _ := iv["statuses"].([]any)
	for _, s := range statuses {
		m, _ := s.(map[string]any)
		code, _ := m["code"].(string)
		if strings.HasPrefix(code, "PowerState/") {
			return code
		}
	}
	return ""
}

func ResourcePath(id string) string {
	if strings.HasPrefix(id, "http://") || strings.HasPrefix(id, "https://") {
		if i := strings.Index(id, "/subscriptions/"); i >= 0 {
			return id[i:]
		}
	}
	if !strings.HasPrefix(id, "/") {
		return "/" + id
	}
	return id
}

func SplitResourceID(id string) (sub, rg, name string) {
	parts := strings.Split(strings.Trim(ResourcePath(id), "/"), "/")
	for i := 0; i < len(parts)-1; i++ {
		switch strings.ToLower(parts[i]) {
		case "subscriptions":
			sub = parts[i+1]
		case "resourcegroups":
			rg = parts[i+1]
		}
	}
	if len(parts) > 0 {
		name = parts[len(parts)-1]
	}
	return sub, rg, name
}
