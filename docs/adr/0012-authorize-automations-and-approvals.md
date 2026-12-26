# Give automation rules their own permissions and keep approvals explicit

An internal team can delegate a routine action without granting every person who triggers it the same authority. Run each rule under a dedicated [automation identity](../../GLOSSARY.md#automation-and-approvals) with explicit permissions. Record the rule and its triggering user separately so reviewers can tell who initiated a change and how it happened.

## Rules

Use a visual builder for triggers, grouped AND/OR conditions and multiple actions. Rules can belong to a workspace, project, folder or list. Parent rules apply to descendants by default. Show inherited rules and let authorized users configure exclusions, enable or disable rules and review execution history.

For example, a developer moves a high-priority bug to Ready to Test. A rule assigns the QA lead, adds a comment, sends an Inbox notification and sets tomorrow's due date. The developer needs permission to make the transition. The automation identity needs permission for each subsequent action.

Apply [delegation limits](0004-separate-dashboard-identities-from-scoped-roles.md#delegation) to rule configuration. Prevent recursive runs and duplicate effects. Record outcomes in run history and identify automated changes in the affected item's [activity history](0008-configure-work-items-and-preserve-activity.md#activity-history). Scheduled and queued work runs in the existing [queue/scheduler](0002-run-three-application-containers.md#deployment-boundary).

## Approvals

A workflow can require a formal approval before a [transition](0007-reuse-workflows-and-configure-status-categories.md#transition-requirements). Support sequential and parallel review steps, named reviewers or eligible roles, approval thresholds, rejection reasons and resubmission. A successful review satisfies the approval requirement. The caller still needs transition permission and must satisfy the other requirements.

Workflow designers select which fields count as material. Changing one of those fields invalidates the applicable approval, preserves the earlier decisions in history and notifies the affected reviewers. For example, a release review may need repeating after an edit to acceptance criteria while a new comment leaves the review intact.
