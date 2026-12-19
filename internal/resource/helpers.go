package resource

import (
	"fmt"
	"strings"
)

func itemMap(r Row) map[string]any {
	item, _ := r.Object.(map[string]any)
	return item
}

func rowName(r Row) string {
	if item := itemMap(r); item != nil {
		if n := AsString(item["name"]); n != "" {
			return n
		}
	}
	if i := strings.LastIndex(r.Key, "/"); i >= 0 && i+1 < len(r.Key) {
		return r.Key[i+1:]
	}
	return r.Key
}

func powerLabel(code string) string {
	code = strings.TrimSpace(code)
	code = strings.TrimPrefix(code, "PowerState/")
	if code == "" {
		return ""
	}
	return code
}

func joinAny(v any) string {
	switch t := v.(type) {
	case []any:
		parts := make([]string, 0, len(t))
		for _, x := range t {
			if s := AsString(x); s != "" {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, ",")
	case []string:
		return strings.Join(t, ",")
	default:
		return AsString(v)
	}
}

func boolLabel(v any) string {
	switch t := v.(type) {
	case bool:
		if t {
			return "true"
		}
		return "false"
	default:
		s := strings.ToLower(AsString(v))
		if s == "" {
			return "false"
		}
		return s
	}
}

func commonActions() []Action {
	return []Action{
		{Binding: "d", Name: "describe"},
		{Binding: "y", Name: "yaml/json"},
		{Binding: "o", Name: "portal"},
		{Binding: "u", Name: "url"},
		{Binding: "a", Name: "activity"},
	}
}

func applyPower(b *Backend, id, power string) string {
	o := b.Overlay(id)
	if o.Busy != "" {
		return o.Busy
	}
	if o.Power != "" {
		if o.Source != "" {
			return powerLabel(o.Power) + " " + o.Source
		}
		return powerLabel(o.Power)
	}
	return powerLabel(power)
}

func formatSize(n int64) string {
	if n <= 0 {
		return ""
	}
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	if n < 1024*1024 {
		return fmt.Sprintf("%.1f KiB", float64(n)/1024)
	}
	return fmt.Sprintf("%.1f MiB", float64(n)/(1024*1024))
}

func asSlice(v any) []any {
	s, _ := v.([]any)
	return s
}

func asMap(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}
