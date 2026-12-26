# Triage requests before creating work items

Teams need to discuss, reject or identify duplicate requests before committing to delivery. An [intake request](../../GLOSSARY.md#views-and-collaboration) has its own review history. Accepting a request creates a work item in the destination list and preserves the original request, submitter, attachments and discussion.

## Forms and visibility

Each project can offer multiple forms with custom fields, required answers, default values and a destination list. For example, a Velodiva bug report can ask for environment, severity, reproduction steps, expected behavior and attachments.

Require sign-in by default. Anonymous submission requires the installation and resource permissions described in [public sharing](0004-separate-dashboard-identities-from-scoped-roles.md#public-sharing).

## Triage

Seed Submitted, Under Review, Needs Information, Snoozed, Duplicate, Rejected and Accepted as configurable triage statuses. Once accepted, the new work item follows the [destination workflow](0007-reuse-workflows-and-configure-status-categories.md). For example, a request can remain Accepted while its work item moves from Pending to Ready to Test.
