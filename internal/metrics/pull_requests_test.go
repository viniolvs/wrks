package metrics

import (
	"testing"
	"time"

	"github.com/viniolvs/wrks/internal/domain"
)

func TestDurationStatistics(t *testing.T) {
	values := []time.Duration{4 * time.Hour, time.Hour, 3 * time.Hour, 2 * time.Hour}
	stats, ok := DurationStatistics(values)
	if !ok || stats.Count != 4 || stats.Min != time.Hour || stats.Max != 4*time.Hour {
		t.Fatalf("DurationStatistics() = %#v, %t", stats, ok)
	}
	if stats.Mean != 150*time.Minute || stats.Median != 150*time.Minute || stats.P75 != 3*time.Hour || stats.P90 != 4*time.Hour {
		t.Fatalf("DurationStatistics() = %#v", stats)
	}
	if values[0] != 4*time.Hour {
		t.Fatalf("DurationStatistics() mutated input: %#v", values)
	}
}

func TestDurationStatisticsEmptyAndSingleValue(t *testing.T) {
	if stats, ok := DurationStatistics(nil); ok || stats != nil {
		t.Fatalf("DurationStatistics(nil) = %#v, %t", stats, ok)
	}
	stats, ok := DurationStatistics([]time.Duration{time.Hour})
	if !ok || stats.Mean != time.Hour || stats.Median != time.Hour || stats.P75 != time.Hour || stats.P90 != time.Hour {
		t.Fatalf("DurationStatistics(single) = %#v, %t", stats, ok)
	}
}

func TestBuildPullRequestMetricsUsesInclusiveHistoricalSemantics(t *testing.T) {
	location := time.UTC
	from := at(2026, time.June, 22, 0, location)
	to := at(2026, time.June, 28, 23, location)
	createdBefore := at(2026, time.June, 20, 10, location)
	completedWithin := at(2026, time.June, 23, 10, location)
	createdWithin := at(2026, time.June, 24, 10, location)
	abandonedWithin := at(2026, time.June, 25, 10, location)
	closedAfter := at(2026, time.June, 29, 10, location)
	prs := []domain.PullRequest{
		{Ref: domain.PullRequestRef{ID: "completed"}, Status: domain.PullRequestCompleted, CreatedAt: createdBefore, ClosedAt: &completedWithin},
		{Ref: domain.PullRequestRef{ID: "abandoned"}, Status: domain.PullRequestAbandoned, CreatedAt: createdWithin, ClosedAt: &abandonedWithin},
		{Ref: domain.PullRequestRef{ID: "historical-active"}, Status: domain.PullRequestCompleted, CreatedAt: createdWithin, ClosedAt: &closedAfter},
		{Ref: domain.PullRequestRef{ID: "open"}, Status: domain.PullRequestActive, CreatedAt: createdWithin},
	}

	metrics, err := BuildPullRequestMetrics(prs, from, to, location)
	if err != nil {
		t.Fatalf("BuildPullRequestMetrics() error = %v", err)
	}
	if metrics.Summary.CreatedInPeriod != 3 || metrics.Summary.CompletedInPeriod != 1 || metrics.Summary.AbandonedInPeriod != 1 || metrics.Summary.ActiveAtPeriodEnd != 2 {
		t.Fatalf("summary = %#v", metrics.Summary)
	}
	if metrics.CycleTime == nil || metrics.CycleTime.Count != 1 || metrics.CycleTime.Mean != 72*time.Hour {
		t.Fatalf("cycle time = %#v", metrics.CycleTime)
	}
	if metrics.Summary.CreatedPerWeek != 3 || metrics.Summary.CompletedPerWeek != 1 {
		t.Fatalf("throughput = %#v", metrics.Summary)
	}
}

func TestBuildPullRequestMetricsHandlesOneCalendarDayAndNoCycleTime(t *testing.T) {
	location := time.UTC
	from := at(2026, time.June, 22, 0, location)
	to := at(2026, time.June, 22, 23, location)
	metrics, err := BuildPullRequestMetrics([]domain.PullRequest{{Status: domain.PullRequestActive, CreatedAt: from}}, from, to, location)
	if err != nil {
		t.Fatalf("BuildPullRequestMetrics() error = %v", err)
	}
	if metrics.CycleTime != nil || metrics.Summary.CreatedPerWeek != 7 {
		t.Fatalf("metrics = %#v", metrics)
	}
}

func TestBuildPullRequestMetricsIncludesPeriodBoundaries(t *testing.T) {
	location := time.UTC
	from := at(2026, time.June, 22, 0, location)
	to := at(2026, time.June, 23, 23, location)
	closedAtEnd := to
	metrics, err := BuildPullRequestMetrics([]domain.PullRequest{
		{Status: domain.PullRequestActive, CreatedAt: from},
		{Status: domain.PullRequestCompleted, CreatedAt: from, ClosedAt: &closedAtEnd},
	}, from, to, location)
	if err != nil {
		t.Fatalf("BuildPullRequestMetrics() error = %v", err)
	}
	if metrics.Summary.CreatedInPeriod != 2 || metrics.Summary.CompletedInPeriod != 1 || metrics.Summary.ActiveAtPeriodEnd != 1 {
		t.Fatalf("summary = %#v", metrics.Summary)
	}
}

func TestBuildPullRequestMetricsRejectsInvalidInputs(t *testing.T) {
	now := time.Now()
	if _, err := BuildPullRequestMetrics(nil, now, now, nil); err == nil {
		t.Fatal("BuildPullRequestMetrics() error = nil for timezone")
	}
	if _, err := BuildPullRequestMetrics(nil, now, now.Add(-time.Hour), time.UTC); err == nil {
		t.Fatal("BuildPullRequestMetrics() error = nil for period")
	}
	closed := now.Add(-time.Hour)
	if _, err := BuildPullRequestMetrics([]domain.PullRequest{{Ref: domain.PullRequestRef{ID: "invalid"}, CreatedAt: now, ClosedAt: &closed}}, now, now, time.UTC); err == nil {
		t.Fatal("BuildPullRequestMetrics() error = nil for invalid duration")
	}
}

func TestWeeklyActivityIncludesEmptyWeeksAndUsesTimezone(t *testing.T) {
	location := time.FixedZone("BRT", -3*60*60)
	from := at(2025, time.December, 29, 0, location)
	to := at(2026, time.January, 12, 23, location)
	created := time.Date(2026, time.January, 5, 1, 0, 0, 0, time.UTC)
	closed := time.Date(2026, time.January, 12, 1, 0, 0, 0, time.UTC)
	activity := WeeklyActivity([]domain.PullRequest{{Status: domain.PullRequestCompleted, CreatedAt: created, ClosedAt: &closed}}, from, to, location)
	if len(activity) != 3 {
		t.Fatalf("weekly length = %d, want 3", len(activity))
	}
	if activity[0].Created != 1 || activity[0].Completed != 0 || activity[1].Created != 0 || activity[1].Completed != 1 || activity[2].Created != 0 || activity[2].Completed != 0 {
		t.Fatalf("weekly activity = %#v", activity)
	}
	if activity[0].WeekStart.Weekday() != time.Monday || activity[0].WeekStart.Year() != 2025 {
		t.Fatalf("week start = %s", activity[0].WeekStart)
	}
}

func at(year int, month time.Month, day, hour int, location *time.Location) time.Time {
	return time.Date(year, month, day, hour, 0, 0, 0, location)
}
