# Spec 02 — Separate sign-in providers, dashboard identities and sessions

Review copy of [Grindstone #2](https://github.com/yhagus/grindstone/issues/2). GitHub tracks implementation progress.

## Problem Statement

A person who administers an installation may also work on projects. The current profile combines grants for the whole account. A project session could carry administrative authority, and a team without mail needs a private way to admit its first Staff users.

## Solution

Let people sign in locally, choose among eligible dashboards and switch without signing in again. Give Administrators control over admission and active sessions while preserving existing accounts and the last working Administrator.

## User Stories

1. As an existing user, I want to keep my account, password and legitimate access after upgrade, so that I can continue working.
2. As an operator, I want to repeat initial setup safely, so that a matching email cannot promote an unrelated account.
3. As a user, I want to see only identities permitted by my sign-in provider, so that one sign-in method cannot confer the powers of another.
4. As a Staff user, I want to go straight to Staff when it is my only choice, so that I can skip a redundant prompt.
5. As an Administrator, I want to enter administration directly when it is my only choice, so that I can finish setup.
6. As a user with both choices, I want to choose before performing privileged work, so that I know which identity I am using.
7. As a dual-access user, I want to switch from either dashboard, so that I can change duties without another login.
8. As a Staff user, I want administration to stop immediately when I switch, so that an old tab cannot keep making privileged changes.
9. As an Administrator, I want private project work to require separate Staff access, so that installation duties stay separate.
10. As a returning user, I want safe internal links to resume after sign-in, so that I can continue at an authorized destination.
11. As an Administrator, I want registration closed until bootstrap and invitation-only afterwards, so that I control who joins.
12. As an Administrator, I want to choose open registration or limit it to approved domains, so that I can match our membership policy.
13. As an Administrator, I want to restrict sign-in to an available provider, so that unavailable providers cannot strand the installation.
14. As an Administrator without mail, I want to issue and revoke a private, expiring invitation, so that I can onboard a new colleague.
15. As an invited user, I want to set a password and sign in as Staff without SMTP, so that I can start work without a verified address.
16. As an account holder, I want my account protected from an invitation for the same address, so that another person cannot take it over.
17. As a user on a mail-enabled installation, I want verification to survive mail outages, so that an outage cannot change the rules.
18. As an Administrator, I want to inspect sessions, revoke access and manage enabled identities, so that changes take effect even in open tabs.
19. As an operator, I want the final active Administrator protected against simultaneous changes, so that someone can always administer the installation.

## Implementation Decisions

- **D1. Account continuity.** Extend users, sessions and user_roles through explicit migrations. Add user_identities, provider links and permitted identity types. Use administrator and staff consistently on identities and assignments. Preserve user IDs, password digests and role mappings. Preserve the verified seed account on repeat runs without promoting an unrelated account.
- **D2. Identity selection.** Extend login, profile and refresh and add versioned selection and switch operations. Intersect enabled identities with the authenticated provider. Deny an empty intersection, activate a sole choice and withhold privileged actions until a dual user chooses. Never link accounts by email alone.
- **D3. Enforcement.** Bind the active identity to the session and scope installation grants to it. Check current state on protected calls and refresh. Invalidate obsolete authority on switch, disablement or revocation. Retain existing sign-out, verification, recovery and password flows.
- **D4. Dashboard entry.** Replace the starter landing experience with minimal Staff at / and Administrator at /admin. Add a chooser, switchers and guarded internal return links. Extend the shared session and API client across tabs. Supply English and Bahasa Indonesia for these flows now. Spec 05 consolidates language resources across the application. Keep access tokens in memory and refresh credentials in the HttpOnly cookie.
- **D5. Admission.** Add installation registration policy and approved domains. Enforce initialization, invitation-only default, open and domain-restricted modes. Offer provider-only access only when viable. Keep local sign-in self-contained. A mail failure never changes the configured mode.
- **D6. Private invitation.** In explicit local mode let an authorized Administrator issue an expiring invitation, hand it privately to its recipient or revoke it. Add the acceptance screen and password setup. Consume once atomically for a new Staff user only. Leave email unverified, grant no Administrator rights and exclude invitation secrets from logs, analytics and audit details.
- **D7. Administration.** Extend user and session APIs and add protected Users, Identities, Administrators and Sessions screens. Record safe audit outcomes. Serialize removal, deactivation and demotion checks so every path preserves a final active Administrator.

## Testing Decisions

Check observable behavior with literal expectations on disposable data. Extend the existing Go feature suites against built commands and the real API. Run the browser journeys in Chromium in English and Bahasa Indonesia. Exercise explicit migrations on clean and upgraded databases for schema changes.

- Extend seed, authentication, registration and mail tests. Upgrade known accounts, repeat seed and check login. Exercise invitation-only, open, allowed and disallowed domains, and unavailable provider policy. Interrupt SMTP and verify that verification still applies.
- Use isolated provider fixtures for the same user with zero, one or two choices. Extend the two-tab session suite through choice, switch, refresh, old administration request, safe return, revocation and sign-out. Expect zero successful administration requests in Staff.
- Race two redemptions for one invitation and expect one new unverified Staff account. Reject expired, revoked and reused invitations and existing addresses. Race two final Administrator removals and expect one active Administrator to remain.

## Out of Scope

External provider integrations, workspace invitations and scoped project roles are separate. Spec 05 expands the layouts and Spec 19 completes the installation settings interface.

## Further Notes

Requires Spec 01 for explicit mail modes and packaged routing. The starter already supports local credentials and session revocation. See ADRs 0003, 0004 and 0013.

Record the commands, observed results and remaining limitations on this issue before closure.
