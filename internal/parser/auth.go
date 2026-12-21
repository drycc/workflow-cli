package parser

import (
	"errors"

	"github.com/drycc/workflow-cli/internal/commands"
	"github.com/drycc/workflow-cli/pkg/i18n"
	"github.com/spf13/cobra"
)

// NewAuthCommand creates the auth command
func NewAuthCommand(cmdr *commands.DryccCmd) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: i18n.T("Manage authentication"),
		RunE:  nil,
	}
	cmd.AddCommand(authLogin(cmdr))
	cmd.AddCommand(authLogout(cmdr))
	cmd.AddCommand(authWhoami(cmdr))
	return cmd
}

// AuthLogin creates the auth:login command
func authLogin(cmdr *commands.DryccCmd) *cobra.Command {
	var flags struct {
		insecure bool
		caCert   string
	}

	cmd := &cobra.Command{
		Use:     "login <controller>",
		Args:    cobra.ExactArgs(1),
		Example: "drycc auth login https://drycc.local3.dryccapp.com/",
		Short:   i18n.T("Authenticate against a controller"),
		Long:    i18n.T("Logs in by authenticating against a controller"),
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("insecure") && cmd.Flags().Changed("ca-cert") {
				return errors.New(i18n.T("--insecure cannot be used together with --ca-cert"))
			}
			return cmdr.Login(args[0], !flags.insecure, flags.caCert)
		},
	}
	cmd.Flags().StringVar(&flags.caCert, "ca-cert", "", i18n.T("Path to a PEM CA certificate file used to verify the controller"))
	cmd.Flags().BoolVar(&flags.insecure, "insecure", false, i18n.T("Skip TLS certificate verification (not recommended; prefer --ca-cert)"))
	cmd.Flags().SortFlags = false
	return cmd
}

// AuthLogout creates the auth:logout command
func authLogout(cmdr *commands.DryccCmd) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "logout",
		Example: "drycc auth logout",
		Short:   i18n.T("Clear the current user session"),
		Long:    i18n.T("Logs out from a controller and clears the user session"),
		RunE: func(_ *cobra.Command, _ []string) error {
			return cmdr.Logout()
		},
	}
	return cmd
}

// AuthWhoami creates the auth:whoami command
func authWhoami(cmdr *commands.DryccCmd) *cobra.Command {
	var flags struct {
		all bool
	}

	cmd := &cobra.Command{
		Use:     "whoami",
		Example: "drycc auth whoami",
		Short:   i18n.T("Display the current user"),
		Long:    i18n.T("Displays the currently logged in user"),
		RunE: func(_ *cobra.Command, _ []string) error {
			return cmdr.Whoami(flags.all)
		},
	}

	cmd.Flags().BoolVarP(&flags.all, "all", "a", false, i18n.T("Fetch detailed user information"))
	cmd.Flags().SortFlags = false
	return cmd
}
