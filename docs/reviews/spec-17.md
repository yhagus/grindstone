# Spec 17 — Track actual time and schedule recurring work

Review copy of [Grindstone #16](https://github.com/yhagus/grindstone/issues/16). GitHub tracks implementation progress.

## Problem Statement

A team that tracks effort needs accurate time across interruptions and local day boundaries. Routine work needs fresh records for each occurrence even when a scheduler retries a job.

## Solution

Let projects opt into time tracking, review and export timesheets, and configure independent recurring work items with a visible next occurrence.

## User Stories

1. As a project lead, I want to enable or disable time tracking, so that our project can choose whether to record hours.
2. As a contributor, I want to start, pause, resume and stop a timer on an item, so that only work time counts.
3. As a contributor, I want timer state to survive reload, so that I can continue after an interruption.
4. As a contributor, I want to enter time manually with a description, so that I can record work done away from the browser.
5. As a timekeeper, I want to correct an entry when authorized, so that timesheets reflect actual effort.
6. As a contributor, I want separate access for viewing and editing other people’s time, so that my entries remain protected.
7. As a reviewer, I want daily and weekly totals for a period in my time zone, so that work across midnight is counted correctly.
8. As a lead, I want actuals compared with time-based estimates, so that I can assess variance without converting points to hours.
9. As a reviewer, I want authorized timesheet downloads, so that I can reconcile a period outside Grindstone.
10. As a planner, I want daily, weekly, monthly, quarterly and custom schedules, so that routine work appears when due.
11. As a planner, I want a time zone, destination, defaults and preview, so that I can check the next dates before saving.
12. As a planner, I want to edit, pause and resume a schedule, so that future work can change without rewriting history.
13. As a contributor, I want a separate key, status and history for each occurrence, so that finishing one check leaves the next independent.
14. As a manager, I want a visible explanation when generation fails, so that I can repair the schedule without duplicate work.

## Implementation Decisions

- **D1. Tracking.** Add a project switch, time entries and timer state with protected item controls and versioned operations. Persist elapsed intervals through reload, exclude pauses and reject invalid or conflicting changes. Stopping twice cannot add time twice. Block new entries when disabled.
- **D2. Access.** Add manual entries, descriptions and authorized corrections. Check viewing and changing another person’s records separately. Apply current workspace and item access before returning rows, totals or files.
- **D3. Timesheets.** Add period selection, daily and weekly totals by user and project and compatible time comparisons. Honor personal time zone and week settings. Keep size and point scales separate. Offer CSV, XLSX and PDF outputs, using private transfers and current download checks.
- **D4. Schedules.** Add recurring work item records, controls and preview for all five patterns, an explicit scheduling time zone, list and template values. Validate authority, references and next dates. Edits, pauses and resumptions affect future generation only.
- **D5. Occurrences.** Run due occurrences through the existing queue/scheduler and durable events. Identify each occurrence within its schedule, guard against competing runs and commit one independent work item, key and initial activity. Recheck active schedule, membership, grants, destination workflow and fields at execution. Report failures without partial work.

## Testing Decisions

Check observable behavior with literal expectations on disposable data. Extend the existing Go feature suites against built commands and the real API. Run the browser journeys in Chromium in English and Bahasa Indonesia. Exercise explicit migrations on clean and upgraded databases for schema changes.

- Extend the session browser suite with a timed example of 10 minutes working, 5 paused and 15 working. Reload and stop twice. Expect 25 minutes. Disable tracking and reject a new entry. Verify unauthorized edits leave the stored duration intact.
- Enter 30 minutes on either side of a local midnight within one reporting week. Check daily totals of 30 minutes each and 60 for the same week. Correct an entry, compare authorized reports and open all three files. Hide a teammate’s hours and verify no total reveals them.
- Use the existing outbox restart pattern. Preview every schedule over month and local date changes. Race two schedulers, interrupt and replay. Expect one item and one creation entry, then another key for the next date. Pause, withdraw access, remove a field or list and inspect outcomes.

## Out of Scope

General reporting dashboards and scheduled report delivery belong to Spec 16. Billing, payroll and external scheduling services are excluded.

## Further Notes

Requires Specs 11 and 12. Deliver before Spec 16 so analytics can use real entries. See ADRs 0002, 0008, 0009, 0014 and 0018.

Record the commands, observed results and remaining limitations on this issue before closure.
