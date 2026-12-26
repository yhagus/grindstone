# Spec 05 — Build the responsive Staff and Administrator interface

Review copy of [Grindstone #5](https://github.com/yhagus/grindstone/issues/5). GitHub tracks implementation progress.

## Problem Statement

People moving between administration and project work need to know where they are. A desktop-only sidebar, global navigation preferences or shortcuts that fire while typing can make ordinary work difficult.

## Solution

Extend the two layouts with one responsive navigation system. Keep appearance personal, navigation specific to each workspace and commands sensitive to the current screen and identity.

## User Stories

1. As a Staff user, I want a compact top bar and collapsible sidebar, so that I can use the remaining width for work.
2. As an Administrator, I want an Overview and grouped installation tools, so that I can find the right control without entering Staff.
3. As a dual-access user, I want a switcher only when permitted, so that I can change dashboards safely.
4. As a member, I want breadcrumbs, deep links and Back to agree, so that I can retrace my steps after reload.
5. As a member, I want to resize, hide and reorder sidebar sections, so that I can prioritize my frequent destinations.
6. As a member, I want to search navigation and pin favorites, so that I can find a resource quickly.
7. As a member of two workspaces, I want each tree to remember its own branches and width, so that my choices stay independent.
8. As a returning user, I want preferences restored on another device, so that I can continue with familiar controls.
9. As a user, I want light, dark and system themes with an accent, density and font size, so that I can read comfortably.
10. As a user sensitive to motion, I want reduced motion and visible focus, so that I can navigate without distracting transitions.
11. As a bilingual user, I want to switch English and Bahasa Indonesia, so that I understand validation, notifications and mail without changing authored text.
12. As a member, I want local dates, times and week boundaries, so that schedules match my location.
13. As a keyboard user, I want a searchable command palette and shortcut help, so that I can work without a pointer.
14. As an author, I want typing and formatting shortcuts to stay in my editor, so that I never launch commands while writing.
15. As a keyboard user, I want to disable single-key shortcuts, so that I can avoid accidental actions.
16. As a phone user, I want a drawer, bottom navigation and touch alternatives, so that I can reach the same destinations on a narrow screen.
17. As a member, I want removed resources to disappear from favorites and commands, so that personal preferences cannot reveal private data.

## Implementation Decisions

- **D1. Shared interface.** Build on the Nuxt starter’s Tailwind, Lucide, shadcn-vue and Reka UI controls. Add Inter, neutral surfaces, indigo default accent, thin borders, restrained corners and shadows, short transitions and visible focus. Support compact, standard and comfortable density.
- **D2. Staff layout.** Add workspace switcher, search, Create, notifications and user menu above a resizable sidebar. Provide Home, Inbox, My Work, Planner, Dashboards, Analytics, Favorites, Projects and Settings as their screens ship. Dashboards opens reporting. Use one full-width work area with breadcrumbs.
- **D3. Administrator layout.** Extend /admin with Overview and Access Management, Organization and System groups. Group Users, Identities, Administrators and Sessions under Access Management. Put Workspaces and Memberships under Organization. Put General Settings, Authentication, Email, Storage, Background Jobs, Audit Logs and System Health under System. Register only available destinations. Check eligibility on navigation, direct entry, reload and dashboard changes.
- **D4. Preferences.** Add persisted user settings and API operations for theme, accent, font, density, motion, sidebar appearance, language, time zone, date and time formats and first weekday. Store width, collapsed state, expansion, hidden sections, pins and order by user and workspace. Recover from a failed save and recheck visibility on load.
- **D5. Language.** Add shared English and Bahasa Indonesia resources for the shell and existing account flows, validation, system messages and email templates. Check missing keys. Keep user content unchanged. Extend the same resources with each feature.
- **D6. Commands.** Add Cmd/Ctrl+K for commands, ? for help and Cmd/Ctrl+B for the sidebar outside editors. Bind C and P to creation, S and A to status and assignment, / to current-view search, J/K to selection and Enter/Escape to open or dismiss as destinations arrive. Guard focus, permission, selection and opt-out.
- **D7. Responsive navigation.** Add sidebar search, favorites and keyboard and touch alternatives to hover and dragging. Use a drawer, frequent destinations along the bottom and full-screen detail on mobile. Hiding a section never changes a permission.

## Testing Decisions

Check observable behavior with literal expectations on disposable data. Extend the existing Go feature suites against built commands and the real API. Run the browser journeys in Chromium in English and Bahasa Indonesia.

- Extend the existing registration and session browser journeys. Change locale on a failing form, inspect captured mail, toggle both themes and system mode and verify all densities, visible focus, motion and unchanged authored text. Run a missing-translation check.
- Use two workspaces and two browser contexts for one user. Save different widths, restore after reload, interrupt a save and revoke a favorite. Verify a forbidden dashboard is absent and direct entry fails.
- Traverse commands by keyboard, dismiss and verify focus returns. Type every single-key shortcut in a field and use formatting in an editor. Expect zero app actions. Repeat navigation by touch at phone width.

## Out of Scope

Full-text content search belongs to Spec 16. Project tree operations, item details and page editing arrive with their domains. Native mobile apps are outside v1.

## Further Notes

Requires Spec 03. Extend the minimal layouts from Spec 02 while Spec 04 proceeds independently. See ADRs 0003, 0014 and 0016.

Record the commands, observed results and remaining limitations on this issue before closure.
