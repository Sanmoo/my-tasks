package issue

import (
	"fmt"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

// parseRecurrence parses the standard five-field cron format plus the three
// supported descriptors. Seconds, years and other cron descriptors are
// deliberately excluded: a Recorrência is stored as a standard calendar rule.
func parseRecurrence(rule string) (cron.Schedule, error) {
	// Recurrence is a naive local-time rule, so reject cron's time-zone prefixes.
	trimmed := strings.TrimSpace(rule)
	if strings.HasPrefix(trimmed, "TZ=") || strings.HasPrefix(trimmed, "CRON_TZ=") {
		return nil, fmt.Errorf("invalid recur expression %q: timezone prefixes are not supported", rule)
	}

	expression := rule
	switch rule {
	case "@daily":
		expression = "0 0 * * *"
	case "@weekly":
		expression = "0 0 * * 0"
	case "@monthly":
		expression = "0 0 1 * *"
	default:
		if strings.HasPrefix(rule, "@") {
			return nil, fmt.Errorf("invalid recur expression %q: only @daily, @weekly, and @monthly are supported", rule)
		}
	}
	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	schedule, err := parser.Parse(expression)
	if err != nil {
		return nil, fmt.Errorf("invalid recur expression %q: %w", rule, err)
	}
	return schedule, nil
}

// ValidateRecurrence reports whether rule is a supported five-field cron
// expression or one of the standard descriptors accepted by the parser.
func ValidateRecurrence(rule string) error {
	_, err := parseRecurrence(rule)
	return err
}

// NextOccurrence returns the first cron instant strictly after the later of
// now and deferredUntil. A non-empty deferredUntil must use NaiveLayout and is
// interpreted in now's local time location, just like Issue datetimes.
func NextOccurrence(rule string, now time.Time, deferredUntil string) (string, error) {
	schedule, err := parseRecurrence(rule)
	if err != nil {
		return "", err
	}

	after := now
	if deferredUntil != "" {
		until, err := time.ParseInLocation(NaiveLayout, deferredUntil, now.Location())
		if err != nil || until.Format(NaiveLayout) != deferredUntil {
			return "", fmt.Errorf("invalid deferred_until %q (want %s)", deferredUntil, NaiveLayout)
		}
		if after.Before(until) {
			after = until
		}
	}

	next := schedule.Next(after)
	if next.IsZero() {
		return "", fmt.Errorf("recur expression %q has no upcoming occurrence", rule)
	}
	return next.Format(NaiveLayout), nil
}
