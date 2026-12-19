package resource

import (
	tui "github.com/rakeshavasarala/tui9s/resource"
)

type (
	RefreshPolicy = tui.RefreshPolicy
	ConfirmLevel  = tui.ConfirmLevel
	Meta          = tui.Meta
	Column        = tui.Column
	Scope         = tui.Scope
	Page          = tui.Page
	Row           = tui.Row
	Detail        = tui.Detail
	Result        = tui.Result
	Capabilities  = tui.Capabilities
	Action        = tui.Action
	Resource      = tui.Resource
)

const (
	RefreshTimed    = tui.RefreshTimed
	RefreshOnDemand = tui.RefreshOnDemand
	ConfirmNone     = tui.ConfirmNone
	ConfirmYesNo    = tui.ConfirmYesNo
	ConfirmType     = tui.ConfirmType
)

func FilterActions(actions []Action, caps Capabilities) []Action {
	return tui.FilterActions(actions, caps)
}

func col(name string, width int, sort string) Column {
	return tui.Col(name, width, sort)
}

func wideCol(name string, width int, sort string) Column {
	return tui.WideCol(name, width, sort)
}

func visibleCols(cols []Column, wide bool) []Column {
	return tui.VisibleCols(cols, wide)
}

func AsString(v any) string { return tui.AsString(v) }

func AZScope(levels map[string]string) Scope {
	return Scope{Levels: levels}
}
