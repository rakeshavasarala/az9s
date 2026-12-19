package config

import tui "github.com/rakeshavasarala/tui9s/config"

var paths = tui.NewPaths("az9s")

func expandHome(p string) string { return tui.ExpandHome(p) }

func ConfigDir() string      { return paths.ConfigDir() }
func StateDir() string       { return paths.StateDir() }
func ConfigFile() string     { return paths.ConfigFile() }
func HotkeysFile() string    { return paths.HotkeysFile() }
func DefaultLogFile() string { return paths.DefaultLogFile() }
func AuditLogFile() string   { return paths.AuditLogFile() }
func Paths() tui.Paths       { return paths }
