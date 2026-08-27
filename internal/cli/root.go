// Package cli defines the command-line interface for wrks.
package cli

import (
	"errors"

	"github.com/spf13/cobra"
)

var errNotImplemented = errors.New("comando ainda não implementado")

// NewRootCmd creates the wrks command tree. Version is supplied by the
// composition root so builds can inject release metadata without the CLI
// reading Git state at runtime.
func NewRootCmd(version string) *cobra.Command {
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

	root.AddCommand(newReportCmd())

	return root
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
