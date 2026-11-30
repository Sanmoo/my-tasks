package issue_test

import (
	"testing"
	"time"

	"github.com/Sanmoo/my-tasks2/internal/issue"
)

func localTime(year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, time.Local)
}

func TestNextOccurrenceUsesFirstScheduledTimeStrictlyAfterNow(t *testing.T) {
	got, err := issue.NextOccurrence("0 5 * * 0", localTime(2026, time.August, 16, 6, 0), "")
	if err != nil {
		t.Fatal(err)
	}
	if want := "2026-08-23T05:00"; got != want {
		t.Errorf("NextOccurrence() = %q, want %q", got, want)
	}
}

func TestNextOccurrenceUsesFutureDeferralAsLowerBound(t *testing.T) {
	got, err := issue.NextOccurrence("0 5 * * 0", localTime(2026, time.August, 15, 6, 0), "2026-08-16T05:00")
	if err != nil {
		t.Fatal(err)
	}
	if want := "2026-08-23T05:00"; got != want {
		t.Errorf("NextOccurrence() = %q, want strictly after scheduled deferral %q", got, want)
	}
}

func TestNextOccurrenceSkipsPastDeferralAndMissedRuns(t *testing.T) {
	got, err := issue.NextOccurrence("@weekly", localTime(2026, time.August, 16, 6, 0), "2000-01-01T00:00")
	if err != nil {
		t.Fatal(err)
	}
	if want := "2026-08-23T00:00"; got != want {
		t.Errorf("NextOccurrence() = %q, want %q", got, want)
	}
}

func TestNextOccurrenceSupportsCronDescriptorsAndMonthBoundary(t *testing.T) {
	got, err := issue.NextOccurrence("@monthly", localTime(2026, time.January, 31, 12, 0), "")
	if err != nil {
		t.Fatal(err)
	}
	if want := "2026-02-01T00:00"; got != want {
		t.Errorf("NextOccurrence(@monthly) = %q, want %q", got, want)
	}
}

func TestNextOccurrenceRejectsInvalidCronAndDeferredDatetime(t *testing.T) {
	now := localTime(2026, time.August, 16, 6, 0)
	for _, tc := range []struct {
		name, rule, deferred string
	}{
		{name: "invalid cron", rule: "not-a-cron"},
		{name: "six fields", rule: "0 0 5 * * 0"},
		{name: "timezone prefix", rule: "TZ=America/New_York 0 5 * * *"},
		{name: "cron timezone prefix", rule: "CRON_TZ=America/New_York 0 5 * * *"},
		{name: "trimmed timezone prefix", rule: "  TZ=America/New_York 0 5 * * *  "},
		{name: "unsupported descriptor", rule: "@hourly"},
		{name: "invalid deferral", rule: "@daily", deferred: "tomorrow"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := issue.NextOccurrence(tc.rule, now, tc.deferred); err == nil {
				t.Fatal("NextOccurrence() error = nil, want validation error")
			}
		})
	}
}
