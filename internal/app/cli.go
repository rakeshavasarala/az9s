package app

import (
	"fmt"
	"strings"

	"github.com/rakeshavasarala/az9s/internal/config"
	"github.com/spf13/cobra"
)

var (
	flagContext  string
	flagReadOnly bool
	flagCommand  string
	flagRG       string
	flagSub      string
	flagLogLevel string
	version      = "0.2.0"
)

func Execute() error {
	root := &cobra.Command{
		Use:   "az9s",
		Short: "A k9s-style terminal UI for Azure",
		RunE:  runRoot,
	}
	root.PersistentFlags().StringVar(&flagContext, "context", "", "context id")
	root.PersistentFlags().BoolVar(&flagReadOnly, "readonly", false, "disable write actions")
	root.PersistentFlags().StringVarP(&flagCommand, "command", "c", "", "start in a view, e.g. -c res")
	root.PersistentFlags().StringVar(&flagRG, "rg", "", "pin a resource group")
	root.PersistentFlags().StringVar(&flagSub, "sub", "", "pin a subscription")
	root.PersistentFlags().StringVar(&flagLogLevel, "log-level", "", "log level")

	root.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println(version)
		},
	})
	root.AddCommand(&cobra.Command{
		Use:   "info",
		Short: "Print config paths, contexts and credential status",
		RunE: func(cmd *cobra.Command, args []string) error {
			resolved, err := config.Resolve(config.Options{ContextID: flagContext, ReadOnly: flagReadOnly})
			if err != nil {
				return err
			}
			fmt.Printf("config: %s\n", config.ConfigFile())
			fmt.Printf("log: %s\n", resolved.File.AZ9s.LogFile)
			fmt.Printf("az: %v %s\n", resolved.AZPresent, resolved.AZVersion)
			fmt.Printf("cloud: %s\n", resolved.File.AZ9s.Cloud)
			fmt.Printf("current: %s\n", resolved.Current.ID)
			for _, c := range resolved.Contexts {
				fmt.Printf("  %s  tenant=%s  credential=%s  user=%s\n", c.ID, c.TenantID, c.Credential, c.User)
			}
			if resolved.Hint != "" {
				fmt.Println(resolved.Hint)
			}
			return nil
		},
	})
	return root.Execute()
}

func runRoot(cmd *cobra.Command, args []string) error {
	view := ""
	if flagCommand != "" {
		parts := strings.Fields(flagCommand)
		if len(parts) > 0 {
			view = parts[0]
		}
	} else if len(args) > 0 {
		view = args[0]
	}
	resolved, err := config.Resolve(config.Options{
		ContextID:     flagContext,
		ReadOnly:      flagReadOnly,
		View:          view,
		ResourceGroup: flagRG,
		Subscription:  flagSub,
	})
	if err != nil {
		return err
	}
	if flagLogLevel != "" {
		resolved.File.AZ9s.LogLevel = flagLogLevel
	}
	application, err := New(resolved)
	if err != nil {
		return err
	}
	if flagSub != "" {
		application.backendPinSub(flagSub)
	}
	if flagRG != "" {
		application.backendPinRG(flagRG)
	}
	if flagCommand != "" {
		application.runCommand(flagCommand)
	}
	return application.Run()
}
