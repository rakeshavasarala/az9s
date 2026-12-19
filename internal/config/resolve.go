package config

import (
	"fmt"
	"path"
	"strings"

	"github.com/rakeshavasarala/az9s/internal/auth"
	"github.com/rakeshavasarala/az9s/internal/model"
)

type Options struct {
	ContextID     string
	ReadOnly      bool
	View          string
	ResourceGroup string
	Subscription  string
}

type Resolved struct {
	File      File
	Contexts  []Context
	Current   Context
	AZPresent bool
	AZVersion string
	Hint      string
	All       bool
}

func Resolve(opts Options) (Resolved, error) {
	cfg, err := LoadFile(ConfigFile())
	if err != nil {
		return Resolved{}, err
	}
	res := Resolved{
		File:      cfg,
		AZPresent: auth.AZAvailable(),
	}
	if res.AZPresent {
		res.AZVersion = auth.AZVersion()
	}

	var accounts []model.Account
	if res.AZPresent {
		accounts, _ = auth.ListAccounts()
	}

	if len(cfg.AZ9s.Contexts) == 0 {
		res.Contexts = contextsFromAccounts(accounts)
	} else {
		for id, c := range cfg.AZ9s.Contexts {
			c.ID = id
			c.Source = "az9s"
			if c.Credential == "" {
				c.Credential = "cli"
			}
			fillFromAccounts(&c, accounts)
			res.Contexts = append(res.Contexts, c)
		}
	}

	want := opts.ContextID
	if want == "" {
		want = cfg.AZ9s.CurrentContext
	}
	if want == "all" {
		res.All = true
		if len(res.Contexts) > 0 {
			res.Current = res.Contexts[0]
			res.Current.ID = "all"
		}
	} else {
		if want == "" {
			want = defaultContextID(res.Contexts, accounts)
		}
		if want != "" {
			c, ok := FindContext(res.Contexts, want)
			if !ok {
				return res, fmt.Errorf("unknown context %q", want)
			}
			res.Current = c
		}
	}

	if res.Current.ID == "" {
		if !res.AZPresent && !auth.EnvReady() {
			res.Hint = "no context configured; run `az login` or add a context in " + ConfigFile()
		} else {
			res.Hint = "no Azure context; run `az login` or `az login --tenant <id>`"
		}
	}
	if opts.ReadOnly {
		res.Current.ReadOnly = true
		res.File.AZ9s.ReadOnly = true
	}
	if res.File.AZ9s.ReadOnly {
		res.Current.ReadOnly = true
	}
	if opts.View != "" {
		res.File.AZ9s.UI.DefaultView = opts.View
	}
	return res, nil
}

func contextsFromAccounts(accounts []model.Account) []Context {
	type tenant struct {
		id, user, sub, domain string
	}
	order := []string{}
	byTenant := map[string]tenant{}
	for _, a := range accounts {
		if a.TenantID == "" {
			continue
		}
		t, ok := byTenant[a.TenantID]
		if !ok {
			order = append(order, a.TenantID)
			t = tenant{id: a.TenantID, user: a.User.Name, domain: a.TenantDomain}
		}
		if a.IsDefault {
			t.sub = a.ID
			t.user = a.User.Name
		}
		if t.sub == "" {
			t.sub = a.ID
		}
		byTenant[a.TenantID] = t
	}
	out := make([]Context, 0, len(order))
	for _, id := range order {
		t := byTenant[id]
		name := t.domain
		if name == "" {
			name = id
		}
		out = append(out, Context{
			ID:                  name,
			Source:              "az",
			TenantID:            id,
			Credential:          "cli",
			User:                t.user,
			DefaultSubscription: t.sub,
		})
	}
	return out
}

func fillFromAccounts(c *Context, accounts []model.Account) {
	for _, a := range accounts {
		if a.TenantID != c.TenantID {
			continue
		}
		if c.User == "" {
			c.User = a.User.Name
		}
		if a.IsDefault && c.DefaultSubscription == "" {
			c.DefaultSubscription = a.ID
		}
		if c.DefaultSubscription == "" {
			c.DefaultSubscription = a.ID
		}
	}
}

func defaultContextID(contexts []Context, accounts []model.Account) string {
	for _, a := range accounts {
		if !a.IsDefault {
			continue
		}
		for _, c := range contexts {
			if c.TenantID == a.TenantID {
				return c.ID
			}
		}
	}
	if len(contexts) > 0 {
		return contexts[0].ID
	}
	return ""
}

func MatchSubscription(sub model.Subscription, patterns []string) bool {
	if len(patterns) == 0 {
		return true
	}
	for _, p := range patterns {
		if p == sub.SubscriptionID || p == sub.DisplayName {
			return true
		}
		if ok, _ := path.Match(p, sub.DisplayName); ok {
			return true
		}
		if ok, _ := path.Match(p, sub.SubscriptionID); ok {
			return true
		}
		if strings.EqualFold(p, sub.DisplayName) {
			return true
		}
	}
	return false
}
