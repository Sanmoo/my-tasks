package issue

// The status-transition rules of an Issue. They encode the special
// behaviors of the spec: done closes a non-recurring Issue (stamps
// completed_at), a recurring Occurrence reopens the same Issue for its next
// cycle, reopen clears the work timestamps, and pick-next starts an Issue
// (stamps started_at). Everything else — the free transition of `mt status` —
// is a bare field write with no timestamps and no state machine.

// Done returns i closed: status "done" and completed_at stamped with
// now. started_at is preserved — done records completion, not a fresh
// start.
func (i Issue) Done(now string) Issue {
	i.Frontmatter.Status = "done"
	i.Frontmatter.CompletedAt = now
	return i
}

// Reopen returns i reopened: status "open" with completed_at, started_at
// and claimed_by cleared — reopening returns the Issue to the state
// "nobody has it". Every other field is untouched; done preserves the
// claim as history.
func (i Issue) Reopen() Issue {
	i.Frontmatter.Status = "open"
	i.Frontmatter.CompletedAt = ""
	i.Frontmatter.StartedAt = ""
	i.Frontmatter.ClaimedBy = ""
	return i
}

// CompleteOccurrence returns i ready for its next recurring cycle. The
// recurrence remains configured; the completed cycle's deferral is replaced
// by next and no closed-work timestamps or active claim carry forward.
func (i Issue) CompleteOccurrence(next string) Issue {
	i.Frontmatter.Status = "open"
	i.Frontmatter.DeferredUntil = next
	i.Frontmatter.StartedAt = ""
	i.Frontmatter.CompletedAt = ""
	i.Frontmatter.ClaimedBy = ""
	return i
}

// SetStatus returns i with its status set to s. It is the free
// transition of `mt status`: no timestamps are touched.
func (i Issue) SetStatus(s string) Issue {
	i.Frontmatter.Status = s
	return i
}

// Start returns i started: status "in_progress" and started_at stamped
// with now. It is the special transition used by `mt pick-next`.
func (i Issue) Start(now string) Issue {
	i.Frontmatter.Status = "in_progress"
	i.Frontmatter.StartedAt = now
	return i
}
