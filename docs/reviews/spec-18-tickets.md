# Spec 18 ticket review

Published breakdown for [Spec 18](spec-18.md) · [#18](https://github.com/yhagus/grindstone/issues/18) · [All 20 specs](v1-tickets.md). The parent defines the full requirements. GitHub tracks implementation progress.

## Published breakdown

1. **18.01 · [#104](https://github.com/yhagus/grindstone/issues/104) — Verify one versioned client contract across domains.** Blocked by [#17](https://github.com/yhagus/grindstone/issues/17). A client developer uses documented versioned operations with consistent error responses, stable addresses and predictable collections.
2. **18.02 · [#105](https://github.com/yhagus/grindstone/issues/105) — Issue, restrict and revoke personal tokens.** Blocked by [#104](https://github.com/yhagus/grindstone/issues/104). A user gives a tool limited rights, checks its last use and revokes the credential.
3. **18.06 · [#135](https://github.com/yhagus/grindstone/issues/135) — Give a noninteractive Service Account its own roles.** Blocked by [#105](https://github.com/yhagus/grindstone/issues/105). An authorized manager assigns a team process scoped roles, inspects activity and retires its credential.
4. **18.03 · [#106](https://github.com/yhagus/grindstone/issues/106) — Subscribe one receiver to selected events.** Blocked by [#104](https://github.com/yhagus/grindstone/issues/104). A workspace manager chooses resource and event filters and can see precisely which committed events qualify for delivery.
5. **18.04 · [#107](https://github.com/yhagus/grindstone/issues/107) — Send signed events and trace retries and redelivery.** Blocked by [#106](https://github.com/yhagus/grindstone/issues/106). An operator follows one event through a temporary receiver failure, verifies a retry and authorizes manual redelivery.
6. **18.05 · [#108](https://github.com/yhagus/grindstone/issues/108) — Trigger one scoped automation from an incoming event.** Blocked by [#104](https://github.com/yhagus/grindstone/issues/104). A team binds a revocable incoming credential to one rule and traces an authorized event to its result.

## Coverage map

**All stories and decisions have acceptance checks.** The last number in each reference identifies the checkbox in the issue body below. A story or decision can require several checks.

| Stories | Decisions | Ticket and check |
| --- | --- | --- |
| 1, 3 | D1, D2 | 18.01.1 |
| 2, 4, 15 | D1, D2 | 18.01.2 |
| 4, 5, 6 | D2, D3 | 18.02.1 |
| 6, 8 | D3 | 18.02.2 |
| 4, 7 | D2, D3 | 18.06.1 |
| 6, 7, 8 | D3 | 18.06.2 |
| 9 | D4 | 18.03.1 |
| 9, 12 | D4 | 18.03.2 |
| 10, 11, 12 | D4, D5 | 18.04.1 |
| 11, 12, 15 | D5 | 18.04.2 |
| 13, 14 | D6 | 18.05.1 |
| 13, 14, 15 | D6 | 18.05.2 |

## Blocker changes

| Ticket | Before | Published blockers | Why |
| --- | --- | --- | --- |
| 18.06 · [#135](https://github.com/yhagus/grindstone/issues/135) | New | [#105](https://github.com/yhagus/grindstone/issues/105) | #105 keeps personal tokens. Service Accounts reuse credential controls with distinct roles and no interactive dashboard. |
| [#106](https://github.com/yhagus/grindstone/issues/106) | [#104](https://github.com/yhagus/grindstone/issues/104), [#105](https://github.com/yhagus/grindstone/issues/105) | [#104](https://github.com/yhagus/grindstone/issues/104) | Workspace permission and the versioned contract suffice. Subscription signing is independent of personal tokens. |
| [#108](https://github.com/yhagus/grindstone/issues/108) | [#105](https://github.com/yhagus/grindstone/issues/105), [#104](https://github.com/yhagus/grindstone/issues/104) | [#104](https://github.com/yhagus/grindstone/issues/104) | The incoming credential is bound to an existing rule and independent of personal tokens. |

## Published issue bodies

### 18.01 · [#104](https://github.com/yhagus/grindstone/issues/104) · Verify one versioned client contract across domains

#### Parent

[Spec 18](https://github.com/yhagus/grindstone/issues/18)

#### What to build

A client developer uses documented versioned operations with consistent error responses, stable addresses and predictable collections.

Stories: 1, 2, 3, 4, 15

Decisions: D1, D2

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Exercise one list, read and mutation path per domain and check response shape and status codes. Verify cursor pagination on work items, Inbox, comments and activity, and offset pagination on small configuration and admin collections. Fill coverage gaps under /api/v1, reconcile generated Go, OpenAPI and Nuxt contracts and compare deterministic filtering and pagination with literal results.
- [ ] A folder move leaves descendant API paths valid. Reject a cross-workspace target and an operation lacking a declared policy. Publish usage examples with synthetic data and no real credentials. Use stable workspace IDs and shallow resource routes. Compare field and workflow decisions with the browser without any enabled webhook.

### 18.02 · [#105](https://github.com/yhagus/grindstone/issues/105) · Issue, restrict and revoke personal tokens

#### Parent

[Spec 18](https://github.com/yhagus/grindstone/issues/18)

#### What to build

A user gives a tool limited rights, checks its last use and revokes the credential.

Stories: 4, 5, 6, 8

Decisions: D2, D3

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Exercise a permitted operation, a hidden field, a forbidden transition and an expired token. Removing an underlying grant or revoking the token blocks the next call.
- [ ] The credential is exposed only when issued. Check that lists, logs, audit records and errors omit secrets. A caller cannot grant permissions beyond the approved delegation boundary. Inspect last-use activity and safe identifiers in the browser and API.

### 18.06 · [#135](https://github.com/yhagus/grindstone/issues/135) · Give a noninteractive Service Account its own roles

#### Parent

[Spec 18](https://github.com/yhagus/grindstone/issues/18)

#### What to build

An authorized manager assigns a team process scoped roles, inspects activity and retires its credential.

Stories: 4, 6, 7, 8

Decisions: D2, D3

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Use a Service Account in two projects with different roles and reject an excessive assignment. Verify there is no dashboard access. Compare a workflow action with the equivalent browser request.
- [ ] Verify restricted issuance, one-time disclosure, expiration, revocation and last use. Inspect activity and errors for secrets and deny a call after grant removal.

### 18.03 · [#106](https://github.com/yhagus/grindstone/issues/106) · Subscribe one receiver to selected events

#### Parent

[Spec 18](https://github.com/yhagus/grindstone/issues/18)

#### What to build

A workspace manager chooses resource and event filters and can see precisely which committed events qualify for delivery.

Stories: 9, 12

Decisions: D4

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Support work items, transitions, approvals, comments, projects, cycles, pages, membership, time entries and automation outcomes. Subscribe a local receiver only to one project's Ready to Test changes. Matching commits yield one event record. Unrelated workspaces, excluded resources and failed transactions produce no matching delivery. Inspect pending history with the local receiver selected.
- [ ] Apply scope and field restrictions when selecting content. A recipient cannot get private items via an overbroad filter. Rotation changes signing material without exposing either secret in read operations or history. Exercise disabled subscriptions and safe status displays. Verify signing on actual sends in 18.04.

### 18.04 · [#107](https://github.com/yhagus/grindstone/issues/107) · Send signed events and trace retries and redelivery

#### Parent

[Spec 18](https://github.com/yhagus/grindstone/issues/18)

#### What to build

An operator follows one event through a temporary receiver failure, verifies a retry and authorizes manual redelivery.

Stories: 10, 11, 12, 15

Decisions: D4, D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] A local fixture verifies a signature, fails one attempt and succeeds on retry. The two attempts refer to one event the receiver can deduplicate. A rotated secret applies to subsequent sends. Use a local receiver to verify filtered content and a distinct attempt record on manual redelivery of the same event.
- [ ] Reject unauthorized redelivery. A disabled subscription cannot keep sending pending events. Validate that failures, timeouts and disallowed destinations are visible without sensitive bodies or credentials. Verify the product still works with webhooks disabled.

### 18.05 · [#108](https://github.com/yhagus/grindstone/issues/108) · Trigger one scoped automation from an incoming event

#### Parent

[Spec 18](https://github.com/yhagus/grindstone/issues/18)

#### What to build

A team binds a revocable incoming credential to one rule and traces an authorized event to its result.

Stories: 13, 14, 15

Decisions: D6

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] An authenticated synthetic event triggers the configured rule once. A repeated delivery cannot duplicate effects. A forged, malformed, revoked or disabled request cannot schedule work. Check acceptance through the real API and one committed effect after retry.
- [ ] The payload cannot choose another workspace, identity or ungranted action. Verify that the authorized user can trace an event through the action log and that sensitive inputs are omitted. Disable all webhooks and verify ordinary internal rules continue to run.
