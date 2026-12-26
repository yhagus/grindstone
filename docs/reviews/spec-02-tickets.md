# Spec 02 ticket review

Published breakdown for [Spec 02](spec-02.md) · [#2](https://github.com/yhagus/grindstone/issues/2) · [All 20 specs](v1-tickets.md). The parent defines the full requirements. GitHub tracks implementation progress.

## Published breakdown

1. **02.01 · [#27](https://github.com/yhagus/grindstone/issues/27) — Keep existing accounts and open the sole eligible dashboard.** Blocked by [#1](https://github.com/yhagus/grindstone/issues/1). An existing user upgrades, signs in locally and lands in the right minimal Staff or Administrator layout. Keep multi-choice sessions unprivileged until selection is available.
2. **02.02 · [#28](https://github.com/yhagus/grindstone/issues/28) — Choose and switch dashboards without signing in again.** Blocked by [#27](https://github.com/yhagus/grindstone/issues/27). A dual-access user chooses a dashboard after sign-in, then switches either way without another login.
3. **02.06 · [#121](https://github.com/yhagus/grindstone/issues/121) — Choose how new accounts may register.** Blocked by [#27](https://github.com/yhagus/grindstone/issues/27). An Administrator can change admission policy and see the result on the registration screen and direct requests.
4. **02.03 · [#29](https://github.com/yhagus/grindstone/issues/29) — Onboard a new Staff user privately without mail.** Blocked by [#121](https://github.com/yhagus/grindstone/issues/121). An Administrator hands an expiring invitation to a new colleague who chooses a password and signs in locally.
5. **02.04 · [#30](https://github.com/yhagus/grindstone/issues/30) — Manage identities and revoke sessions without losing administration.** Blocked by [#28](https://github.com/yhagus/grindstone/issues/28). An Administrator can inspect and revoke sessions and manage enabled identities from protected Users, Identities, Administrators and Sessions screens.
6. **02.05 · [#31](https://github.com/yhagus/grindstone/issues/31) — Resume safe dashboard links and synchronize open tabs.** Blocked by [#28](https://github.com/yhagus/grindstone/issues/28). A returning user follows an authorized link and sees the current identity across tabs even when a refresh arrives late.

## Coverage map

**All stories and decisions have acceptance checks.** The last number in each reference identifies the checkbox in the issue body below. A story or decision can require several checks.

| Stories | Decisions | Ticket and check |
| --- | --- | --- |
| 1, 2 | D1 | 02.01.1 |
| 3, 4, 5 | D1, D2, D4 | 02.01.2 |
| 1, 9 | D3 | 02.01.3 |
| 3, 6 | D2, D4 | 02.02.1 |
| 7, 8, 9 | D3, D4 | 02.02.2 |
| 7, 8 | D3 | 02.02.3 |
| 11, 12 | D5 | 02.06.1 |
| 13, 17 | D5 | 02.06.2 |
| 14 | D6 | 02.03.1 |
| 15, 16 | D6 | 02.03.2 |
| 16, 17 | D5, D6 | 02.03.3 |
| 18 | D3, D7 | 02.04.1 |
| 19 | D7 | 02.04.2 |
| 4, 6, 10 | D2, D4 | 02.05.1 |
| 7, 8, 18 | D3, D4 | 02.05.2 |

## Blocker changes

| Ticket | Before | Published blockers | Why |
| --- | --- | --- | --- |
| 02.06 · [#121](https://github.com/yhagus/grindstone/issues/121) | New | [#27](https://github.com/yhagus/grindstone/issues/27) | #29 separates open, restricted and provider-only registration from private onboarding. |
| [#29](https://github.com/yhagus/grindstone/issues/29) | [#27](https://github.com/yhagus/grindstone/issues/27) | [#121](https://github.com/yhagus/grindstone/issues/121) | Invitation redemption uses the new default admission policy. Its policy tests can run independently of invitation delivery. |
| [#31](https://github.com/yhagus/grindstone/issues/31) | [#28](https://github.com/yhagus/grindstone/issues/28), [#29](https://github.com/yhagus/grindstone/issues/29) | [#28](https://github.com/yhagus/grindstone/issues/28) | Choice and switching are sufficient. The existing API can revoke a session and these checks need no invitation. |

## Published issue bodies

### 02.01 · [#27](https://github.com/yhagus/grindstone/issues/27) · Keep existing accounts and open the sole eligible dashboard

#### Parent

[Spec 02](https://github.com/yhagus/grindstone/issues/2)

#### What to build

An existing user upgrades, signs in locally and lands in the right minimal Staff or Administrator layout. Keep multi-choice sessions unprivileged until selection is available.

Stories: 1, 2, 3, 4, 5, 9

Decisions: D1, D2, D3, D4

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Apply explicit migrations on empty and upgraded installations. Preserve IDs, passwords and legitimate role mappings across repeat seed. A matching address never promotes another account.
- [ ] Use separate provider links and identity-aware installation grants. In both languages open Staff at / or Administrator at /admin for a sole choice. With two choices withhold privileged access until selection. Zero choices fail. A matching email never links an account.
- [ ] Verify the active identity through profile and a protected request. Administration alone grants no Staff content access. Preserve password change, recovery, verification and sign-out.

### 02.02 · [#28](https://github.com/yhagus/grindstone/issues/28) · Choose and switch dashboards without signing in again

#### Parent

[Spec 02](https://github.com/yhagus/grindstone/issues/2)

#### What to build

A dual-access user chooses a dashboard after sign-in, then switches either way without another login.

Stories: 3, 6, 7, 8, 9

Decisions: D2, D3, D4

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Test the same person through two isolated providers. Offer both choices through one and Staff alone through the other. Reject a forced unavailable choice in the API.
- [ ] Offer switching in both eligible layouts. After switching to Staff, a previous administration request and a refresh cannot restore authority. A deliberate permitted switch back succeeds.
- [ ] Use the shared browser session and API client. Keep access tokens in memory and refresh credentials in the HttpOnly cookie. Check expiry and revocation on protected calls.

### 02.06 · [#121](https://github.com/yhagus/grindstone/issues/121) · Choose how new accounts may register

#### Parent

[Spec 02](https://github.com/yhagus/grindstone/issues/2)

#### What to build

An Administrator can change admission policy and see the result on the registration screen and direct requests.

Stories: 11, 12, 13, 17

Decisions: D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Reject registration before initialization. Default to invitation only afterwards. Verify open registration and admission for one approved domain while a different domain fails.
- [ ] Offer provider-only access only when viable. Reject a setting that strands the last Administrator. Test with a provider fixture. Mail outage cannot weaken verification or change configured policy.

### 02.03 · [#29](https://github.com/yhagus/grindstone/issues/29) · Onboard a new Staff user privately without mail

#### Parent

[Spec 02](https://github.com/yhagus/grindstone/issues/2)

#### What to build

An Administrator hands an expiring invitation to a new colleague who chooses a password and signs in locally.

Stories: 14, 15, 16, 17

Decisions: D5, D6

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Issue, privately hand over and revoke an invitation in explicit local mode. Staff cannot issue one. No invitation secret appears in logs, analytics or audit details.
- [ ] An invited local user sets a password and signs in as Staff without email verification or SMTP. The email remains unverified. Expired, revoked and already used links fail, including concurrent use. Race two redemptions and expect one new account. A matching existing account remains unchanged.
- [ ] An invitation cannot take over an existing account or grant Administrator. Mail-enabled verification remains mandatory through a mail outage. Avoid tokens in logs and analytics.

### 02.04 · [#30](https://github.com/yhagus/grindstone/issues/30) · Manage identities and revoke sessions without losing administration

#### Parent

[Spec 02](https://github.com/yhagus/grindstone/issues/2)

#### What to build

An Administrator can inspect and revoke sessions and manage enabled identities from protected Users, Identities, Administrators and Sessions screens.

Stories: 18, 19

Decisions: D3, D7

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Removing an identity takes effect on the next protected action and blocks further refresh into it. A Staff caller cannot administer another user. Revoke a listed session in the browser and verify both access and refresh stop. Record a safe audit outcome without credentials.
- [ ] A single remaining active Administrator cannot be removed, disabled or demoted. Two concurrent attempts cannot leave zero active Administrators. Test each path through administration and direct requests.

### 02.05 · [#31](https://github.com/yhagus/grindstone/issues/31) · Resume safe dashboard links and synchronize open tabs

#### Parent

[Spec 02](https://github.com/yhagus/grindstone/issues/2)

#### What to build

A returning user follows an authorized link and sees the current identity across tabs even when a refresh arrives late.

Stories: 4, 6, 7, 8, 10, 18

Decisions: D2, D3, D4

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Preserve valid internal destinations through choice and reload. Ignore external return links. A dual-access sign-in offers a choice. A Staff-only provider opens Staff and never offers the switcher. Direct administration links from Staff are refused.
- [ ] Switching dashboards needs no additional login for an eligible session. Refresh, sign-out and session revocation give consistent results in two tabs and never expose the other dashboard’s data. Use the existing session revocation operation. Race a late refresh against a switch and check no stale privileged view returns. Use keyboard and narrow screens in both languages.
