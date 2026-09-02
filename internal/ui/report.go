// Package ui renders application results for terminal and structured output.
package ui

import (
	"encoding/json"
	"fmt"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/viniolvs/wrks/internal/report"
)

// RenderPullRequestText renders a report without terminal-specific styling.
func RenderPullRequestText(value report.PullRequestReport) []byte {
	var output strings.Builder
	fmt.Fprintln(&output, "RELATÓRIO DE PULL REQUESTS")
	fmt.Fprintln(&output)
	fmt.Fprintf(&output, "%s · %s\n", value.ProviderID, value.Subject.UniqueName)
	fmt.Fprintf(&output, "%s → %s\n\n", formatDate(value.Period.From), formatDate(value.Period.To))
	fmt.Fprintln(&output, "RESUMO")
	writer := tabwriter.NewWriter(&output, 0, 0, 2, ' ', 0)
	fmt.Fprintf(writer, "Criados no período\t%d\n", value.Summary.CreatedInPeriod)
	fmt.Fprintf(writer, "Concluídos no período\t%d\n", value.Summary.CompletedInPeriod)
	fmt.Fprintf(writer, "Abandonados no período\t%d\n", value.Summary.AbandonedInPeriod)
	fmt.Fprintf(writer, "Ativos no fim do período\t%d\n", value.Summary.ActiveAtPeriodEnd)
	_ = writer.Flush()
	fmt.Fprintln(&output, "\nVAZÃO")
	writer = tabwriter.NewWriter(&output, 0, 0, 2, ' ', 0)
	fmt.Fprintf(writer, "Criados por semana\t%.1f\n", value.Summary.CreatedPerWeek)
	fmt.Fprintf(writer, "Concluídos por semana\t%.1f\n", value.Summary.CompletedPerWeek)
	_ = writer.Flush()
	fmt.Fprintln(&output, "\nTEMPO DE CICLO")
	if value.CycleTime == nil {
		fmt.Fprintln(&output, "Sem dados de Pull Requests concluídos no período.")
	} else {
		writer = tabwriter.NewWriter(&output, 0, 0, 2, ' ', 0)
		fmt.Fprintf(writer, "Mediana\t%s\n", formatDuration(value.CycleTime.Median))
		fmt.Fprintf(writer, "Média\t%s\n", formatDuration(value.CycleTime.Mean))
		fmt.Fprintf(writer, "P75\t%s\n", formatDuration(value.CycleTime.P75))
		fmt.Fprintf(writer, "P90\t%s\n", formatDuration(value.CycleTime.P90))
		_ = writer.Flush()
	}
	fmt.Fprintln(&output, "\nATIVIDADE SEMANAL")
	writer = tabwriter.NewWriter(&output, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "Semana\tCriados\tConcluídos")
	for _, week := range value.Weekly {
		fmt.Fprintf(writer, "%s\t%d\t%d\n", formatDate(week.WeekStart), week.Created, week.Completed)
	}
	_ = writer.Flush()
	return []byte(output.String())
}

// RenderPullRequestJSON renders the stable v1 structured representation.
func RenderPullRequestJSON(value report.PullRequestReport) ([]byte, error) {
	type subject struct {
		ID          string `json:"id"`
		DisplayName string `json:"display_name"`
		UniqueName  string `json:"unique_name"`
	}
	type period struct {
		From     string `json:"from"`
		To       string `json:"to"`
		Timezone string `json:"timezone"`
	}
	type summary struct {
		Created          int     `json:"created_in_period"`
		Completed        int     `json:"completed_in_period"`
		Abandoned        int     `json:"abandoned_in_period"`
		Active           int     `json:"active_at_period_end"`
		CreatedPerWeek   float64 `json:"created_per_week"`
		CompletedPerWeek float64 `json:"completed_per_week"`
	}
	type cycleTime struct {
		Count         int   `json:"count"`
		MinSeconds    int64 `json:"min_seconds"`
		MaxSeconds    int64 `json:"max_seconds"`
		MeanSeconds   int64 `json:"mean_seconds"`
		MedianSeconds int64 `json:"median_seconds"`
		P75Seconds    int64 `json:"p75_seconds"`
		P90Seconds    int64 `json:"p90_seconds"`
	}
	type weekly struct {
		WeekStart string `json:"week_start"`
		Created   int    `json:"created"`
		Completed int    `json:"completed"`
	}
	type payload struct {
		SchemaVersion int        `json:"schema_version"`
		Report        string     `json:"report"`
		Provider      string     `json:"provider"`
		Subject       subject    `json:"subject"`
		Period        period     `json:"period"`
		Summary       summary    `json:"summary"`
		CycleTime     *cycleTime `json:"cycle_time,omitempty"`
		Weekly        []weekly   `json:"weekly"`
	}

	weeks := make([]weekly, 0, len(value.Weekly))
	for _, item := range value.Weekly {
		weeks = append(weeks, weekly{WeekStart: formatDate(item.WeekStart), Created: item.Created, Completed: item.Completed})
	}
	result := payload{
		SchemaVersion: 1,
		Report:        "pull_requests",
		Provider:      value.ProviderID,
		Subject:       subject{ID: value.Subject.ID, DisplayName: value.Subject.DisplayName, UniqueName: value.Subject.UniqueName},
		Period:        period{From: formatDate(value.Period.From), To: formatDate(value.Period.To), Timezone: value.Period.Timezone},
		Summary:       summary{Created: value.Summary.CreatedInPeriod, Completed: value.Summary.CompletedInPeriod, Abandoned: value.Summary.AbandonedInPeriod, Active: value.Summary.ActiveAtPeriodEnd, CreatedPerWeek: value.Summary.CreatedPerWeek, CompletedPerWeek: value.Summary.CompletedPerWeek},
		Weekly:        weeks,
	}
	if value.CycleTime != nil {
		result.CycleTime = &cycleTime{Count: value.CycleTime.Count, MinSeconds: seconds(value.CycleTime.Min), MaxSeconds: seconds(value.CycleTime.Max), MeanSeconds: seconds(value.CycleTime.Mean), MedianSeconds: seconds(value.CycleTime.Median), P75Seconds: seconds(value.CycleTime.P75), P90Seconds: seconds(value.CycleTime.P90)}
	}
	return json.MarshalIndent(result, "", "  ")
}

func formatDate(value time.Time) string         { return value.Format("2006-01-02") }
func formatDuration(value time.Duration) string { return fmt.Sprintf("%.1fd", value.Hours()/24) }
func seconds(value time.Duration) int64         { return int64(value / time.Second) }
