# Grindstone v1 ticket review

Published breakdown for [the delivery plan](../v1-delivery-plan.md). All 20 parents keep their scope and native prerequisites. Spec 01 keeps its seven approved tickets. The remaining 93 existing tickets keep their issue numbers and gain 17 companion tickets. No issues close or merge.

**117 tickets · 332 stories · 130 decisions · 254 acceptance checks.** The plan has 171 native blocking links including the unchanged parent links. The graph remains acyclic even when parent completion requires every child. Only #21, #22 and #25 can start immediately.

## What changes

The 17 additions below separate independently verifiable outcomes. Their issue numbers link to GitHub.

| Ticket | Reason |
| --- | --- |
| 02.06 · [#121](https://github.com/yhagus/grindstone/issues/121) | #29 separates open, restricted and provider-only registration from private onboarding. |
| 08.09 · [#122](https://github.com/yhagus/grindstone/issues/122) | #58 keeps contextual creation and drafts. Presentation, history navigation and inline conflicts get a separate browser journey. |
| 08.10 · [#123](https://github.com/yhagus/grindstone/issues/123) | #59 keeps parentage and completion. Relationships have separate direction and endpoint checks. |
| 09.07 · [#124](https://github.com/yhagus/grindstone/issues/124) | #64 keeps List focus and paging. Spreadsheet verifies bulk and inline changes. |
| 09.08 · [#125](https://github.com/yhagus/grindstone/issues/125) | #67 supplies date controls. Gantt adds dependency visibility and scheduling. |
| 09.09 · [#126](https://github.com/yhagus/grindstone/issues/126) | #67 supplies date controls. Timeline verifies resource allocation and restricted assignees. |
| 11.05 · [#127](https://github.com/yhagus/grindstone/issues/127) | #72–#74 can start independently after Spec 08. This join checks their real planning data against the shared filter from #62. |
| 12.06 · [#128](https://github.com/yhagus/grindstone/issues/128) | #79 keeps reminders. Preferences, quiet hours and digests use real notifications from #77. |
| 13.06 · [#129](https://github.com/yhagus/grindstone/issues/129) | #84 keeps rich editing and templates. Anchored discussions need a live document and their own permission tests. |
| 13.07 · [#130](https://github.com/yhagus/grindstone/issues/130) | #85 keeps revision recovery. Exports need rich content from #84 and checks of both file formats. |
| 15.05 · [#131](https://github.com/yhagus/grindstone/issues/131) | #94 keeps board and view publication. Anonymous submissions need a form and both publication gates, without depending on acceptance. |
| 16.06 · [#132](https://github.com/yhagus/grindstone/issues/132) | #96 keeps cycle charts. Duration measures use dated history and can proceed separately. |
| 16.07 · [#133](https://github.com/yhagus/grindstone/issues/133) | #98 keeps the report builder. Shared dashboards verify persisted layout and per-viewer results. |
| 16.08 · [#134](https://github.com/yhagus/grindstone/issues/134) | #99 keeps scheduled reporting. Item and audit downloads establish independently authorized file generation. |
| 18.06 · [#135](https://github.com/yhagus/grindstone/issues/135) | #105 keeps personal tokens. Service Accounts reuse credential controls with distinct roles and no interactive dashboard. |
| 19.07 · [#136](https://github.com/yhagus/grindstone/issues/136) | #113 proves a matched backup. Off-host scheduling and pruning can proceed in parallel with restore. |
| 20.06 · [#137](https://github.com/yhagus/grindstone/issues/137) | #117 keeps the functional journey. Concurrent edits, isolation and revocation produce separate evidence for #119. |

## Numbered breakdown

Each entry gives the ticket, its direct blockers and its observable result. The linked review for each spec includes the complete issue bodies and a map to individual acceptance checks. A parent number as a blocker preserves an approved delivery prerequisite. Spec 17 precedes Spec 16. The isolated collaboration experiment can proceed after Spec 05.

### [Spec 01 — Run the six-container foundation on one host](spec-01-tickets.md)

1. **01.01 · [#21](https://github.com/yhagus/grindstone/issues/21) — Build and sign in on the target toolchain.** No blockers. A contributor can start from a clean checkout, build the frontend and backend using the recorded tool versions, initialize disposable services and sign in with the seeded Administrator. Reuse the existing browser and migration suites.
2. **01.02 · [#22](https://github.com/yhagus/grindstone/issues/22) — Repeat setup and sign in without SMTP.** No blockers. An operator can prepare the installation from the environment example, run the existing migration and seed commands and sign in locally without supplying a mail server.
3. **01.03 · [#23](https://github.com/yhagus/grindstone/issues/23) — Upgrade and recover the database.** Blocked by [#21](https://github.com/yhagus/grindstone/issues/21). An operator can take a disposable copy of a PostgreSQL 16 installation through the documented upgrade, confirm previously saved data and recover from a failed attempt.
4. **01.04 · [#24](https://github.com/yhagus/grindstone/issues/24) — Deliver pending work after API and queue restarts.** Blocked by [#21](https://github.com/yhagus/grindstone/issues/21), [#22](https://github.com/yhagus/grindstone/issues/22). A user can rely on a committed operation finishing when the queue returns. An operator can run both Go roles separately, replace the containers and observe recovery using mail capture and a test event consumer.
5. **01.05 · [#25](https://github.com/yhagus/grindstone/issues/25) — Use the application through either browser origin.** No blockers. An Administrator can use the same sign-in and sign-out journey through one local address or same-site frontend and API subdomains. Keep development reload available and verify live traffic forwarding with a test-only upstream.
6. **01.07 · [#120](https://github.com/yhagus/grindstone/issues/120) — Verify a private RustFS transfer in a browser.** Blocked by [#22](https://github.com/yhagus/grindstone/issues/22). An operator can prove that private object storage works from both the server network and the browser. Use an isolated signed transfer fixture with the storage configuration prepared at setup.
7. **01.06 · [#26](https://github.com/yhagus/grindstone/issues/26) — Install and recover both deployment shapes.** Blocked by [#23](https://github.com/yhagus/grindstone/issues/23), [#24](https://github.com/yhagus/grindstone/issues/24), [#25](https://github.com/yhagus/grindstone/issues/25), [#120](https://github.com/yhagus/grindstone/issues/120). An operator can choose local or supplied backing services, start a clean deployment and diagnose it after a failure. Provide the new start command, explicit upgrade-safe installation steps and a repeatable deployment rehearsal.

### [Spec 02 — Separate sign-in providers, dashboard identities and sessions](spec-02-tickets.md)

8. **02.01 · [#27](https://github.com/yhagus/grindstone/issues/27) — Keep existing accounts and open the sole eligible dashboard.** Blocked by [#1](https://github.com/yhagus/grindstone/issues/1). An existing user upgrades, signs in locally and lands in the right minimal Staff or Administrator layout. Keep multi-choice sessions unprivileged until selection is available.
9. **02.02 · [#28](https://github.com/yhagus/grindstone/issues/28) — Choose and switch dashboards without signing in again.** Blocked by [#27](https://github.com/yhagus/grindstone/issues/27). A dual-access user chooses a dashboard after sign-in, then switches either way without another login.
10. **02.06 · [#121](https://github.com/yhagus/grindstone/issues/121) — Choose how new accounts may register.** Blocked by [#27](https://github.com/yhagus/grindstone/issues/27). An Administrator can change admission policy and see the result on the registration screen and direct requests.
11. **02.03 · [#29](https://github.com/yhagus/grindstone/issues/29) — Onboard a new Staff user privately without mail.** Blocked by [#121](https://github.com/yhagus/grindstone/issues/121). An Administrator hands an expiring invitation to a new colleague who chooses a password and signs in locally.
12. **02.04 · [#30](https://github.com/yhagus/grindstone/issues/30) — Manage identities and revoke sessions without losing administration.** Blocked by [#28](https://github.com/yhagus/grindstone/issues/28). An Administrator can inspect and revoke sessions and manage enabled identities from protected Users, Identities, Administrators and Sessions screens.
13. **02.05 · [#31](https://github.com/yhagus/grindstone/issues/31) — Resume safe dashboard links and synchronize open tabs.** Blocked by [#28](https://github.com/yhagus/grindstone/issues/28). A returning user follows an authorized link and sees the current identity across tabs even when a refresh arrives late.

### [Spec 03 — Establish workspaces, membership and ownership](spec-03-tickets.md)

14. **03.01 · [#32](https://github.com/yhagus/grindstone/issues/32) — Create a workspace and appoint its first Staff owner.** Blocked by [#2](https://github.com/yhagus/grindstone/issues/2). An authorized creator chooses an eligible owner and a unique readable address in the dashboard and opens the new workspace.
15. **03.02 · [#33](https://github.com/yhagus/grindstone/issues/33) — Invite, list and remove workspace members.** Blocked by [#32](https://github.com/yhagus/grindstone/issues/32). A membership manager reviews members and pending invitations, admits an intended Staff user and withdraws access without affecting another organization.
16. **03.03 · [#34](https://github.com/yhagus/grindstone/issues/34) — Transfer ownership and protect the current owner.** Blocked by [#33](https://github.com/yhagus/grindstone/issues/33). A Workspace Owner can recover control, appoint a successor and then leave. Daily access remains separate from ownership.
17. **03.04 · [#35](https://github.com/yhagus/grindstone/issues/35) — Switch workspaces and reload a readable address.** Blocked by [#33](https://github.com/yhagus/grindstone/issues/33). A Staff user sees their available workspaces or an empty state, then switches without carrying private results across organizations.

### [Spec 04 — Enforce scoped, configurable permissions](spec-04-tickets.md)

18. **04.01 · [#36](https://github.com/yhagus/grindstone/issues/36) — Customize a workspace role without changing another workspace.** Blocked by [#3](https://github.com/yhagus/grindstone/issues/3). A role manager opens the workspace catalog, duplicates an editable preset and customizes it within their authority.
19. **04.02 · [#37](https://github.com/yhagus/grindstone/issues/37) — Explain which grants apply to a resource.** Blocked by [#36](https://github.com/yhagus/grindstone/issues/36). A manager previews a member’s permitted actions and checks the result against protected workspace operations and temporary project and folder data.
20. **04.03 · [#38](https://github.com/yhagus/grindstone/issues/38) — Enforce the same access on results, counts and changes.** Blocked by [#37](https://github.com/yhagus/grindstone/issues/37). A restricted viewer opens a filtered collection and sees only permitted records and fields, even after access changes.
21. **04.04 · [#39](https://github.com/yhagus/grindstone/issues/39) — Delegate scoped permissions and preview their effects.** Blocked by [#37](https://github.com/yhagus/grindstone/issues/37). A manager searches groups, selects field and action grants, assigns roles and sees the same limits applied to invitations.

### [Spec 05 — Build the responsive Staff and Administrator interface](spec-05-tickets.md)

22. **05.01 · [#40](https://github.com/yhagus/grindstone/issues/40) — Use bilingual account forms with accessible shared controls.** Blocked by [#3](https://github.com/yhagus/grindstone/issues/3). A user changes language and completes an existing account journey with readable feedback, visible focus and localized mail.
23. **05.02 · [#41](https://github.com/yhagus/grindstone/issues/41) — Navigate between Staff and Administrator on desktop and mobile.** Blocked by [#40](https://github.com/yhagus/grindstone/issues/40). A user navigates from a compact top bar and collapsible Staff sidebar or the Administrator Overview, seeing only available destinations.
24. **05.03 · [#42](https://github.com/yhagus/grindstone/issues/42) — Restore appearance and per-workspace navigation on another device.** Blocked by [#41](https://github.com/yhagus/grindstone/issues/41). A member personalizes the application, searches the sidebar and pins resources. Returning on another device restores the right choices.
25. **05.04 · [#43](https://github.com/yhagus/grindstone/issues/43) — Run permitted commands without interrupting typing.** Blocked by [#41](https://github.com/yhagus/grindstone/issues/41). A keyboard user opens the command palette, navigates results and returns focus to the original view.

### [Spec 06 — Organize projects, folders, lists and restricted branches](spec-06-tickets.md)

26. **06.01 · [#44](https://github.com/yhagus/grindstone/issues/44) — Create a project with settings and a default list.** Blocked by [#4](https://github.com/yhagus/grindstone/issues/4), [#5](https://github.com/yhagus/grindstone/issues/5). A lead creates a project from the workspace, opens its overview and manages membership, defaults and enabled destinations.
27. **06.02 · [#45](https://github.com/yhagus/grindstone/issues/45) — Nest and move folders and lists without breaking links.** Blocked by [#44](https://github.com/yhagus/grindstone/issues/44). A member creates a tree from the root list, then moves a branch and reopens the original address.
28. **06.03 · [#46](https://github.com/yhagus/grindstone/issues/46) — Share one branch and restrict its descendants.** Blocked by [#45](https://github.com/yhagus/grindstone/issues/45). A manager gives a workspace guest access to Documentation, restricts a child and checks the result as the guest.
29. **06.04 · [#47](https://github.com/yhagus/grindstone/issues/47) — Organize the project tree with keyboard, touch or drag.** Blocked by [#45](https://github.com/yhagus/grindstone/issues/45). A member finds, creates, renames and orders resources from the sidebar without losing selection.
30. **06.05 · [#48](https://github.com/yhagus/grindstone/issues/48) — Archive, trash and restore a project hierarchy.** Blocked by [#46](https://github.com/yhagus/grindstone/issues/46). A member archives work for reference or restores a deleted branch under current access. An authorized manager can purge eligible content.

### [Spec 07 — Design reusable workflows and control status transitions](spec-07-tickets.md)

31. **07.01 · [#49](https://github.com/yhagus/grindstone/issues/49) — Customize reporting behavior without renaming statuses.** Blocked by [#6](https://github.com/yhagus/grindstone/issues/6). A workspace manager edits category presets and sees how category flags classify work.
32. **07.02 · [#50](https://github.com/yhagus/grindstone/issues/50) — Reuse a workflow with project defaults and list overrides.** Blocked by [#49](https://github.com/yhagus/grindstone/issues/49). A designer creates ordered, colored statuses with one category each and can see the effective workflow on every list.
33. **07.03 · [#51](https://github.com/yhagus/grindstone/issues/51) — Grant a directed transition from either workflow editor.** Blocked by [#50](https://github.com/yhagus/grindstone/issues/50). A designer draws or selects an edge and a role manager sees the same grant in the matrix.
34. **07.04 · [#52](https://github.com/yhagus/grindstone/issues/52) — Explain missing requirements and confirm parent completion.** Blocked by [#51](https://github.com/yhagus/grindstone/issues/51). A designer tests a proposed transition against temporary work item data and sees why it can or cannot proceed.
35. **07.05 · [#53](https://github.com/yhagus/grindstone/issues/53) — Preview a workflow change and map retired statuses.** Blocked by [#51](https://github.com/yhagus/grindstone/issues/51). A designer sees affected projects, lists, items and edges, can cancel safely or supply a valid replacement before saving.

### [Spec 08 — Manage work items, custom fields and durable project keys](spec-08-tickets.md)

36. **08.01 · [#54](https://github.com/yhagus/grindstone/issues/54) — Choose a project’s types, labels and ranked priorities.** Blocked by [#7](https://github.com/yhagus/grindstone/issues/7). A lead configures available types, labels and priorities and previews the choices contributors will receive.
37. **08.02 · [#55](https://github.com/yhagus/grindstone/issues/55) — Configure reusable fields and list-specific defaults.** Blocked by [#7](https://github.com/yhagus/grindstone/issues/7). A field manager defines each supported field family, enables it selectively and checks the form preview.
38. **08.03 · [#56](https://github.com/yhagus/grindstone/issues/56) — Create a work item and find it by project key.** Blocked by [#54](https://github.com/yhagus/grindstone/issues/54). A contributor creates a work item in a list and finds it by key and in All Work Items. Include basic editing and history from the first save.
39. **08.04 · [#57](https://github.com/yhagus/grindstone/issues/57) — Edit typed values and enforce an assigned transition.** Blocked by [#55](https://github.com/yhagus/grindstone/issues/55), [#56](https://github.com/yhagus/grindstone/issues/56). An assigned Developer sees editable properties, corrects missing fields and hands work to QA under the actual workflow.
40. **08.05 · [#58](https://github.com/yhagus/grindstone/issues/58) — Create from context, resume a draft and create another.** Blocked by [#57](https://github.com/yhagus/grindstone/issues/57). A contributor starts from the top bar, keyboard, list or template, leaves a draft and resumes it without losing context.
41. **08.09 · [#122](https://github.com/yhagus/grindstone/issues/122) — Edit one item in a panel, modal or full page.** Blocked by [#57](https://github.com/yhagus/grindstone/issues/57). A user switches presentation without losing the selected item, rearranges properties and returns to the original list.
42. **08.06 · [#59](https://github.com/yhagus/grindstone/issues/59) — Create nested sub-items and enforce parent completion.** Blocked by [#57](https://github.com/yhagus/grindstone/issues/57). A planner creates an independent hierarchy and sees how unfinished children affect completion.
43. **08.10 · [#123](https://github.com/yhagus/grindstone/issues/123) — Link related work across projects without changing parentage.** Blocked by [#57](https://github.com/yhagus/grindstone/issues/57). A planner defines named links and views each direction while private targets stay hidden.
44. **08.07 · [#60](https://github.com/yhagus/grindstone/issues/60) — Move items between lists and projects with permanent aliases.** Blocked by [#57](https://github.com/yhagus/grindstone/issues/57). A project manager maps incompatible values, moves one or many items and follows the original key under destination permissions.
45. **08.08 · [#61](https://github.com/yhagus/grindstone/issues/61) — Review history and recover archived or deleted work.** Blocked by [#59](https://github.com/yhagus/grindstone/issues/59), [#60](https://github.com/yhagus/grindstone/issues/60), [#123](https://github.com/yhagus/grindstone/issues/123). A member reviews changes, archives an item and restores a hierarchy without reviving earlier deletions.

### [Spec 09 — Display and filter live work in six layouts](spec-09-tickets.md)

46. **09.01 · [#62](https://github.com/yhagus/grindstone/issues/62) — Find accessible work with nested filters.** Blocked by [#8](https://github.com/yhagus/grindstone/issues/8). A member builds an AND/OR expression in All Work Items and sees a stable set of matching rows across pages.
47. **09.02 · [#63](https://github.com/yhagus/grindstone/issues/63) — Save and share independent view tabs.** Blocked by [#62](https://github.com/yhagus/grindstone/issues/62). A member saves a List tab, duplicates it, changes its presentation and shares a definition without sharing private work.
48. **09.03 · [#64](https://github.com/yhagus/grindstone/issues/64) — Browse a virtualized List without losing focus.** Blocked by [#63](https://github.com/yhagus/grindstone/issues/63). A keyboard user moves through compact groups, chooses columns and returns from details to the selected row.
49. **09.07 · [#124](https://github.com/yhagus/grindstone/issues/124) — Edit rows and bulk selections in Spreadsheet.** Blocked by [#63](https://github.com/yhagus/grindstone/issues/63). A member displays chosen properties as columns and edits individual fields or selected rows within current authority.
50. **09.04 · [#65](https://github.com/yhagus/grindstone/issues/65) — Keep two viewers synchronized after reconnecting.** Blocked by [#63](https://github.com/yhagus/grindstone/issues/63). Two viewers watch a saved tab across Go API replicas and recover current results after a disconnect.
51. **09.05 · [#66](https://github.com/yhagus/grindstone/issues/66) — Move cards on independent live Boards.** Blocked by [#65](https://github.com/yhagus/grindstone/issues/65). A Developer creates a card inline and changes its status while another viewer watches a differently grouped board.
52. **09.06 · [#67](https://github.com/yhagus/grindstone/issues/67) — Schedule dated and undated work on Calendar.** Blocked by [#65](https://github.com/yhagus/grindstone/issues/65). A planner sets dates on Calendar and sees the same change on a second browser.
53. **09.08 · [#125](https://github.com/yhagus/grindstone/issues/125) — Plan dependencies on Gantt.** Blocked by [#67](https://github.com/yhagus/grindstone/issues/67). A planner sees scheduled work and permitted dependencies, then adjusts dates from Gantt.
54. **09.09 · [#126](https://github.com/yhagus/grindstone/issues/126) — Review allocation on Timeline.** Blocked by [#67](https://github.com/yhagus/grindstone/issues/67). A lead reviews work by resource and period, then reschedules without disclosing hidden assignments.

### [Spec 10 — Store private attachments in RustFS and manage their lifecycle](spec-10-tickets.md)

55. **10.01 · [#68](https://github.com/yhagus/grindstone/issues/68) — Attach a verified file to a work item.** Blocked by [#8](https://github.com/yhagus/grindstone/issues/8). A contributor checks upload limits in the item form, sends one file directly to private RustFS and sees it appear only after confirmation.
56. **10.02 · [#69](https://github.com/yhagus/grindstone/issues/69) — Retry a browser transfer and enforce download expiry.** Blocked by [#68](https://github.com/yhagus/grindstone/issues/68). A reader retrieves the original bytes while a contributor can interrupt, cancel and retry an upload without exposing credentials.
57. **10.03 · [#70](https://github.com/yhagus/grindstone/issues/70) — Keep retained files and reclaim abandoned uploads.** Blocked by [#68](https://github.com/yhagus/grindstone/issues/68). Files follow their owning record through moves and recovery while the queue/scheduler releases only unneeded space.
58. **10.04 · [#71](https://github.com/yhagus/grindstone/issues/71) — Diagnose storage and verify restored files.** Blocked by [#69](https://github.com/yhagus/grindstone/issues/69), [#70](https://github.com/yhagus/grindstone/issues/70). An Administrator checks storage usage privately and a permitted member retrieves a restored attachment.

### [Spec 11 — Plan cycles and modules and preserve closed results](spec-11-tickets.md)

59. **11.01 · [#72](https://github.com/yhagus/grindstone/issues/72) — Estimate work using the project’s selected scale.** Blocked by [#8](https://github.com/yhagus/grindstone/issues/8). A planner defines a reusable scale and a contributor saves an estimate on an item.
60. **11.02 · [#73](https://github.com/yhagus/grindstone/issues/73) — Schedule cycles and keep active commitments unique.** Blocked by [#8](https://github.com/yhagus/grindstone/issues/8). A planner assigns visible work across lists to dated cycles and enables parallel team schedules only when needed.
61. **11.03 · [#74](https://github.com/yhagus/grindstone/issues/74) — Track deliverables across lists with modules.** Blocked by [#8](https://github.com/yhagus/grindstone/issues/8). A lead adds members, status, dates, description and links to a module, then tracks a deliverable independently of list membership.
62. **11.04 · [#75](https://github.com/yhagus/grindstone/issues/75) — Close a cycle and carry unfinished work forward.** Blocked by [#72](https://github.com/yhagus/grindstone/issues/72), [#73](https://github.com/yhagus/grindstone/issues/73). A planner compares progress and workload, closes a cycle and moves its unfinished commitment to a valid future cycle.
63. **11.05 · [#127](https://github.com/yhagus/grindstone/issues/127) — Filter real planning data across cycles and modules.** Blocked by [#73](https://github.com/yhagus/grindstone/issues/73), [#74](https://github.com/yhagus/grindstone/issues/74), [#72](https://github.com/yhagus/grindstone/issues/72), [#62](https://github.com/yhagus/grindstone/issues/62). A member selects one module across two cycles and combines cycle, module and estimate criteria in the shared filters.

### [Spec 12 — Deliver discussions, Inbox, My Work and reminders](spec-12-tickets.md)

64. **12.01 · [#76](https://github.com/yhagus/grindstone/issues/76) — Discuss a work item with formatted replies and files.** Blocked by [#9](https://github.com/yhagus/grindstone/issues/9), [#10](https://github.com/yhagus/grindstone/issues/10). Members share a rich description, discuss it live and manage a thread with appropriately limited editor controls.
65. **12.02 · [#77](https://github.com/yhagus/grindstone/issues/77) — Follow an item and manage a live personal Inbox.** Blocked by [#76](https://github.com/yhagus/grindstone/issues/76). Subscribers see committed changes in a grouped Inbox that they can clear independently of the work.
66. **12.03 · [#78](https://github.com/yhagus/grindstone/issues/78) — Assign a comment and convert it once.** Blocked by [#77](https://github.com/yhagus/grindstone/issues/77). An eligible recipient opens an assigned comment in Inbox, plans a work item and returns to the original discussion.
67. **12.04 · [#79](https://github.com/yhagus/grindstone/issues/79) — Schedule a private reminder in local time.** Blocked by [#77](https://github.com/yhagus/grindstone/issues/77). A member schedules a standalone reminder or links one to a comment or work item, then receives it privately in Inbox.
68. **12.06 · [#128](https://github.com/yhagus/grindstone/issues/128) — Choose delivery by event and project.** Blocked by [#77](https://github.com/yhagus/grindstone/issues/77). A member controls immediate alerts, quiet hours and digests with project overrides and optional configured email or browser push.
69. **12.05 · [#80](https://github.com/yhagus/grindstone/issues/80) — Plan the day in My Work.** Blocked by [#77](https://github.com/yhagus/grindstone/issues/77). A member switches personal workload views, saves a filter and changes a permitted due date from List, Board or Calendar.

### [Spec 13 — Co-edit nested, versioned pages through the Go API](spec-13-tickets.md)

70. **13.01 · [#81](https://github.com/yhagus/grindstone/issues/81) — Prove collaborative editing and recovery through Go.** Blocked by [#5](https://github.com/yhagus/grindstone/issues/5). In an isolated prototype two authors can edit, disconnect and recover a document without changing the three application containers.
71. **13.02 · [#82](https://github.com/yhagus/grindstone/issues/82) — Move nested pages and control who can open them.** Blocked by [#12](https://github.com/yhagus/grindstone/issues/12). An author organizes pages in projects, folders and parent pages, controls their audience and reuses permanent links.
72. **13.03 · [#83](https://github.com/yhagus/grindstone/issues/83) — Co-edit a page and recover acknowledged changes.** Blocked by [#81](https://github.com/yhagus/grindstone/issues/81), [#82](https://github.com/yhagus/grindstone/issues/82). Two authorized authors see each other’s cursors, autosave status and current text while a read-only participant follows.
73. **13.04 · [#84](https://github.com/yhagus/grindstone/issues/84) — Author rich pages and reuse templates.** Blocked by [#83](https://github.com/yhagus/grindstone/issues/83). An author formats a page, references authorized work and creates independent copies from workspace or project templates.
74. **13.06 · [#129](https://github.com/yhagus/grindstone/issues/129) — Discuss a selected passage and plan follow-up.** Blocked by [#83](https://github.com/yhagus/grindstone/issues/83). A reviewer anchors a discussion to selected text, assigns it and returns from Inbox to the right passage.
75. **13.05 · [#85](https://github.com/yhagus/grindstone/issues/85) — Compare retained revisions and restore without losing edits.** Blocked by [#83](https://github.com/yhagus/grindstone/issues/83). An author names a version, compares it with automatic revisions and restores earlier content while another editor is connected.
76. **13.07 · [#130](https://github.com/yhagus/grindstone/issues/130) — Export current page content as Markdown or PDF.** Blocked by [#84](https://github.com/yhagus/grindstone/issues/84). A reader downloads the authorized page in either format, including edits saved by another person.

### [Spec 14 — Run scoped automation rules and enforce approvals](spec-14-tickets.md)

77. **14.01 · [#86](https://github.com/yhagus/grindstone/issues/86) — Preview inherited automation rules before enabling them.** Blocked by [#12](https://github.com/yhagus/grindstone/issues/12). A designer configures a scoped trigger, nested filters and ordered actions, then previews which records match.
78. **14.02 · [#87](https://github.com/yhagus/grindstone/issues/87) — Hand work to QA exactly once under the rule’s own grants.** Blocked by [#86](https://github.com/yhagus/grindstone/issues/86). An authorized transition triggers independent automated actions even when the initiating user cannot assign QA personally.
79. **14.03 · [#88](https://github.com/yhagus/grindstone/issues/88) — Trace rule outcomes from work item activity.** Blocked by [#87](https://github.com/yhagus/grindstone/issues/87). A reviewer follows a change back to the rule and sees which actions ran, failed or were skipped.
80. **14.04 · [#89](https://github.com/yhagus/grindstone/issues/89) — Decide parallel and sequential approval steps.** Blocked by [#12](https://github.com/yhagus/grindstone/issues/12). A requester selects named or role-based reviewers and sends a review. Eligible reviewers decide from Inbox with retained history.
81. **14.05 · [#90](https://github.com/yhagus/grindstone/issues/90) — Require current approval before a transition.** Blocked by [#87](https://github.com/yhagus/grindstone/issues/87), [#89](https://github.com/yhagus/grindstone/issues/89). A designer marks material fields on a directed edge. Reviewers learn when changes invalidate their decision.

### [Spec 15 — Triage requests and control public sharing](spec-15-tickets.md)

82. **15.01 · [#91](https://github.com/yhagus/grindstone/issues/91) — Submit a private request through a project form.** Blocked by [#13](https://github.com/yhagus/grindstone/issues/13), [#14](https://github.com/yhagus/grindstone/issues/14). A manager configures forms and an authenticated requester submits a bug report for review.
83. **15.02 · [#92](https://github.com/yhagus/grindstone/issues/92) — Triage a request and accept it into a list once.** Blocked by [#91](https://github.com/yhagus/grindstone/issues/91). A reviewer asks for clarification, snoozes the discussion and accepts a request without losing its original record.
84. **15.03 · [#93](https://github.com/yhagus/grindstone/issues/93) — Publish and withdraw one page under installation policy.** Blocked by [#13](https://github.com/yhagus/grindstone/issues/13), [#14](https://github.com/yhagus/grindstone/issues/14). An Administrator enables sharing and an authorized owner chooses one public page. A reader can see only its published content.
85. **15.04 · [#94](https://github.com/yhagus/grindstone/issues/94) — Publish a project board or view without exposing its sources.** Blocked by [#93](https://github.com/yhagus/grindstone/issues/93). An authorized publisher shares one board or saved view and can withdraw either independently.
86. **15.05 · [#131](https://github.com/yhagus/grindstone/issues/131) — Accept anonymous submissions to one published form.** Blocked by [#91](https://github.com/yhagus/grindstone/issues/91), [#93](https://github.com/yhagus/grindstone/issues/93). A publisher opens just one Intake Form to anonymous contributors and can stop submissions without disrupting signed-in Intake.

### [Spec 17 — Track actual time and schedule recurring work](spec-17-tickets.md)

87. **17.01 · [#100](https://github.com/yhagus/grindstone/issues/100) — Track elapsed work and correct manual entries.** Blocked by [#11](https://github.com/yhagus/grindstone/issues/11), [#12](https://github.com/yhagus/grindstone/issues/12). A project opts into tracking and a contributor records described work manually or with a persistent timer.
88. **17.02 · [#101](https://github.com/yhagus/grindstone/issues/101) — Review and export timesheets within current access.** Blocked by [#100](https://github.com/yhagus/grindstone/issues/100). A reviewer selects a period, compares compatible estimates with actual effort and retrieves authorized totals.
89. **17.03 · [#102](https://github.com/yhagus/grindstone/issues/102) — Preview, pause and resume recurring work.** Blocked by [#11](https://github.com/yhagus/grindstone/issues/11), [#12](https://github.com/yhagus/grindstone/issues/12). A planner sets schedule, destination list, defaults and time zone, then checks the next local dates.
90. **17.04 · [#103](https://github.com/yhagus/grindstone/issues/103) — Create one independent work item per occurrence.** Blocked by [#102](https://github.com/yhagus/grindstone/issues/102). A due schedule creates an item under current access and workflow rules, or explains to the planner why it could not.

### [Spec 16 — Search the workspace and report only visible data](spec-16-tickets.md)

91. **16.01 · [#95](https://github.com/yhagus/grindstone/issues/95) — Search accessible workspace content from the keyboard.** Blocked by [#15](https://github.com/yhagus/grindstone/issues/15), [#16](https://github.com/yhagus/grindstone/issues/16). A member finds work from the palette using an exact key, an old alias or text in a permitted document.
92. **16.02 · [#96](https://github.com/yhagus/grindstone/issues/96) — Compare live delivery with closed cycle commitments.** Blocked by [#15](https://github.com/yhagus/grindstone/issues/15), [#16](https://github.com/yhagus/grindstone/issues/16). A planner opens burndown, burnup, scope change, velocity and throughput reports with supporting records.
93. **16.06 · [#132](https://github.com/yhagus/grindstone/issues/132) — Measure lead time, cycle time, aging and bottlenecks.** Blocked by [#15](https://github.com/yhagus/grindstone/issues/15), [#16](https://github.com/yhagus/grindstone/issues/16). A lead compares time since creation with time since work started and identifies where open items wait.
94. **16.03 · [#97](https://github.com/yhagus/grindstone/issues/97) — Compare workload, actual effort and approval duration.** Blocked by [#15](https://github.com/yhagus/grindstone/issues/15), [#16](https://github.com/yhagus/grindstone/issues/16). A manager opens built-in reports and drills into permitted assignments, actual time and review steps.
95. **16.04 · [#98](https://github.com/yhagus/grindstone/issues/98) — Save a custom report and reuse its presentation.** Blocked by [#96](https://github.com/yhagus/grindstone/issues/96), [#97](https://github.com/yhagus/grindstone/issues/97), [#132](https://github.com/yhagus/grindstone/issues/132). An analyst combines measures, periods, filters, grouping and segments into a reusable report.
96. **16.07 · [#133](https://github.com/yhagus/grindstone/issues/133) — Arrange and share reporting dashboards.** Blocked by [#98](https://github.com/yhagus/grindstone/issues/98). A viewer adds saved reports as movable widgets, then shares a definition while results remain personal to each viewer’s access.
97. **16.08 · [#134](https://github.com/yhagus/grindstone/issues/134) — Download authorized work items and audit history.** Blocked by [#15](https://github.com/yhagus/grindstone/issues/15), [#16](https://github.com/yhagus/grindstone/issues/16). A member exports visible work and an authorized operator exports audit events using separate permissions.
98. **16.05 · [#99](https://github.com/yhagus/grindstone/issues/99) — Schedule and retrieve permission-aware reports.** Blocked by [#133](https://github.com/yhagus/grindstone/issues/133), [#134](https://github.com/yhagus/grindstone/issues/134). A viewer schedules a report and compares downloaded results with the dashboard, details and export history.

### [Spec 18 — Open the developer API and generic webhook controls](spec-18-tickets.md)

99. **18.01 · [#104](https://github.com/yhagus/grindstone/issues/104) — Verify one versioned client contract across domains.** Blocked by [#17](https://github.com/yhagus/grindstone/issues/17). A client developer uses documented versioned operations with consistent error responses, stable addresses and predictable collections.
100. **18.02 · [#105](https://github.com/yhagus/grindstone/issues/105) — Issue, restrict and revoke personal tokens.** Blocked by [#104](https://github.com/yhagus/grindstone/issues/104). A user gives a tool limited rights, checks its last use and revokes the credential.
101. **18.06 · [#135](https://github.com/yhagus/grindstone/issues/135) — Give a noninteractive Service Account its own roles.** Blocked by [#105](https://github.com/yhagus/grindstone/issues/105). An authorized manager assigns a team process scoped roles, inspects activity and retires its credential.
102. **18.03 · [#106](https://github.com/yhagus/grindstone/issues/106) — Subscribe one receiver to selected events.** Blocked by [#104](https://github.com/yhagus/grindstone/issues/104). A workspace manager chooses resource and event filters and can see precisely which committed events qualify for delivery.
103. **18.04 · [#107](https://github.com/yhagus/grindstone/issues/107) — Send signed events and trace retries and redelivery.** Blocked by [#106](https://github.com/yhagus/grindstone/issues/106). An operator follows one event through a temporary receiver failure, verifies a retry and authorizes manual redelivery.
104. **18.05 · [#108](https://github.com/yhagus/grindstone/issues/108) — Trigger one scoped automation from an incoming event.** Blocked by [#104](https://github.com/yhagus/grindstone/issues/104). A team binds a revocable incoming credential to one rule and traces an authorized event to its result.

### [Spec 19 — Operate, back up and restore the installation](spec-19-tickets.md)

105. **19.01 · [#109](https://github.com/yhagus/grindstone/issues/109) — Change live installation policy without exposing secrets.** Blocked by [#18](https://github.com/yhagus/grindstone/issues/18). An Administrator changes registration, authentication, email policy, notifications, workspace defaults, retention and public sharing in protected settings.
106. **19.02 · [#110](https://github.com/yhagus/grindstone/issues/110) — Inspect, retry and cancel background work.** Blocked by [#18](https://github.com/yhagus/grindstone/issues/18). An Administrator distinguishes pending, scheduled, processing, completed, failed and retried jobs and intervenes only where permitted.
107. **19.03 · [#111](https://github.com/yhagus/grindstone/issues/111) — Manage storage capacity without reading private files.** Blocked by [#18](https://github.com/yhagus/grindstone/issues/18). An Administrator inspects storage health and usage by project and workspace, adjusts upload policy and tracks cleanup.
108. **19.04 · [#112](https://github.com/yhagus/grindstone/issues/112) — Diagnose service health with or without monitoring.** Blocked by [#110](https://github.com/yhagus/grindstone/issues/110), [#111](https://github.com/yhagus/grindstone/issues/111). An Administrator checks version, consumer activity, dependency status, storage usage and protected audit history from Overview and System Health.
109. **19.05 · [#113](https://github.com/yhagus/grindstone/issues/113) — Create and verify one matched encrypted backup.** Blocked by [#18](https://github.com/yhagus/grindstone/issues/18). An operator creates a consistent recovery point, lists it and verifies its contents with independently held keys.
110. **19.07 · [#136](https://github.com/yhagus/grindstone/issues/136) — Schedule encrypted off-host copies and prune safely.** Blocked by [#113](https://github.com/yhagus/grindstone/issues/113). An operator sets retention and a schedule and can recover a verified copy away from the source host.
111. **19.06 · [#114](https://github.com/yhagus/grindstone/issues/114) — Restore matched data and reconcile pending work.** Blocked by [#113](https://github.com/yhagus/grindstone/issues/113). An operator restores to a clean installation, checks real records and reconciles sessions and pending events before reopening writes.

### [Spec 20 — Rehearse, verify and release Grindstone v1](spec-20-tickets.md)

112. **20.01 · [#115](https://github.com/yhagus/grindstone/issues/115) — Build immutable candidates and rehearse the operator guide.** Blocked by [#19](https://github.com/yhagus/grindstone/issues/19). An operator identifies both versioned images and follows the documented installation sequence on a clean host.
113. **20.02 · [#116](https://github.com/yhagus/grindstone/issues/116) — Install both deployment shapes and exercise both browser origins.** Blocked by [#115](https://github.com/yhagus/grindstone/issues/115). An operator starts the exact candidates in isolated environments with local and supplied dependencies and onboards a team.
114. **20.03 · [#117](https://github.com/yhagus/grindstone/issues/117) — Rehearse the complete product journey on the release candidates.** Blocked by [#115](https://github.com/yhagus/grindstone/issues/115). A team runs the candidate from a fresh workspace through project delivery and reporting using both supported languages.
115. **20.06 · [#137](https://github.com/yhagus/grindstone/issues/137) — Verify concurrent edits, isolation and revocation across the release.** Blocked by [#115](https://github.com/yhagus/grindstone/issues/115). Two organizations use the same candidates without exposing each other’s data through any client.
116. **20.04 · [#118](https://github.com/yhagus/grindstone/issues/118) — Rehearse upgrade, rollback and matched restoration.** Blocked by [#115](https://github.com/yhagus/grindstone/issues/115). An operator upgrades a disposable installation and demonstrates each rollback path using the recorded candidate digests.
117. **20.05 · [#119](https://github.com/yhagus/grindstone/issues/119) — Record the human release decision.** Blocked by [#116](https://github.com/yhagus/grindstone/issues/116), [#117](https://github.com/yhagus/grindstone/issues/117), [#118](https://github.com/yhagus/grindstone/issues/118), [#137](https://github.com/yhagus/grindstone/issues/137). **Human decision.** The release owner reviews candidate-specific evidence and records a go or hold decision. This review grants no publication or deployment authority.

## Coverage map

**Unmapped stories and decisions — none.** Coverage indicates what each ticket must verify. It does not imply an implementation or a passing test. Read the full numbered stories and decisions in each parent. In the detailed maps, the final number is the checkbox within that ticket, counted from one.

| Spec | Ticket | Stories | Decisions | Acceptance checks |
| --- | --- | --- | --- | --- |
| [01](spec-01-tickets.md#coverage-map) | 01.01 · [#21](https://github.com/yhagus/grindstone/issues/21) | 1, 2 | D1 | 1–2 |
| [01](spec-01-tickets.md#coverage-map) | 01.02 · [#22](https://github.com/yhagus/grindstone/issues/22) | 3, 4, 5, 6 | D2, D3 | 1–4 |
| [01](spec-01-tickets.md#coverage-map) | 01.03 · [#23](https://github.com/yhagus/grindstone/issues/23) | 7, 8 | D4 | 1–3 |
| [01](spec-01-tickets.md#coverage-map) | 01.04 · [#24](https://github.com/yhagus/grindstone/issues/24) | 9, 10, 11, 12 | D5, D6 | 1–4 |
| [01](spec-01-tickets.md#coverage-map) | 01.05 · [#25](https://github.com/yhagus/grindstone/issues/25) | 13, 14, 15 | D7 | 1–4 |
| [01](spec-01-tickets.md#coverage-map) | 01.07 · [#120](https://github.com/yhagus/grindstone/issues/120) | 16, 17 | D8 | 1–3 |
| [01](spec-01-tickets.md#coverage-map) | 01.06 · [#26](https://github.com/yhagus/grindstone/issues/26) | 18, 19, 20, 21 | D9, D10 | 1–5 |
| [02](spec-02-tickets.md#coverage-map) | 02.01 · [#27](https://github.com/yhagus/grindstone/issues/27) | 1, 2, 3, 4, 5, 9 | D1, D2, D3, D4 | 1–3 |
| [02](spec-02-tickets.md#coverage-map) | 02.02 · [#28](https://github.com/yhagus/grindstone/issues/28) | 3, 6, 7, 8, 9 | D2, D3, D4 | 1–3 |
| [02](spec-02-tickets.md#coverage-map) | 02.06 · [#121](https://github.com/yhagus/grindstone/issues/121) | 11, 12, 13, 17 | D5 | 1–2 |
| [02](spec-02-tickets.md#coverage-map) | 02.03 · [#29](https://github.com/yhagus/grindstone/issues/29) | 14, 15, 16, 17 | D5, D6 | 1–3 |
| [02](spec-02-tickets.md#coverage-map) | 02.04 · [#30](https://github.com/yhagus/grindstone/issues/30) | 18, 19 | D3, D7 | 1–2 |
| [02](spec-02-tickets.md#coverage-map) | 02.05 · [#31](https://github.com/yhagus/grindstone/issues/31) | 4, 6, 7, 8, 10, 18 | D2, D3, D4 | 1–2 |
| [03](spec-03-tickets.md#coverage-map) | 03.01 · [#32](https://github.com/yhagus/grindstone/issues/32) | 1, 2, 3, 4, 5, 15 | D1, D2, D3 | 1–2 |
| [03](spec-03-tickets.md#coverage-map) | 03.02 · [#33](https://github.com/yhagus/grindstone/issues/33) | 7, 8, 9, 11 | D1, D4, D6 | 1–3 |
| [03](spec-03-tickets.md#coverage-map) | 03.03 · [#34](https://github.com/yhagus/grindstone/issues/34) | 12, 13, 14 | D5 | 1–2 |
| [03](spec-03-tickets.md#coverage-map) | 03.04 · [#35](https://github.com/yhagus/grindstone/issues/35) | 6, 10, 11, 15 | D3, D6 | 1–2 |
| [04](spec-04-tickets.md#coverage-map) | 04.01 · [#36](https://github.com/yhagus/grindstone/issues/36) | 1, 2, 4, 5, 14 | D1, D2, D6, D7 | 1–3 |
| [04](spec-04-tickets.md#coverage-map) | 04.02 · [#37](https://github.com/yhagus/grindstone/issues/37) | 6, 7, 8, 9, 10, 11, 13, 15 | D3, D4, D7 | 1–3 |
| [04](spec-04-tickets.md#coverage-map) | 04.03 · [#38](https://github.com/yhagus/grindstone/issues/38) | 9, 11, 12, 15 | D3, D4, D5 | 1–2 |
| [04](spec-04-tickets.md#coverage-map) | 04.04 · [#39](https://github.com/yhagus/grindstone/issues/39) | 3, 4, 10, 13, 14 | D1, D4, D6, D7 | 1–2 |
| [05](spec-05-tickets.md#coverage-map) | 05.01 · [#40](https://github.com/yhagus/grindstone/issues/40) | 9, 10, 11 | D1, D5 | 1–2 |
| [05](spec-05-tickets.md#coverage-map) | 05.02 · [#41](https://github.com/yhagus/grindstone/issues/41) | 1, 2, 3, 4, 5, 16 | D2, D3, D7 | 1–2 |
| [05](spec-05-tickets.md#coverage-map) | 05.03 · [#42](https://github.com/yhagus/grindstone/issues/42) | 5, 6, 7, 8, 9, 10, 12, 17 | D1, D4, D7 | 1–2 |
| [05](spec-05-tickets.md#coverage-map) | 05.04 · [#43](https://github.com/yhagus/grindstone/issues/43) | 13, 14, 15, 17 | D6, D7 | 1–2 |
| [06](spec-06-tickets.md#coverage-map) | 06.01 · [#44](https://github.com/yhagus/grindstone/issues/44) | 1, 2, 3 | D1, D4, D5 | 1–2 |
| [06](spec-06-tickets.md#coverage-map) | 06.02 · [#45](https://github.com/yhagus/grindstone/issues/45) | 4, 5, 6, 9 | D2, D4 | 1–2 |
| [06](spec-06-tickets.md#coverage-map) | 06.03 · [#46](https://github.com/yhagus/grindstone/issues/46) | 10, 11, 12 | D2, D3 | 1–2 |
| [06](spec-06-tickets.md#coverage-map) | 06.04 · [#47](https://github.com/yhagus/grindstone/issues/47) | 6, 7, 8, 9 | D2, D4 | 1–2 |
| [06](spec-06-tickets.md#coverage-map) | 06.05 · [#48](https://github.com/yhagus/grindstone/issues/48) | 13, 14, 15 | D6 | 1–2 |
| [07](spec-07-tickets.md#coverage-map) | 07.01 · [#49](https://github.com/yhagus/grindstone/issues/49) | 1, 2, 3, 4 | D1 | 1–2 |
| [07](spec-07-tickets.md#coverage-map) | 07.02 · [#50](https://github.com/yhagus/grindstone/issues/50) | 5, 6, 7 | D2 | 1–2 |
| [07](spec-07-tickets.md#coverage-map) | 07.03 · [#51](https://github.com/yhagus/grindstone/issues/51) | 7, 8, 9, 10 | D3 | 1–2 |
| [07](spec-07-tickets.md#coverage-map) | 07.04 · [#52](https://github.com/yhagus/grindstone/issues/52) | 10, 11, 12, 13, 15 | D3, D4, D5 | 1–3 |
| [07](spec-07-tickets.md#coverage-map) | 07.05 · [#53](https://github.com/yhagus/grindstone/issues/53) | 14, 15 | D6 | 1–2 |
| [08](spec-08-tickets.md#coverage-map) | 08.01 · [#54](https://github.com/yhagus/grindstone/issues/54) | 1, 2 | D1 | 1–2 |
| [08](spec-08-tickets.md#coverage-map) | 08.02 · [#55](https://github.com/yhagus/grindstone/issues/55) | 3, 4, 5 | D2 | 1–2 |
| [08](spec-08-tickets.md#coverage-map) | 08.03 · [#56](https://github.com/yhagus/grindstone/issues/56) | 6, 7, 16, 22 | D3, D4, D9 | 1–2 |
| [08](spec-08-tickets.md#coverage-map) | 08.04 · [#57](https://github.com/yhagus/grindstone/issues/57) | 3, 4, 5, 14, 15 | D2, D4 | 1–2 |
| [08](spec-08-tickets.md#coverage-map) | 08.05 · [#58](https://github.com/yhagus/grindstone/issues/58) | 8, 9, 16 | D4, D5 | 1–2 |
| [08](spec-08-tickets.md#coverage-map) | 08.09 · [#122](https://github.com/yhagus/grindstone/issues/122) | 10, 11, 12, 13, 16 | D4, D6 | 1–2 |
| [08](spec-08-tickets.md#coverage-map) | 08.06 · [#59](https://github.com/yhagus/grindstone/issues/59) | 14, 17 | D3, D4, D7 | 1–2 |
| [08](spec-08-tickets.md#coverage-map) | 08.10 · [#123](https://github.com/yhagus/grindstone/issues/123) | 5, 18 | D4, D7 | 1–2 |
| [08](spec-08-tickets.md#coverage-map) | 08.07 · [#60](https://github.com/yhagus/grindstone/issues/60) | 19, 20, 21, 22 | D8, D9 | 1–2 |
| [08](spec-08-tickets.md#coverage-map) | 08.08 · [#61](https://github.com/yhagus/grindstone/issues/61) | 5, 21, 22, 23 | D8, D9 | 1–2 |
| [09](spec-09-tickets.md#coverage-map) | 09.01 · [#62](https://github.com/yhagus/grindstone/issues/62) | 4, 5 | D1 | 1–2 |
| [09](spec-09-tickets.md#coverage-map) | 09.02 · [#63](https://github.com/yhagus/grindstone/issues/63) | 2, 3, 6 | D2 | 1–2 |
| [09](spec-09-tickets.md#coverage-map) | 09.03 · [#64](https://github.com/yhagus/grindstone/issues/64) | 7, 8 | D3 | 1–2 |
| [09](spec-09-tickets.md#coverage-map) | 09.07 · [#124](https://github.com/yhagus/grindstone/issues/124) | 8 | D3 | 1–2 |
| [09](spec-09-tickets.md#coverage-map) | 09.04 · [#65](https://github.com/yhagus/grindstone/issues/65) | 15, 16 | D6 | 1–2 |
| [09](spec-09-tickets.md#coverage-map) | 09.05 · [#66](https://github.com/yhagus/grindstone/issues/66) | 1, 2, 9, 10, 14, 16 | D2, D4, D6 | 1–3 |
| [09](spec-09-tickets.md#coverage-map) | 09.06 · [#67](https://github.com/yhagus/grindstone/issues/67) | 11, 14 | D5, D6 | 1–2 |
| [09](spec-09-tickets.md#coverage-map) | 09.08 · [#125](https://github.com/yhagus/grindstone/issues/125) | 12, 14 | D5 | 1–2 |
| [09](spec-09-tickets.md#coverage-map) | 09.09 · [#126](https://github.com/yhagus/grindstone/issues/126) | 13, 14 | D5 | 1–2 |
| [10](spec-10-tickets.md#coverage-map) | 10.01 · [#68](https://github.com/yhagus/grindstone/issues/68) | 1, 2, 4, 5 | D1, D2, D3 | 1–2 |
| [10](spec-10-tickets.md#coverage-map) | 10.02 · [#69](https://github.com/yhagus/grindstone/issues/69) | 3, 6, 7, 8 | D3, D4 | 1–2 |
| [10](spec-10-tickets.md#coverage-map) | 10.03 · [#70](https://github.com/yhagus/grindstone/issues/70) | 9, 10, 11 | D2, D5 | 1–2 |
| [10](spec-10-tickets.md#coverage-map) | 10.04 · [#71](https://github.com/yhagus/grindstone/issues/71) | 3, 9, 10, 12 | D1, D3, D4, D5 | 1–2 |
| [11](spec-11-tickets.md#coverage-map) | 11.01 · [#72](https://github.com/yhagus/grindstone/issues/72) | 1, 2, 3, 12 | D1, D4 | 1–2 |
| [11](spec-11-tickets.md#coverage-map) | 11.02 · [#73](https://github.com/yhagus/grindstone/issues/73) | 4, 5, 6, 7, 8 | D2, D4 | 1–2 |
| [11](spec-11-tickets.md#coverage-map) | 11.03 · [#74](https://github.com/yhagus/grindstone/issues/74) | 9, 10, 11, 12, 15 | D3, D4 | 1–2 |
| [11](spec-11-tickets.md#coverage-map) | 11.04 · [#75](https://github.com/yhagus/grindstone/issues/75) | 12, 13, 14, 15 | D4, D5 | 1–2 |
| [11](spec-11-tickets.md#coverage-map) | 11.05 · [#127](https://github.com/yhagus/grindstone/issues/127) | 3, 10, 12, 15 | D1, D2, D3, D4 | 1–2 |
| [12](spec-12-tickets.md#coverage-map) | 12.01 · [#76](https://github.com/yhagus/grindstone/issues/76) | 1, 2, 3 | D1 | 1–2 |
| [12](spec-12-tickets.md#coverage-map) | 12.02 · [#77](https://github.com/yhagus/grindstone/issues/77) | 4, 5, 6, 11, 13 | D2, D3 | 1–2 |
| [12](spec-12-tickets.md#coverage-map) | 12.03 · [#78](https://github.com/yhagus/grindstone/issues/78) | 6, 7, 8, 13 | D2, D4 | 1–2 |
| [12](spec-12-tickets.md#coverage-map) | 12.04 · [#79](https://github.com/yhagus/grindstone/issues/79) | 11, 12, 13 | D2, D6 | 1–2 |
| [12](spec-12-tickets.md#coverage-map) | 12.06 · [#128](https://github.com/yhagus/grindstone/issues/128) | 9, 10, 11, 13 | D2, D5 | 1–2 |
| [12](spec-12-tickets.md#coverage-map) | 12.05 · [#80](https://github.com/yhagus/grindstone/issues/80) | 14, 15, 16 | D7 | 1–2 |
| [13](spec-13-tickets.md#coverage-map) | 13.01 · [#81](https://github.com/yhagus/grindstone/issues/81) | 6, 7, 8, 9, 10, 18, 19 | D1 | 1–2 |
| [13](spec-13-tickets.md#coverage-map) | 13.02 · [#82](https://github.com/yhagus/grindstone/issues/82) | 1, 2, 3, 4, 5, 10 | D2, D3 | 1–2 |
| [13](spec-13-tickets.md#coverage-map) | 13.03 · [#83](https://github.com/yhagus/grindstone/issues/83) | 5, 6, 7, 8, 9, 10, 19 | D3, D4 | 1–2 |
| [13](spec-13-tickets.md#coverage-map) | 13.04 · [#84](https://github.com/yhagus/grindstone/issues/84) | 11, 12, 15 | D3, D5 | 1–2 |
| [13](spec-13-tickets.md#coverage-map) | 13.06 · [#129](https://github.com/yhagus/grindstone/issues/129) | 5, 13, 14 | D3, D5, D6 | 1–2 |
| [13](spec-13-tickets.md#coverage-map) | 13.05 · [#85](https://github.com/yhagus/grindstone/issues/85) | 9, 16, 17, 19 | D4, D7 | 1–2 |
| [13](spec-13-tickets.md#coverage-map) | 13.07 · [#130](https://github.com/yhagus/grindstone/issues/130) | 10, 12, 18 | D3, D4, D7 | 1–2 |
| [14](spec-14-tickets.md#coverage-map) | 14.01 · [#86](https://github.com/yhagus/grindstone/issues/86) | 1, 2, 3, 4, 6 | D1, D2 | 1–2 |
| [14](spec-14-tickets.md#coverage-map) | 14.02 · [#87](https://github.com/yhagus/grindstone/issues/87) | 5, 6, 7, 8, 9 | D2, D3 | 1–2 |
| [14](spec-14-tickets.md#coverage-map) | 14.03 · [#88](https://github.com/yhagus/grindstone/issues/88) | 6, 8, 9 | D2, D4 | 1–2 |
| [14](spec-14-tickets.md#coverage-map) | 14.04 · [#89](https://github.com/yhagus/grindstone/issues/89) | 10, 11, 12, 13 | D5 | 1–2 |
| [14](spec-14-tickets.md#coverage-map) | 14.05 · [#90](https://github.com/yhagus/grindstone/issues/90) | 14, 15, 16 | D2, D6 | 1–2 |
| [15](spec-15-tickets.md#coverage-map) | 15.01 · [#91](https://github.com/yhagus/grindstone/issues/91) | 1, 2, 3, 11 | D1 | 1–2 |
| [15](spec-15-tickets.md#coverage-map) | 15.02 · [#92](https://github.com/yhagus/grindstone/issues/92) | 4, 5, 6, 7, 8, 9, 10 | D2, D3 | 1–2 |
| [15](spec-15-tickets.md#coverage-map) | 15.03 · [#93](https://github.com/yhagus/grindstone/issues/93) | 11, 12, 13, 15, 16 | D4, D5 | 1–2 |
| [15](spec-15-tickets.md#coverage-map) | 15.04 · [#94](https://github.com/yhagus/grindstone/issues/94) | 11, 12, 13, 15, 16 | D4, D5 | 1–2 |
| [15](spec-15-tickets.md#coverage-map) | 15.05 · [#131](https://github.com/yhagus/grindstone/issues/131) | 11, 12, 14, 15, 16 | D1, D4, D5 | 1–2 |
| [17](spec-17-tickets.md#coverage-map) | 17.01 · [#100](https://github.com/yhagus/grindstone/issues/100) | 1, 2, 3, 4, 5, 6 | D1, D2 | 1–2 |
| [17](spec-17-tickets.md#coverage-map) | 17.02 · [#101](https://github.com/yhagus/grindstone/issues/101) | 6, 7, 8, 9 | D2, D3 | 1–2 |
| [17](spec-17-tickets.md#coverage-map) | 17.03 · [#102](https://github.com/yhagus/grindstone/issues/102) | 10, 11, 12 | D4 | 1–2 |
| [17](spec-17-tickets.md#coverage-map) | 17.04 · [#103](https://github.com/yhagus/grindstone/issues/103) | 12, 13, 14 | D4, D5 | 1–2 |
| [16](spec-16-tickets.md#coverage-map) | 16.01 · [#95](https://github.com/yhagus/grindstone/issues/95) | 1, 2, 3, 4 | D1, D2 | 1–2 |
| [16](spec-16-tickets.md#coverage-map) | 16.02 · [#96](https://github.com/yhagus/grindstone/issues/96) | 5, 6, 12 | D2, D3 | 1–2 |
| [16](spec-16-tickets.md#coverage-map) | 16.06 · [#132](https://github.com/yhagus/grindstone/issues/132) | 7, 8 | D2, D3 | 1–2 |
| [16](spec-16-tickets.md#coverage-map) | 16.03 · [#97](https://github.com/yhagus/grindstone/issues/97) | 9, 10, 11, 17 | D2, D4 | 1–2 |
| [16](spec-16-tickets.md#coverage-map) | 16.04 · [#98](https://github.com/yhagus/grindstone/issues/98) | 13, 14, 17 | D2, D5 | 1–2 |
| [16](spec-16-tickets.md#coverage-map) | 16.07 · [#133](https://github.com/yhagus/grindstone/issues/133) | 15, 16, 17 | D2, D5 | 1–2 |
| [16](spec-16-tickets.md#coverage-map) | 16.08 · [#134](https://github.com/yhagus/grindstone/issues/134) | 17, 19 | D2, D6, D7 | 1–2 |
| [16](spec-16-tickets.md#coverage-map) | 16.05 · [#99](https://github.com/yhagus/grindstone/issues/99) | 17, 18, 19 | D2, D5, D6, D7 | 1–2 |
| [18](spec-18-tickets.md#coverage-map) | 18.01 · [#104](https://github.com/yhagus/grindstone/issues/104) | 1, 2, 3, 4, 15 | D1, D2 | 1–2 |
| [18](spec-18-tickets.md#coverage-map) | 18.02 · [#105](https://github.com/yhagus/grindstone/issues/105) | 4, 5, 6, 8 | D2, D3 | 1–2 |
| [18](spec-18-tickets.md#coverage-map) | 18.06 · [#135](https://github.com/yhagus/grindstone/issues/135) | 4, 6, 7, 8 | D2, D3 | 1–2 |
| [18](spec-18-tickets.md#coverage-map) | 18.03 · [#106](https://github.com/yhagus/grindstone/issues/106) | 9, 12 | D4 | 1–2 |
| [18](spec-18-tickets.md#coverage-map) | 18.04 · [#107](https://github.com/yhagus/grindstone/issues/107) | 10, 11, 12, 15 | D4, D5 | 1–2 |
| [18](spec-18-tickets.md#coverage-map) | 18.05 · [#108](https://github.com/yhagus/grindstone/issues/108) | 13, 14, 15 | D6 | 1–2 |
| [19](spec-19-tickets.md#coverage-map) | 19.01 · [#109](https://github.com/yhagus/grindstone/issues/109) | 1, 2, 3 | D1 | 1–2 |
| [19](spec-19-tickets.md#coverage-map) | 19.02 · [#110](https://github.com/yhagus/grindstone/issues/110) | 6, 7 | D2 | 1–2 |
| [19](spec-19-tickets.md#coverage-map) | 19.03 · [#111](https://github.com/yhagus/grindstone/issues/111) | 8, 9, 10 | D3 | 1–2 |
| [19](spec-19-tickets.md#coverage-map) | 19.04 · [#112](https://github.com/yhagus/grindstone/issues/112) | 2, 4, 5, 11 | D4 | 1–2 |
| [19](spec-19-tickets.md#coverage-map) | 19.05 · [#113](https://github.com/yhagus/grindstone/issues/113) | 12, 14, 15 | D5 | 1–2 |
| [19](spec-19-tickets.md#coverage-map) | 19.07 · [#136](https://github.com/yhagus/grindstone/issues/136) | 13, 14 | D5 | 1–2 |
| [19](spec-19-tickets.md#coverage-map) | 19.06 · [#114](https://github.com/yhagus/grindstone/issues/114) | 15, 16, 17, 18 | D6 | 1–3 |
| [20](spec-20-tickets.md#coverage-map) | 20.01 · [#115](https://github.com/yhagus/grindstone/issues/115) | 1, 2, 4 | D1, D2 | 1–2 |
| [20](spec-20-tickets.md#coverage-map) | 20.02 · [#116](https://github.com/yhagus/grindstone/issues/116) | 3, 4, 5, 6 | D2, D3 | 1–2 |
| [20](spec-20-tickets.md#coverage-map) | 20.03 · [#117](https://github.com/yhagus/grindstone/issues/117) | 7, 8, 9 | D4 | 1–2 |
| [20](spec-20-tickets.md#coverage-map) | 20.06 · [#137](https://github.com/yhagus/grindstone/issues/137) | 10, 11 | D4 | 1–2 |
| [20](spec-20-tickets.md#coverage-map) | 20.04 · [#118](https://github.com/yhagus/grindstone/issues/118) | 12, 13, 14, 15 | D5, D6 | 1–2 |
| [20](spec-20-tickets.md#coverage-map) | 20.05 · [#119](https://github.com/yhagus/grindstone/issues/119) | 16 | D4, D7 | 1–2 |

## Changed blockers on existing tickets

Only these 20 existing tickets change their direct blockers. GitHub keeps all parent relationships. The release owner makes the final decision on #119, which keeps its ready-for-human label.

| Ticket | Before | Published blockers | Why |
| --- | --- | --- | --- |
| [#29](https://github.com/yhagus/grindstone/issues/29) | [#27](https://github.com/yhagus/grindstone/issues/27) | [#121](https://github.com/yhagus/grindstone/issues/121) | Invitation redemption uses the new default admission policy. Its policy tests can run independently of invitation delivery. |
| [#31](https://github.com/yhagus/grindstone/issues/31) | [#28](https://github.com/yhagus/grindstone/issues/28), [#29](https://github.com/yhagus/grindstone/issues/29) | [#28](https://github.com/yhagus/grindstone/issues/28) | Choice and switching are sufficient. The existing API can revoke a session and these checks need no invitation. |
| [#35](https://github.com/yhagus/grindstone/issues/35) | [#33](https://github.com/yhagus/grindstone/issues/33), [#32](https://github.com/yhagus/grindstone/issues/32) | [#33](https://github.com/yhagus/grindstone/issues/33) | Joining two workspaces already requires creation through #33. |
| [#39](https://github.com/yhagus/grindstone/issues/39) | [#38](https://github.com/yhagus/grindstone/issues/38), [#37](https://github.com/yhagus/grindstone/issues/37) | [#37](https://github.com/yhagus/grindstone/issues/37) | Delegation compares effective grants from #37. The collection-filtering work can proceed alongside the editor. |
| [#47](https://github.com/yhagus/grindstone/issues/47) | [#45](https://github.com/yhagus/grindstone/issues/45), [#46](https://github.com/yhagus/grindstone/issues/46) | [#45](https://github.com/yhagus/grindstone/issues/45) | Tree ordering and navigation require real folders. Revoking project access exercises the failure path without waiting for direct folder sharing. |
| [#53](https://github.com/yhagus/grindstone/issues/53) | [#51](https://github.com/yhagus/grindstone/issues/51), [#50](https://github.com/yhagus/grindstone/issues/50) | [#51](https://github.com/yhagus/grindstone/issues/51) | A directed edge supplies both workflow and status prerequisites. |
| [#55](https://github.com/yhagus/grindstone/issues/55) | [#54](https://github.com/yhagus/grindstone/issues/54) | [#7](https://github.com/yhagus/grindstone/issues/7) | Field definitions and list activation can be previewed independently of the type catalog. |
| [#60](https://github.com/yhagus/grindstone/issues/60) | [#57](https://github.com/yhagus/grindstone/issues/57), [#59](https://github.com/yhagus/grindstone/issues/59) | [#57](https://github.com/yhagus/grindstone/issues/57) | Moves require typed values and workflow checks. Independent parentage and relationship editing can proceed alongside moves. |
| [#61](https://github.com/yhagus/grindstone/issues/61) | [#58](https://github.com/yhagus/grindstone/issues/58), [#60](https://github.com/yhagus/grindstone/issues/60) | [#59](https://github.com/yhagus/grindstone/issues/59), [#60](https://github.com/yhagus/grindstone/issues/60), [#123](https://github.com/yhagus/grindstone/issues/123) | Restoration and history exercise hierarchy, aliases and relationships. Draft creation is independent. |
| [#66](https://github.com/yhagus/grindstone/issues/66) | [#64](https://github.com/yhagus/grindstone/issues/64), [#65](https://github.com/yhagus/grindstone/issues/65) | [#65](https://github.com/yhagus/grindstone/issues/65) | The live tab supplies saved definitions and delivery. Cards have their own input controls and can ship independently of List. |
| [#67](https://github.com/yhagus/grindstone/issues/67) | [#63](https://github.com/yhagus/grindstone/issues/63), [#65](https://github.com/yhagus/grindstone/issues/65) | [#65](https://github.com/yhagus/grindstone/issues/65) | The live tab already depends on saved views. |
| [#80](https://github.com/yhagus/grindstone/issues/80) | [#78](https://github.com/yhagus/grindstone/issues/78), [#77](https://github.com/yhagus/grindstone/issues/77) | [#77](https://github.com/yhagus/grindstone/issues/77) | My Work uses subscriptions and existing item assignments. A comment conversion is unnecessary. |
| [#85](https://github.com/yhagus/grindstone/issues/85) | [#83](https://github.com/yhagus/grindstone/issues/83), [#84](https://github.com/yhagus/grindstone/issues/84) | [#83](https://github.com/yhagus/grindstone/issues/83) | Version recovery can use simple co-edited text. Rich exports have their own check. |
| [#94](https://github.com/yhagus/grindstone/issues/94) | [#92](https://github.com/yhagus/grindstone/issues/92), [#93](https://github.com/yhagus/grindstone/issues/93) | [#93](https://github.com/yhagus/grindstone/issues/93) | The publication gates and a working page establish the shared controls. Board and view sharing need no Intake decision. |
| [#97](https://github.com/yhagus/grindstone/issues/97) | [#96](https://github.com/yhagus/grindstone/issues/96) | [#15](https://github.com/yhagus/grindstone/issues/15), [#16](https://github.com/yhagus/grindstone/issues/16) | Time and review data are ready under the two reporting prerequisites. Cycle charts can proceed separately. |
| [#98](https://github.com/yhagus/grindstone/issues/98) | [#97](https://github.com/yhagus/grindstone/issues/97), [#96](https://github.com/yhagus/grindstone/issues/96) | [#96](https://github.com/yhagus/grindstone/issues/96), [#97](https://github.com/yhagus/grindstone/issues/97), [#132](https://github.com/yhagus/grindstone/issues/132) | The selectable measures come from delivery, duration and team reports. |
| [#99](https://github.com/yhagus/grindstone/issues/99) | [#98](https://github.com/yhagus/grindstone/issues/98), [#97](https://github.com/yhagus/grindstone/issues/97) | [#133](https://github.com/yhagus/grindstone/issues/133), [#134](https://github.com/yhagus/grindstone/issues/134) | Compare scheduled output with dashboard details and reuse private file generation. Both earlier report tasks are covered transitively. |
| [#106](https://github.com/yhagus/grindstone/issues/106) | [#104](https://github.com/yhagus/grindstone/issues/104), [#105](https://github.com/yhagus/grindstone/issues/105) | [#104](https://github.com/yhagus/grindstone/issues/104) | Workspace permission and the versioned contract suffice. Subscription signing is independent of personal tokens. |
| [#108](https://github.com/yhagus/grindstone/issues/108) | [#105](https://github.com/yhagus/grindstone/issues/105), [#104](https://github.com/yhagus/grindstone/issues/104) | [#104](https://github.com/yhagus/grindstone/issues/104) | The incoming credential is bound to an existing rule and independent of personal tokens. |
| [#119](https://github.com/yhagus/grindstone/issues/119) | [#118](https://github.com/yhagus/grindstone/issues/118), [#117](https://github.com/yhagus/grindstone/issues/117), [#116](https://github.com/yhagus/grindstone/issues/116) | [#116](https://github.com/yhagus/grindstone/issues/116), [#117](https://github.com/yhagus/grindstone/issues/117), [#118](https://github.com/yhagus/grindstone/issues/118), [#137](https://github.com/yhagus/grindstone/issues/137) | The release owner must also see isolation and concurrency results for the same candidate. |
