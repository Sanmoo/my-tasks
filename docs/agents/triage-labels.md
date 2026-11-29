# Triage Labels

The skills speak in terms of five canonical triage roles. This file maps those roles to the actual label strings used in this repo's issue tracker.

| Label in mattpocock/skills | Label in our tracker | Meaning                                  |
| -------------------------- | -------------------- | ---------------------------------------- |
| `needs-triage`             | `needs-triage`       | Maintainer needs to evaluate this issue  |
| `needs-info`               | `needs-info`         | Waiting on reporter for more information |
| `ready-for-agent`          | `ready-for-agent`    | Fully specified, ready for an AFK agent  |
| `ready-for-human`          | `ready-for-human`    | Requires human implementation            |
| `wontfix`                  | `wontfix`            | Will not be actioned                     |

### `ready-for-agent` has two labels

The AFK-ready role maps to two labels. They differ in **who** picks the issue up, so never choose one blindly:

| Label                     | Who picks it up                                          |
| ------------------------- | -------------------------------------------------------- |
| `ready-for-agent`         | An AFK agent the user starts themselves                  |
| `factory:ready-for-agent` | The autonomous Software Factory, with no human kick-off  |

`factory:ready-for-agent` is the user's explicit choice to hand the issue to the factory. When a skill asks for the AFK-ready label and the user has not said which one, ask before labelling.

When a skill mentions a role (e.g. "apply the AFK-ready triage label"), use the corresponding label string from this table.

Edit the right-hand column to match whatever vocabulary you actually use.
