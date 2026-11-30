// Package list_test holds the black-box unit tests of the mt list pure
// logic (Seam 2): the ordering the vistas hand to their consumers (Sort,
// PickNext — the order rule itself is the domain's, issue.Compare), the
// per-status glyphs, the deferred-until rules, and duplicate-rank
// detection.
package list_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Sanmoo/my-tasks2/internal/issue"
	"github.com/Sanmoo/my-tasks2/internal/list"
)

func intPtr(v int) *int { return &v }

func item(id, status string, rank *int, createdAt, deferredUntil string) issue.Item {
	return issue.Item{
		ID: id,
		Issue: issue.Issue{
			Frontmatter: issue.Frontmatter{
				Status:        status,
				Rank:          rank,
				CreatedAt:     createdAt,
				DeferredUntil: deferredUntil,
			},
		},
	}
}

// labeled builds an item with labels (and a canonical created_at) for
// the visibility tests.
func labeled(id, status string, labels []string, deferredUntil string) issue.Item {
	return issue.Item{
		ID: id,
		Issue: issue.Issue{
			Frontmatter: issue.Frontmatter{
				Status:        status,
				Labels:        labels,
				CreatedAt:     "2026-08-15T09:30",
				DeferredUntil: deferredUntil,
			},
		},
	}
}

func ids(items []issue.Item) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.ID
	}
	return out
}

func TestClaimSuffixMarksPossessionAndNothingElse(t *testing.T) {
	cases := []struct {
		name string
		who  string
		want string
	}{
		{"unclaimed is unmarked", "", ""},
		{"a claimed issue is marked", "pi-sessao-7", "[claimed]"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := list.ClaimSuffix(c.who); got != c.want {
				t.Errorf("ClaimSuffix(%q) = %q, want %q", c.who, got, c.want)
			}
		})
	}
}

func TestSortOrdersByRankThenBacklogCreatedAtThenID(t *testing.T) {
	r1, r2 := intPtr(1), intPtr(2)
	items := []issue.Item{
		item("pkm-003", "open", nil, "2026-08-16T09:30", ""),
		item("pkm-002", "open", r2, "", ""),
		item("pkm-004", "open", nil, "2026-08-15T09:30", ""),
		item("pkm-001", "open", r1, "", ""),
	}
	list.Sort(items)
	want := []string{"pkm-001", "pkm-002", "pkm-004", "pkm-003"}
	if got := ids(items); !slices.Equal(got, want) {
		t.Errorf("Sort order = %v, want %v", got, want)
	}
}

func TestSortDoesNotReorderAnEmptyOrSingleList(t *testing.T) {
	list.Sort(nil)
	single := []issue.Item{item("pkm-001", "open", intPtr(1), "", "")}
	list.Sort(single)
	if got := ids(single); !slices.Equal(got, []string{"pkm-001"}) {
		t.Errorf("Sort(single) = %v, want unchanged", got)
	}
}

func TestSortIsStableForItemsThatCompareEqual(t *testing.T) {
	// Two items that order equal (same rank, created_at and ID) must
	// keep their relative order under a stable sort. Their titles differ
	// so the test can tell them apart.
	mk := func(title string) issue.Item {
		return issue.Item{
			ID: "same-id",
			Issue: issue.Issue{
				Frontmatter: issue.Frontmatter{
					Title:     title,
					Status:    "open",
					CreatedAt: "2026-08-15T09:30",
				},
			},
		}
	}
	items := []issue.Item{mk("first"), mk("second")}
	list.Sort(items)
	if items[0].Issue.Frontmatter.Title != "first" || items[1].Issue.Frontmatter.Title != "second" {
		t.Errorf("Sort reordered equal items: %q, %q", items[0].Issue.Frontmatter.Title, items[1].Issue.Frontmatter.Title)
	}
}

func TestGlyph(t *testing.T) {
	cases := []struct {
		status string
		want   string
	}{
		{"open", "○"},
		{"in_progress", "◐"},
		{"done", "●"},
		{"blocked", "?"}, // custom status falls back
		{"", "?"},        // unknown/empty also falls back
		{"OPEN", "?"},    // statuses are case-sensitive
	}
	for _, c := range cases {
		t.Run(c.status+"_"+c.want, func(t *testing.T) {
			if got := list.Glyph(c.status); got != c.want {
				t.Errorf("Glyph(%q) = %q, want %q", c.status, got, c.want)
			}
		})
	}
}

func TestIsFutureDeferred(t *testing.T) {
	now := time.Date(2026, 8, 15, 12, 0, 0, 0, time.Local)
	cases := []struct {
		name     string
		deferred string
		want     bool
	}{
		{"empty is not deferred", "", false},
		{"malformed is not deferred", "not-a-date", false},
		{"past is not deferred", "2026-08-10T08:00", false},
		{"exactly now is available", "2026-08-15T12:00", false},
		{"future is deferred", "2026-08-20T08:00", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := list.IsFutureDeferred(c.deferred, now); got != c.want {
				t.Errorf("IsFutureDeferred(%q, now) = %t, want %t", c.deferred, got, c.want)
			}
		})
	}
}

// TestAvailable is the single truth table of availability (Seam 2):
// status × Deferral × blocked state over the exported whole-Vault
// predicate. Each case is a whole vault — the wanted IDs are listed in
// the vault's input order, so the table also pins that unavailable
// Issues drop out without the available ones being reordered.
func TestAvailable(t *testing.T) {
	now := time.Date(2026, 8, 15, 12, 0, 0, 0, time.Local)
	blockedBy := func(it issue.Item, ids ...string) issue.Item {
		it.Issue.Frontmatter.BlockedBy = ids
		return it
	}
	claimedBy := func(it issue.Item, who string) issue.Item {
		it.Issue.Frontmatter.ClaimedBy = who
		return it
	}
	cases := []struct {
		name  string
		items []issue.Item
		want  []string
	}{
		{name: "empty vault"},
		{
			name:  "open without deferral or blockers is available",
			items: []issue.Item{item("open", "open", nil, "", "")},
			want:  []string{"open"},
		},
		{
			name:  "empty blocked_by never blocks",
			items: []issue.Item{blockedBy(item("open", "open", nil, "", ""))},
			want:  []string{"open"},
		},
		{
			name:  "in_progress is never available",
			items: []issue.Item{item("progress", "in_progress", nil, "", "")},
		},
		{
			name:  "custom status is never available",
			items: []issue.Item{item("waiting", "waiting", nil, "", "")},
		},
		{
			name:  "done is never available",
			items: []issue.Item{item("closed", "done", nil, "", "")},
		},
		{
			name:  "past deferral is available",
			items: []issue.Item{item("past", "open", nil, "", "2026-08-10T08:00")},
			want:  []string{"past"},
		},
		{
			name:  "deferral exactly at now is available",
			items: []issue.Item{item("at-now", "open", nil, "", "2026-08-15T12:00")},
			want:  []string{"at-now"},
		},
		{
			name:  "malformed deferral does not remove availability",
			items: []issue.Item{item("malformed", "open", nil, "", "not-a-date")},
			want:  []string{"malformed"},
		},
		{
			name:  "future deferral is unavailable",
			items: []issue.Item{item("future", "open", nil, "", "2026-08-20T08:00")},
		},
		{
			name: "only a done blocker satisfies a block",
			items: []issue.Item{
				item("blocker-closed", "done", nil, "", ""),
				blockedBy(item("subject", "open", nil, "", ""), "blocker-closed"),
			},
			want: []string{"subject"},
		},
		{
			name: "an open blocker blocks",
			items: []issue.Item{
				item("blocker-open", "open", nil, "", ""),
				blockedBy(item("subject", "open", nil, "", ""), "blocker-open"),
			},
			want: []string{"blocker-open"},
		},
		{
			name: "an in_progress blocker blocks",
			items: []issue.Item{
				item("blocker-progress", "in_progress", nil, "", ""),
				blockedBy(item("subject", "open", nil, "", ""), "blocker-progress"),
			},
		},
		{
			name: "one non-done blocker among done ones is enough",
			items: []issue.Item{
				item("blocker-closed", "done", nil, "", ""),
				item("blocker-progress", "in_progress", nil, "", ""),
				blockedBy(item("subject", "open", nil, "", ""), "blocker-closed", "blocker-progress"),
			},
		},
		{
			name: "dangling blocked_by keeps the Issue blocked",
			items: []issue.Item{
				blockedBy(item("subject", "open", nil, "", ""), "ghost"),
			},
		},
		{
			name:  "a claimed open Issue is unavailable",
			items: []issue.Item{claimedBy(item("claimed", "open", nil, "", ""), "pi-sessao-7")},
		},
		{
			name: "a claim adds unavailability on top of open+free",
			items: []issue.Item{
				claimedBy(item("claimed", "open", nil, "", ""), "pi-sessao-7"),
				item("free", "open", nil, "", ""),
			},
			want: []string{"free"},
		},
		{
			name:  "a claimed Issue with an expired deferral stays unavailable",
			items: []issue.Item{claimedBy(item("claimed", "open", nil, "", "2026-08-10T08:00"), "pi-sessao-7")},
		},
		{
			name: "claim and block compose",
			items: []issue.Item{
				item("blocker-open", "open", nil, "", ""),
				blockedBy(claimedBy(item("subject", "open", nil, "", ""), "pi"), "blocker-open"),
			},
			want: []string{"blocker-open"},
		},
		{
			name: "blocked and future-deferred is unavailable once",
			items: []issue.Item{
				item("blocker-progress", "in_progress", nil, "", ""),
				blockedBy(item("subject", "open", nil, "", "2026-08-20T08:00"), "blocker-progress"),
			},
		},
		{
			name: "only done satisfies the block, a deferred blocker still blocks",
			items: []issue.Item{
				item("deferred", "open", nil, "", "2026-08-20T08:00"),
				blockedBy(item("subject", "open", nil, "", ""), "deferred"),
			},
		},
		{
			name: "available Issues keep the input order",
			items: []issue.Item{
				item("second-rank", "open", intPtr(2), "2026-08-15T09:00", ""),
				item("progress", "in_progress", intPtr(1), "2026-08-15T09:00", ""),
				item("first-rank", "open", intPtr(1), "2026-08-15T09:00", ""),
				item("future", "open", nil, "2026-08-15T09:00", "2026-08-20T08:00"),
			},
			want: []string{"second-rank", "first-rank"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			before := slices.Clone(ids(c.items))
			got := list.Available(c.items, now)
			if gotIDs := ids(got); !slices.Equal(gotIDs, c.want) {
				t.Errorf("Available() = %v, want %v", gotIDs, c.want)
			}
			if after := ids(c.items); !slices.Equal(after, before) {
				t.Errorf("Available() reordered its input: %v, want %v", after, before)
			}
		})
	}
}

func TestOverdue(t *testing.T) {
	now := time.Date(2026, 8, 15, 12, 0, 0, 0, time.Local)
	withDeadline := func(status, deadline string) issue.Item {
		it := item("issue", status, nil, "", "")
		it.Issue.Frontmatter.Deadline = deadline
		return it
	}
	cases := []struct {
		name string
		it   issue.Item
		want bool
	}{
		{"past deadline is overdue", withDeadline("open", "2026-08-10T08:00"), true},
		{"future deadline is not overdue", withDeadline("open", "2026-08-20T08:00"), false},
		{"deadline exactly now is not overdue", withDeadline("open", "2026-08-15T12:00"), false},
		{"missing deadline is not overdue", withDeadline("open", ""), false},
		{"malformed deadline is not overdue", withDeadline("open", "not-a-date"), false},
		{"done issue is not overdue", withDeadline("done", "2026-08-10T08:00"), false},
		{"deferred issue can be overdue", func() issue.Item {
			it := withDeadline("open", "2026-08-10T08:00")
			it.Issue.Frontmatter.DeferredUntil = "2026-08-20T08:00"
			return it
		}(), true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := list.Overdue(c.it, now); got != c.want {
				t.Errorf("Overdue(%s) = %t, want %t", c.name, got, c.want)
			}
		})
	}
}

func TestDeferSuffix(t *testing.T) {
	now := time.Date(2026, 8, 15, 12, 0, 0, 0, time.Local)
	cases := []struct {
		name     string
		deferred string
		want     string
	}{
		{"empty has no suffix", "", ""},
		{"malformed has no suffix", "garbage", ""},
		{"past has no suffix", "2026-08-10T08:00", ""},
		{"exactly now has no suffix", "2026-08-15T12:00", ""},
		{"future gets a defer suffix", "2026-08-20T08:00", "[defer 08-20 08:00]"},
		{"future in another year includes year and zero-pads date/time", "2027-03-05T04:06", "[defer 27-03-05 04:06]"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := list.DeferSuffix(c.deferred, now); got != c.want {
				t.Errorf("DeferSuffix(%q, now) = %q, want %q", c.deferred, got, c.want)
			}
		})
	}
}

func TestDeferSuffixIncludesYearAcrossNewYear(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.Local)
	got := list.DeferSuffix("2027-01-02T08:09", now)
	if want := "[defer 27-01-02 08:09]"; got != want {
		t.Errorf("DeferSuffix across New Year = %q, want %q", got, want)
	}
}

func TestDeferralExpired(t *testing.T) {
	now := time.Date(2026, 8, 15, 12, 0, 0, 0, time.Local)
	cases := []struct {
		name     string
		deferred string
		want     bool
	}{
		{"empty is not expired", "", false},
		{"malformed is not expired", "not-a-date", false},
		{"past is expired", "2026-08-10T08:00", true},
		{"exactly now is expired", "2026-08-15T12:00", true},
		{"future is not expired", "2026-08-20T08:00", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := list.DeferralExpired(c.deferred, now); got != c.want {
				t.Errorf("DeferralExpired(%q, now) = %t, want %t", c.deferred, got, c.want)
			}
		})
	}
}

func TestExpiredSuffix(t *testing.T) {
	now := time.Date(2026, 8, 15, 12, 0, 0, 0, time.Local)
	cases := []struct {
		name     string
		deferred string
		want     string
	}{
		{"empty has no suffix", "", ""},
		{"malformed has no suffix", "garbage", ""},
		{"future has no suffix", "2026-08-20T08:00", ""},
		{"exactly now gets an expired suffix", "2026-08-15T12:00", "[expirada 08-15]"},
		{"past gets an expired suffix", "2026-08-10T08:00", "[expirada 08-10]"},
		{"suffix zero-pads month and day", "2026-03-05T04:06", "[expirada 03-05]"},
		{"prior year includes two-digit year", "2025-12-01T04:06", "[expirada 25-12-01]"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := list.ExpiredSuffix(c.deferred, now); got != c.want {
				t.Errorf("ExpiredSuffix(%q, now) = %q, want %q", c.deferred, got, c.want)
			}
		})
	}
}

func TestDeadlineSuffix(t *testing.T) {
	now := time.Date(2026, 8, 15, 12, 0, 0, 0, time.Local)
	cases := []struct {
		name     string
		deadline string
		want     string
	}{
		{"empty has no suffix", "", ""},
		{"malformed has no suffix", "garbage", ""},
		{"future has no suffix", "2026-08-20T08:00", ""},
		{"exactly now has no suffix", "2026-08-15T12:00", ""},
		{"past gets a deadline suffix", "2026-08-10T08:00", "[deadline 08-10]"},
		{"suffix zero-pads month and day", "2026-03-05T04:06", "[deadline 03-05]"},
		{"prior year includes two-digit year", "2025-12-01T04:06", "[deadline 25-12-01]"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := list.DeadlineSuffix(c.deadline, now); got != c.want {
				t.Errorf("DeadlineSuffix(%q, now) = %q, want %q", c.deadline, got, c.want)
			}
		})
	}
}

// overdueItem builds an item with a deadline and an optional
// deferred_until, for the OverdueGroups tests.
func overdueItem(id, status, deadline, deferredUntil string) issue.Item {
	it := item(id, status, nil, "", deferredUntil)
	it.Issue.Frontmatter.Deadline = deadline
	return it
}

func TestOverdueGroups(t *testing.T) {
	now := time.Date(2026, 8, 15, 12, 0, 0, 0, time.Local)
	expired := "2026-08-10T08:00"
	future := "2026-08-20T08:00"

	t.Run("partitions expired deferrals and passed deadlines", func(t *testing.T) {
		items := []issue.Item{
			overdueItem("late", "open", expired, ""),
			overdueItem("expired", "open", "", expired),
			overdueItem("quiet", "open", "", ""),
		}
		exp, late := list.OverdueGroups(items, now)
		if got := ids(exp); !slices.Equal(got, []string{"expired"}) {
			t.Errorf("expired group = %v, want [expired]", got)
		}
		if got := ids(late); !slices.Equal(got, []string{"late"}) {
			t.Errorf("late group = %v, want [late]", got)
		}
	})

	t.Run("both signals appear once in the expired group", func(t *testing.T) {
		items := []issue.Item{
			overdueItem("both", "open", expired, expired),
		}
		exp, late := list.OverdueGroups(items, now)
		if got := ids(exp); !slices.Equal(got, []string{"both"}) {
			t.Errorf("expired group = %v, want [both]", got)
		}
		if len(late) != 0 {
			t.Errorf("late group = %v, want empty", ids(late))
		}
	})

	t.Run("done is excluded from both groups", func(t *testing.T) {
		items := []issue.Item{
			overdueItem("done", "done", expired, expired),
			overdueItem("open", "open", expired, ""),
		}
		exp, late := list.OverdueGroups(items, now)
		if len(exp) != 0 {
			t.Errorf("expired group = %v, want empty", ids(exp))
		}
		if got := ids(late); !slices.Equal(got, []string{"open"}) {
			t.Errorf("late group = %v, want [open]", got)
		}
	})

	t.Run("in_progress participates", func(t *testing.T) {
		items := []issue.Item{
			overdueItem("progress", "in_progress", "", expired),
		}
		exp, late := list.OverdueGroups(items, now)
		if got := ids(exp); !slices.Equal(got, []string{"progress"}) {
			t.Errorf("expired group = %v, want [progress]", got)
		}
		if len(late) != 0 {
			t.Errorf("late group = %v, want empty", ids(late))
		}
	})

	t.Run("preserves input order within each group", func(t *testing.T) {
		items := []issue.Item{
			overdueItem("late-2", "open", expired, ""),
			overdueItem("expired-2", "open", "", expired),
			overdueItem("late-1", "open", expired, ""),
			overdueItem("expired-1", "open", "", expired),
		}
		exp, late := list.OverdueGroups(items, now)
		if got := ids(exp); !slices.Equal(got, []string{"expired-2", "expired-1"}) {
			t.Errorf("expired group = %v, want input order", got)
		}
		if got := ids(late); !slices.Equal(got, []string{"late-2", "late-1"}) {
			t.Errorf("late group = %v, want input order", got)
		}
	})

	t.Run("empty input gives empty groups", func(t *testing.T) {
		exp, late := list.OverdueGroups(nil, now)
		if len(exp) != 0 || len(late) != 0 {
			t.Errorf("groups = (%v, %v), want empty", ids(exp), ids(late))
		}
	})

	t.Run("future deferral with passed deadline is late", func(t *testing.T) {
		items := []issue.Item{
			overdueItem("later", "open", expired, future),
		}
		exp, late := list.OverdueGroups(items, now)
		if len(exp) != 0 {
			t.Errorf("expired group = %v, want empty", ids(exp))
		}
		if got := ids(late); !slices.Equal(got, []string{"later"}) {
			t.Errorf("late group = %v, want [later]", got)
		}
	})

	t.Run("malformed values participate in no group", func(t *testing.T) {
		items := []issue.Item{
			overdueItem("bad", "open", "garbage", "garbage"),
		}
		exp, late := list.OverdueGroups(items, now)
		if len(exp) != 0 || len(late) != 0 {
			t.Errorf("groups = (%v, %v), want empty", ids(exp), ids(late))
		}
	})
}

func TestVisible(t *testing.T) {
	now := time.Date(2026, 8, 15, 12, 0, 0, 0, time.Local)
	open := item("open", "open", nil, "", "")
	progress := item("progress", "in_progress", nil, "", "")
	done := item("done", "done", nil, "", "")
	custom := item("custom", "blocked", nil, "", "")
	futureDeferred := item("future", "open", nil, "", "2026-08-20T08:00")
	pastDeferred := item("past", "open", nil, "", "2026-08-10T08:00")
	doneDeferred := item("doned", "done", nil, "", "2099-01-01T00:00")
	deferredAtNow := item("at-now", "open", nil, "", "2026-08-15T12:00")
	malformedDeferred := item("malformed", "open", nil, "", "someday")
	progressDeferred := item("progress-deferred", "in_progress", nil, "", "2026-08-20T08:00")
	customDeferred := item("custom-deferred", "blocked", nil, "", "2026-08-20T08:00")
	labeledDeferred := labeled("labeled-deferred", "open", []string{"compras"}, "2026-08-20T08:00")
	labeledExpired := labeled("labeled-expired", "open", []string{"compras"}, "2026-08-10T08:00")

	cases := []struct {
		name string
		it   issue.Item
		opts list.Options
		want bool
	}{
		{"default shows open", open, list.Options{}, true},
		{"default shows in_progress", progress, list.Options{}, true},
		{"default shows a custom status", custom, list.Options{}, true},
		{"default hides done", done, list.Options{}, false},
		{"default shows future-deferred", futureDeferred, list.Options{}, true},
		{"default shows past-deferred (available)", pastDeferred, list.Options{}, true},
		{"done hides even with a future deferral", doneDeferred, list.Options{}, false},
		{"all shows done", done, list.Options{All: true}, true},
		{"all shows future-deferred", futureDeferred, list.Options{All: true}, true},
		{"all shows done even with a future deferral", doneDeferred, list.Options{All: true}, true},
		{"status done shows done without all", done, list.Options{Status: "done"}, true},
		{"status in_progress shows only it", progress, list.Options{Status: "in_progress"}, true},
		{"status in_progress hides open", open, list.Options{Status: "in_progress"}, false},
		{"status open shows future-deferred", futureDeferred, list.Options{Status: "open"}, true},
		{"label matches", labeled("a", "open", []string{"compras"}, ""), list.Options{Labels: []string{"compras"}}, true},
		{"label any-match", labeled("a", "open", []string{"saude"}, ""), list.Options{Labels: []string{"compras", "saude"}}, true},
		{"label mismatch hides", labeled("a", "open", []string{"saude"}, ""), list.Options{Labels: []string{"compras"}}, false},
		{"unlabelled issue vs label filter hides", open, list.Options{Labels: []string{"compras"}}, false},

		{"deferred shows a future deferral", futureDeferred, list.Options{Deferred: true}, true},
		{"deferred hides an issue without a deferral", open, list.Options{Deferred: true}, false},
		{"deferred hides an expired deferral", pastDeferred, list.Options{Deferred: true}, false},
		{"deferred hides a deferral that falls exactly at now", deferredAtNow, list.Options{Deferred: true}, false},
		{"deferred hides a malformed deferral", malformedDeferred, list.Options{Deferred: true}, false},
		{"deferred shows an in_progress issue with a future deferral", progressDeferred, list.Options{Deferred: true}, true},
		{"deferred shows a custom status with a future deferral", customDeferred, list.Options{Deferred: true}, true},
		{"deferred keeps done hidden by default", doneDeferred, list.Options{Deferred: true}, false},
		{"deferred with all shows done with a future deferral", doneDeferred, list.Options{Deferred: true, All: true}, true},
		{"deferred with status done shows done with a future deferral", doneDeferred, list.Options{Deferred: true, Status: "done"}, true},
		{"deferred with a matching status shows", progressDeferred, list.Options{Deferred: true, Status: "in_progress"}, true},
		{"deferred with another status hides", progressDeferred, list.Options{Deferred: true, Status: "open"}, false},
		{"deferred with a matching label shows", labeledDeferred, list.Options{Deferred: true, Labels: []string{"compras"}}, true},
		{"deferred with another label hides", labeledDeferred, list.Options{Deferred: true, Labels: []string{"saude"}}, false},
		{"deferred with a matching label still hides an expired deferral", labeledExpired, list.Options{Deferred: true, Labels: []string{"compras"}}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := list.Visible(c.it, c.opts, now); got != c.want {
				t.Errorf("Visible(%s) = %t, want %t", c.name, got, c.want)
			}
		})
	}
}

func TestPickNextChoosesLowestRankedAvailableOpenIssue(t *testing.T) {
	now := time.Date(2026, 8, 15, 12, 0, 0, 0, time.Local)
	items := []issue.Item{
		item("backlog-old", "open", nil, "2020-01-01T10:00", ""),
		item("rank-two", "open", intPtr(2), "2026-08-14T10:00", ""),
		item("rank-one", "open", intPtr(1), "2026-08-15T10:00", ""),
		item("in-progress", "in_progress", intPtr(-1), "2026-08-13T10:00", ""),
		item("done", "done", intPtr(-2), "2026-08-12T10:00", ""),
		item("deferred", "open", intPtr(-3), "2026-08-11T10:00", "2026-08-20T08:00"),
	}

	got, err := list.PickNext(items, now)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "rank-one" {
		t.Errorf("PickNext() = %s, want rank-one", got.ID)
	}
}

func TestPickNextUsesAvailableBacklogWhenNoRankedCandidate(t *testing.T) {
	now := time.Date(2026, 8, 15, 12, 0, 0, 0, time.Local)
	items := []issue.Item{
		item("future-old", "open", nil, "2020-01-01T10:00", "2026-08-20T08:00"),
		item("backlog-newer", "open", nil, "2026-08-16T10:00", ""),
		item("backlog-id-b", "open", nil, "2026-08-15T10:00", ""),
		item("backlog-id-a", "open", nil, "2026-08-15T10:00", ""),
	}

	got, err := list.PickNext(items, now)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "backlog-id-a" {
		t.Errorf("PickNext() = %s, want backlog-id-a", got.ID)
	}
}

func TestPickNextTreatsDeferredUntilNowAsAvailable(t *testing.T) {
	now := time.Date(2026, 8, 15, 12, 0, 0, 0, time.Local)
	items := []issue.Item{
		item("at-now", "open", intPtr(1), "2026-08-15T10:00", "2026-08-15T12:00"),
	}

	got, err := list.PickNext(items, now)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "at-now" {
		t.Errorf("PickNext() = %s, want at-now", got.ID)
	}
}

func TestStatusByID(t *testing.T) {
	items := []issue.Item{
		item("a", "open", nil, "", ""),
		item("b", "in_progress", nil, "", ""),
		item("c", "done", nil, "", ""),
	}
	got := list.StatusByID(items)
	if len(got) != 3 || got["a"] != "open" || got["b"] != "in_progress" || got["c"] != "done" {
		t.Errorf("StatusByID = %v", got)
	}
}

// blockedByItem builds an item that lists blockers in blocked_by.
func blockedByItem(id, status string, blockedBy []string) issue.Item {
	it := item(id, status, nil, "", "")
	it.Issue.Frontmatter.BlockedBy = blockedBy
	return it
}

func TestBlocked(t *testing.T) {
	byID := list.StatusByID([]issue.Item{
		item("done", "done", nil, "", ""),
		item("open", "open", nil, "", ""),
		item("progress", "in_progress", nil, "", ""),
	})
	tests := []struct {
		name      string
		blockedBy []string
		want      bool
	}{
		{"no blockers", nil, false},
		{"all blockers done", []string{"done"}, false},
		{"open blocker", []string{"open"}, true},
		{"in_progress blocker", []string{"progress"}, true},
		{"any blocker not done", []string{"done", "open"}, true},
		{"unknown blocker ID stays blocked", []string{"ghost"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := list.Blocked(tt.blockedBy, byID); got != tt.want {
				t.Errorf("Blocked(%v) = %v, want %v", tt.blockedBy, got, tt.want)
			}
		})
	}
}

func TestPickNextSkipsBlockedIssues(t *testing.T) {
	now := time.Date(2026, 8, 15, 12, 0, 0, 0, time.Local)
	items := []issue.Item{
		blockedByItem("blocked-rank-one", "open", []string{"open-blocker"}),
		blockedByItem("open-blocker", "open", nil),
		blockedByItem("blocked-by-done", "open", []string{"done-blocker"}),
		blockedByItem("done-blocker", "done", nil),
	}

	got, err := list.PickNext(items, now)
	if err != nil {
		t.Fatal(err)
	}
	// open-blocker has no rank and is available; blocked-by-done is
	// unblocked and available — the oldest Backlog by created_at wins,
	// and both blocked-by-open and blocked-by-done have equal created_at,
	// so the tie-break is the ID.
	if got.ID != "blocked-by-done" {
		t.Errorf("PickNext() = %s, want blocked-by-done", got.ID)
	}
}

func TestPickNextRejectsWhenEverythingIsBlocked(t *testing.T) {
	now := time.Date(2026, 8, 15, 12, 0, 0, 0, time.Local)
	items := []issue.Item{
		blockedByItem("a", "open", []string{"b"}),
		blockedByItem("b", "in_progress", nil),
	}

	if _, err := list.PickNext(items, now); err == nil || !strings.Contains(err.Error(), "no available") {
		t.Fatalf("PickNext() error = %v, want no-available error", err)
	}
}

func TestPickNextDoesNotReorderInput(t *testing.T) {
	now := time.Date(2026, 8, 15, 12, 0, 0, 0, time.Local)
	items := []issue.Item{
		item("backlog", "open", nil, "2026-08-16T10:00", ""),
		item("ranked", "open", intPtr(1), "2026-08-15T10:00", ""),
	}

	if _, err := list.PickNext(items, now); err != nil {
		t.Fatal(err)
	}
	if got := ids(items); !slices.Equal(got, []string{"backlog", "ranked"}) {
		t.Errorf("PickNext reordered input: %v", got)
	}
}

func TestPickNextRejectsDuplicateRanks(t *testing.T) {
	now := time.Date(2026, 8, 15, 12, 0, 0, 0, time.Local)
	items := []issue.Item{
		item("open", "open", intPtr(1), "2026-08-15T10:00", ""),
		item("in-progress", "in_progress", intPtr(1), "2026-08-15T11:00", ""),
	}

	if _, err := list.PickNext(items, now); err == nil || !strings.Contains(err.Error(), "duplicate rank") {
		t.Fatalf("PickNext() error = %v, want duplicate-rank error", err)
	}
}

func TestPickNextRejectsWhenNothingIsAvailable(t *testing.T) {
	now := time.Date(2026, 8, 15, 12, 0, 0, 0, time.Local)
	cases := []struct {
		name  string
		items []issue.Item
	}{
		{name: "empty vault"},
		{name: "no open issues", items: []issue.Item{
			item("progress", "in_progress", nil, "2026-08-15T10:00", ""),
			item("done", "done", nil, "2026-08-15T11:00", ""),
		}},
		{name: "all open issues deferred", items: []issue.Item{
			item("future", "open", nil, "2026-08-15T10:00", "2026-08-20T08:00"),
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := list.PickNext(tc.items, now); err == nil || !strings.Contains(err.Error(), "no available") {
				t.Fatalf("PickNext() error = %v, want no-available error", err)
			}
		})
	}
}

func TestDuplicateRanks(t *testing.T) {
	t.Run("no duplicates", func(t *testing.T) {
		got := list.DuplicateRanks([]issue.Item{
			item("a", "open", intPtr(1), "", ""),
			item("b", "open", intPtr(2), "", ""),
			item("c", "open", nil, "", ""),
		})
		if len(got) != 0 {
			t.Errorf("DuplicateRanks = %v, want empty", got)
		}
	})

	t.Run("nil rank is never a duplicate", func(t *testing.T) {
		got := list.DuplicateRanks([]issue.Item{
			item("a", "open", nil, "", ""),
			item("b", "open", nil, "", ""),
			item("c", "open", nil, "", ""),
		})
		if len(got) != 0 {
			t.Errorf("DuplicateRanks = %v, want empty", got)
		}
	})

	t.Run("multiple duplicates sorted ascending", func(t *testing.T) {
		got := list.DuplicateRanks([]issue.Item{
			item("a", "open", intPtr(3), "", ""),
			item("b", "open", intPtr(1), "", ""),
			item("c", "open", nil, "", ""),
			item("d", "open", intPtr(1), "", ""),
			item("e", "open", intPtr(3), "", ""),
		})
		want := []int{1, 3}
		if !slices.Equal(got, want) {
			t.Errorf("DuplicateRanks = %v, want %v", got, want)
		}
	})

	t.Run("nil input has no duplicates", func(t *testing.T) {
		if got := list.DuplicateRanks(nil); len(got) != 0 {
			t.Errorf("DuplicateRanks(nil) = %v, want empty", got)
		}
	})
}
