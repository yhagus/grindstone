# Triage requests before creating work items

Teams need to discuss, reject or identify duplicate requests before committing to delivery. An [intake request](../../GLOSSARY.md#views-and-collaboration) has its own review history. Accepting a request creates a work item in the destination list and preserves the original request, submitter, attachments and discussion.

## Forms and visibility

Each project can offer multiple forms with custom fields, required answers, default values and a destination list. For example, a Velodiva bug report can ask for environment, severity, reproduction steps, expected behavior and attachments.

Require sign-in by default. Anonymous submission requires the installation and resource permissions described in [public sharing](0004-separate-dashboard-identities-from-scoped-roles.md#public-sharing).

## Triage

Seed Submitted, Under Review, Needs Information, Snoozed, Duplicate, Rejected and Accepted as configurable triage statuses. Once accepted, the new work item follows the [destination workflow](0007-reuse-workflows-and-configure-status-categories.md). For example, a request can remain Accepted while its work item moves from Pending to Ready to Test.

A workspace has exactly one status of each of these seven kinds, with a name, color and place of its own. A decision names the kind, so a second status of the same kind would need a rule that says which one it means. That can be added later without a change to the requests.

Reviewers and the author talk in a discussion of their own instead of [comments](../../GLOSSARY.md#views-and-collaboration). A comment belongs to people who can open a work item or a page, and brings mentions, threads, assignments and conversions that would each need a rule for an author who sees nothing else in the project. The author reads the discussion, the status and its reasons. They never learn of a destination, duplicate or work item that they cannot open.

## Acceptance

An accepted request is final and leads to one work item, however many reviewers accept it at once. The request and the work item keep separate access. Files stay with the request, so accepting it shows them to nobody new, and people who can read both records follow the link between them. Deleting the work item leaves the request Accepted, because the decision was made.
