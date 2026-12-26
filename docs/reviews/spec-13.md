# Spec 13 — Co-edit nested, versioned pages through the Go API

Review copy of [Grindstone #13](https://github.com/yhagus/grindstone/issues/13). GitHub tracks implementation progress.

## Problem Statement

Teams write requirements beside project work. They need to edit together through network interruptions, keep private drafts hidden and recover earlier decisions without losing newer revisions.

## Solution

Give every page a permanent address, a place in the project tree and explicit access. Save collaborative edits through the Go API, keep reviewable versions and let authorized readers discuss and export the document.

## User Stories

1. As an author, I want to nest pages under projects, folders and pages, so that I can organize documentation at any depth.
2. As a reader, I want permanent links and current breadcrumbs, so that I can find a moved document.
3. As a keyboard user, I want to reorder and move pages without dragging, so that I can manage the tree independently.
4. As a page owner, I want inherited, private or restricted visibility, so that I can choose my audience.
5. As a page owner, I want separate viewing, commenting, editing, sharing and deletion rights, so that reviewers can discuss without editing.
6. As a collaborator, I want to see participants and named cursors, so that we can coordinate simultaneous edits.
7. As an author, I want autosave and visible connection state, so that I know whether my work is saved.
8. As a returning editor, I want missed changes reconciled after disconnect, so that our copies converge.
9. As a reader, I want acknowledged edits available after restart, so that a document survives without an editor connected.
10. As a page owner, I want permission changes applied to open sessions, so that a former editor cannot continue writing.
11. As an author, I want block formatting, shortcuts, diagrams, code and media, so that I can explain technical decisions.
12. As a writer, I want permission-aware mentions, page links and work item references, so that I can connect relevant work safely.
13. As a reviewer, I want to discuss a selected passage and assign follow-up, so that comments retain their context as text moves.
14. As a contributor, I want to create work from selected text and set page reminders, so that follow-up stays connected to the source.
15. As a team lead, I want workspace and project templates, so that each new document starts with independent content.
16. As an author, I want automatic and named versions with comparison, so that I can inspect how a decision changed.
17. As an author, I want to restore an earlier version as a new revision, so that I can still retrieve the intervening work.
18. As a reader, I want Markdown and PDF exports within my access, so that I can share a usable copy privately.
19. As an operator, I want to recover text and retained versions after compaction, so that a storage optimization cannot discard records.

## Implementation Decisions

- **D1. Early experiment.** After 05, prove Tiptap and Yjs in an isolated Nuxt editor with Go WebSockets before selecting the wire format. Demonstrate reconciliation, permission changes, durable restart, current text extraction and historical reconstruction. Record compatibility, persistence choices and limitations. Bring a required additional runtime back for a decision.
- **D2. Page tree.** Add workspace-scoped pages and versioned operations, permanent ID routes, parent and order changes, breadcrumbs and accessible reordering. Reject cycles and foreign parents. Check the new location after a move.
- **D3. Access.** Support inherited project or folder access, owner-only Private and explicitly selected Restricted readers. Authorize actions separately, including each referenced resource. Recheck membership, roles, restrictions, active identity and session on open connections. Keep public publishing disabled until Spec 15.
- **D4. Synchronization.** Integrate the validated design in the existing Go API. Persist document updates and reconstruction snapshots in PostgreSQL. Use Redis for transient presence and distribution. Show avatars, named colored cursors, autosave and recoverable failures. Tolerate repeats and recover missing changes. Expose current text for authorized search and export.
- **D5. Editor.** Extend the shared editor with slash commands, Markdown shortcuts, headings, formatting, tables, nested lists, checklists, collapsible sections, highlighted code, callouts, dividers, quotes, diagrams, images, video, files, mentions and references. Support narrow screens, selected-text work item creation and independent template copies.
- **D6. Discussion.** Anchor shared threads to selected text. Integrate replies, mentions, reactions, attachments, pinning, editing, deletion, assignment, resolution, reopening, conversion to a work item, Inbox and private page reminders with current access.
- **D7. Versions.** Add automatic and named Page Versions, configurable retention, comparison and restoration as a new revision visible to connected editors. Separate revision retention from synchronization compaction. Generate authorized Markdown and PDF, checking embedded content and files.

## Testing Decisions

Check observable behavior with literal expectations on disposable data. Extend the existing Go feature suites against built commands and the real API. Run the browser journeys in Chromium in English and Bahasa Indonesia. Exercise explicit migrations on clean and upgraded databases for schema changes.

- Extend the multi-browser session harness for the isolated experiment and repeat after integration. Edit concurrently through separate connections, interrupt one, deliver a duplicate and restart the API with no editors. Compare visible and extracted text with known content. Deny a read-only write and stop an open editor on revocation, expiry or identity change.
- Move a nested page and revisit its link. Refuse a cycle and foreign parent. Check a private page stays absent from guest navigation, notifications and references. Create two copies from a template, edit one, move text around an assigned discussion and verify the other copy is unchanged.
- Save A then B, restore A and expect a new current A with B still readable. Compact and reload. Inspect both export formats for tables and absence of restricted references and files. Repeat editing on a phone viewport.

## Out of Scope

Anonymous publication belongs to 15 and workspace indexing to 16. The experiment does not authorize a new service or settle the synchronization format in advance.

## Further Notes

The isolated experiment may start after Spec 05. Integrated delivery requires Spec 12 and successful experiment evidence. See ADRs 0002, 0010, 0011, 0018 and 0019.

Record the commands, observed results and remaining limitations on this issue before closure.
