package app

import (
	"context"
	"encoding/base64"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/gdamore/tcell/v2"
	"github.com/rakeshavasarala/az9s/internal/auth"
	"github.com/rakeshavasarala/az9s/internal/client"
	"github.com/rakeshavasarala/az9s/internal/client/arg"
	"github.com/rakeshavasarala/az9s/internal/client/arm"
	"github.com/rakeshavasarala/az9s/internal/config"
	"github.com/rakeshavasarala/az9s/internal/model"
	"github.com/rakeshavasarala/az9s/internal/plugins"
	"github.com/rakeshavasarala/az9s/internal/resource"
	tuiapp "github.com/rakeshavasarala/tui9s/app"
	tuicfg "github.com/rakeshavasarala/tui9s/config"
	tuiplugin "github.com/rakeshavasarala/tui9s/plugin"
	tuires "github.com/rakeshavasarala/tui9s/resource"
	"github.com/rakeshavasarala/tui9s/ui"
	"github.com/rivo/tview"
)

type App struct {
	core     *tuiapp.App
	tv       *tview.Application
	cfg      config.Resolved
	backend  *resource.Backend
	registry map[string]resource.Resource
	logger   interface{ Close() error }
	readOnly bool
	throttle bool
	user     string
}

type azHost struct {
	app *App
	tuiapp.BaseHost
}

func New(cfg config.Resolved) (*App, error) {
	logger, closer, err := setupLogger(cfg.File.AZ9s.LogFile, cfg.File.AZ9s.LogLevel)
	if err != nil {
		return nil, err
	}
	if cfg.AZVersion != "" {
		logger.Info("az version", "version", cfg.AZVersion)
	}
	slog.SetDefault(logger)
	a := &App{
		cfg:      cfg,
		logger:   closer,
		readOnly: cfg.Current.ReadOnly || cfg.File.AZ9s.ReadOnly,
		user:     cfg.Current.User,
	}
	if err := a.connect(cfg); err != nil && cfg.Current.ID != "" {
		a.coreFlash(err.Error())
	}
	host := &azHost{app: a}
	host.IsReady = a.backend != nil
	paths := tuicfg.NewPaths("az9s")
	start := cfg.File.AZ9s.UI.DefaultView
	if cfg.Current.ID == "" {
		start = "ctx"
	}
	core, err := tuiapp.New(tuiapp.Options{
		Name:        "az9s",
		Skin:        tuicfg.LoadSkin(paths, cfg.File.AZ9s.Skin),
		Hotkeys:     tuicfg.LoadHotkeys(paths),
		ReadOnly:    a.readOnly,
		Refresh:     cfg.File.AZ9s.RefreshRate.Duration,
		Headless:    cfg.File.AZ9s.UI.Headless,
		Crumbsless:  cfg.File.AZ9s.UI.Crumbsless,
		DefaultView: start,
		StartScope:  a.startScope(),
		LogFile:     cfg.File.AZ9s.LogFile,
		Host:        host,
	})
	if err != nil {
		return nil, err
	}
	a.core = core
	a.tv = core.Application()
	a.attachFlash()
	if a.backend == nil && cfg.Hint != "" {
		core.SetFlash(cfg.Hint)
	}
	return a, nil
}

func (a *App) attachFlash() {
	if a.backend == nil {
		return
	}
	a.backend.OnFlash = func(msg string) {
		if a.tv == nil || a.core == nil {
			return
		}
		a.tv.QueueUpdateDraw(func() { a.core.Flashf("%s", msg) })
	}
	a.backend.OnRefresh = func() {
		if a.tv == nil || a.core == nil {
			return
		}
		a.tv.QueueUpdateDraw(func() { a.core.Reload(true) })
	}
}

func (a *App) startScope() tuires.Scope {
	s := resource.AZScope(map[string]string{})
	if a.cfg.Current.TenantID != "" {
		s = s.With("tenant", a.cfg.Current.TenantID)
	}
	if a.cfg.Current.DefaultResourceGroup != "" {
		s = s.With("resourceGroup", a.cfg.Current.DefaultResourceGroup)
	}
	return s
}

func (a *App) Run() error { return a.core.Run() }

func (a *App) runCommand(text string) { a.core.RunCommand(text) }

func (a *App) backendPinSub(v string) {
	if a.backend != nil {
		a.backend.PinnedSub = v
	}
}

func (a *App) backendPinRG(v string) {
	if a.backend != nil {
		a.backend.PinnedRG = v
	}
}

func (a *App) coreFlash(msg string) {
	if a.core != nil {
		a.core.SetFlash(msg)
	}
}

func (a *App) connect(cfg config.Resolved) error {
	if cfg.Current.ID == "" && !cfg.All {
		return nil
	}
	cloud := model.CloudByName(cfg.File.AZ9s.Cloud)
	endpoint := cloud.ARMEndpoint
	if v := os.Getenv("AZ9S_ARM_ENDPOINT"); v != "" {
		endpoint = v
	}
	allowed := auth.AllowedTenants(tenantIDs(cfg.Contexts))
	contexts := cfg.Contexts
	if !cfg.All {
		contexts = []config.Context{cfg.Current}
	}
	backend := &resource.Backend{
		Current:  cfg.Current,
		Contexts: cfg.Contexts,
		All:      cfg.All,
		Cloud:    cloud,
		SavedARG: cfg.File.ARG,
		Caps: resource.Capabilities{
			User:          cfg.Current.User,
			ReadOnly:      a.readOnly,
			WritesEnabled: !a.readOnly,
		},
	}
	for i, ctxCfg := range contexts {
		cred, err := credentialFor(ctxCfg, allowed)
		if err != nil {
			return err
		}
		cli := client.New(cred, client.Options{
			Endpoint: endpoint,
			TenantID: ctxCfg.TenantID,
			ReadOnly: a.readOnly,
			OnQuota: func(q client.Quota) {
				a.throttle = q.Low
			},
		})
		if probeSignIn(cli) {
			ctxCfg.SignedIn = "yes"
		} else {
			ctxCfg.SignedIn = "no"
		}
		contexts[i] = ctxCfg
		backend.Sessions = append(backend.Sessions, resource.Session{
			Context: ctxCfg,
			Client:  cli,
			ARG:     arg.New(cli),
			ARM:     arm.New(cli),
		})
	}
	if !cfg.All {
		for i, c := range backend.Contexts {
			if c.ID == cfg.Current.ID && len(contexts) > 0 {
				backend.Contexts[i].SignedIn = contexts[0].SignedIn
			}
		}
	} else {
		backend.Contexts = contexts
	}
	a.backend = backend
	a.registry = resource.Registry(backend)
	backend.Views = a.registry
	a.attachFlash()
	return nil
}

func credentialFor(ctx config.Context, allowed []string) (azcore.TokenCredential, error) {
	if tok := os.Getenv("AZ9S_TOKEN"); tok != "" {
		return client.StaticCredential{Token: tok}, nil
	}
	return auth.Credential(ctx.Credential, ctx.TenantID, allowed)
}

func tenantIDs(contexts []config.Context) []string {
	out := make([]string, 0, len(contexts))
	for _, c := range contexts {
		out = append(out, c.TenantID)
	}
	return out
}

func probeSignIn(cli *client.Client) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	_, _, err := cli.Get(ctx, "/subscriptions?api-version="+arm.SubscriptionsAPIVersion)
	return err == nil
}

func (h *azHost) Header() ui.HeaderInfo { return h }

func (h *azHost) HeaderText(readOnly bool) string {
	a := h.app
	ro := ""
	if readOnly {
		ro = " [red]RO[-]"
	}
	th := ""
	if a.throttle {
		th = " [yellow]THROTTLE[-]"
	}
	lh := ""
	sub := ""
	rg := ""
	if a.backend != nil {
		if a.backend.PinnedSub != "" {
			sub = " ─ sub: " + a.backend.PinnedSub
			if a.backend.Lighthouse(a.backend.PinnedSub) {
				lh = " [yellow]LH[-]"
			}
		}
		if a.backend.PinnedRG != "" {
			rg = " ─ rg: " + a.backend.PinnedRG
		}
	}
	user := a.user
	if user == "" {
		user = a.cfg.Current.User
	}
	ctxID := a.cfg.Current.ID
	if a.cfg.All {
		ctxID = "all"
	}
	return fmt.Sprintf("[aqua]az9s[-] ─ ctx: %s ─ user: %s%s%s%s%s%s  <?>help",
		ctxID, user, sub, rg, lh, th, ro)
}

func (h *azHost) Views() map[string]tuires.Resource {
	out := map[string]tuires.Resource{}
	for k, v := range h.app.registry {
		out[k] = v
	}
	return out
}

func (h *azHost) Caps() tuires.Capabilities {
	if h.app.backend == nil {
		return tuires.Capabilities{ReadOnly: h.app.readOnly, WritesEnabled: !h.app.readOnly}
	}
	return h.app.backend.Caps
}

func (h *azHost) Aliases() map[string]string { return h.app.cfg.File.Aliases }
func (h *azHost) Favourites() map[string]string {
	return h.app.cfg.File.Favourites
}
func (h *azHost) Ready() bool { return h.app.backend != nil }
func (h *azHost) Hint() string {
	if h.app.cfg.Hint != "" {
		return h.app.cfg.Hint
	}
	return "no context; use :ctx or az login"
}
func (h *azHost) UserMessage(err error) string { return client.UserMessage(err) }
func (h *azHost) ContextID() string            { return h.app.cfg.Current.ID }

func (h *azHost) FillScope(s tuires.Scope) tuires.Scope {
	if h.app.cfg.Current.TenantID != "" {
		s = s.With("tenant", h.app.cfg.Current.TenantID)
	}
	if h.app.backend != nil {
		if s.Get("subscription") == "" && h.app.backend.PinnedSub != "" {
			s = s.With("subscription", h.app.backend.PinnedSub)
		}
		if s.Get("resourceGroup") == "" && h.app.backend.PinnedRG != "" {
			s = s.With("resourceGroup", h.app.backend.PinnedRG)
		}
		if tag := h.app.backend.TagFilter; tag != "" {
			s = s.WithFilter("tag", tag)
		}
	}
	return s
}

func (h *azHost) InheritScope(parent, child tuires.Scope) tuires.Scope {
	out := child.Clone()
	for _, level := range []string{"tenant", "subscription", "resourceGroup", "resource", "loginServer", "registry", "repository", "orchestration"} {
		if out.Get(level) == "" && parent.Get(level) != "" {
			out = out.With(level, parent.Get(level))
		}
	}
	return out
}

func (h *azHost) TitleScope(s tuires.Scope) string {
	if s.Get("resourceGroup") != "" {
		return s.Get("resourceGroup")
	}
	if s.Get("subscription") != "" {
		return s.Get("subscription")
	}
	return ""
}

func (h *azHost) Crumbs(stack []tuiapp.Frame) string {
	if len(stack) == 0 {
		return ""
	}
	f := stack[len(stack)-1]
	p := "<" + f.View + ">"
	if f.Scope.Get("subscription") != "" {
		p += " > " + f.Scope.Get("subscription")
	}
	if f.Scope.Get("resourceGroup") != "" {
		p += " > " + f.Scope.Get("resourceGroup")
	}
	if f.Scope.Get("resource") != "" {
		p += " > " + f.Scope.Get("resource")
	}
	return p
}

func (h *azHost) Columns(view string, page tuires.Page, wide bool, res tuires.Resource) []tuires.Column {
	if view == "arg" {
		return resource.ARGColumns(page)
	}
	if res == nil {
		return nil
	}
	return res.Columns(wide)
}

func (h *azHost) Completions() []string {
	return []string{"q", "quit", "ctx", "sub", "rg", "res", "arg", "activity", "vm", "vmss", "aks", "acr"}
}

func (h *azHost) HandleCommand(core *tuiapp.App, cmd string, fields []string, raw string) bool {
	a := h.app
	switch cmd {
	case "ctx":
		if len(fields) > 1 {
			a.switchContext(fields[1])
			return true
		}
		core.Push("ctx", tuires.Scope{}, "ctx")
		return true
	case "sub":
		if a.backend == nil {
			return true
		}
		if len(fields) > 1 {
			if fields[1] == "all" {
				a.backend.PinnedSub = ""
				core.Flashf("subscription pin cleared")
			} else {
				a.backend.PinnedSub = fields[1]
				core.Flashf("subscription %s", fields[1])
			}
			core.Reload(true)
			return true
		}
		core.Reset("sub", tuires.Scope{}, "sub")
		return true
	case "rg":
		if a.backend == nil {
			return true
		}
		if len(fields) > 1 {
			if fields[1] == "all" {
				a.backend.PinnedRG = ""
				core.Flashf("resource group pin cleared")
			} else {
				a.backend.PinnedRG = fields[1]
				core.Flashf("resource group %s", fields[1])
			}
			core.Reload(true)
			return true
		}
		core.Reset("rg", tuires.Scope{}, "rg")
		return true
	case "arg":
		query := strings.TrimSpace(strings.TrimPrefix(raw, "arg"))
		core.Push("arg", resource.AZScope(map[string]string{"query": query}), "arg")
		return true
	case "res":
		scope := tuires.Scope{}
		if len(fields) > 1 {
			scope = scope.With("type", fields[1])
		}
		core.Reset("res", scope, "res")
		return true
	case "activity", "a":
		scope := tuires.Scope{}
		if len(fields) > 1 {
			scope = scope.WithFilter("range", fields[1])
		}
		core.Push("activity", scope, "activity")
		return true
	}
	res, ok := a.registry[cmd]
	if !ok {
		return false
	}
	core.Reset(res.Meta().Name, tuires.Scope{}, res.Meta().Name)
	return true
}

func (h *azHost) HandleKey(core *tuiapp.App, ev *tcell.EventKey) bool {
	if ev.Key() == tcell.KeyCtrlP {
		h.app.openPowerMenu()
		return true
	}
	return false
}

func (h *azHost) ConfirmNeed(view string, scope tuires.Scope, act tuires.Action, targets int) string {
	if targets > 1 {
		return fmt.Sprintf("%d", targets)
	}
	if act.Confirm != tuires.ConfirmType {
		return ""
	}
	row, ok := h.app.core.Table().SelectedRow()
	if !ok {
		return ""
	}
	if item, ok := row.Object.(map[string]any); ok {
		if n := resource.AsString(item["name"]); n != "" {
			return n
		}
	}
	if i := strings.LastIndex(row.Key, "/"); i >= 0 && i+1 < len(row.Key) {
		return row.Key[i+1:]
	}
	return row.Key
}

func (h *azHost) HandleBinding(core *tuiapp.App, binding string, row tuires.Row) bool {
	a := h.app
	switch binding {
	case "o":
		a.openPortal(row)
		return true
	case "u":
		if a.core.Current().View == "acrrepo" || a.core.Current().View == "acrtag" {
			a.copyPullRef(row)
			return true
		}
		a.copyURL(row)
		return true
	case "a":
		a.openActivity(row)
		return true
	case "s":
		if a.core.Current().View == "aks" {
			a.openK9s(row)
			return true
		}
		a.saveARG()
		return true
	}
	return false
}

func (h *azHost) HandleDrill(core *tuiapp.App, frame tuiapp.Frame, row tuires.Row) bool {
	if frame.View == "ctx" {
		h.app.switchContext(row.Key)
		return true
	}
	return false
}

func (h *azHost) HandleFavourite(core *tuiapp.App, n string) bool {
	a := h.app
	if q, ok := a.cfg.File.Favourites[n]; ok {
		core.RunCommand(q)
		return true
	}
	if q, ok := a.cfg.File.ARG[n]; ok {
		core.RunCommand("arg " + q)
		return true
	}
	return false
}

func (h *azHost) Offline(core *tuiapp.App, view string) bool {
	a := h.app
	if a.backend != nil {
		return false
	}
	if view == "ctx" {
		rows := make([]resource.Row, 0, len(a.cfg.Contexts))
		for _, c := range a.cfg.Contexts {
			ro := "no"
			if c.ReadOnly {
				ro = "yes"
			}
			rows = append(rows, resource.Row{
				Key:   c.ID,
				Cells: []string{c.ID, c.TenantID, c.Credential, "all", ro, "unknown"},
				Sort:  []any{c.ID, c.TenantID, c.Credential, "all", ro, "unknown"},
			})
		}
		core.Table().SetData([]resource.Column{
			{Name: "NAME"}, {Name: "TENANT ID"}, {Name: "CREDENTIAL"}, {Name: "SUBS"}, {Name: "READONLY"}, {Name: "SIGNED IN"},
		}, rows, "")
		core.RenderChrome()
		return true
	}
	return false
}

func (h *azHost) CellStyle(text string) tcell.Color {
	if strings.EqualFold(text, "lighthouse") {
		return tcell.ColorYellow
	}
	return tcell.ColorDefault
}

func (h *azHost) PluginDefaults() []byte { return plugins.Defaults() }
func (h *azHost) PluginEnv() (map[string]string, error) {
	sub := ""
	if h.app.backend != nil {
		sub = h.app.backend.PinnedSub
	}
	if sub == "" {
		sub = h.app.cfg.Current.DefaultSubscription
	}
	return plugins.Env(h.app.cfg.Current, sub)
}
func (h *azHost) ReservedChords() []string { return plugins.Reserved() }
func (h *azHost) AuditPlugin(e tuiplugin.PluginAuditEntry) {
	plugins.Audit(e)
}
func (h *azHost) AppVarNames() []string { return plugins.AppVarNames() }
func (h *azHost) AppVars() map[string]string {
	return plugins.AppVars(h.app.cfg.Current)
}

func (a *App) switchContext(id string) {
	if id == "all" {
		a.cfg.All = true
		a.cfg.Current.ID = "all"
		if a.backend != nil {
			a.backend.Invalidate()
		}
		a.core.DAO().DropAll()
		if err := a.connect(a.cfg); err != nil {
			a.core.Flashf("%v", err)
			return
		}
		a.core.Reset(a.cfg.File.AZ9s.UI.DefaultView, a.startScope(), a.cfg.File.AZ9s.UI.DefaultView)
		return
	}
	ctx, ok := config.FindContext(a.cfg.Contexts, id)
	if !ok {
		a.core.Flashf("unknown context %s", id)
		return
	}
	a.cfg.All = false
	a.cfg.Current = ctx
	a.user = ctx.User
	a.readOnly = ctx.ReadOnly || a.cfg.File.AZ9s.ReadOnly
	a.core.SetReadOnly(a.readOnly)
	a.core.DAO().DropAll()
	if err := a.connect(a.cfg); err != nil {
		a.core.Flashf("%v", err)
		return
	}
	start := a.cfg.File.AZ9s.UI.DefaultView
	a.core.Reset(start, a.startScope(), start)
}

func (a *App) openActivity(row resource.Row) {
	scope := a.core.Current().Scope.Clone()
	switch a.core.Current().View {
	case "sub":
		scope = scope.With("subscription", row.Key)
	case "rg":
		item, _ := row.Object.(map[string]any)
		scope = scope.With("subscription", resourceAsString(item["subscriptionId"]))
		scope = scope.With("resourceGroup", resourceAsString(item["name"]))
	case "res", "arg", "vm", "vmss", "aks", "acr", "vmssinst":
		item, _ := row.Object.(map[string]any)
		scope = scope.With("subscription", resourceAsString(item["subscriptionId"]))
		scope = scope.With("resourceGroup", resourceAsString(item["resourceGroup"]))
		id := resourceAsString(item["id"])
		if id == "" {
			id = row.Key
		}
		scope = scope.With("resource", id)
	}
	a.core.Push("activity", scope, "activity")
}

func resourceAsString(v any) string { return resource.AsString(v) }

func (a *App) portalTarget(row resource.Row) (tenant, id string) {
	tenant = a.cfg.Current.TenantID
	view := a.core.Current().View
	switch view {
	case "sub":
		if sub, ok := row.Object.(model.Subscription); ok {
			if sub.Via() == "lighthouse" {
				tenant = a.cfg.Current.TenantID
			} else if sub.TenantID != "" {
				tenant = sub.TenantID
			}
			return tenant, SubscriptionPortalID(sub.SubscriptionID)
		}
		return tenant, SubscriptionPortalID(row.Key)
	case "rg", "res", "arg", "vm", "vmss", "aks", "acr", "vmdisk", "vmssinst":
		item, _ := row.Object.(map[string]any)
		id = resourceAsString(item["id"])
		if id == "" {
			id = row.Key
		}
		subID := resourceAsString(item["subscriptionId"])
		if a.backend != nil && a.backend.Lighthouse(subID) {
			tenant = a.cfg.Current.TenantID
		}
		return tenant, id
	case "activity":
		ev, _ := row.Object.(model.ActivityEvent)
		if ev.ResourceID != "" {
			return tenant, ev.ResourceID
		}
		return tenant, row.Key
	default:
		if strings.HasPrefix(row.Key, "/") {
			return tenant, row.Key
		}
		return tenant, ""
	}
}

func (a *App) openPortal(row resource.Row) {
	tenant, id := a.portalTarget(row)
	if id == "" {
		a.core.Flashf("no portal URL for this row")
		return
	}
	url := PortalURL(model.CloudByName(a.cfg.File.AZ9s.Cloud), tenant, id)
	var cmd *exec.Cmd
	switch {
	case fileExists("/usr/bin/open"):
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
	a.core.Flashf("opened portal")
}

func (a *App) copyURL(row resource.Row) {
	tenant, id := a.portalTarget(row)
	url := PortalURL(model.CloudByName(a.cfg.File.AZ9s.Cloud), tenant, id)
	_, _ = fmt.Fprintf(os.Stdout, "\033]52;c;%s\007", base64.StdEncoding.EncodeToString([]byte(url)))
	a.core.Flashf("copied URL")
}

func (a *App) saveARG() {
	q := a.core.Current().Scope.Get("query")
	if q == "" {
		return
	}
	if a.cfg.File.ARG == nil {
		a.cfg.File.ARG = map[string]string{}
	}
	name := fmt.Sprintf("q%d", len(a.cfg.File.ARG)+1)
	a.cfg.File.ARG[name] = q
	_ = config.SaveFile(config.ConfigFile(), a.cfg.File)
	a.core.Flashf("saved %s", name)
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func (a *App) openPowerMenu() {
	view := a.core.Current().View
	if view != "vm" && view != "aks" {
		a.core.Flashf("power menu is available on vm and aks")
		return
	}
	if a.readOnly {
		a.core.Flashf("read-only mode")
		return
	}
	label := "start / deallocate / stop / restart"
	if view == "aks" {
		label = "start / stop"
	}
	if view == "vm" {
		label = "start / deallocate / stop (keeps billing) / restart"
	}
	a.core.Prompt("Power", label, func(choice string) {
		binding := resource.PowerAction(view, choice)
		if binding == "" {
			a.core.Flashf("unknown power action %s", choice)
			return
		}
		a.core.RunBinding(binding)
	})
}

func (a *App) copyPullRef(row resource.Row) {
	item, _ := row.Object.(map[string]any)
	ref := resourceAsString(item["pull"])
	if ref == "" {
		ref = resource.PullRef(a.core.Current().Scope.Get("loginServer"), row.Key, "")
		if a.core.Current().View == "acrtag" {
			ref = resource.PullRef(a.core.Current().Scope.Get("loginServer"), a.core.Current().Scope.Get("repository"), row.Key)
		}
	}
	_, _ = fmt.Fprintf(os.Stdout, "\033]52;c;%s\007", base64.StdEncoding.EncodeToString([]byte(ref)))
	a.core.Flashf("copied %s", ref)
}

func (a *App) openK9s(row resource.Row) {
	if a.backend == nil {
		return
	}
	sess := a.backend.Session()
	if sess.ARM == nil {
		a.core.Flashf("not signed in")
		return
	}
	kube, err := sess.ARM.AKSUserKubeconfig(context.Background(), row.Key)
	if err != nil {
		a.core.Flashf("%v", err)
		return
	}
	item, _ := row.Object.(map[string]any)
	if resource.ClusterNeedsKubeLogin(item, kube) {
		if _, err := exec.LookPath("kubelogin"); err != nil {
			a.core.Flashf("this cluster uses Entra ID; install kubelogin and put it on PATH")
			return
		}
	}
	if _, err := exec.LookPath("k9s"); err != nil {
		a.core.Flashf("k9s is not on PATH")
		return
	}
	f, err := os.CreateTemp("", "az9s-kubeconfig-*")
	if err != nil {
		a.core.Flashf("%v", err)
		return
	}
	name := f.Name()
	_, _ = f.Write(kube)
	_ = f.Close()
	_ = os.Chmod(name, 0o600)
	a.core.Suspend(func() {
		cmd := exec.Command("k9s", "--kubeconfig", name)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		_ = cmd.Run()
	})
	_ = os.Remove(name)
}
