# Grindstone

Grindstone helps organizations plan work, track delivery and document decisions. One installation can serve several independent organizations.

## Language

### People and access

**User** — A person with a Grindstone account. One user can have both Administrator and Staff identities.

**Identity** — The capacity in which a user or automation acts in Grindstone. For a signed-in user, one dashboard identity is active at a time, either Administrator or Staff.

**Provider** — The source that verifies a user's sign-in, such as Grindstone itself or a company sign-in service.

**Administrator** — The identity used to manage a Grindstone installation, its users and its settings. This identity alone grants no access to private project content.

**Staff** — The identity used to participate in workspaces and projects. A Staff user can be a Project Manager in one project and a Developer in another.

**Dashboard** — The working area a user chooses for administration or project work. Administrator and Staff are the two dashboard choices at sign-in.

**Scope** — The installation, workspace, project or folder where a role assignment applies.

**Permission** — Authorization to perform a particular action, such as creating a work item or moving it from Pending to Ready to Test.

**Role** — A named, configurable set of permissions. Each workspace defines roles that it can reuse across its projects and folders.

**Role Preset** — A starting set of permissions for a role that a team can customize.

**Role Assignment** — A grant of a role to a user's identity in a particular scope.

**Permission Condition** — A limit on which work items a permission covers, such as items assigned to the user.

**Effective Permissions** — The actions a user can perform on a particular resource under their active identity, after accounting for role assignments, inheritance and conditions.

**Workspace Owner** — The one person accountable for transferring ownership and recovering control of a workspace. The owner's everyday permissions come from their role assignments.

**Restricted Folder** — A folder that limits access to explicitly authorized people. Its descendants inherit the restriction.

**Private Project** — A project that only people with a role in it can reach. A role in one of its folders reaches that folder alone. Roles in the whole workspace do not count there.

### Planning and delivery

**Workspace** — The boundary for an organization's members, projects and shared information.

_Avoid_ Tenant

**Project** — A group of related work within one workspace, with its own members, work item numbering and optional folder hierarchy.

**Project Identifier** — The short name of a project in capital letters and digits, such as `ATL`. It is unique within the workspace. After a change, the former identifier remains a permanent reference to the same project.

**Folder** — A named group of content within one project. It sits at the project root or inside another folder in the same project, with no fixed limit on nesting depth.

**List** — A collection of work items at the project root or in a folder. Each list uses the project's default workflow or selects another workflow from the workspace.

**Work Item** — A unit of work that a team can describe, assign and track through its list's workflow.

_Avoid_ Issue, ticket, task

**Work Item Key** — A project's identifier paired with a sequence number, such as `VLD-42`. An item keeps its key within the project. After a move to another project, the former key remains a permanent reference to the same item, which takes it again when it returns. No key is given twice.

**Sub-item** — A work item with a parent work item of the same project. It has its own key, assignees, dates, priority and status.

**Work Item Type** — A classification for the kind of work an item represents, such as a Bug or Feature. The workspace defines the types, and a project can restrict itself to some of them.

**Priority** — A ranked indication of how urgently a team should address a work item. The workspace ranks its priorities, the most urgent first. A name has no effect of its own.

**Label** — A colored mark for the work items of one project. Other projects do not know it.

**Custom Field** — A workspace-defined property that a project or list can use to capture information about a work item, such as its target environment.

**Assignee** — A person responsible for working on an item. Several people can share the work.

**Primary Assignee** — The optional single assignee who takes the lead on a work item.

**Relationship** — A named link between work items, such as Blocks or Relates to. A link can have a different meaning when read in the opposite direction.

**Attachment** — A private file of a work item or page. Others see it once its upload is confirmed.

**Activity History** — The chronological record of who or what changed a work item and when.

**Workflow** — A reusable set of statuses and directed transitions that describes how work progresses in a workspace.

**Effective Workflow** — The workflow that counts for the work in a list: its own, otherwise the default of its project, otherwise none.

**Status** — A configurable stage of a work item in its workflow, such as Pending or Ready to Test.

**Retirement** — Removing a status from its workflow. Work items in it move to a replacement, while its transitions and their grants end.

**Status Replacement** — The status that work items move to when their own is retired or missing from another workflow. It has the same effect as the former one, unless somebody who manages workflows decides otherwise.

**Workflow Impact** — What retiring a status or choosing another workflow would touch: projects, lists, work items, transitions and the roles that grant them. A change based on an outdated impact is refused.

**Status Category** — A workspace-wide grouping of statuses that determines how work counts toward progress and completion. For example, Developing and Testing can both count as work in progress.

**Effect** — How the work in a status category counts in reports: not started, in progress, completed or cancelled. It follows from the settings of the category and never from its name.

**Transition** — A change from one specific status to another. The reverse direction is a separate transition.

**Transition Grant** — A permission in a role to make one transition. A new transition has none, and deleting it ends them.

**Permission Matrix** — The view of a workflow that shows which roles grant which transitions. It edits the same grants as the role itself.

**Transition Requirement** — A condition the work item must meet before a transition can occur, such as having a QA engineer assigned. Meeting it does not replace the grant.

**Transition Check** — A judgment about a transition of a work item described only for that purpose. It explains what is missing and permits nothing.

**Children Policy** — What a workflow does when a work item is completed while some of its sub-items are unfinished: allow, warn or block. A sub-item is finished when it is completed or cancelled.

**Recurring Work Item** — Work that repeats in a list on a schedule. Each occurrence is an independent work item with its own key, status and history.

**Schedule** — When a recurring work item is due: a pattern of dates, a start, perhaps an end, a time of day and the time zone in which these count. It can be paused.

**Occurrence** — One date on which a schedule was due, with the work item that it brought or the reason why there is none. A failed one can be tried again after a repair, and never gets a second work item.

**Responsible Person** — Who last saved or resumed a recurring work item. It creates work items with their access.

### Planning and reporting

**Cycle** — A period in which a project team plans to complete a set of work items. An item can be in only one active cycle at a time.

_Avoid_ Sprint

**Cycle Snapshot** — The record of a cycle's results at closure, using the reporting rules in effect at that time. It holds the facts about every work item that the cycle had since its start.

**Scope Change** — A work item that came into a cycle or left it after the start. Work carried forward after closure is no scope change of the closed cycle.

**Carryover** — The transfer of a closed cycle's unfinished work items to a later cycle of the same project. It happens once and keeps their membership in the closed cycle.

**Module** — A project deliverable or functional area that groups work items across lists, folders and cycles. A work item can contribute to multiple modules.

**Estimation Scale** — A set of values or units a project uses to estimate work, such as Fibonacci points, sizes or hours.

**Estimate** — The value of the estimation scale of its project that a work item has. An estimate in a former scale of the project waits until the project uses that scale again.

**Time Entry** — Work of one person on a work item, recorded manually or with a timer. It has a description and one or more intervals without the pauses between them. Others see it only with a permission of their own.

**Timer** — A time entry that is still being measured. It runs or is paused until its person stops it, which records the time.

**Timesheet** — The recorded time of a reporting period by day and week, for each person and project and as far as its viewer may view it. It compares work items with their estimates in hours or days, never with points or sizes.

**Timesheet Export** — A timesheet as a private CSV, XLSX or PDF file of the person who asked for it. It shows the time as it was when the file was generated.

**Report** — A measure of work presented for a selected period and set of records, optionally grouped or segmented by a field.

**Reporting Dashboard** — A customizable collection of widgets for one person, a project or a workspace.

**Widget** — One part of a reporting dashboard, such as a workload chart, an upcoming deadlines list or a count of overdue items.

### Views and collaboration

**View** — A saved selection of work items with its own filters, grouping, ordering, visible properties and layout. Several views of the same list can use the same layout. It is a tab of a workspace, project, folder or list, holds no work items and gives nobody access to any. A personal view exists for its owner alone, and a shared one for everybody who reaches the place. Each person puts the tabs in an order of their own.

_Avoid_ Saved search

**Filter** — Conditions on the fields of work items, combined with AND and OR. Me and relative dates such as this week are those of whoever uses it, so one filter can select different work for different people.

**View Layout** — The way a view presents its work items. The choices are List, Board, Calendar, Spreadsheet, Gantt and Timeline.

**Work Item Draft** — An unfinished work item that a user can save during creation and return to later.

**Work Item Template** — Values that new work items can start with, available in every list of a workspace or of one project.

**Archive** — A place for work the team has set aside while keeping it available for reference. An archived work item is read only and takes its sub-items along.

**Trash** — A holding area for deleted work that can be restored until its retention period expires or an authorized person permanently deletes it.

**Intake** — The place where a project team reviews incoming requests before deciding which to take on.

**Intake Form** — A project's reusable set of questions, defaults and destination list for incoming requests.

**Intake Request** — A submission that retains its original details, submitter, attachments and discussion even after acceptance creates a work item.

**Anonymous Request** — An intake request that somebody without an account made through a published intake form. It has no submitter, and nobody but the reviewers can read it afterwards.

**Triage Status** — The stage of an intake request during review. A workspace names and orders one for each fixed kind, such as Snoozed or Accepted. The resulting work item follows its list's workflow.

**Page** — A collaborative document for specifications, notes and decisions. A page can have child pages and keeps its permanent link when reorganized.

**Publication** — The decision of an authorized member to let everybody with the link read one resource or, for an intake form, send requests through it. It ends with its withdrawal, and publishing the resource again makes a new link.

**Public Sharing** — The switch of the installation without which no publication lets anybody in. It is off at first and publishes nothing itself.

**Page Template** — A reusable starting document available across a workspace or within a project.

**Page Version** — A saved revision of a page that people can compare with another revision or restore.

**Discussion** — A comment and its replies on a work item or page. A page discussion can refer to a particular selection of text.

**Thread** — One comment of a discussion together with its replies. People can resolve it, reopen it and pin it before the others.

**Assigned Comment** — A comment that asks a specific person to follow up. The recipient can track it in their Inbox and turn it into a work item.

**Inbox** — A person's collection of notifications, assigned comments and reminders.

**Notification** — A message to one person about one event that concerns them. It has its own read, snoozed and archived state, apart from the work.

**Digest** — One mail a day with the unread notifications of a person in a workspace, for the events they chose for it. When its hour is in their Quiet Hours, it leaves at the end of these.

**Quiet Hours** — The part of each day in which nothing interrupts a person outside the application. What would leave then waits until they end, while the Inbox goes on.

**Subscription** — A person's choice to get the updates of a work item in their Inbox. Taking part in the work starts it, and unfollowing ends it.

**My Work** — A personal view of work items across the projects a person can access in one workspace. It groups those assigned to them by due date, and shows what they created, follow, delegated and completed.

**Delegated Work Item** — An open work item to which a person assigned somebody else.

**Personal Reminder** — A private prompt scheduled by a user for themselves, either on its own or linked to a work item, comment or page.

### Automation and approvals

**Automation Rule** — A trigger, conditions and actions that describe what Grindstone should do when an event occurs.

**Automation Run** — One execution of a rule, including the event that triggered it and the outcome of its actions.

**Automation Identity** — The identity whose permissions govern the actions of an automation rule. The person who triggered the rule may have different permissions. It is no user and no member.

**Approval Request** — A request for designated reviewers to authorize a specific change.

**Approval Step** — One stage of a review that identifies eligible reviewers and how many must approve.

**Material Change** — An edit to a field that the workflow requires reviewers to approve again.

**Service Account** — An account with its own scoped roles for an automated client.
