# Triage Labels

The skills speak in terms of five canonical triage roles. This file maps those roles to the actual label strings used in this repo's issue tracker.

| Label in mattpocock/skills | Label in our tracker | Meaning                                  |
| -------------------------- | -------------------- | ---------------------------------------- |
| `needs-triage`             | `needs-triage`       | Maintainer needs to evaluate this issue  |
| `needs-info`               | `needs-info`         | Waiting on reporter for more information |
| `ready-for-agent`          | `ready-for-agent`    | Fully specified, ready for an AFK agent  |
| `ready-for-human`          | `ready-for-human`    | Requires human implementation            |
| `wontfix`                  | `wontfix`            | Will not be actioned                     |

### Factory labels

The Software Factory has two labels of its own. The AFK-ready role maps to two labels that differ in **who** picks the issue up, so never choose one blindly: `ready-for-agent` goes to an AFK agent the user starts themselves; `factory:ready-for-agent` is the user's explicit choice to hand the issue to the factory.

| Label                     | Effect                                                                                                                                                       |
| ------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `factory:ready-for-agent` | Hands the issue to the autonomous Software Factory: an AFK task, fully specified, that the factory implements and delivers as a PR, with no human kick-off. |
| `factory:needs-triage`    | Asks the Software Factory to triage the issue.                                                                                                               |

- The `factory:` prefix keeps the development tracker's own triage (`needs-triage`, `ready-for-agent`) from admitting or triaging an issue in the factory by mistake.
- An issue has `ready-for-agent` or `factory:ready-for-agent`, never both: with both, an agent of the development tracker and the factory could work the same issue at once. Delegating to the factory is swapping `ready-for-agent` for `factory:ready-for-agent`; taking it back is the inverse swap.
- `needs-info`, `ready-for-human` and `wontfix` get no prefix: they only describe state, and a factory Triage publishes them with the same meaning.
- When a skill asks for the AFK-ready label and the user has not said which one, ask before labelling.

When a skill mentions a role (e.g. "apply the AFK-ready triage label"), use the corresponding label string from this table.

Edit the right-hand column to match whatever vocabulary you actually use.
