# Spec 13 ticket review

Published breakdown for [Spec 13](spec-13.md) · [#13](https://github.com/yhagus/grindstone/issues/13) · [All 20 specs](v1-tickets.md). The parent defines the full requirements. GitHub tracks implementation progress.

## Published breakdown

1. **13.01 · [#81](https://github.com/yhagus/grindstone/issues/81) — Prove collaborative editing and recovery through Go.** Blocked by [#5](https://github.com/yhagus/grindstone/issues/5). In an isolated prototype two authors can edit, disconnect and recover a document without changing the three application containers.
2. **13.02 · [#82](https://github.com/yhagus/grindstone/issues/82) — Move nested pages and control who can open them.** Blocked by [#12](https://github.com/yhagus/grindstone/issues/12). An author organizes pages in projects, folders and parent pages, controls their audience and reuses permanent links.
3. **13.03 · [#83](https://github.com/yhagus/grindstone/issues/83) — Co-edit a page and recover acknowledged changes.** Blocked by [#81](https://github.com/yhagus/grindstone/issues/81), [#82](https://github.com/yhagus/grindstone/issues/82). Two authorized authors see each other’s cursors, autosave status and current text while a read-only participant follows.
4. **13.04 · [#84](https://github.com/yhagus/grindstone/issues/84) — Author rich pages and reuse templates.** Blocked by [#83](https://github.com/yhagus/grindstone/issues/83). An author formats a page, references authorized work and creates independent copies from workspace or project templates.
5. **13.06 · [#129](https://github.com/yhagus/grindstone/issues/129) — Discuss a selected passage and plan follow-up.** Blocked by [#83](https://github.com/yhagus/grindstone/issues/83). A reviewer anchors a discussion to selected text, assigns it and returns from Inbox to the right passage.
6. **13.05 · [#85](https://github.com/yhagus/grindstone/issues/85) — Compare retained revisions and restore without losing edits.** Blocked by [#83](https://github.com/yhagus/grindstone/issues/83). An author names a version, compares it with automatic revisions and restores earlier content while another editor is connected.
7. **13.07 · [#130](https://github.com/yhagus/grindstone/issues/130) — Export current page content as Markdown or PDF.** Blocked by [#84](https://github.com/yhagus/grindstone/issues/84). A reader downloads the authorized page in either format, including edits saved by another person.

## Coverage map

**All stories and decisions have acceptance checks.** The last number in each reference identifies the checkbox in the issue body below. A story or decision can require several checks.

| Stories | Decisions | Ticket and check |
| --- | --- | --- |
| 6, 7, 8, 9, 10 | D1 | 13.01.1 |
| 18, 19 | D1 | 13.01.2 |
| 1, 2, 3 | D2 | 13.02.1 |
| 4, 5, 10 | D3 | 13.02.2 |
| 6, 7, 8, 9 | D4 | 13.03.1 |
| 5, 10, 19 | D3, D4 | 13.03.2 |
| 11, 12 | D5 | 13.04.1 |
| 12, 15 | D3, D5 | 13.04.2 |
| 5, 13 | D3, D6 | 13.06.1 |
| 13, 14 | D5, D6 | 13.06.2 |
| 16, 17 | D7 | 13.05.1 |
| 9, 19 | D4, D7 | 13.05.2 |
| 12, 18 | D3, D4, D7 | 13.07.1 |
| 10, 18 | D3, D7 | 13.07.2 |

## Blocker changes

| Ticket | Before | Published blockers | Why |
| --- | --- | --- | --- |
| 13.06 · [#129](https://github.com/yhagus/grindstone/issues/129) | New | [#83](https://github.com/yhagus/grindstone/issues/83) | #84 keeps rich editing and templates. Anchored discussions need a live document and their own permission tests. |
| [#85](https://github.com/yhagus/grindstone/issues/85) | [#83](https://github.com/yhagus/grindstone/issues/83), [#84](https://github.com/yhagus/grindstone/issues/84) | [#83](https://github.com/yhagus/grindstone/issues/83) | Version recovery can use simple co-edited text. Rich exports have their own check. |
| 13.07 · [#130](https://github.com/yhagus/grindstone/issues/130) | New | [#84](https://github.com/yhagus/grindstone/issues/84) | #85 keeps revision recovery. Exports need rich content from #84 and checks of both file formats. |

## Published issue bodies

### 13.01 · [#81](https://github.com/yhagus/grindstone/issues/81) · Prove collaborative editing and recovery through Go

#### Parent

[Spec 13](https://github.com/yhagus/grindstone/issues/13)

#### What to build

In an isolated prototype two authors can edit, disconnect and recover a document without changing the three application containers.

Stories: 6, 7, 8, 9, 10, 18, 19

Decisions: D1

Record reproducible steps, observed failures and the recommendation on disposable data.

#### Acceptance criteria

- [ ] Run two editors through concurrent changes, interrupted networks, duplicate updates, a read-only connection and mid-session revocation. Restart the API and recover every acknowledged edit. Use isolated fixtures for identity and access before integrated Pages. Show participant state and the difference between unsaved and acknowledged edits with Tiptap and Yjs through Go WebSockets, PostgreSQL snapshots and Redis.
- [ ] Prove extraction of current searchable and exportable text and restoration of historical content. Record the tested wire format, persistence strategy, trade-offs and blockers. Escalate any additional runtime requirement for a design decision. Demonstrate known extracted text after compaction. Keep the experiment independent of the integrated editor.

### 13.02 · [#82](https://github.com/yhagus/grindstone/issues/82) · Move nested pages and control who can open them

#### Parent

[Spec 13](https://github.com/yhagus/grindstone/issues/13)

#### What to build

An author organizes pages in projects, folders and parent pages, controls their audience and reuses permanent links.

Stories: 1, 2, 3, 4, 5, 10

Decisions: D2, D3

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Move a child page, reload its original link and confirm the updated tree. Reject cycles, cross-workspace parents and direct reads that bypass privacy. Cover arbitrary nesting, reordering, breadcrumbs and a keyboard alternative to dragging.
- [ ] A folder guest cannot discover a private page in recent items, search inputs, breadcrumbs or notifications. Removing a page grant updates access immediately. Verify inherited, owner-only and explicitly restricted visibility. Authorize view, comment, edit, share and delete separately with anonymous publication off.

### 13.03 · [#83](https://github.com/yhagus/grindstone/issues/83) · Co-edit a page and recover acknowledged changes

#### Parent

[Spec 13](https://github.com/yhagus/grindstone/issues/13)

#### What to build

Two authorized authors see each other’s cursors, autosave status and current text while a read-only participant follows.

Stories: 5, 6, 7, 8, 9, 10, 19

Decisions: D3, D4

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Edit the same page concurrently across two clients, reconnect after missed messages and reload after server restart. Verify converged document content and searchable text. Use the validated design, avatars, named colored cursors and visible failure recovery. Confirm durable reconstruction without connected editors.
- [ ] Read-only viewers cannot submit updates. Revocation, identity switching and session expiry stop access on open sockets. Replaying a duplicate update does not corrupt text or revisions. Apply membership and page restrictions live across replicas and compare extracted text after compaction.

### 13.04 · [#84](https://github.com/yhagus/grindstone/issues/84) · Author rich pages and reuse templates

#### Parent

[Spec 13](https://github.com/yhagus/grindstone/issues/13)

#### What to build

An author formats a page, references authorized work and creates independent copies from workspace or project templates.

Stories: 11, 12, 15

Decisions: D3, D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Support slash and Markdown shortcuts, headings, formatting, tables, nested lists, checklists, collapsible sections, highlighted code, callouts, dividers, quotes, diagrams, images, video, files, mentions and page or work item references. Edit and reload representative content on desktop and mobile.
- [ ] Create a requirements template, instantiate it twice and change one copy independently. Verify mobile and desktop keyboard editing. Restricted references and attachments never grant their own access. Verify both template scopes and refuse access to private references after a permission change.

### 13.06 · [#129](https://github.com/yhagus/grindstone/issues/129) · Discuss a selected passage and plan follow-up

#### Parent

[Spec 13](https://github.com/yhagus/grindstone/issues/13)

#### What to build

A reviewer anchors a discussion to selected text, assigns it and returns from Inbox to the right passage.

Stories: 5, 13, 14

Decisions: D3, D5, D6

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Exercise threaded replies, mentions, reactions, files, pinning, edits and deletion while nearby text moves. Resolve and reopen a thread. Reject comments by a reader lacking that action.
- [ ] Create work from a selection and convert an assigned comment once. Set a private page reminder. Check revocation hides the source and prevents further conversion or private delivery.

### 13.05 · [#85](https://github.com/yhagus/grindstone/issues/85) · Compare retained revisions and restore without losing edits

#### Parent

[Spec 13](https://github.com/yhagus/grindstone/issues/13)

#### What to build

An author names a version, compares it with automatic revisions and restores earlier content while another editor is connected.

Stories: 9, 16, 17, 19

Decisions: D4, D7

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Save A, save B and restore A. The latest revision contains A and B remains readable within retention. A connected editor sees restoration without losing acknowledged content. Compare A and B and verify restoration created a separate version visible in both sessions.
- [ ] Configure retention and run document compaction and expiry. Reload after restart. Retained versions and current content remain readable independently of reconstruction snapshots.

### 13.07 · [#130](https://github.com/yhagus/grindstone/issues/130) · Export current page content as Markdown or PDF

#### Parent

[Spec 13](https://github.com/yhagus/grindstone/issues/13)

#### What to build

A reader downloads the authorized page in either format, including edits saved by another person.

Stories: 10, 12, 18

Decisions: D3, D4, D7

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Export a page containing a table, permitted attachment and restricted references. Open both files and compare known text and authorized content.
- [ ] Revoke a page or attachment grant. Deny further unauthorized exports or file links. Verify both formats omit hidden linked content and use current saved text.
