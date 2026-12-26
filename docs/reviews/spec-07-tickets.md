# Spec 07 ticket review

Published breakdown for [Spec 07](spec-07.md) · [#7](https://github.com/yhagus/grindstone/issues/7) · [All 20 specs](v1-tickets.md). The parent defines the full requirements. GitHub tracks implementation progress.

## Published breakdown

1. **07.01 · [#49](https://github.com/yhagus/grindstone/issues/49) — Customize reporting behavior without renaming statuses.** Blocked by [#6](https://github.com/yhagus/grindstone/issues/6). A workspace manager edits category presets and sees how category flags classify work.
2. **07.02 · [#50](https://github.com/yhagus/grindstone/issues/50) — Reuse a workflow with project defaults and list overrides.** Blocked by [#49](https://github.com/yhagus/grindstone/issues/49). A designer creates ordered, colored statuses with one category each and can see the effective workflow on every list.
3. **07.03 · [#51](https://github.com/yhagus/grindstone/issues/51) — Grant a directed transition from either workflow editor.** Blocked by [#50](https://github.com/yhagus/grindstone/issues/50). A designer draws or selects an edge and a role manager sees the same grant in the matrix.
4. **07.04 · [#52](https://github.com/yhagus/grindstone/issues/52) — Explain missing requirements and confirm parent completion.** Blocked by [#51](https://github.com/yhagus/grindstone/issues/51). A designer tests a proposed transition against temporary work item data and sees why it can or cannot proceed.
5. **07.05 · [#53](https://github.com/yhagus/grindstone/issues/53) — Preview a workflow change and map retired statuses.** Blocked by [#51](https://github.com/yhagus/grindstone/issues/51). A designer sees affected projects, lists, items and edges, can cancel safely or supply a valid replacement before saving.

## Coverage map

**All stories and decisions have acceptance checks.** The last number in each reference identifies the checkbox in the issue body below. A story or decision can require several checks.

| Stories | Decisions | Ticket and check |
| --- | --- | --- |
| 1, 2, 3, 4 | D1 | 07.01.1 |
| 1, 2 | D1 | 07.01.2 |
| 5, 6 | D2 | 07.02.1 |
| 7 | D2 | 07.02.2 |
| 8, 9, 10 | D3 | 07.03.1 |
| 7, 8, 9 | D3 | 07.03.2 |
| 11, 12 | D4 | 07.04.1 |
| 13 | D5 | 07.04.2 |
| 10, 15 | D3, D4 | 07.04.3 |
| 14 | D6 | 07.05.1 |
| 14, 15 | D6 | 07.05.2 |

## Blocker changes

| Ticket | Before | Published blockers | Why |
| --- | --- | --- | --- |
| [#53](https://github.com/yhagus/grindstone/issues/53) | [#51](https://github.com/yhagus/grindstone/issues/51), [#50](https://github.com/yhagus/grindstone/issues/50) | [#51](https://github.com/yhagus/grindstone/issues/51) | A directed edge supplies both workflow and status prerequisites. |

## Published issue bodies

### 07.01 · [#49](https://github.com/yhagus/grindstone/issues/49) · Customize reporting behavior without renaming statuses

#### Parent

[Spec 07](https://github.com/yhagus/grindstone/issues/7)

#### What to build

A workspace manager edits category presets and sees how category flags classify work.

Stories: 1, 2, 3, 4

Decisions: D1

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Seed Backlog and Unstarted with no flags and Started, Completed and Cancelled with their distinct behaviors. Create a category named Verification and have it count as started. Allow all three flags off and reject two flags enabled together. Verify the displayed reporting effect independently of label.
- [ ] Rename and reorder seeded categories, then rerun seed. Custom names, flags, ordering and references remain intact. A category from another workspace cannot be selected. Exercise color and order through the editor and reject a conflicting direct update.

### 07.02 · [#50](https://github.com/yhagus/grindstone/issues/50) · Reuse a workflow with project defaults and list overrides

#### Parent

[Spec 07](https://github.com/yhagus/grindstone/issues/7)

#### What to build

A designer creates ordered, colored statuses with one category each and can see the effective workflow on every list.

Stories: 5, 6, 7

Decisions: D2

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Two projects reuse one workflow. A list-specific override survives a project default change. A list without an override follows the new default. Repeat through settings and the scoped list API.
- [ ] Prevent dangling references and cross-workspace assignment. Keep status identity stable through renames. Return the effective workflow for item creation and editing. Check category, order and color after reload.

### 07.03 · [#51](https://github.com/yhagus/grindstone/issues/51) · Grant a directed transition from either workflow editor

#### Parent

[Spec 07](https://github.com/yhagus/grindstone/issues/7)

#### What to build

A designer draws or selects an edge and a role manager sees the same grant in the matrix.

Stories: 7, 8, 9, 10

Decisions: D3

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Draw Pending → Ready to Test. It starts without ordinary grants. Grant Developer that edge in the matrix and verify it in both editors. The reverse edge remains unavailable. Confirm that a directed grant leaves title editing unavailable.
- [ ] Rename either status and retain the existing grant. Reject a transition crossing workflows and a grant beyond the editor's own authority. Provide a keyboard alternative to drawing. Reject bulk delegation beyond the same limit.

### 07.04 · [#52](https://github.com/yhagus/grindstone/issues/52) · Explain missing requirements and confirm parent completion

#### Parent

[Spec 07](https://github.com/yhagus/grindstone/issues/7)

#### What to build

A designer tests a proposed transition against temporary work item data and sees why it can or cannot proceed.

Stories: 10, 11, 12, 13, 15

Decisions: D3, D4, D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Configure standard and custom values, relationship and review-link presence without contacting a provider. Use fixtures to demonstrate missing QA and acceptance criteria, successful correction and explicit warning confirmation. A mandatory child completion rule cannot be bypassed through Warn or Allow. Explain missing values without disclosing hidden fields.
- [ ] Enter a completed category with unfinished children. Allow proceeds, default Warn requires confirmation and Block refuses. Mandatory completion overrides both Allow and Warn.
- [ ] A caller still needs the directed grant even when every requirement passes. Cover a status or permission change between preview and submission. Exercise preview and submission through public operations. Repeat with real work items in Spec 08.

### 07.05 · [#53](https://github.com/yhagus/grindstone/issues/53) · Preview a workflow change and map retired statuses

#### Parent

[Spec 07](https://github.com/yhagus/grindstone/issues/7)

#### What to build

A designer sees affected projects, lists, items and edges, can cancel safely or supply a valid replacement before saving.

Stories: 14, 15

Decisions: D6

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] A referenced status cannot be deleted before the user supplies a valid replacement. Reject a replacement from another workflow. Cancellation leaves assignments untouched. Use isolated records for pending item functionality. Include automation references when Spec 14 arrives.
- [ ] Use a migration fixture to prove mapping keeps earlier status history and does not grant new transitions accidentally. Verify the impact preview reflects changes made since opening it. Check single and bulk mappings through the UI and public operation. Preserve historical labels.
