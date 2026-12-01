Feature: List issues

  mt list shows the vault's issues in priority order — ranked first
  (lowest rank first), then the Backlog by created_at, then ID — with a
  status glyph per line. Only done issues are hidden by default (--all
  shows them too); future-deferred issues are always shown, marked with
  a [defer MM-DD HH:MM] suffix; --deferred, --status and --label narrow
  the view; a duplicate rank prints a warning to stderr. The ordering
  comparator is decision-dense pure logic covered at Seam 2 (internal/list); these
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
    And stdout contains "pkm-002  deferred future [defer 06-15 14:30]"
    And stdout contains "pkm-003"
    When I run `mt list --vault <vault> --all`
    Then the exit code is 0
    And stdout contains "pkm-002  deferred future [defer 06-15 14:30]"
    And stdout does not contain "pkm-003  deferred past [defer"

  Scenario: --deferred shows only future deferrals in Fila order and composes with filters
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: future open
      status: open
      labels: [compras]
      created_at: 2026-01-01T10:00
      rank: 1
      deferred_until: 2999-06-15T14:30
      blocked_by: [pkm-008]
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-002.md" is written with:
      """
      ---
      title: future progress
      status: in_progress
      labels: [saude]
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
      title: future custom
      status: paused
      labels: [pessoal]
      created_at: 2026-01-02T10:00
      deferred_until: 2999-06-15T14:30
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-010.md" is written with:
      """
      ---
      title: future backlog older
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      deferred_until: 2999-06-15T14:30
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-004.md" is written with:
      """
      ---
      title: future done
      status: done
      labels: [compras]
      created_at: 2026-01-01T10:00
      rank: 4
      deferred_until: 2999-06-15T14:30
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-005.md" is written with:
      """
      ---
      title: no deferral
      status: open
      labels: [compras]
      created_at: 2026-01-01T10:00
      rank: 5
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-006.md" is written with:
      """
      ---
      title: expired
      status: open
      labels: [saude]
      created_at: 2026-01-01T10:00
      rank: 6
      deferred_until: 2000-03-10T09:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-007.md" is written with:
      """
      ---
      title: malformed
      status: open
      labels: [pessoal]
      created_at: 2026-01-01T10:00
      rank: 7
      deferred_until: not-a-date
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-008.md" is written with:
      """
      ---
      title: blocker
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      rank: 8
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-009.md" is written with:
      """
      ---
      title: another unfiltered issue
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      rank: 8
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt list --vault <vault> --deferred`
    Then the exit code is 0
    And stdout matches "(?s)○ pkm-001\s+future open \[defer 06-15 14:30\] \[blocked\].*◐ pkm-002\s+future progress \[defer 06-15 14:30\].*○ pkm-010\s+future backlog older \[defer 06-15 14:30\].*\? pkm-003\s+future custom \[defer 06-15 14:30\]"
    And stdout does not contain "pkm-004"
    And stdout does not contain "pkm-005"
    And stdout does not contain "pkm-006"
    And stdout does not contain "pkm-007"
    And stderr contains "Warning: duplicate rank: 8"
    When I run `mt list --vault <vault> --deferred --all`
    Then the exit code is 0
    And stdout contains "● pkm-004  future done [defer 06-15 14:30]"
    And stdout does not contain "pkm-005"
    When I run `mt list --vault <vault> --deferred --label saude`
    Then the exit code is 0
    And stdout contains "pkm-002  future progress"
    And stdout does not contain "pkm-001"
    And stdout does not contain "pkm-003"
    When I run `mt list --vault <vault> --deferred --status in_progress`
    Then the exit code is 0
    And stdout contains "◐ pkm-002  future progress [defer 06-15 14:30]"
    And stdout does not contain "pkm-001"
    And stdout does not contain "pkm-003"

  Scenario: --deferred returns empty output successfully when no deferral is future
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: expired
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      deferred_until: 2000-03-10T09:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-002.md" is written with:
      """
      ---
      title: malformed
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      deferred_until: not-a-date
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-003.md" is written with:
      """
      ---
      title: not deferred
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt list --vault <vault> --deferred`
    Then the exit code is 0
    And stdout is empty

  Scenario: --deferred resolves an @bookmark vault
    Given the file "<base>/config/mt/config.yaml" is written with:
      """
      default: tasks
      bookmarks:
        tasks: <vault>
      """
    And the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: bookmarked future
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      deferred_until: 2999-06-15T14:30
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt list @tasks --deferred`
    Then the exit code is 0
    And stdout contains "pkm-001  bookmarked future [defer 06-15 14:30]"

  Scenario: list help describes --deferred
    When I run `mt list --help`
    Then the exit code is 0
    And stdout contains "--deferred"
    And stdout contains "only issues with a future deferral"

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
