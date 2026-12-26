# Spec 14 ticket review

Published breakdown for [Spec 14](spec-14.md) · [#14](https://github.com/yhagus/grindstone/issues/14) · [All 20 specs](v1-tickets.md). The parent defines the full requirements. GitHub tracks implementation progress.

## Published breakdown

1. **14.01 · [#86](https://github.com/yhagus/grindstone/issues/86) — Preview inherited automation rules before enabling them.** Blocked by [#12](https://github.com/yhagus/grindstone/issues/12). A designer configures a scoped trigger, nested filters and ordered actions, then previews which records match.
2. **14.02 · [#87](https://github.com/yhagus/grindstone/issues/87) — Hand work to QA exactly once under the rule’s own grants.** Blocked by [#86](https://github.com/yhagus/grindstone/issues/86). An authorized transition triggers independent automated actions even when the initiating user cannot assign QA personally.
3. **14.03 · [#88](https://github.com/yhagus/grindstone/issues/88) — Trace rule outcomes from work item activity.** Blocked by [#87](https://github.com/yhagus/grindstone/issues/87). A reviewer follows a change back to the rule and sees which actions ran, failed or were skipped.
4. **14.04 · [#89](https://github.com/yhagus/grindstone/issues/89) — Decide parallel and sequential approval steps.** Blocked by [#12](https://github.com/yhagus/grindstone/issues/12). A requester selects named or role-based reviewers and sends a review. Eligible reviewers decide from Inbox with retained history.
5. **14.05 · [#90](https://github.com/yhagus/grindstone/issues/90) — Require current approval before a transition.** Blocked by [#87](https://github.com/yhagus/grindstone/issues/87), [#89](https://github.com/yhagus/grindstone/issues/89). A designer marks material fields on a directed edge. Reviewers learn when changes invalidate their decision.

## Coverage map

**All stories and decisions have acceptance checks.** The last number in each reference identifies the checkbox in the issue body below. A story or decision can require several checks.

| Stories | Decisions | Ticket and check |
| --- | --- | --- |
| 1, 2, 3, 4 | D1 | 14.01.1 |
| 3, 6 | D1, D2 | 14.01.2 |
| 5, 6, 9 | D2, D3 | 14.02.1 |
| 7, 8 | D3 | 14.02.2 |
| 8, 9 | D4 | 14.03.1 |
| 6, 8 | D2, D4 | 14.03.2 |
| 10, 11, 13 | D5 | 14.04.1 |
| 12, 13 | D5 | 14.04.2 |
| 14, 15 | D6 | 14.05.1 |
| 16 | D2, D6 | 14.05.2 |

## Blocker changes

The existing direct blockers are unchanged.

## Published issue bodies

### 14.01 · [#86](https://github.com/yhagus/grindstone/issues/86) · Preview inherited automation rules before enabling them

#### Parent

[Spec 14](https://github.com/yhagus/grindstone/issues/14)

#### What to build

A designer configures a scoped trigger, nested filters and ordered actions, then previews which records match.

Stories: 1, 2, 3, 4, 6

Decisions: D1, D2

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Build workspace, project, folder and list rules using nested AND/OR groups. Configure a rule on a project for high-priority bugs entering Ready to Test. It applies to one list and skips an explicitly excluded branch. Show exactly which rule matched in preview. Show origin, exclusions, enablement and workflow impact references.
- [ ] Reject a rule referencing a hidden field, foreign workspace or action beyond delegation rights. Previewing a rule produces no actions. Bind a dedicated scoped Automation Identity, check its visibility and verify preview leaves history and records unchanged.

### 14.02 · [#87](https://github.com/yhagus/grindstone/issues/87) · Hand work to QA exactly once under the rule’s own grants

#### Parent

[Spec 14](https://github.com/yhagus/grindstone/issues/14)

#### What to build

An authorized transition triggers independent automated actions even when the initiating user cannot assign QA personally.

Stories: 5, 6, 7, 8, 9

Decisions: D2, D3

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] A Developer initiates a transition. A permitted rule assigns QA, adds a comment, creates an Inbox notification and updates the due date even though the Developer lacks assignment rights. Check a denied trigger produces zero actions. Commit pending work with the transition and identify the user and automation separately in activity.
- [ ] Replay after a failure partway through the actions. Completed actions do not repeat. A self-triggering rule terminates safely. Revoking the automation grant before execution prevents the protected change. Check one assignment, one comment, one notification and tomorrow’s date. Recheck exclusions and disablement before executing.

### 14.03 · [#88](https://github.com/yhagus/grindstone/issues/88) · Trace rule outcomes from work item activity

#### Parent

[Spec 14](https://github.com/yhagus/grindstone/issues/14)

#### What to build

A reviewer follows a change back to the rule and sees which actions ran, failed or were skipped.

Stories: 6, 8, 9

Decisions: D2, D4

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Trace one triggered event from a work item to its run history. Verify an excluded target, a disabled rule and a failed action have distinguishable outcomes. Inspect trigger, both actors, timestamps, loop termination and per-action results through browser and API.
- [ ] A user lacking access to the affected record or field gets no private details from rule previews, errors or history. A retry keeps the earlier result inspectable. Revoke access before reopening the history.

### 14.04 · [#89](https://github.com/yhagus/grindstone/issues/89) · Decide parallel and sequential approval steps

#### Parent

[Spec 14](https://github.com/yhagus/grindstone/issues/14)

#### What to build

A requester selects named or role-based reviewers and sends a review. Eligible reviewers decide from Inbox with retained history.

Stories: 10, 11, 12, 13

Decisions: D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Complete a two-reviewer parallel threshold followed by one sequential step. The later step cannot be decided early. A reviewer cannot satisfy the threshold twice. Check eligible roles at decision time and deliver the request using each reviewer’s notification settings.
- [ ] Reject with a reason and resubmit. Earlier decisions remain inspectable. Revoked or unrelated reviewers cannot decide or read a private request. Reopen the history and check the rejection reason and separate submission.

### 14.05 · [#90](https://github.com/yhagus/grindstone/issues/90) · Require current approval before a transition

#### Parent

[Spec 14](https://github.com/yhagus/grindstone/issues/14)

#### What to build

A designer marks material fields on a directed edge. Reviewers learn when changes invalidate their decision.

Stories: 14, 15, 16

Decisions: D2, D6

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Changing acceptance criteria invalidates approval, preserves prior review history and notifies reviewers. A comment alone leaves it valid. Race an edit with approval to prove stale approval cannot advance the changed item. Verify the specific reviewers receive notice and can inspect the earlier decision.
- [ ] An approval satisfies only the review condition. An actor without the directed grant still cannot complete the move. Enforce the rule from the board, API, bulk edit and automation. Also check a missing required value, the manual form and a revoked automation grant against the same current revision.
