# Spec 15 — Triage requests and control public sharing

Review copy of [Grindstone #15](https://github.com/yhagus/grindstone/issues/15). GitHub tracks implementation progress.

## Problem Statement

A team wants to review a request before committing to work. It also needs to publish specific information without opening its private project or making every form anonymous.

## Solution

Collect requests in a separate Intake queue. Accept a request once into a destination list and keep its original record. Require both installation enablement and an explicit publishing decision for each public resource.

## User Stories

1. As a project manager, I want several forms with different destination lists, so that requests reach the right team.
2. As a form designer, I want required questions, custom fields and defaults, so that reports include the details needed for triage.
3. As a signed-in requester, I want to submit a bug with an attachment, so that the team can inspect it before planning work.
4. As a triage lead, I want configurable triage statuses, so that review follows our process.
5. As a reviewer, I want to discuss a request and ask for information, so that I can clarify missing details.
6. As a reviewer, I want to snooze and resume a request, so that I can defer a decision.
7. As a reviewer, I want to reject or link a duplicate, so that we avoid redundant work.
8. As a reviewer, I want to accept a request once, so that two reviewers cannot create two work items.
9. As a requester, I want my original answers, files and discussion preserved, so that I can understand the decision later.
10. As a contributor, I want the new work item to follow its list workflow, so that delivery can advance while Intake stays Accepted.
11. As an Administrator, I want anonymous access disabled by default, so that the installation starts private.
12. As a publisher, I want a visible audience and separate publish and withdraw controls, so that I can review what people can open.
13. As a public reader, I want to open a shared page, board or view, so that I can see the intended information without membership.
14. As an anonymous requester, I want to submit an explicitly published form, so that I can contribute without seeing other requests.
15. As a member, I want private neighbors, linked records and files excluded, so that publication stays within its selected audience.
16. As an Administrator, I want existing public links to stop working when sharing is disabled, so that I can end public access centrally.

## Implementation Decisions

- **D1. Forms.** Add scoped project Intake Forms, destination list selection and validation, custom questions, required answers, defaults and permitted attachments. Add signed-in submission and review screens and versioned operations. Persist an independent Intake Request with original answers, submitter, files and discussion.
- **D2. Triage.** Seed editable Submitted, Under Review, Needs Information, Snoozed, Duplicate, Rejected and Accepted. Preserve changes on reseed. Add clarification, duplicate links and scheduled snooze expiry. Keep review history independent of the list workflow.
- **D3. Acceptance.** Recheck destination rights, mappings, required values and workflow before committing one linked work item and acceptance. Serialize competing decisions and tolerate retries. Preserve the original request, author, discussion and file references with their own access. Leave failures recoverable.
- **D4. Publishing.** Add an Administrator installation switch initially off and resource-specific publish and withdraw actions with permission checks, audience indication and reviewable history. Changing the switch alone publishes nothing. Enforce both gates on each anonymous request.
- **D5. Public surfaces.** Add explicit public routes in the same frontend and API for selected pages, project boards, views and Intake Forms. Filter fields, links, children, attachments, comments and ancestry independently. A form exposes only submission to its configured queue. Withdrawal stops new reads and download authorizations immediately.

## Testing Decisions

Check observable behavior with literal expectations on disposable data. Extend the existing Go feature suites against built commands and the real API. Run the browser journeys in Chromium in English and Bahasa Indonesia. Exercise explicit migrations on clean and upgraded databases for schema changes.

- Extend database and browser tests with two forms and two lists. Reject missing answers, a foreign list and an unauthorized submitter. Ask for details, snooze, resume and race acceptance. Expect one linked item and an unchanged Accepted request after a transition. Expect zero items for duplicate, rejected or failed mappings.
- Use signed-in and anonymous Chromium contexts for each of the four surfaces. Check default off, enabled only, unauthorized publish, explicit publish, withdrawal and global disablement. Repeat through direct requests and fresh download links. Check a public page with a private child.
- Submit anonymously through one published form. Verify one private request, no request index and no destination list data. Check that authenticated Intake works with public sharing off. Reuse the job restart tests for snooze expiry.

## Out of Scope

Anonymous project membership, general public editing, incoming email and provider-specific intake integrations are excluded. Previously issued signed downloads retain the Spec 10 expiration bound.

## Further Notes

Requires Specs 13 and 14. Spec 19 consolidates the installation switch with other policy controls. See ADRs 0004, 0010, 0015 and 0018.

Record the commands, observed results and remaining limitations on this issue before closure.
