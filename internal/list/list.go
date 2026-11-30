// Package list holds the pure logic of `mt list` and `mt pick-next`: the
// Rank ordering of issues (the Fila order, issue.Compare — the rule
// itself lives in internal/issue), the per-status glyphs, the
// visibility rules (only done hides by default;
// status/label/deferred filters), the single availability predicate over the
// whole Vault and its deferred-until suffix rules, the computed blocked
// state (an Issue is blocked while any ID in its blocked_by is not
// done), and duplicate-rank detection. It is
// decision-dense, so it lives at Seam 2: black-box unit tested, with the
// coverage and mutation gates. Reading the issue files themselves lives
// in internal/issuefiles.
package list

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/Sanmoo/my-tasks2/internal/issue"
)

// glyphs maps the three built-in statuses to their list glyph. Any
// other (custom) status falls back to a distinct marker.
const (
	glyphOpen       = "○"
	glyphInProgress = "◐"
	glyphDone       = "●"
	glyphOther      = "?"
)

// Glyph returns the list glyph for a status: ○ for open, ◐ for
// in_progress, ● for done, and ? for any other (custom) status.
func Glyph(status string) string {
	switch status {
	case "open":
		return glyphOpen
	case "in_progress":
		return glyphInProgress
	case "done":
		return glyphDone
	default:
		return glyphOther
	}
}

// Sort orders items in place under the Fila order — the domain rule,
// issue.Compare, is consumed here rather than restated, so the vistas
// and the rest of the tool can never drift apart.
func Sort(items []issue.Item) {
	sort.SliceStable(items, func(i, j int) bool {
		return issue.Compare(items[i], items[j]) < 0
	})
}

// parseNaive parses a stored naive datetime in the local zone. ok is
// false when s is empty or malformed; callers then treat the field as
// absent (list is lenient — mt check owns format validation).
func parseNaive(s string) (time.Time, bool) {
	t, err := time.ParseInLocation(issue.NaiveLayout, s, time.Local)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

// IsFutureDeferred reports whether deferredUntil is a datetime after
// now. An empty or malformed value is not deferred.
func IsFutureDeferred(deferredUntil string, now time.Time) bool {
	t, ok := parseNaive(deferredUntil)
	return ok && t.After(now)
}

// Available returns the Vault's available Issues at now, in the input
// order. It is the single availability predicate — ready iterates its
// result and pick-next orders it — so no caller builds the status index
// (StatusByID) or combines halves by hand: available means open, its
// Deferral (if any) has passed, nothing not done blocks it, and no
// active claim holds it.
//
// The canonical definition, with its nuances named here: in_progress,
// custom statuses and done are never available; an empty or malformed
// deferred_until does not remove availability (mt check owns format
// validation); a blocked_by reference to an ID absent from the Vault
// keeps the Issue Blocked; only done satisfies a block; an empty
// blocked_by never blocks; a set claimed_by removes availability — the
// claim's own format is mt check's (mt claim never writes a blank one).
// Blocked stays a separate question for the [blocked] marker of the
// listing: a future-deferred Issue is unavailable without being
// Blocked, and a claimed open Issue is unavailable without a claim
// marker ever hiding it from a listing.
func Available(items []issue.Item, now time.Time) []issue.Item {
	statusByID := StatusByID(items)
	available := make([]issue.Item, 0, len(items))
	for _, item := range items {
		fm := item.Issue.Frontmatter
		if fm.Status != "open" {
			continue
		}
		if IsFutureDeferred(fm.DeferredUntil, now) {
			continue
		}
		if Blocked(fm.BlockedBy, statusByID) {
			continue
		}
		if fm.ClaimedBy != "" {
			continue
		}
		available = append(available, item)
	}
	return available
}

// Overdue reports whether item has a Deadline before now and is not done.
// Deadline is informational, so a future deferral does not affect this result.
// An empty or malformed deadline is not overdue; mt check owns validation.
func Overdue(item issue.Item, now time.Time) bool {
	deadline, ok := parseNaive(item.Issue.Frontmatter.Deadline)
	return ok && deadline.Before(now) && item.Issue.Frontmatter.Status != "done"
}

// DeferralExpired reports whether deferredUntil is a datetime whose time
// has arrived: now >= deferred_until. It is the mirror of IsFutureDeferred.
// An empty or malformed value is not an expired deferral (format
// validation is mt check's).
func DeferralExpired(deferredUntil string, now time.Time) bool {
	t, ok := parseNaive(deferredUntil)
	return ok && !t.After(now)
}

// suffixDateLayout selects the compact date layout for the local calendar
// year, or includes a two-digit year when date is in another year.
func suffixDateLayout(date, now time.Time) string {
	if date.Year() == now.In(time.Local).Year() {
		return "01-02"
	}
	return "06-01-02"
}

// ExpiredSuffix returns the "[expirada MM-DD]" marker when deferredUntil
// is in the current local calendar year, or "[expirada YY-MM-DD]" when
// it is in another year. It returns "" when deferredUntil is empty, still
// in the future, or malformed.
func ExpiredSuffix(deferredUntil string, now time.Time) string {
	t, ok := parseNaive(deferredUntil)
	if !ok || t.After(now) {
		return ""
	}
	return "[expirada " + t.Format(suffixDateLayout(t, now)) + "]"
}

// DeadlineSuffix returns the "[deadline MM-DD]" marker when deadline is
// in the current local calendar year, or "[deadline YY-MM-DD]" when it is
// in another year. It returns "" when deadline is empty, not yet passed,
// or malformed.
func DeadlineSuffix(deadline string, now time.Time) string {
	t, ok := parseNaive(deadline)
	if !ok || !t.Before(now) {
		return ""
	}
	return "[deadline " + t.Format(suffixDateLayout(t, now)) + "]"
}

// OverdueGroups partitions items into the two groups of the overdue
// temporal-attention view: items whose deferral has expired first, then
// items whose deadline has passed. Only non-done Issues participate; an
// Issue with both signals appears once, in the expired group. The input
// order (the vault's Rank order) is preserved within each group.
func OverdueGroups(items []issue.Item, now time.Time) (expired, late []issue.Item) {
	for _, it := range items {
		if it.Issue.Frontmatter.Status == "done" {
			continue
		}
		if DeferralExpired(it.Issue.Frontmatter.DeferredUntil, now) {
			expired = append(expired, it)
			continue
		}
		if Overdue(it, now) {
			late = append(late, it)
		}
	}
	return expired, late
}

// DeferSuffix returns the "[defer MM-DD HH:MM]" marker when deferredUntil
// is in the current local calendar year, or "[defer YY-MM-DD HH:MM]" when
// it is in another year. It returns "" when deferredUntil is empty, not in
// the future, or malformed.
func DeferSuffix(deferredUntil string, now time.Time) string {
	t, ok := parseNaive(deferredUntil)
	if !ok || !t.After(now) {
		return ""
	}
	return "[defer " + t.Format(suffixDateLayout(t, now)+" 15:04") + "]"
}

// ClaimSuffix returns the "[claimed]" marker for an Issue with an active
// claim (non-empty claimedBy). It returns "" for an unclaimed Issue. The
// claim's value never appears in the one-line view — mt show owns the
// full value; the marker only marks possession, historical (a claimed
// done Issue, revealed by --all) or active alike.
func ClaimSuffix(claimedBy string) string {
	if claimedBy == "" {
		return ""
	}
	return "[claimed]"
}

// StatusByID indexes items by their ID for the blocked lookup: the map
// holds each item's status, and an ID with no issue is absent. The
// caller builds it once per vault view and passes it to Blocked.
func StatusByID(items []issue.Item) map[string]string {
	byID := make(map[string]string, len(items))
	for _, item := range items {
		byID[item.ID] = item.Issue.Frontmatter.Status
	}
	return byID
}

// Blocked reports whether an Issue with the given blocked_by list is
// blocked: at least one referenced ID is not done. An ID absent from
// statusByID counts as not done — a dangling reference can never be
// done, so the Issue stays blocked; mt check owns flagging the missing
// reference. An empty list is never blocked.
func Blocked(blockedBy []string, statusByID map[string]string) bool {
	for _, id := range blockedBy {
		if statusByID[id] != "done" {
			return true
		}
	}
	return false
}

// FormatLine renders the standard one-line Issue representation used by
// list and focused single-Issue views.
func FormatLine(item issue.Item) string {
	fm := item.Issue.Frontmatter
	return fmt.Sprintf("%s %s  %s", Glyph(fm.Status), item.ID, fm.Title)
}

// Options selects the issues a list view shows.
//
// All reveals done issues; without it, done issues are hidden. A future
// deferral never hides an issue: the [defer ...] suffix marks it.
type Options struct {
	// All reveals done issues (future-deferred issues are always
	// shown, marked with DeferSuffix).
	All bool
	// Status narrows to a single status when non-empty. An explicit
	// Status overrides the default hiding of done: --status done shows
	// done issues even without All.
	Status string
	// Labels narrows, when non-empty, to issues carrying at least one
	// of these labels.
	Labels []string
	// Deferred narrows to issues with a future deferral (IsFutureDeferred).
	Deferred bool
}

// Visible reports whether item appears in a list view under opts at now.
// done issues are hidden unless opts.All or an explicit opts.Status asks
// for them; a future deferral does not hide an issue (the [defer ...]
// suffix signals its unavailability) unless opts.Deferred asks for only
// those; opts.Labels narrow the view to issues carrying at least one of
// the labels.
func Visible(item issue.Item, opts Options, now time.Time) bool {
	fm := item.Issue.Frontmatter
	if opts.Status != "" {
		if fm.Status != opts.Status {
			return false
		}
	} else if !opts.All && fm.Status == "done" {
		return false
	}
	if len(opts.Labels) > 0 && !hasAnyLabel(fm.Labels, opts.Labels) {
		return false
	}
	if opts.Deferred && !IsFutureDeferred(fm.DeferredUntil, now) {
		return false
	}
	return true
}

// PickNext returns the first available open Issue under the Rank order:
// the lowest rank wins; when no ranked candidate is
// available, the oldest Backlog Issue wins, with ID as the final tie-break.
// Availability comes from Available — it is not re-stated here — so a
// deferred_until exactly at now is available. Duplicate ranks anywhere in
// the vault are rejected before candidate selection, including ranks on
// non-open Issues.
func PickNext(items []issue.Item, now time.Time) (issue.Item, error) {
	if dups := DuplicateRanks(items); len(dups) > 0 {
		return issue.Item{}, fmt.Errorf("duplicate rank: %d", dups[0])
	}

	candidates := Available(items, now)
	if len(candidates) == 0 {
		return issue.Item{}, errors.New("no available open issues")
	}
	Sort(candidates)
	return candidates[0], nil
}

// hasAnyLabel reports whether labels contains at least one of filters.
func hasAnyLabel(labels, filters []string) bool {
	for _, f := range filters {
		if slices.Contains(labels, f) {
			return true
		}
	}
	return false
}

// DuplicateRanks returns the rank values that appear in more than one
// ranked item, sorted ascending. A nil rank (Backlog) is not a rank
// value and never counts as a duplicate.
func DuplicateRanks(items []issue.Item) []int {
	counts := make(map[int]int)
	for _, it := range items {
		if r := it.Issue.Frontmatter.Rank; r != nil {
			counts[*r]++
		}
	}
	dups := make([]int, 0)
	for r, n := range counts {
		if n > 1 {
			dups = append(dups, r)
		}
	}
	slices.Sort(dups)
	return dups
}
