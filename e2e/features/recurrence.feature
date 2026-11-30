Feature: Recurring Issues

  An Issue with recur records each completion as one Comment and defers the
  same Issue to the next calendar occurrence. The command and files are
  observed through the compiled CLI process; the cron calculation is covered
  at the pure-domain seam.

  Background:
    When I run `mt init --prefix pkm <vault>`
    Then the exit code is 0

  Scenario: done records one occurrence and preserves the recurring Issue
    Given the file "<vault>/issues/pkm-002.md" is written with:
      """
      ---
      title: blocker
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: filter maintenance
      status: in_progress
      labels: [routine]
      created_at: 2026-01-01T10:00
      rank: 3
      deferred_until: 2099-01-01T10:15
      started_at: 2026-01-02T10:00
      claimed_by: session-7
      blocked_by: [pkm-002]
      recur: "@daily"
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt done --vault <vault> pkm-001 "filtro limpo"`
    Then the exit code is 0
    And stdout contains "pkm-001 recurs: deferred until 2099-01-02T00:00: filter maintenance"
    And the file "<vault>/issues/pkm-001.md" contains "status: open"
    And the file "<vault>/issues/pkm-001.md" contains "deferred_until: 2099-01-02T00:00"
    And the file "<vault>/issues/pkm-001.md" contains "recur:"
    And the file "<vault>/issues/pkm-001.md" contains "rank: 3"
    And the file "<vault>/issues/pkm-001.md" contains "labels: [routine]"
    And the file "<vault>/issues/pkm-001.md" contains "blocked_by: [pkm-002]"
    And the file "<vault>/issues/pkm-001.md" does not contain "started_at:"
    And the file "<vault>/issues/pkm-001.md" does not contain "completed_at:"
    And the file "<vault>/issues/pkm-001.md" does not contain "claimed_by:"
    And the file "<vault>/issues/pkm-001.md" contains "Concluída; próxima ocorrência em 2099-01-02T00:00"
    And the file "<vault>/issues/pkm-001.md" contains "filtro limpo"
    And the file "<vault>/issues/pkm-001.md" contains 1 occurrences of "<!-- comment: "
    When I run `mt list --vault <vault>`
    Then the exit code is 0
    And stdout contains "pkm-001"
    And stdout contains "[defer 99-01-02 00:00]"
    And stdout does not contain "[recur]"
    When I run `mt ready --vault <vault>`
    Then the exit code is 0
    And stdout contains "pkm-002"
    And stdout does not contain "pkm-001"
    When I run `mt pick-next --vault <vault>`
    Then the exit code is 0
    And stdout does not contain "pkm-001"
    And the file "<vault>/issues/pkm-001.md" contains "status: open"

  Scenario: missed weekly occurrences are skipped when the Issue is done late
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: routine
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      deferred_until: 2000-01-01T00:00
      recur: "@weekly"
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt done --vault <vault> pkm-001`
    Then the exit code is 0
    And stdout matches "pkm-001 recurs: deferred until [0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}: routine"
    And the file "<vault>/issues/pkm-001.md" matches "deferred_until: [0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}"
    And the file "<vault>/issues/pkm-001.md" does not contain "deferred_until: 2000-01-01T00:00"
    And the file "<vault>/issues/pkm-001.md" contains "Concluída; próxima ocorrência em "
    And the file "<vault>/issues/pkm-001.md" contains 1 occurrences of "<!-- comment: "

  Scenario: early completion counts from the scheduled deferral
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: routine
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      deferred_until: 2099-01-01T10:00
      recur: "0 5 * * 0"
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt done --vault <vault> pkm-001`
    Then the exit code is 0
    And stdout contains "pkm-001 recurs: deferred until 2099-01-04T05:00: routine"
    And the file "<vault>/issues/pkm-001.md" contains "deferred_until: 2099-01-04T05:00"

  Scenario: close is an alias and also schedules a recurring Issue
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: routine
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      deferred_until: 2099-01-01T10:15
      recur: "@daily"
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt close --vault <vault> pkm-001`
    Then the exit code is 0
    And stdout contains "pkm-001 recurs: deferred until 2099-01-02T00:00: routine"
    And the file "<vault>/issues/pkm-001.md" contains "status: open"
    And the file "<vault>/issues/pkm-001.md" does not contain "completed_at:"

  Scenario: done stop closes the Issue and removes recurrence
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: routine
      status: in_progress
      labels: []
      created_at: 2026-01-01T10:00
      started_at: 2026-01-02T10:00
      recur: "@daily"
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt done --stop --vault <vault> pkm-001 "rotina encerrada"`
    Then the exit code is 0
    And stdout contains "pkm-001 is now done: routine"
    And the file "<vault>/issues/pkm-001.md" contains "status: done"
    And the file "<vault>/issues/pkm-001.md" matches "completed_at: [0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}"
    And the file "<vault>/issues/pkm-001.md" does not contain "recur:"
    And the file "<vault>/issues/pkm-001.md" contains "rotina encerrada"

  Scenario: done stop without recurrence is a usage error and does not mutate
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: one-off
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt done --stop --vault <vault> pkm-001`
    Then the exit code is 2
    And stderr contains "done --stop requires an Issue with recur"
    And the file "<vault>/issues/pkm-001.md" contains "status: open"
    And the file "<vault>/issues/pkm-001.md" does not contain "completed_at:"

  Scenario: the free status transition to done does not reschedule
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: routine
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      deferred_until: 2099-01-01T10:15
      recur: "@daily"
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt status --vault <vault> pkm-001 done`
    Then the exit code is 0
    And the file "<vault>/issues/pkm-001.md" contains "status: done"
    And the file "<vault>/issues/pkm-001.md" contains "deferred_until: 2099-01-01T10:15"
    And the file "<vault>/issues/pkm-001.md" contains "recur: "
    And the file "<vault>/issues/pkm-001.md" does not contain "completed_at:"
    And the file "<vault>/issues/pkm-001.md" does not contain "<!-- comment: "

  Scenario: check accepts a valid recurring Issue even when its status is done
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: routine
      status: done
      labels: []
      created_at: 2026-01-01T10:00
      recur: "@daily"
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt check --vault <vault>`
    Then the exit code is 0
    And stdout contains "OK"

  Scenario: check rejects an invalid recurrence rule
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: routine
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      recur: "1w"
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt check --vault <vault>`
    Then the exit code is 1
    And stderr contains "invalid recur"
    And stderr contains "pkm-001"

  Scenario: check rejects a timezone-prefixed recurrence rule
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: routine
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      recur: "TZ=America/New_York 0 5 * * *"
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt check --vault <vault>`
    Then the exit code is 1
    And stderr contains "invalid recur"
    And stderr contains "pkm-001"

  Scenario: check suggests quoting an unquoted wildcard recurrence
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: routine
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      recur: * * * * *
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt check --vault <vault>`
    Then the exit code is 1
    And stderr contains "malformed frontmatter"
    And stderr contains "quote recur in double quotes"

  Scenario: show renders the recurrence metadata line
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: routine
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      recur: "@weekly"
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When I run `mt show --vault <vault> pkm-001`
    Then the exit code is 0
    And stdout contains "Recur: @weekly"

  Scenario: recurrence can be set through edit without a create flag
    Given the file "<vault>/issues/pkm-001.md" is written with:
      """
      ---
      title: routine
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      ---

      ## Description
      ## Notes
      ## Comments
      """
    When the fake editor writes
      """
      ---
      title: routine
      status: open
      labels: []
      created_at: 2026-01-01T10:00
      recur: "@weekly"
      ---

      ## Description
      ## Notes
      ## Comments
      """
    And I run `mt edit --vault <vault> pkm-001`
    Then the exit code is 0
    And the file "<vault>/issues/pkm-001.md" matches "recur: \x22@weekly\x22"

  Scenario: create does not accept a recur flag
    When I run `mt create --vault <vault> --recur "@daily" routine`
    Then the exit code is 2
    And stderr contains "unknown flag"
