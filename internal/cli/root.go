// Package cli defines the command-line interface for wrks.
package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/viniolvs/wrks/internal/diagnostic"
	"github.com/viniolvs/wrks/internal/domain"
	"github.com/viniolvs/wrks/internal/provider"
	"github.com/viniolvs/wrks/internal/report"
	"github.com/viniolvs/wrks/internal/ui"
	"github.com/viniolvs/wrks/internal/workitems"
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

// WorkItemRunner runs read-only work item use cases.
type WorkItemRunner interface {
	List(context.Context, string, workitems.ListQuery) ([]domain.WorkItem, error)
	Get(context.Context, domain.WorkItemRef) (domain.WorkItem, error)
}

// LinkOpener opens a URL in the user's browser.
type LinkOpener interface {
	Open(context.Context, string) error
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
func NewRootCmd(version string, providerLister ProviderLister, reportRunner PullRequestReportRunner, workItemRunner WorkItemRunner, linkOpener LinkOpener) *cobra.Command {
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

	root.AddCommand(newReportCmd(reportRunner), newProviderCmd(providerLister), newWorkCmd(workItemRunner, linkOpener))
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return &UsageError{Cause: err}
	})

	return root
}

func newWorkCmd(runner WorkItemRunner, opener LinkOpener) *cobra.Command {
	work := &cobra.Command{
		Use:     "work",
		Aliases: []string{"w"},
		Short:   "Consulta work items atribuídos no Azure DevOps",
		RunE:    func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}

	var providerID string
	var includeAll, jsonOutput bool
	var types, states []string
	list := &cobra.Command{
		Use:   "list",
		Short: "Lista work items atribuídos",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if providerID == "" {
				return &UsageError{Cause: errors.New("--provider é obrigatório")}
			}
			if runner == nil {
				return errors.New("consulta de work items não configurada")
			}
			for _, value := range append(append([]string(nil), types...), states...) {
				if strings.TrimSpace(value) == "" {
					return &UsageError{Cause: errors.New("--type e --state não aceitam valores vazios")}
				}
			}
			items, err := runner.List(cmd.Context(), providerID, workitems.ListQuery{
				IncludeComplete: includeAll || len(states) > 0,
				Types:           types,
				States:          states,
			})
			if err != nil {
				return err
			}
			if jsonOutput {
				content, err := ui.RenderWorkItemsJSON(items)
				if err != nil {
					return err
				}
				_, _ = cmd.OutOrStdout().Write(content)
				return nil
			}
			_, _ = cmd.OutOrStdout().Write(ui.RenderWorkItemsText(items))
			return nil
		},
	}
	list.Flags().StringVarP(&providerID, "provider", "p", "", "ID do provider configurado")
	list.Flags().BoolVar(&includeAll, "all", false, "Inclui work items concluídos")
	list.Flags().BoolVar(&jsonOutput, "json", false, "Emite JSON em stdout")
	list.Flags().StringArrayVar(&types, "type", nil, "Filtra por tipo (pode ser repetido)")
	list.Flags().StringArrayVar(&states, "state", nil, "Filtra por estado (pode ser repetido)")
	work.AddCommand(list)

	work.AddCommand(newWorkItemCommand("show", "Exibe os detalhes de um work item", runner, false, nil))
	work.AddCommand(newWorkItemCommand("open", "Abre o work item no navegador", runner, true, opener))
	return work
}

func newWorkItemCommand(name, short string, runner WorkItemRunner, open bool, opener LinkOpener) *cobra.Command {
	var jsonOutput bool
	command := &cobra.Command{
		Use:   name + " <provider:id>",
		Short: short,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != 1 {
				return &UsageError{Cause: fmt.Errorf("informe uma referência provider:id")}
			}
			if _, err := domain.ParseWorkItemRef(args[0]); err != nil {
				return &UsageError{Cause: err}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if runner == nil {
				return errors.New("consulta de work items não configurada")
			}
			ref, _ := domain.ParseWorkItemRef(args[0])
			item, err := runner.Get(cmd.Context(), ref)
			if err != nil {
				return err
			}
			if open {
				if item.URL == "" {
					return errors.New("work item não possui URL para abrir")
				}
				if opener == nil {
					fmt.Fprintf(cmd.OutOrStdout(), "Não foi possível abrir o navegador. URL: %s\n", item.URL)
					return nil
				}
				if err := opener.Open(cmd.Context(), item.URL); err != nil {
					fmt.Fprintf(cmd.OutOrStdout(), "Não foi possível abrir o navegador. URL: %s\n", item.URL)
					return nil
				}
				return nil
			}
			if jsonOutput {
				content, err := ui.RenderWorkItemJSON(item)
				if err != nil {
					return err
				}
				_, _ = cmd.OutOrStdout().Write(content)
				return nil
			}
			_, _ = cmd.OutOrStdout().Write(ui.RenderWorkItemText(item))
			return nil
		},
	}
	if !open {
		command.Flags().BoolVar(&jsonOutput, "json", false, "Emite JSON em stdout")
	}
	return command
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
	pr.Flags().StringVarP(&providerID, "provider", "p", "", "ID do provider configurado")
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
