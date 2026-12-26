# Spec 04 ticket review

Published breakdown for [Spec 04](spec-04.md) · [#4](https://github.com/yhagus/grindstone/issues/4) · [All 20 specs](v1-tickets.md). The parent defines the full requirements. GitHub tracks implementation progress.

## Published breakdown

1. **04.01 · [#36](https://github.com/yhagus/grindstone/issues/36) — Customize a workspace role without changing another workspace.** Blocked by [#3](https://github.com/yhagus/grindstone/issues/3). A role manager opens the workspace catalog, duplicates an editable preset and customizes it within their authority.
2. **04.02 · [#37](https://github.com/yhagus/grindstone/issues/37) — Explain which grants apply to a resource.** Blocked by [#36](https://github.com/yhagus/grindstone/issues/36). A manager previews a member’s permitted actions and checks the result against protected workspace operations and temporary project and folder data.
3. **04.03 · [#38](https://github.com/yhagus/grindstone/issues/38) — Enforce the same access on results, counts and changes.** Blocked by [#37](https://github.com/yhagus/grindstone/issues/37). A restricted viewer opens a filtered collection and sees only permitted records and fields, even after access changes.
4. **04.04 · [#39](https://github.com/yhagus/grindstone/issues/39) — Delegate scoped permissions and preview their effects.** Blocked by [#37](https://github.com/yhagus/grindstone/issues/37). A manager searches groups, selects field and action grants, assigns roles and sees the same limits applied to invitations.

## Coverage map

**All stories and decisions have acceptance checks.** The last number in each reference identifies the checkbox in the issue body below. A story or decision can require several checks.

| Stories | Decisions | Ticket and check |
| --- | --- | --- |
| 1, 2, 5 | D1, D2 | 04.01.1 |
| 2, 4, 5 | D1, D7 | 04.01.2 |
| 2, 14 | D6 | 04.01.3 |
| 6, 7, 8 | D3 | 04.02.1 |
| 9, 10, 11 | D3, D4 | 04.02.2 |
| 13, 15 | D3, D7 | 04.02.3 |
| 9, 12 | D5 | 04.03.1 |
| 11, 15 | D3, D4, D5 | 04.03.2 |
| 3, 13 | D7 | 04.04.1 |
| 4, 10, 14 | D1, D4, D6 | 04.04.2 |

## Blocker changes

| Ticket | Before | Published blockers | Why |
| --- | --- | --- | --- |
| [#39](https://github.com/yhagus/grindstone/issues/39) | [#38](https://github.com/yhagus/grindstone/issues/38), [#37](https://github.com/yhagus/grindstone/issues/37) | [#37](https://github.com/yhagus/grindstone/issues/37) | Delegation compares effective grants from #37. The collection-filtering work can proceed alongside the editor. |

## Published issue bodies

### 04.01 · [#36](https://github.com/yhagus/grindstone/issues/36) · Customize a workspace role without changing another workspace

#### Parent

[Spec 04](https://github.com/yhagus/grindstone/issues/4)

#### What to build

A role manager opens the workspace catalog, duplicates an editable preset and customizes it within their authority.

Stories: 1, 2, 4, 5, 14

Decisions: D1, D2, D6, D7

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Explicitly seed Owner, Admin, Member and Guest. Verify the parent’s folder action matrix before editing. Installation seeding excludes project content. Create a Developer in two workspaces with different permissions. Editing or reseeding one leaves the other untouched, including renamed and customized presets.
- [ ] Expose protected role editing, naming and duplication. Keep updates specific to the active identity and scope. Changing the Owner preset does not transfer ownership. Replacing one folder assignment does not delete roles for other identities, projects or workspaces.
- [ ] Reject a clone or edit exceeding current rights. Keep unsupported grants unavailable until enforceable. Inspect the unchanged role and owner after denial.

### 04.02 · [#37](https://github.com/yhagus/grindstone/issues/37) · Explain which grants apply to a resource

#### Parent

[Spec 04](https://github.com/yhagus/grindstone/issues/4)

#### What to build

A manager previews a member’s permitted actions and checks the result against protected workspace operations and temporary project and folder data.

Stories: 6, 7, 8, 9, 10, 11, 13, 15

Decisions: D3, D4, D7

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] A workspace title editor assigned only a transition role closer to an item cannot edit its title. A second role at that scope adds only its own permitted actions. Check the containing folder first, then each ancestor, project and workspace. Combine only the first explicit scope’s grants. Stop after checking a restricted folder. Deny undeclared actions and missing grants.
- [ ] Exercise All accessible items, Created by me and Assigned to me separately, together and with neither match. Combine Developer and QA. Check a directed transition without title, relationship or sub-item editing. Hide unrelated siblings.
- [ ] Change identity and scope. Verify the user/resource preview matches actual allowed and refused API actions. Use disposable fixtures only for domains still to come.

### 04.03 · [#38](https://github.com/yhagus/grindstone/issues/38) · Enforce the same access on results, counts and changes

#### Parent

[Spec 04](https://github.com/yhagus/grindstone/issues/4)

#### What to build

A restricted viewer opens a filtered collection and sees only permitted records and fields, even after access changes.

Stories: 9, 11, 12, 15

Decisions: D3, D4, D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] A collection with ten items and three hidden items returns seven accessible items and count seven. A denied field cannot be inferred through filters or sort keys. Limit ancestors to navigation and test pagination, grouping and individual reads through public operations with temporary resource data.
- [ ] A permission reduction takes effect immediately even with a warm cache. A denied update cannot partially write data or enqueue its success events. Warm access first, then change role, membership and identity. Check a background actor under the same policy and repeat on real resources as they ship.

### 04.04 · [#39](https://github.com/yhagus/grindstone/issues/39) · Delegate scoped permissions and preview their effects

#### Parent

[Spec 04](https://github.com/yhagus/grindstone/issues/4)

#### What to build

A manager searches groups, selects field and action grants, assigns roles and sees the same limits applied to invitations.

Stories: 3, 4, 10, 13, 14

Decisions: D1, D4, D6, D7

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Preview agrees with the protected API for multiple roles, direct overrides and restricted folders. The editor supports search, grouped selection and field-specific actions. Register the parent’s permission groups as their actions become available. Test single and bulk selection through the browser.
- [ ] A project manager restricted to assigned items cannot grant all-item edits by cloning a role, inviting someone or changing a shared role. Changes outside the actor’s authority are rejected atomically. Check the impact across existing assignments and reject broader scope or conditions even on bulk changes. An allowed invitation confers only the selected grants.
