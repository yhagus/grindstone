# Spec 18 — Open the developer API and generic webhook controls

Review copy of [Grindstone #18](https://github.com/yhagus/grindstone/issues/18). GitHub tracks implementation progress.

## Problem Statement

Teams want to automate work with their own tools. A personal credential should never exceed the user’s current rights, and an interrupted delivery should be traceable without silently repeating a business action.

## Solution

Complete the versioned API, give programmatic callers limited credentials and let teams connect their own receivers and automation rules through optional generic webhooks.

## User Stories

1. As a client developer, I want documented operations, responses and errors across domains, so that I can build a client against a predictable contract.
2. As a client developer, I want stable workspace and resource addresses, so that a folder move cannot break my client.
3. As a client developer, I want consistent filters and deterministic pagination, so that I can traverse large collections reliably.
4. As a member, I want the same workflow and field rules through every client, so that an integration cannot bypass a restriction.
5. As a user, I want to create a restricted, expiring personal token, so that a tool can perform only selected actions.
6. As a credential owner, I want to inspect last use and revoke access, so that I can retire an unused credential.
7. As a workspace manager, I want a noninteractive Service Account with scoped roles, so that a team process has its own authority.
8. As an auditor, I want safe credential activity records, so that I can investigate use without seeing secrets.
9. As a workspace administrator, I want to select event groups and resources for a receiver, so that only relevant changes leave the workspace.
10. As a receiver operator, I want signed notifications with stable event identifiers, so that I can verify origin and recognize duplicates.
11. As an integration manager, I want attempt history, retries and controlled redelivery, so that I can recover from receiver downtime.
12. As an integration manager, I want to rotate signing material and disable delivery, so that I can maintain endpoints safely.
13. As a rule manager, I want to bind an incoming event to one authorized rule, so that my tool can trigger an approved action.
14. As a maintainer, I want repeated incoming events handled once and invalid ones rejected, so that a retry cannot duplicate changes.
15. As an operator, I want the product usable with every webhook disabled, so that external tools remain optional.

## Implementation Decisions

- **D1. Contract coverage.** Review and fill gaps under /api/v1 using Protobuf, declared operation access policies, generated Go, OpenAPI and Nuxt types. Keep workspace collections under /api/v1/workspaces and scope owned resources by stable workspace ID. Use shallow paths and project, folder or list query filters. Document status, response shape, errors and synthetic examples.
- **D2. Collections.** Enforce deterministic cursor pagination for work items, Inbox, comments and activity and offsets for administration and small configuration tables. Apply identical current access, field and workflow checks for browser and programmatic callers. Deny undeclared operations.
- **D3. Credentials.** Add issuance, restrictions, expiry, revocation, safe identifiers, last use and activity history for personal tokens and dedicated Service Accounts. Intersect personal restrictions with current owner rights. Delegate service roles within scope and grant no dashboard. Reveal credentials only at issuance.
- **D4. Subscriptions.** Add protected workspace subscription and delivery screens and operations. Filter receivers by resource and events for items, status changes, approvals, comments, projects, cycles, pages, membership, time entries and automation outcomes. Check current scope and fields. Dispatch committed events only.
- **D5. Delivery.** Sign outgoing payloads and allow secret rotation. Keep a stable event ID with distinct redacted attempt records. Enforce destination policy, timeouts, queue retries, authorized manual redelivery and disablement of pending sends. Never expose secrets in lists, diagnostics, errors or audit history.
- **D6. Incoming rules.** Add authenticated, revocable incoming bindings to a fixed workspace, rule and Automation Identity. Validate event shape, reject disabled or invalid inputs, deduplicate deliveries and apply execution-time permissions. Record a safe link to the Automation Run.

## Testing Decisions

Check observable behavior with literal expectations on disposable data. Extend the existing Go feature suites against built commands and the real API. Run the browser journeys in Chromium in English and Bahasa Indonesia. Exercise explicit migrations on clean and upgraded databases for schema changes.

- Extend the OpenAPI contract and access tests. Check list, read and mutation responses per applicable domain, pagination and stable paths after a move. Compare browser, token and Service Account outcomes. Revoke an underlying grant, expire or revoke a token and verify the next request fails.
- Use an isolated local receiver following the mail delivery test pattern. Subscribe only to Atlas entering Ready to Test. Verify signatures and one event ID across a failure, retry and manual redelivery. Rotate the secret. Check zero sends for rollback, excluded scope and disabled subscriptions. Test timeout and destination refusal.
- In Chromium review redacted history and reject unauthorized redelivery. Submit a valid incoming event twice and observe one permitted effect. Reject malformed, unauthenticated, disabled and revoked requests. Confirm input cannot redirect the rule or change its acting identity.

## Out of Scope

Native Git and chat connectors, incoming email, executable plugins, marketplaces and a provider framework are excluded. Receiver operation belongs to the team.

## Further Notes

Requires Spec 16. Feature APIs ship with each feature. This pass completes coverage and adds programmatic access and delivery controls. See ADRs 0002, 0004, 0012 and 0013.

Record the commands, observed results and remaining limitations on this issue before closure.
