# Spec 12 — Deliver discussions, Inbox, My Work and reminders

Review copy of [Grindstone #12](https://github.com/yhagus/grindstone/issues/12). GitHub tracks implementation progress.

## Problem Statement

A teammate asks for follow-up in a comment. The recipient needs a reminder and may create a work item. Clearing the notification must leave the discussion, assignment and delivery status intact.

## Solution

Give Staff threaded discussions, a personal Inbox for events and a separate My Work area for delivery. Keep reminders private and make in-app delivery work without external services.

## User Stories

1. As an author, I want formatted descriptions and comments with mentions and attachments, so that I can give context alongside work.
2. As a participant, I want threaded replies and reactions, so that I can respond in place.
3. As a moderator, I want to edit, delete, pin, resolve and reopen discussions as permitted, so that the team can maintain a useful record.
4. As a subscriber, I want to follow or unfollow an item, so that I can control the updates I receive.
5. As a recipient, I want grouped live notifications and unread counts, so that I can see what needs attention.
6. As a recipient, I want to read, snooze or archive entries in bulk, so that I can organize Inbox without changing work.
7. As a commenter, I want to assign a follow-up to an eligible colleague, so that responsibility is clear.
8. As an assignee, I want to convert a comment into a work item and return to its thread, so that I can plan follow-up without losing context.
9. As a member, I want to choose delivery by event and project, so that I can mute routine updates.
10. As a member, I want quiet hours, immediate delivery and daily digests, so that I can manage interruptions.
11. As a self-hosted user, I want Inbox to work without email or push, so that I receive events on an isolated installation.
12. As a member, I want to set or cancel a private reminder in local time, so that I can follow up without changing a deadline.
13. As a former member, I want queued and open notifications to respect lost access, so that private text stays protected.
14. As a contributor, I want one view of assigned, created, delegated and subscribed work, so that I can plan across projects in this workspace.
15. As a contributor, I want date groups in my time zone and saved filters, so that I can focus on the right work today.
16. As a planner, I want List, Board and Calendar with accessible rescheduling, so that I can change dates where authorized.

## Implementation Decisions

- **D1. Discussion.** Add a shared rich-text editor with surface-specific controls for descriptions and comments. Persist cursor-paged threads, replies, mentions, reactions, files, pinning, resolution and assignment. Check access to sources, attachments and people. Keep unrelated replies on deletion and record item activity.
- **D2. Inbox.** Add subscriptions, per-recipient notifications and independent read, snooze and archive state. Use committed events, retry-safe queue delivery and live updates. Group and paginate with stable cursors. Recheck permission at delivery, preview and open. Clear stale previews on revocation.
- **D3. Inbox screens.** Add the workspace Inbox with All, Unread, Mentions, Replies, Assigned Comments, Assigned Work Items, Reminders, Snoozed and Archived. Support counts, bulk actions and links to accessible sources.
- **D4. Follow-up.** Check assignment eligibility. Allow authorized conversion into a selected list once per conversion request. Keep the original thread linked. Archiving a notification leaves assignment, discussion and work item state unchanged.
- **D5. Delivery.** Add preferences for assignments, mentions, replies, status changes, approaching due dates, subscriptions and later approval requests. Support per-project overrides, quiet hours, immediate delivery and daily digests. Keep Inbox independent of optional configured mail and browser push.
- **D6. Reminders.** Add private standalone or linked reminders with scheduled delivery, cancellation and retry protection. Support items and comments now and pages when available. Respect local time, privacy and current source access without mutating due dates.
- **D7. My Work.** Add a workspace route with Today, Overdue, Upcoming, No due date, Created by me, Subscribed, Delegated by me and Completed. Reuse protected filtering, saved personal selections and List, Board and Calendar. Reschedule through the ordinary date action by drag, keyboard or touch.

## Testing Decisions

Check observable behavior with literal expectations on disposable data. Extend the existing Go feature suites against built commands and the real API. Run the browser journeys in Chromium in English and Bahasa Indonesia. Exercise explicit migrations on clean and upgraded databases for schema changes.

- Extend two-context browser tests with a permitted guest and a member. Reply, edit, react twice, resolve, reopen and remove a comment. Verify one intended reaction and retained replies. Assign, convert twice and expect one item. Archive the entry and verify the item stays open and another recipient’s count stays unchanged.
- Extend mail and outbox restart tests for one private reminder after retry, zero after cancellation, unchanged deadline and correct local delivery. Exercise muted events, project overrides, quiet hours and digest generation. Revoke before delivery and check open previews, reconnect and digest contents.
- Use two workspaces and a midnight boundary. Check every My Work group against literal keys, reschedule by keyboard and reject a forbidden change. Run without mail or push and verify local Inbox delivery.

## Out of Scope

Page-specific discussions and approval events join in 13 and 14. Incoming email, chat connectors and mandatory external delivery services are excluded.

## Further Notes

Requires Specs 09 and 10. Reuse protected live updates and attachment access. See ADRs 0002, 0010, 0011, 0013 and 0016.

Record the commands, observed results and remaining limitations on this issue before closure.
