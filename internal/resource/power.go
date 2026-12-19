package resource

import (
	"context"
	"fmt"
	"strings"
	"time"
)

func vmPowerActions(b *Backend) []Action {
	return []Action{
		{Binding: "start", Name: "start", Mutates: true, Confirm: ConfirmYesNo, Run: powerRun(b, "vm", "start", "Starting…")},
		{Binding: "deallocate", Name: "deallocate", Mutates: true, Confirm: ConfirmType, Run: powerRun(b, "vm", "deallocate", "Stopping…")},
		{Binding: "stop", Name: "stop (keeps billing)", Mutates: true, Confirm: ConfirmType, Run: powerRun(b, "vm", "powerOff", "Stopping…")},
		{Binding: "restart", Name: "restart", Mutates: true, Confirm: ConfirmType, Run: powerRun(b, "vm", "restart", "Starting…")},
	}
}

func aksPowerActions(b *Backend) []Action {
	return []Action{
		{Binding: "start", Name: "start", Mutates: true, Confirm: ConfirmYesNo, Run: powerRun(b, "aks", "start", "Starting…")},
		{Binding: "stop", Name: "stop", Mutates: true, Confirm: ConfirmType, Run: powerRun(b, "aks", "stop", "Stopping…")},
	}
}

func powerRun(b *Backend, kind, action, busy string) func(context.Context, Row) (Result, error) {
	return func(ctx context.Context, r Row) (Result, error) {
		id := r.Key
		if item := itemMap(r); item != nil && AsString(item["id"]) != "" {
			id = AsString(item["id"])
		}
		sess := b.Session()
		if sess.ARM == nil {
			return Result{}, fmt.Errorf("not signed in")
		}
		b.SetOverlay(id, ARMOverlay{Busy: busy})
		go finishPower(b, sess, kind, action, id, rowName(r))
		return Result{Message: busy + " " + rowName(r), Refresh: true}, nil
	}
}

func finishPower(b *Backend, sess Session, kind, action, id, name string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	var err error
	switch kind {
	case "vm":
		err = sess.ARM.VMPower(ctx, id, action)
	case "aks":
		err = sess.ARM.AKSPower(ctx, id, action)
	}
	if err != nil {
		b.SetOverlay(id, ARMOverlay{})
		b.Flash(fmt.Sprintf("%s %s: %v", action, name, err))
		b.Refresh()
		return
	}
	power := ""
	switch kind {
	case "vm":
		_, power, err = sess.ARM.VMInstanceView(ctx, id)
	case "aks":
		var obj map[string]any
		obj, err = sess.ARM.AKSCluster(ctx, id)
		if err == nil {
			power = clusterPowerFromARM(obj)
		}
	}
	if err != nil {
		b.SetOverlay(id, ARMOverlay{Source: "↻ ARM"})
		b.Flash(fmt.Sprintf("%s %s finished; ARM refresh failed: %v", action, name, err))
		b.Refresh()
		return
	}
	b.SetOverlay(id, ARMOverlay{Power: power, Source: "↻ ARM"})
	b.Flash(fmt.Sprintf("%s %s: %s", action, name, powerLabel(power)))
	b.Refresh()
}

func clusterPowerFromARM(obj map[string]any) string {
	props := asMap(obj["properties"])
	ps := asMap(props["powerState"])
	return AsString(ps["code"])
}

func PowerAction(kind, choice string) string {
	choice = strings.ToLower(strings.TrimSpace(choice))
	switch choice {
	case "start":
		return "start"
	case "deallocate", "d":
		if kind == "vm" {
			return "deallocate"
		}
	case "stop", "s":
		return "stop"
	case "restart", "r":
		if kind == "vm" {
			return "restart"
		}
	}
	if kind == "vm" && choice == "" {
		return "deallocate"
	}
	return ""
}
