# Spec 15 ticket review

Published breakdown for [Spec 15](spec-15.md) · [#15](https://github.com/yhagus/grindstone/issues/15) · [All 20 specs](v1-tickets.md). The parent defines the full requirements. GitHub tracks implementation progress.

## Published breakdown

1. **15.01 · [#91](https://github.com/yhagus/grindstone/issues/91) — Submit a private request through a project form.** Blocked by [#13](https://github.com/yhagus/grindstone/issues/13), [#14](https://github.com/yhagus/grindstone/issues/14). A manager configures forms and an authenticated requester submits a bug report for review.
2. **15.02 · [#92](https://github.com/yhagus/grindstone/issues/92) — Triage a request and accept it into a list once.** Blocked by [#91](https://github.com/yhagus/grindstone/issues/91). A reviewer asks for clarification, snoozes the discussion and accepts a request without losing its original record.
3. **15.03 · [#93](https://github.com/yhagus/grindstone/issues/93) — Publish and withdraw one page under installation policy.** Blocked by [#13](https://github.com/yhagus/grindstone/issues/13), [#14](https://github.com/yhagus/grindstone/issues/14). An Administrator enables sharing and an authorized owner chooses one public page. A reader can see only its published content.
4. **15.04 · [#94](https://github.com/yhagus/grindstone/issues/94) — Publish a project board or view without exposing its sources.** Blocked by [#93](https://github.com/yhagus/grindstone/issues/93). An authorized publisher shares one board or saved view and can withdraw either independently.
5. **15.05 · [#131](https://github.com/yhagus/grindstone/issues/131) — Accept anonymous submissions to one published form.** Blocked by [#91](https://github.com/yhagus/grindstone/issues/91), [#93](https://github.com/yhagus/grindstone/issues/93). A publisher opens just one Intake Form to anonymous contributors and can stop submissions without disrupting signed-in Intake.

## Coverage map

**All stories and decisions have acceptance checks.** The last number in each reference identifies the checkbox in the issue body below. A story or decision can require several checks.

| Stories | Decisions | Ticket and check |
| --- | --- | --- |
| 1, 2, 3 | D1 | 15.01.1 |
| 2, 3, 11 | D1 | 15.01.2 |
| 4, 5, 6, 7 | D2 | 15.02.1 |
| 8, 9, 10 | D3 | 15.02.2 |
| 11, 12, 13, 16 | D4, D5 | 15.03.1 |
| 15 | D5 | 15.03.2 |
| 11, 12, 13, 16 | D4, D5 | 15.04.1 |
| 15 | D5 | 15.04.2 |
| 11, 12, 14, 16 | D4, D5 | 15.05.1 |
| 14, 15 | D1, D5 | 15.05.2 |

## Blocker changes

| Ticket | Before | Published blockers | Why |
| --- | --- | --- | --- |
| [#94](https://github.com/yhagus/grindstone/issues/94) | [#92](https://github.com/yhagus/grindstone/issues/92), [#93](https://github.com/yhagus/grindstone/issues/93) | [#93](https://github.com/yhagus/grindstone/issues/93) | The publication gates and a working page establish the shared controls. Board and view sharing need no Intake decision. |
| 15.05 · [#131](https://github.com/yhagus/grindstone/issues/131) | New | [#91](https://github.com/yhagus/grindstone/issues/91), [#93](https://github.com/yhagus/grindstone/issues/93) | #94 keeps board and view publication. Anonymous submissions need a form and both publication gates, without depending on acceptance. |

## Published issue bodies

### 15.01 · [#91](https://github.com/yhagus/grindstone/issues/91) · Submit a private request through a project form

#### Parent

[Spec 15](https://github.com/yhagus/grindstone/issues/15)

#### What to build

A manager configures forms and an authenticated requester submits a bug report for review.

Stories: 1, 2, 3, 11

Decisions: D1

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Create two forms with different destination lists. Submit a valid bug report and confirm it appears for triage without creating a delivery item. Preserve its author and attachment. Exercise custom questions, defaults, required answers and attachment access through both form and API.
- [ ] Reject missing required fields, foreign list references and unauthorized submissions. Anonymous access is unavailable by default. Inspect original answers and destination in the protected review queue.

### 15.02 · [#92](https://github.com/yhagus/grindstone/issues/92) · Triage a request and accept it into a list once

#### Parent

[Spec 15](https://github.com/yhagus/grindstone/issues/15)

#### What to build

A reviewer asks for clarification, snoozes the discussion and accepts a request without losing its original record.

Stories: 4, 5, 6, 7, 8, 9, 10

Decisions: D2, D3

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Seed all seven editable triage states and preserve renamed values on reseed. Request information, discuss, resume after scheduled snooze expiry and exercise rejection and duplicate linking.
- [ ] Request clarification, snooze and resume a request, then accept it. Original answers, submitter, attachments and discussion remain linked. Progressing the work item leaves the request Accepted. Two competing acceptance requests create one item. A rejected or duplicate request creates none. A failed workflow mapping or revoked destination grant leaves the request recoverable. Confirm the linked item follows the destination workflow and both records retain independent access.

### 15.03 · [#93](https://github.com/yhagus/grindstone/issues/93) · Publish and withdraw one page under installation policy

#### Parent

[Spec 15](https://github.com/yhagus/grindstone/issues/15)

#### What to build

An Administrator enables sharing and an authorized owner chooses one public page. A reader can see only its published content.

Stories: 11, 12, 13, 15, 16

Decisions: D4, D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Enabling the switch alone publishes nothing. An actor lacking explicit publish authority cannot expose a resource. Turning the switch off blocks existing anonymous links. Verify default off, audience indication, protected history, public read and withdrawal by direct API and browser reload. Recheck access before issuing new file links.
- [ ] Use a private linked resource to check that publication grants no implicit access to ancestors, siblings, unshared attachments, comments or restricted source fields. Verify a private child stays hidden and the authenticated page remains usable with sharing off.

### 15.04 · [#94](https://github.com/yhagus/grindstone/issues/94) · Publish a project board or view without exposing its sources

#### Parent

[Spec 15](https://github.com/yhagus/grindstone/issues/15)

#### What to build

An authorized publisher shares one board or saved view and can withdraw either independently.

Stories: 11, 12, 13, 15, 16

Decisions: D4, D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] For each surface exercise default off, switch only, explicit publication, withdrawal and global disablement. Compare browser reload and direct access. Check audience and action history.
- [ ] Keep hidden branches, fields, private comments, neighboring views, linked pages and files out of results and counts. Refuse new download links after withdrawal.

### 15.05 · [#131](https://github.com/yhagus/grindstone/issues/131) · Accept anonymous submissions to one published form

#### Parent

[Spec 15](https://github.com/yhagus/grindstone/issues/15)

#### What to build

A publisher opens just one Intake Form to anonymous contributors and can stop submissions without disrupting signed-in Intake.

Stories: 11, 12, 14, 15, 16

Decisions: D1, D4, D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Exercise both gates, withdrawal and global disablement for the form and its submission operation. Reject stale submissions and keep authenticated access working.
- [ ] Submit once and verify one request in the selected private queue. Expose no request index, internal list details, other form or private file. Verify withdrawal stops new download links.
