// Package cli defines the command-line interface for wrks.
package cli

import (
	"context"
	"errors"
	"fmt"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/viniolvs/wrks/internal/diagnostic"
	"github.com/viniolvs/wrks/internal/provider"
	"github.com/viniolvs/wrks/internal/report"
	"github.com/viniolvs/wrks/internal/ui"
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

// PullRequestReportRunner builds reports for the CLI.
type PullRequestReportRunner interface {
	Build(context.Context, report.PullRequestReportQuery) (report.PullRequestReport, error)
}

// UsageError identifies invalid command input.
type UsageError struct{ Cause error }

func (e *UsageError) Error() string { return e.Cause.Error() }
func (e *UsageError) Unwrap() error { return e.Cause }

// ExitCode maps wrapped application errors to the documented CLI code.
func ExitCode(err error) int {
	var usageError *UsageError
	if errors.As(err, &usageError) {
		return 2
	}
	if errors.Is(err, provider.ErrNotFound) {
		return 3
	}
	var coded interface{ ExitCode() int }
	if errors.As(err, &coded) {
		return coded.ExitCode()
	}
	return 1
}

// NewRootCmd creates the wrks command tree. Version is supplied by the
// composition root so builds can inject release metadata without the CLI
// reading Git state at runtime.
func NewRootCmd(version string, providerLister ProviderLister, reportRunner PullRequestReportRunner) *cobra.Command {
	root := &cobra.Command{
		Use:           "wrks",
		Short:         "Centraliza seu trabalho no terminal",
		Long:          "wrks é uma CLI para consultar e organizar trabalho de diferentes fontes.",
		Version:       version,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	root.AddCommand(newReportCmd(reportRunner), newProviderCmd(providerLister))
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return &UsageError{Cause: err}
	})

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

func newReportCmd(reportRunner PullRequestReportRunner) *cobra.Command {
	reportCmd := &cobra.Command{
		Use:   "report",
		Short: "Gera relatórios de atividade",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	var providerID, user, repository, fromValue, toValue, outputPath string
	var jsonOutput, verbose, debug bool
	pr := &cobra.Command{
		Use:   "pr",
		Short: "Gera um relatório de atividade de Pull Requests",
		Long:  "Gera um relatório de atividade de Pull Requests de um provider configurado.",
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != 0 {
				return &UsageError{Cause: fmt.Errorf("argumentos inesperados: %v", args)}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			if providerID == "" {
				return &UsageError{Cause: errors.New("--provider é obrigatório")}
			}
			if fromValue == "" {
				return &UsageError{Cause: errors.New("--from é obrigatório")}
			}
			from, err := parseReportDate(fromValue, false)
			if err != nil {
				return &UsageError{Cause: fmt.Errorf("--from: %w", err)}
			}
			var to *time.Time
			if toValue != "" {
				parsed, err := parseReportDate(toValue, true)
				if err != nil {
					return &UsageError{Cause: fmt.Errorf("--to: %w", err)}
				}
				to = &parsed
				if from.After(*to) {
					return &UsageError{Cause: errors.New("--from não pode ser posterior a --to")}
				}
			}
			if reportRunner == nil {
				return errors.New("relatório de Pull Requests não configurado")
			}
			level := diagnostic.Off
			if debug {
				level = diagnostic.Debug
			} else if verbose {
				level = diagnostic.Verbose
			}
			ctx := diagnostic.WithLogger(cmd.Context(), cmd.ErrOrStderr(), level)
			value, err := reportRunner.Build(ctx, report.PullRequestReportQuery{ProviderID: providerID, User: user, Repository: repository, From: from, To: to, Location: time.Local})
			if err != nil {
				return err
			}
			var content []byte
			if jsonOutput {
				content, err = ui.RenderPullRequestJSON(value)
				if err != nil {
					return err
				}
				content = append(content, '\n')
			} else {
				content = ui.RenderPullRequestText(value)
			}
			if outputPath != "" {
				if err := ui.WriteFileAtomically(outputPath, content); err != nil {
					return err
				}
				if !jsonOutput {
					fmt.Fprintf(cmd.OutOrStdout(), "Relatório gravado em %s\n", outputPath)
				}
				return nil
			}
			_, _ = cmd.OutOrStdout().Write(content)
			return nil
		},
	}
	pr.Flags().StringVar(&providerID, "provider", "", "ID do provider configurado")
	pr.Flags().StringVar(&user, "user", "", "Usuário que será usado no relatório")
	pr.Flags().StringVar(&repository, "repository", "", "Restringe o relatório a um repositório")
	pr.Flags().StringVar(&fromValue, "from", "", "Início do período (YYYY-MM-DD)")
	pr.Flags().StringVar(&toValue, "to", "", "Fim do período (YYYY-MM-DD)")
	pr.Flags().BoolVar(&jsonOutput, "json", false, "Emite JSON em stdout")
	pr.Flags().StringVar(&outputPath, "output", "", "Grava a saída em arquivo")
	pr.Flags().BoolVar(&verbose, "verbose", false, "Habilita logs operacionais")
	pr.Flags().BoolVar(&debug, "debug", false, "Habilita logs detalhados")
	reportCmd.AddCommand(pr)

	return reportCmd
}

func parseReportDate(value string, endOfDay bool) (time.Time, error) {
	parsed, err := time.ParseInLocation("2006-01-02", value, time.Local)
	if err != nil {
		return time.Time{}, fmt.Errorf("data deve estar em YYYY-MM-DD")
	}
	if !endOfDay {
		return parsed, nil
	}
	return parsed.AddDate(0, 0, 1).Add(-time.Nanosecond), nil
}
