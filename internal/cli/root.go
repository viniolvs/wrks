// Package cli defines the command-line interface for wrks.
package cli

import (
	"errors"
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var errNotImplemented = errors.New("comando ainda não implementado")

// ProviderInfo is the non-sensitive provider data displayed by provider list.
type ProviderInfo struct {
	ID           string
	Type         string
	Organization string
	Project      string
	User         string
}

// ProviderLister provides configured provider data to the CLI.
type ProviderLister interface {
	ListProviders() ([]ProviderInfo, error)
}

// NewRootCmd creates the wrks command tree. Version is supplied by the
// composition root so builds can inject release metadata without the CLI
// reading Git state at runtime.
func NewRootCmd(version string, providerLister ProviderLister) *cobra.Command {
	root := &cobra.Command{
		Use:           "wrks",
		Short:         "Centraliza seu trabalho no terminal",
		Long:          "wrks é uma CLI para consultar e organizar trabalho de diferentes fontes.",
		Version:       version,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	root.AddCommand(newReportCmd(), newProviderCmd(providerLister))

	return root
}

func newProviderCmd(providerLister ProviderLister) *cobra.Command {
	provider := &cobra.Command{
		Use:   "provider",
		Short: "Consulta providers configurados",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	provider.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "Lista providers configurados",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if providerLister == nil {
				return errors.New("listagem de providers não configurada")
			}
			providers, err := providerLister.ListProviders()
			if err != nil {
				return err
			}

			writer := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			fmt.Fprintln(writer, "ID\tTYPE\tORGANIZATION\tPROJECT\tUSER")
			for _, configuredProvider := range providers {
				fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%s\n", configuredProvider.ID, configuredProvider.Type, configuredProvider.Organization, configuredProvider.Project, configuredProvider.User)
			}
			return writer.Flush()
		},
	})

	return provider
}

func newReportCmd() *cobra.Command {
	report := &cobra.Command{
		Use:   "report",
		Short: "Gera relatórios de atividade",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	report.AddCommand(&cobra.Command{
		Use:   "pr",
		Short: "Gera um relatório de atividade de Pull Requests",
		Long:  "Gera um relatório de atividade de Pull Requests de um provider configurado.",
		RunE: func(_ *cobra.Command, _ []string) error {
			return errNotImplemented
		},
	})

	return report
}
