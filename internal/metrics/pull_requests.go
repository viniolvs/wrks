// Package metrics calculates provider-agnostic work indicators.
package metrics

import (
	"fmt"
	"sort"
	"time"

	"github.com/viniolvs/wrks/internal/domain"
)

// PullRequestSummary contains counts and throughput for a reporting period.
type PullRequestSummary struct {
	CreatedInPeriod   int
	CompletedInPeriod int
	AbandonedInPeriod int
	ActiveAtPeriodEnd int
	CreatedPerWeek    float64
	CompletedPerWeek  float64
}

// DurationStats contains duration distribution statistics.
type DurationStats struct {
	Count  int
	Min    time.Duration
	Max    time.Duration
	Mean   time.Duration
	Median time.Duration
	P75    time.Duration
	P90    time.Duration
}

// WeeklyPullRequestActivity groups created and completed pull requests by week.
type WeeklyPullRequestActivity struct {
	WeekStart time.Time
	Created   int
	Completed int
}

// PullRequestMetrics is the complete set of v0.1 pull request metrics.
// CycleTime is nil when no completed pull request exists in the period.
type PullRequestMetrics struct {
	Summary   PullRequestSummary
	CycleTime *DurationStats
	Weekly    []WeeklyPullRequestActivity
}

// BuildPullRequestMetrics calculates a reproducible report for one period.
func BuildPullRequestMetrics(prs []domain.PullRequest, from, to time.Time, location *time.Location) (PullRequestMetrics, error) {
	if location == nil {
		return PullRequestMetrics{}, fmt.Errorf("metric timezone is required")
	}
	if from.After(to) {
		return PullRequestMetrics{}, fmt.Errorf("metric period start is after end")
	}

	metrics := PullRequestMetrics{}
	cycleTimes := make([]time.Duration, 0)
	for _, pullRequest := range prs {
		if pullRequest.ClosedAt != nil && pullRequest.ClosedAt.Before(pullRequest.CreatedAt) {
			return PullRequestMetrics{}, fmt.Errorf("pull request %q closes before it was created", pullRequest.Ref.ID)
		}

		if inPeriod(pullRequest.CreatedAt, from, to) {
			metrics.Summary.CreatedInPeriod++
		}
		if closedInPeriod(pullRequest, from, to, domain.PullRequestCompleted) {
			metrics.Summary.CompletedInPeriod++
			cycleTimes = append(cycleTimes, pullRequest.ClosedAt.Sub(pullRequest.CreatedAt))
		}
		if closedInPeriod(pullRequest, from, to, domain.PullRequestAbandoned) {
			metrics.Summary.AbandonedInPeriod++
		}
		if activeAtPeriodEnd(pullRequest, to) {
			metrics.Summary.ActiveAtPeriodEnd++
		}
	}

	days := calendarDaysInclusive(from, to, location)
	weeks := float64(days) / 7.0
	metrics.Summary.CreatedPerWeek = float64(metrics.Summary.CreatedInPeriod) / weeks
	metrics.Summary.CompletedPerWeek = float64(metrics.Summary.CompletedInPeriod) / weeks
	metrics.CycleTime, _ = DurationStatistics(cycleTimes)
	metrics.Weekly = WeeklyActivity(prs, from, to, location)
	return metrics, nil
}

// DurationStatistics calculates statistics using the nearest-rank percentile
// definition. It never mutates values.
func DurationStatistics(values []time.Duration) (*DurationStats, bool) {
	if len(values) == 0 {
		return nil, false
	}

	sorted := append([]time.Duration(nil), values...)
	sort.Slice(sorted, func(left, right int) bool { return sorted[left] < sorted[right] })
	stats := &DurationStats{
		Count: len(sorted),
		Min:   sorted[0],
		Max:   sorted[len(sorted)-1],
		Mean:  meanDuration(sorted),
		P75:   nearestRank(sorted, 0.75),
		P90:   nearestRank(sorted, 0.90),
	}
	stats.Median = medianDuration(sorted)
	return stats, true
}

// WeekStart returns the Monday midnight that starts t's week in location.
func WeekStart(t time.Time, location *time.Location) time.Time {
	local := t.In(location)
	dayStart := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, location)
	daysSinceMonday := (int(dayStart.Weekday()) + 6) % 7
	return dayStart.AddDate(0, 0, -daysSinceMonday)
}

// WeeklyActivity returns all weeks touched by the inclusive period, including
// weeks without activity.
func WeeklyActivity(prs []domain.PullRequest, from, to time.Time, location *time.Location) []WeeklyPullRequestActivity {
	weeks := make(map[time.Time]*WeeklyPullRequestActivity)
	for week := WeekStart(from, location); !week.After(WeekStart(to, location)); week = week.AddDate(0, 0, 7) {
		weekCopy := week
		weeks[week] = &WeeklyPullRequestActivity{WeekStart: weekCopy}
	}

	for _, pullRequest := range prs {
		if inPeriod(pullRequest.CreatedAt, from, to) {
			weeks[WeekStart(pullRequest.CreatedAt, location)].Created++
		}
		if closedInPeriod(pullRequest, from, to, domain.PullRequestCompleted) {
			weeks[WeekStart(*pullRequest.ClosedAt, location)].Completed++
		}
	}

	activity := make([]WeeklyPullRequestActivity, 0, len(weeks))
	for week := WeekStart(from, location); !week.After(WeekStart(to, location)); week = week.AddDate(0, 0, 7) {
		activity = append(activity, *weeks[week])
	}
	return activity
}

func inPeriod(value, from, to time.Time) bool {
	return !value.Before(from) && !value.After(to)
}

func closedInPeriod(pullRequest domain.PullRequest, from, to time.Time, status domain.PullRequestStatus) bool {
	return pullRequest.Status == status && pullRequest.ClosedAt != nil && inPeriod(*pullRequest.ClosedAt, from, to)
}

func activeAtPeriodEnd(pullRequest domain.PullRequest, to time.Time) bool {
	return !pullRequest.CreatedAt.After(to) && (pullRequest.ClosedAt == nil || pullRequest.ClosedAt.After(to))
}

func calendarDaysInclusive(from, to time.Time, location *time.Location) int {
	start := time.Date(from.In(location).Year(), from.In(location).Month(), from.In(location).Day(), 0, 0, 0, 0, location)
	end := time.Date(to.In(location).Year(), to.In(location).Month(), to.In(location).Day(), 0, 0, 0, 0, location)
	days := 0
	for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
		days++
	}
	return days
}

func meanDuration(values []time.Duration) time.Duration {
	var total time.Duration
	for _, value := range values {
		total += value
	}
	return total / time.Duration(len(values))
}

func medianDuration(sorted []time.Duration) time.Duration {
	middle := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[middle]
	}
	return sorted[middle-1] + (sorted[middle]-sorted[middle-1])/2
}

func nearestRank(sorted []time.Duration, percentile float64) time.Duration {
	rank := int(percentile*float64(len(sorted)) + 0.999999999)
	return sorted[rank-1]
}
