# Spec 05 ticket review

Published breakdown for [Spec 05](spec-05.md) · [#5](https://github.com/yhagus/grindstone/issues/5) · [All 20 specs](v1-tickets.md). The parent defines the full requirements. GitHub tracks implementation progress.

## Published breakdown

1. **05.01 · [#40](https://github.com/yhagus/grindstone/issues/40) — Use bilingual account forms with accessible shared controls.** Blocked by [#3](https://github.com/yhagus/grindstone/issues/3). A user changes language and completes an existing account journey with readable feedback, visible focus and localized mail.
2. **05.02 · [#41](https://github.com/yhagus/grindstone/issues/41) — Navigate between Staff and Administrator on desktop and mobile.** Blocked by [#40](https://github.com/yhagus/grindstone/issues/40). A user navigates from a compact top bar and collapsible Staff sidebar or the Administrator Overview, seeing only available destinations.
3. **05.03 · [#42](https://github.com/yhagus/grindstone/issues/42) — Restore appearance and per-workspace navigation on another device.** Blocked by [#41](https://github.com/yhagus/grindstone/issues/41). A member personalizes the application, searches the sidebar and pins resources. Returning on another device restores the right choices.
4. **05.04 · [#43](https://github.com/yhagus/grindstone/issues/43) — Run permitted commands without interrupting typing.** Blocked by [#41](https://github.com/yhagus/grindstone/issues/41). A keyboard user opens the command palette, navigates results and returns focus to the original view.

## Coverage map

**All stories and decisions have acceptance checks.** The last number in each reference identifies the checkbox in the issue body below. A story or decision can require several checks.

| Stories | Decisions | Ticket and check |
| --- | --- | --- |
| 10, 11 | D1, D5 | 05.01.1 |
| 9, 10 | D1 | 05.01.2 |
| 1, 2, 3, 4 | D2, D3 | 05.02.1 |
| 5, 16 | D2, D7 | 05.02.2 |
| 5, 6, 7, 8, 17 | D4, D7 | 05.03.1 |
| 8, 9, 10, 12 | D1, D4 | 05.03.2 |
| 13, 15, 17 | D6, D7 | 05.04.1 |
| 13, 14 | D6 | 05.04.2 |

## Blocker changes

The existing direct blockers are unchanged.

## Published issue bodies

### 05.01 · [#40](https://github.com/yhagus/grindstone/issues/40) · Use bilingual account forms with accessible shared controls

#### Parent

[Spec 05](https://github.com/yhagus/grindstone/issues/5)

#### What to build

A user changes language and completes an existing account journey with readable feedback, visible focus and localized mail.

Stories: 9, 10, 11

Decisions: D1, D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Switch languages without changing user-authored text. Missing translated keys are reported by a check. Confirm meaningful labels and visible keyboard focus in both themes. Exercise validation, system messages and mail capture in English and Bahasa Indonesia. Use Inter, Lucide and the existing component stack with neutral surfaces and an indigo default.
- [ ] Light, dark and system modes, three density levels, font sizing and reduced motion work on an actual form with validation errors. Verify contrast and focus through the complete form with keyboard navigation.

### 05.02 · [#41](https://github.com/yhagus/grindstone/issues/41) · Navigate between Staff and Administrator on desktop and mobile

#### Parent

[Spec 05](https://github.com/yhagus/grindstone/issues/5)

#### What to build

A user navigates from a compact top bar and collapsible Staff sidebar or the Administrator Overview, seeing only available destinations.

Stories: 1, 2, 3, 4, 5, 16

Decisions: D2, D3, D7

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Click through Staff and Administrator, use Back and reload a deep link. Access is checked at each destination and the current workspace remains clear. Check the Staff destinations and three Administrator groups against the parent as screens arrive. Offer switching only to eligible identities. Reject unauthorized direct entry.
- [ ] Use the drawer and frequent-destination bottom navigation on a small screen. Sidebar controls have keyboard and touch equivalents for hover and drag actions. Verify resize, selection and breadcrumbs in a full-width working area without hover.

### 05.03 · [#42](https://github.com/yhagus/grindstone/issues/42) · Restore appearance and per-workspace navigation on another device

#### Parent

[Spec 05](https://github.com/yhagus/grindstone/issues/5)

#### What to build

A member personalizes the application, searches the sidebar and pins resources. Returning on another device restores the right choices.

Stories: 5, 6, 7, 8, 9, 10, 12, 17

Decisions: D1, D4, D7

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Persist width, collapse, expansion, hidden and ordered sections and pins per member and workspace. Changing workspace A’s sidebar leaves B unchanged. Returning on a second device restores the saved settings. Expired or inaccessible favorites do not reveal content. Search and remove a favorite with keyboard and touch.
- [ ] Restore theme, accent, density, font, motion, language, zone, date and time formats and first weekday across devices. Verify defaults on a new account and recovery after a failed save. Hidden sections remain subject to their regular permission checks.

### 05.04 · [#43](https://github.com/yhagus/grindstone/issues/43) · Run permitted commands without interrupting typing

#### Parent

[Spec 05](https://github.com/yhagus/grindstone/issues/5)

#### What to build

A keyboard user opens the command palette, navigates results and returns focus to the original view.

Stories: 13, 14, 15, 17

Decisions: D6, D7

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Open with Cmd/Ctrl+K, show help with ?, and scope commands to identity, workspace and selection. Verify keyboard traversal, selection, Escape and focus restoration. Disabled and unauthorized commands cannot execute. A user can turn off single-key shortcuts. Revoke access between display and selection.
- [ ] Typing C, P, S, A, slash or J/K in a field never triggers app actions. Cmd/Ctrl+B retains its editor formatting behavior. Test switching workspace and identity without stale results. Exercise sidebar toggle and theme, navigation and contextual commands as they ship. Test opt-out and focus restoration on Escape.
