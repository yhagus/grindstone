# Spec 14 — Run scoped automation rules and enforce approvals

Review copy of [Grindstone #14](https://github.com/yhagus/grindstone/issues/14). GitHub tracks implementation progress.

## Problem Statement

A Developer can hand work to QA without the authority to assign reviewers. Teams need automation to perform that follow-up under its own grants, and reviewers need assurance that approved work has not materially changed.

## Solution

Let teams configure scoped rules with visible outcomes and require explicit reviews on selected transitions. Recheck the authority of each actor and the current work item when an action runs.

## User Stories

1. As a rule designer, I want to combine a trigger, nested conditions and ordered actions, so that I can express a multi-step handoff.
2. As a list manager, I want to see inherited rules and exclude a branch, so that a general policy can accommodate local exceptions.
3. As a designer, I want to preview matches without running actions, so that I can verify the rule safely.
4. As a manager, I want to enable or disable rules, so that I can stop unwanted work.
5. As a Developer, I want an authorized rule to assign QA after my transition, so that I need no extra personal permissions.
6. As a workspace manager, I want automation limited to delegated authority, so that rule authors cannot bypass access checks.
7. As a contributor, I want one outcome per intended action after retries, so that interruptions cannot duplicate follow-up.
8. As a maintainer, I want loops detected and failures explained, so that I can correct a faulty rule.
9. As a reviewer, I want to see both initiator and automation identity, so that I can trace the origin of a change.
10. As a workflow designer, I want named or role-based reviewers with thresholds, so that I can express who must agree.
11. As a reviewer, I want parallel and sequential steps in my Inbox, so that I can decide when it is my turn.
12. As a requester, I want a rejection reason and resubmission history, so that I can revise work without losing feedback.
13. As a reviewer, I want each decision counted once, so that one person cannot fill two votes in a step.
14. As a designer, I want to mark fields material to approval, so that a significant edit requires review again.
15. As a reviewer, I want notification when an approval becomes invalid, so that I can revisit the changed work.
16. As a project lead, I want approval enforced alongside other requirements, so that no client can treat review as permission to move.

## Implementation Decisions

- **D1. Rules.** Add versioned operations and a visual builder for workspace, project, folder and list rules. Use shared nested AND/OR filters and ordered actions. Inherit by default, expose origins, exclusions and enabled state, and preview effective matches without side effects. Expose rule references to workflow impact checks.
- **D2. Authority.** Bind each rule to a dedicated Automation Identity with scoped grants. Check delegation, fields and references at configuration. Evaluate conditions and each action under current automation rights. The original action must independently pass under its initiator.
- **D3. Execution.** Dispatch committed events through the outbox and queue/scheduler. Prevent recursion, track completed actions across retries and respect disabled rules and exclusions. Support the QA assignment, comment, Inbox notification and due-date handoff.
- **D4. History.** Store trigger, rule, initiator, acting identity, times, per-action results, skips, failures and retries. Link automated changes to Activity History. Filter previews, errors and history under current permissions.
- **D5. Review.** Add Approval Requests and ordered Approval Steps with parallel thresholds, names or eligible roles, Inbox delivery and protected decisions. Check reviewer eligibility and distinct votes at decision time. Retain rejection reasons and prior decisions through resubmission.
- **D6. Transition enforcement.** Attach review to a directed edge. Check approval validity, permission and remaining requirements together against current work for forms, boards, bulk edits, API and automation. Invalidate applicable approval on a configured Material Change, preserve history and notify reviewers. Unrelated comments leave it intact.

## Testing Decisions

Check observable behavior with literal expectations on disposable data. Extend the existing Go feature suites against built commands and the real API. Run the browser journeys in Chromium in English and Bahasa Indonesia. Exercise explicit migrations on clean and upgraded databases for schema changes.

- Extend role and outbox recovery tests. Preview a high-priority Bug entering Ready to Test, then have a Developer trigger assignment, one comment, one notification and tomorrow’s due date. Stop midway and replay. Expect one of each and separate actors. Exercise exclusions, disablement, a loop and a revoked grant.
- In two browser contexts complete two distinct parallel approvals followed by a sequential review. Reject a duplicate vote, early decision and removed reviewer. Reject with a reason, resubmit and inspect earlier decisions. Limit history for an unauthorized viewer.
- Race an acceptance-criteria edit against approval. Verify the changed item cannot advance on stale approval. Compare a harmless comment, missing directed grant and missing field through every transition entry point.

## Out of Scope

Generic webhook triggers belong to Spec 18. Native connectors and executable plugins are outside v1.

## Further Notes

Requires Spec 12. This completes the approval requirement reserved in Spec 07. See ADRs 0002, 0006, 0007, 0012 and 0014.

Record the commands, observed results and remaining limitations on this issue before closure.
