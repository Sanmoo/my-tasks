Feature: List issues

  mt list shows the vault's issues in priority order — ranked first
  (lowest rank first), then the Backlog by created_at, then ID — with a
  status glyph per line. Only done issues are hidden by default (--all
  shows them too); future-deferred issues are always shown, marked with
  [defer MM-DD HH:MM] in the current local calendar year and [defer
  YY-MM-DD HH:MM] otherwise; --status and --label narrow the view, and
  so does --deferred, which keeps only the future-deferred issues; a
  duplicate rank prints a warning to stderr. The ordering comparator is
  decision-dense pure logic covered at Seam 2 (internal/list); these
  scenarios cover the process: the compiled binary against a temporary
  Vault.

  Scenario: list orders by rank then backlog created_at then id
    Given the file "<vault>/issues/pkm-002.md" is written with:
      """
      ---
      title: rank two
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      rank: 2
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-004.md" is written with:
      """
      ---
      title: backlog newer
      status: open
      labels: []
      created_at: 2026-01-03T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: rank one
      status: open
      labels: []
      created_at: 2026-01-05T10:00
      rank: 1
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-003.md" is written with:
      """
      ---
      title: backlog older
      status: open
      labels: []
      created_at: 2026-01-02T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt list --vault <vault>`
    Then the exit code is 0
    And stdout matches "(?s)○ pkm-001\s+rank one.*○ pkm-002\s+rank two.*○ pkm-003\s+backlog older.*○ pkm-004\s+backlog newer"

  Scenario: list shows the status glyph and a fallback for custom statuses
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: open one
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-002.md" is written with:
      """
      ---
      title: progress two
      status: in_progress
      labels: []
      created_at: 2026-01-01T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-003.md" is written with:
      """
      ---
      title: done three
      status: done
      labels: []
      created_at: 2026-01-01T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-004.md" is written with:
      """
      ---
      title: blocked four
      status: blocked
      labels: []
      created_at: 2026-01-01T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt list --vault <vault> --all`
    Then the exit code is 0
    And stdout contains "○ pkm-001"
    And stdout contains "◐ pkm-002"
    And stdout contains "● pkm-003"
    And stdout contains "? pkm-004"

  Scenario: done issues are hidden by default and shown with --all
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: alive
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-002.md" is written with:
      """
      ---
      title: closed
      status: done
      labels: []
      created_at: 2026-01-01T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt list --vault <vault>`
    Then the exit code is 0
    And stdout contains "pkm-001"
    And stdout does not contain "pkm-002"
    When I run `mt list --vault <vault> --all`
    Then the exit code is 0
    And stdout contains "pkm-002"

  Scenario: future-deferred issues are always visible with a [defer ...] suffix; --all only adds done
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: available
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-002.md" is written with:
      """
      ---
      title: deferred future
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      deferred_until: 2999-06-15T14:30
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-003.md" is written with:
      """
      ---
      title: deferred past
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      deferred_until: 2000-03-10T09:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt list --vault <vault>`
    Then the exit code is 0
    And stdout contains "pkm-001"
    And stdout contains "pkm-002  deferred future [defer 99-06-15 14:30]"
    And stdout contains "pkm-003"
    When I run `mt list --vault <vault> --all`
    Then the exit code is 0
    And stdout contains "pkm-002  deferred future [defer 99-06-15 14:30]"
    And stdout does not contain "pkm-003  deferred past [defer"

  Scenario: list filters by status
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: open one
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-002.md" is written with:
      """
      ---
      title: progress two
      status: in_progress
      labels: []
      created_at: 2026-01-01T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-003.md" is written with:
      """
      ---
      title: done three
      status: done
      labels: []
      created_at: 2026-01-01T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt list --vault <vault> --status in_progress`
    Then the exit code is 0
    And stdout contains "pkm-002"
    And stdout does not contain "pkm-001"
    And stdout does not contain "pkm-003"
    When I run `mt list --vault <vault> --status done`
    Then the exit code is 0
    And stdout contains "pkm-003"
    And stdout does not contain "pkm-001"

  Scenario: list filters by label
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: compras issue
      status: open
      labels: [compras, familia]
      created_at: 2026-01-01T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-002.md" is written with:
      """
      ---
      title: saude issue
      status: open
      labels: [saude]
      created_at: 2026-01-01T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt list --vault <vault> --label compras`
    Then the exit code is 0
    And stdout contains "pkm-001"
    And stdout does not contain "pkm-002"
    When I run `mt list --vault <vault> --label saude`
    Then the exit code is 0
    And stdout contains "pkm-002"
    And stdout does not contain "pkm-001"
    When I run `mt list --vault <vault> --label compras --label saude`
    Then the exit code is 0
    And stdout contains "pkm-001"
    And stdout contains "pkm-002"

  Scenario: --deferred keeps only the future deferrals, in the Fila, with the usual line and suffixes
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: available
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-002.md" is written with:
      """
      ---
      title: deferred rank two
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      rank: 2
      deferred_until: 2999-06-15T14:30
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-003.md" is written with:
      """
      ---
      title: deferred backlog
      status: open
      labels: []
      created_at: 2026-01-02T10:00
      deferred_until: 2999-01-02T09:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-004.md" is written with:
      """
      ---
      title: deferred rank one
      status: in_progress
      labels: []
      created_at: 2026-01-01T10:00
      rank: 1
      deferred_until: 2999-12-31T23:59
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-005.md" is written with:
      """
      ---
      title: deferral expired
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      deferred_until: 2000-03-10T09:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-006.md" is written with:
      """
      ---
      title: done with a future deferral
      status: done
      labels: []
      created_at: 2026-01-01T10:00
      deferred_until: 2999-02-03T08:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-007.md" is written with:
      """
      ---
      title: deferred custom status
      status: waiting
      labels: []
      created_at: 2026-01-01T09:00
      deferred_until: 2999-03-04T07:30
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-008.md" is written with:
      """
      ---
      title: malformed deferral
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      deferred_until: 2999-06-15
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-009.md" is written with:
      """
      ---
      title: deferred and blocked
      status: open
      labels: []
      created_at: 2026-01-03T10:00
      blocked_by: [pkm-001]
      deferred_until: 2999-04-05T06:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt list --vault <vault> --deferred`
    Then the exit code is 0
    And stdout matches "(?s)◐ pkm-004  deferred rank one \[defer 99-12-31 23:59\].*○ pkm-002  deferred rank two \[defer 99-06-15 14:30\].*\? pkm-007  deferred custom status \[defer 99-03-04 07:30\].*○ pkm-003  deferred backlog \[defer 99-01-02 09:00\].*○ pkm-009  deferred and blocked \[defer 99-04-05 06:00\] \[blocked\]"
    And stdout does not contain "pkm-001"
    And stdout does not contain "pkm-005"
    And stdout does not contain "pkm-006"
    And stdout does not contain "pkm-008"

  Scenario: --deferred composes with --all, --status and --label as one more narrowing
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: compras open
      status: open
      labels: [compras]
      created_at: 2026-01-01T10:00
      deferred_until: 2999-05-01T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-002.md" is written with:
      """
      ---
      title: saude open
      status: open
      labels: [saude]
      created_at: 2026-01-02T10:00
      deferred_until: 2999-05-02T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-003.md" is written with:
      """
      ---
      title: compras in progress
      status: in_progress
      labels: [compras]
      created_at: 2026-01-03T10:00
      deferred_until: 2999-05-03T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-004.md" is written with:
      """
      ---
      title: compras done
      status: done
      labels: [compras]
      created_at: 2026-01-04T10:00
      deferred_until: 2999-05-04T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-005.md" is written with:
      """
      ---
      title: compras without deferral
      status: open
      labels: [compras]
      created_at: 2026-01-05T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt list --vault <vault> --deferred`
    Then the exit code is 0
    And stdout contains "pkm-001"
    And stdout contains "pkm-002"
    And stdout contains "pkm-003"
    And stdout does not contain "pkm-004"
    And stdout does not contain "pkm-005"
    When I run `mt list --vault <vault> --deferred --all`
    Then the exit code is 0
    And stdout contains "pkm-001"
    And stdout contains "pkm-002"
    And stdout contains "pkm-003"
    And stdout contains "● pkm-004  compras done [defer 99-05-04 10:00]"
    And stdout does not contain "pkm-005"
    When I run `mt list --vault <vault> --deferred --status done`
    Then the exit code is 0
    And stdout contains "● pkm-004  compras done [defer 99-05-04 10:00]"
    And stdout does not contain "pkm-001"
    And stdout does not contain "pkm-002"
    And stdout does not contain "pkm-003"
    When I run `mt list --vault <vault> --deferred --status in_progress`
    Then the exit code is 0
    And stdout contains "◐ pkm-003  compras in progress [defer 99-05-03 10:00]"
    And stdout does not contain "pkm-001"
    And stdout does not contain "pkm-002"
    And stdout does not contain "pkm-004"
    When I run `mt list --vault <vault> --deferred --label compras`
    Then the exit code is 0
    And stdout contains "pkm-001"
    And stdout contains "pkm-003"
    And stdout does not contain "pkm-002"
    And stdout does not contain "pkm-004"
    And stdout does not contain "pkm-005"

  Scenario: --deferred prints nothing and exits 0 when no issue has a future deferral
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: available
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-002.md" is written with:
      """
      ---
      title: deferral expired
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      deferred_until: 2000-03-10T09:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt list --vault <vault> --deferred`
    Then the exit code is 0
    And stdout is empty

  Scenario: --deferred still warns about a duplicate rank found anywhere in the vault
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: first
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      rank: 1
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-002.md" is written with:
      """
      ---
      title: second
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      rank: 1
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-003.md" is written with:
      """
      ---
      title: deferred
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      deferred_until: 2999-06-15T14:30
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt list --vault <vault> --deferred`
    Then the exit code is 0
    And stderr contains "Warning: duplicate rank: 1"
    And stdout contains "pkm-003  deferred [defer 99-06-15 14:30]"
    And stdout does not contain "pkm-001"
    And stdout does not contain "pkm-002"

  Scenario: --deferred resolves the vault by @bookmark like the other filters
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: available
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-002.md" is written with:
      """
      ---
      title: deferred
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      deferred_until: 2999-06-15T14:30
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt bookmark add pkm <vault>`
    Then the exit code is 0
    When I run `mt list @pkm --deferred`
    Then the exit code is 0
    And stdout contains "pkm-002  deferred [defer 99-06-15 14:30]"
    And stdout does not contain "pkm-001"

  Scenario: the list help describes --deferred
    When I run `mt list --help`
    Then the exit code is 0
    And stdout contains "--deferred"
    And stdout contains "only issues with a future deferral"

  Scenario: list warns about a duplicate rank
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: first
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      rank: 1
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-002.md" is written with:
      """
      ---
      title: second
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      rank: 1
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt list --vault <vault>`
    Then the exit code is 0
    And stderr contains "Warning: duplicate rank: 1"
    And stdout contains "pkm-001"
    And stdout contains "pkm-002"

  Scenario: list without a vault fails with instructions
    When I run `mt list`
    Then the exit code is 1
    And stderr contains "@bookmark"
    And stderr contains "--vault"
    And stderr contains "default"
