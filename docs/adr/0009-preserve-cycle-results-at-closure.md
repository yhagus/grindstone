# Preserve cycle results at closure

Teams need to compare past commitments with delivery even after work moves or reporting rules change. Use live data for ongoing work and capture a [cycle snapshot](../../GLOSSARY.md#planning-and-reporting) at closure. Preserve each item's previous cycle memberships when carrying unfinished work forward.

## Cycles and modules

A cycle belongs to one project and has a name, description, owner, start date and end date. Teams can plan future cycles, select work across lists and folders, review progress charts and see workload distribution.

Projects disallow overlapping cycles by default. A project can enable parallel cycles for teams such as Backend and Mobile. Even then, a work item can belong to only one active cycle at a time.

Modules group work by deliverable or functional area independently of the folder tree and cycle schedule. Each module has a lead, members, description, dates, progress, status and links. A work item can belong to several modules, and each module can span cycles.

## Closed cycles

Record the results using the [status category behavior](0007-reuse-workflows-and-configure-status-categories.md#statuses-and-categories) in effect at closure. Transferring unfinished items to another cycle preserves their contribution to the original cycle's history.

The snapshot copies the facts about each work item instead of totals, because the totals depend on who looks. It includes archived items and those that left the cycle after its start, and leaves out what is in the Trash at closure. A later deletion, archiving or move changes only who may see an item's facts. A purge removes them.

Carry unfinished work forward once, to a cycle that starts later. An item goes along if it is still unfinished, in the project, neither archived nor in the Trash, and in no other active cycle. Managing cycles is enough for that, so items hidden from the person who closes the cycle move too and are reported only as a number.

For example, January closes with 25 completed items. In February, the team changes the Delivered category to count as work in progress. The January report still shows 25 completed items. Live reports use the new definition.

The snapshot preserves the historical facts. [Current viewer permissions](0014-evaluate-reports-with-viewer-permissions.md#access-to-results) determine which of those facts a person can see, including in totals and exports.

## Estimates and time tracking

Workspaces define reusable estimation scales. Each project selects a scale or disables estimation. Support Fibonacci points, linear points, T-shirt sizes, time in hours or days, and custom values.

Time tracking is an optional project feature. People can start, pause and stop timers or enter time manually, describe their work and generate timesheets. Support comparisons of estimated and actual time and exports of time reports. Control who may view and modify entries through [scoped permissions](0006-configurable-roles-and-workflow-transitions.md#permissions-and-conditions).

The server measures a timer by the clock of the database and stores each interval, so that a reload, a pause or a second stop never changes the result. A person runs one timer at a time in a workspace. Hours of others stay out of the activity history, the totals and the live updates of anybody who may not view them.
