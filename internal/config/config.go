package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	tui "github.com/rakeshavasarala/tui9s/config"
	"gopkg.in/yaml.v3"
)

type File struct {
	AZ9s       Settings          `yaml:"az9s"`
	Aliases    map[string]string `yaml:"aliases"`
	Favourites map[string]string `yaml:"favourites"`
	ARG        map[string]string `yaml:"arg"`
}

type Settings struct {
	CurrentContext string             `yaml:"currentContext"`
	RefreshRate    tui.Duration       `yaml:"refreshRate"`
	ReadOnly       bool               `yaml:"readOnly"`
	Cloud          string             `yaml:"cloud"`
	LogFile        string             `yaml:"logFile"`
	LogLevel       string             `yaml:"logLevel"`
	Skin           string             `yaml:"skin"`
	UI             UISettings         `yaml:"ui"`
	Contexts       map[string]Context `yaml:"contexts"`
}

type UISettings struct {
	Headless    bool   `yaml:"headless"`
	Crumbsless  bool   `yaml:"crumbsless"`
	DefaultView string `yaml:"defaultView"`
}

type Context struct {
	ID                   string   `yaml:"-" json:"id"`
	Source               string   `yaml:"-" json:"source"`
	TenantID             string   `yaml:"tenantId" json:"tenantId"`
	Credential           string   `yaml:"credential" json:"credential"`
	Subscriptions        []string `yaml:"subscriptions" json:"subscriptions"`
	DefaultResourceGroup string   `yaml:"defaultResourceGroup" json:"defaultResourceGroup"`
	ReadOnly             bool     `yaml:"readOnly" json:"readOnly"`
	ProxyURL             string   `yaml:"proxyURL" json:"proxyURL"`
	CAFile               string   `yaml:"caFile" json:"caFile"`
	User                 string   `yaml:"-" json:"user"`
	DefaultSubscription  string   `yaml:"-" json:"defaultSubscription"`
	SignedIn             string   `yaml:"-" json:"signedIn"`
}

func DefaultFile() File {
	return File{
		AZ9s: Settings{
			RefreshRate: tui.Duration{Duration: 30 * time.Second},
			Cloud:       "AzureCloud",
			LogFile:     DefaultLogFile(),
			LogLevel:    "info",
			Skin:        "default",
			UI:          UISettings{DefaultView: "res"},
			Contexts:    map[string]Context{},
		},
		Aliases:    map[string]string{},
		Favourites: map[string]string{},
		ARG:        map[string]string{},
	}
}

func LoadFile(path string) (File, error) {
	cfg := DefaultFile()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, err
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parse %s: %w", path, err)
	}
	if cfg.AZ9s.RefreshRate.Duration == 0 {
		cfg.AZ9s.RefreshRate.Duration = 30 * time.Second
	}
	if cfg.AZ9s.Cloud == "" {
		cfg.AZ9s.Cloud = "AzureCloud"
	}
	if cfg.AZ9s.LogFile == "" {
		cfg.AZ9s.LogFile = DefaultLogFile()
	} else {
		cfg.AZ9s.LogFile = expandHome(cfg.AZ9s.LogFile)
	}
	if cfg.AZ9s.LogLevel == "" {
		cfg.AZ9s.LogLevel = "info"
	}
	if cfg.AZ9s.Skin == "" {
		cfg.AZ9s.Skin = "default"
	}
	if cfg.AZ9s.UI.DefaultView == "" {
		cfg.AZ9s.UI.DefaultView = "res"
	}
	if cfg.AZ9s.Contexts == nil {
		cfg.AZ9s.Contexts = map[string]Context{}
	}
	if cfg.Aliases == nil {
		cfg.Aliases = map[string]string{}
	}
	if cfg.Favourites == nil {
		cfg.Favourites = map[string]string{}
	}
	if cfg.ARG == nil {
		cfg.ARG = map[string]string{}
	}
	for id, ctx := range cfg.AZ9s.Contexts {
		ctx.ID = id
		ctx.Source = "az9s"
		ctx.CAFile = expandHome(ctx.CAFile)
		if ctx.Credential == "" {
			ctx.Credential = "cli"
		}
		cfg.AZ9s.Contexts[id] = ctx
	}
	return cfg, nil
}

func SaveFile(path string, cfg File) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func FindContext(contexts []Context, id string) (Context, bool) {
	for _, c := range contexts {
		if c.ID == id {
			return c, true
		}
	}
	return Context{}, false
}
