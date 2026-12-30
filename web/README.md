# Web application

A client-rendered Nuxt application. It has its own dependencies and builds to static files, separately from the Go API.

## Setup

Use the Node.js version in `.nvmrc` and pnpm 12.30.1. Older pnpm releases may fail to switch to it on their own, so install it first:

```sh
npm install --global pnpm@12.30.1
```

Then, in this directory:

```sh
pnpm install --frozen-lockfile
pnpm dev
```

Open http://localhost:3000.

## Commands

| Command             | Purpose                                                                        |
| ------------------- | ------------------------------------------------------------------------------ |
| `pnpm dev`          | Start the development server on port 3000.                                     |
| `pnpm build`        | Build the static files into `.output/public`.                                  |
| `pnpm serve:static` | Serve the last build on port 3000. See [Browser tests](#browser-tests).        |
| `pnpm check`        | Run the format, lint and type checks.                                          |
| `pnpm format`       | Format every file with Oxfmt. `pnpm format:check` only reports.                |
| `pnpm lint`         | Lint with Oxlint. Warnings fail.                                               |
| `pnpm typecheck`    | Check types with vue-tsc.                                                      |
| `pnpm generate:api` | Write the API types from the OpenAPI document. See [API client](#api-client).  |
| `pnpm test:e2e`     | Test the running application in Chromium. See [Browser tests](#browser-tests). |

## Settings

Set these in the environment, in a `.env` file here for `pnpm dev`, or on the container of the production image. Never put a secret in them.

| Variable                   | Default                                   | Purpose                                                                                            |
| -------------------------- | ----------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `NUXT_PUBLIC_API_BASE_URL` | empty                                     | Address of the API in the browser, no trailing slash. Empty means the address of this application. |
| `API_UPSTREAM`             | `localhost:8001`, in the image `api:8000` | `host:port` that `/api` is forwarded to, WebSockets included.                                      |
| `TRUSTED_PROXIES`          | empty                                     | Proxies in front of the production image: IP addresses and CIDR ranges, separated by commas only.  |

`pnpm build` stores `NUXT_PUBLIC_API_BASE_URL` in the static files. The production image reads these settings when its container starts.

The development server forwards only addresses below `/api/v1`, where every operation is. The production image forwards all of `/api`. Neither takes a page such as `/api-team`.

The application name is in `nuxt.config.ts`.

## API client

`$api` is one client for the whole application, created in `app/plugins/api.ts`. Paths, bodies and responses are typed from the API's OpenAPI document. Wrap each call in `unwrap` to get the response body:

```ts
const { $api } = useNuxtApp();
const profile = await unwrap($api.GET("/api/v1/auth/me"));
```

When the API refuses a request, `unwrap` throws an `ApiError` with `status`, `errorCode` and `details`. Branch on `errorCode`, never on the message. `UNEXPECTED_RESPONSE` means the answer did not come from the API, for example a proxy's error page. If no answer arrives, the error from `fetch` passes through. `useAsyncData` wraps errors, so read the `ApiError` from `error.value.cause`, as with `useProfile()`.

The client sends cookies, and the [session](#sessions) adds the access token.

### After the API contract changes

The types in `app/generated` are committed, and `pnpm build` never regenerates them. Do not edit them. After a contract change, run these in the project root, with the dependencies here installed:

```sh
make generate
make generate-check
```

`make generate` refreshes the OpenAPI document and then the types. Commit both. `make generate-check` changes nothing and names every type file that is out of date, with the command that fixes it. Then run `pnpm check` here, which reports the code that no longer matches the contract.

To refresh only the types from the current document, without Go, run `pnpm generate:api`.

## Sessions

`$session`, in `app/utils/session.ts`, is the only code that knows the access token. Pages use `isSignedIn`, `activeIdentity`, `availableIdentities`, `endedBy`, `signIn()`, `selectIdentity()`, `signOut()` and `check()`.

- The access token lives in memory. A reload or a new tab gets a new one through the refresh cookie before the first page opens, so the user stays signed in.
- The refresh token arrives as an HttpOnly cookie. The copy in the response body is ignored. Never put either token in `localStorage`, `sessionStorage` or a readable cookie.
- A page is protected by the `dashboard` it belongs to. See [Dashboards](#dashboards). `app/plugins/route-guard.ts` sends signed-out visitors to `/login`, both when they open the page and when their session ends while they are on it, and returns them afterwards.
- When the access token expires, `$api` refreshes it and sends the request once more, in full. Requests in flight share one refresh. A request made under one identity is never repeated under the other: it fails with `AUTH_UNAUTHENTICATED`.
- Signing out always ends the session in the browser. When the API does not confirm it, the sign-in page says that the session may still be active. A reload does not bring it back, and the user can sign in again.
- Only the API's refusal of the refresh cookie ends a session. When the API cannot be reached or answers with 429 or a server error, the page shows the problem and the user stays signed in.

This only controls what the browser shows. The API checks every request itself.

### Dashboards

A session acts under one identity, and each identity has its own dashboard. `$session.activeIdentity` says which one, as the API last reported it at sign-in, selection or refresh:

| `activeIdentity`  | Start     | Layout          |
| ----------------- | --------- | --------------- |
| `"staff"`         | `/`       | `staff`         |
| `"administrator"` | `/admin`  | `administrator` |
| `"not-chosen"`    | `/choose` | `default`       |
| `undefined`       | none      | none            |

`"not-chosen"` is a user with both identities who has not picked one. `undefined` means that nobody is signed in, or that the API could not be asked yet.

Give every page of a dashboard its layout and its identity:

```ts
definePageMeta({ layout: "administrator", dashboard: "administrator" });
```

The route guard sends every other session to its own start, also when the identity changes while the page is open. Following a link never changes the identity. Link to `/` for "the dashboard" of whoever is signed in. `/dashboard` is the former address and redirects there.

`/login` and `/choose` keep the page that the visitor asked for in the query parameter `redirect`, so it survives a reload at each step. `readReturnPath()` in `app/utils/returnPath.ts` accepts only a page with a `dashboard` in this application and ignores everything else. It opens when the identity permits it, and otherwise the session goes to its own start.

After each change of page, `app/plugins/page-focus.ts` moves the focus to the `main` element of the page, so that keyboard and screen reader users continue in the new page.

### Navigation

`DashboardFrame.vue` is the frame of both dashboards. From 48rem on, the navigation is a sidebar. Below that it is a drawer behind the button "Menu", with the frequent destinations along the bottom. The other pages have the plain `PageFrame.vue`.

Every screen of a dashboard is a destination in a registry, in both languages:

| Registry                  | File                               | Screens                                    |
| ------------------------- | ---------------------------------- | ------------------------------------------ |
| `ADMINISTRATION_SECTIONS` | `app/utils/administrationPages.ts` | The Administrator dashboard.               |
| `STAFF_SECTIONS`          | `app/utils/staffPages.ts`          | The Staff dashboard outside any workspace. |
| `WORKSPACE_SECTIONS`      | `app/utils/staffPages.ts`          | A workspace, below its address.            |

`STAFF_CREATIONS`, in the same file as the last two, holds what the menu "Create" in the top bar of Staff offers, also inside a workspace. On a narrow screen the drawer has the same entries. The menu is absent when `visibleTo` leaves none. To let users create something else, add an entry there, with the whole path of its page. `WORKSPACE_CREATIONS` holds what the menu offers first while a workspace is open, such as a project. Its paths continue the address of the workspace, and its `visibleTo` lists permissions there. `<CreateWorkItemButton>` stands before them, because it opens a dialog and no page.

- To add a screen, add its destination there. A screen for one item of a list, such as a role, needs none: its address continues that of the list, which the breadcrumbs then link to. The page adds its own steps after that with `announceBreadcrumbs()`. The sidebar, the drawer, the bottom navigation and the breadcrumbs follow, all through `useNavigation()`. Give the page the label as its title.
- Keep the `id` of a destination and of a section for good, because stored choices refer to it.
- `visibleTo` names the permission that a destination needs. For a screen of a workspace, it lists permissions in that workspace, and one of them is enough. `visibleAnywhereTo` lists those that are enough in a single project, folder or list too. Both only leave the link out. The page still has to explain a refusal, because its address can be opened directly.
- `isFrequent` puts it into the bottom navigation, which has room for four.
- A link with an `unreadCount` shows it with `<UnreadCount>`, which also names it for screen readers. Only the [inbox](#inbox) has one.
- Give links and buttons of the frame and of the pages of a workspace the class `touch-target`, which makes them at least 44 pixels high and wide on a narrow screen and for a finger. Fields and drop-down lists have it already. What has its place from a script, such as a bar in a chart, asks `useHasLargeTargets()` for the same.

The links that the user may open are in `useNavigation(identity).sections`. `useSidebar(identity)` holds how they arranged the sidebar and changes it, and `useSidebarSections(identity)` combines both. The sidebar of a workspace follows the account, separately for each workspace. The sidebars of administration and of Staff outside a workspace stay on the device, below `account:` like the copies in [Preferences](#preferences), so the next user of the device starts with the defaults.

- In a workspace, a section with a title can be hidden and moved. `<SidebarSettings>` does that with buttons, which work with a mouse, a finger and the keyboard. The star beside a link makes it a favorite. Projects, folders, lists and pages become one through their menu, and all favorites share one order.
- Hiding a section takes it out of the sidebar, the drawer and the bottom navigation, never out of reach: its screens stay open at their address, and the search of the sidebar still finds them. It also finds projects, folders, lists and pages by name. It changes no permission.
- The API leaves out favorites that the user may not open now, and they return with the permission. When it refuses a list with such a favorite, the application loads the list and the permissions again and keeps the rest of the change.
- While the permissions load, the sidebar leaves out what needs one. A change then still sends the whole arrangement, with the favorites and sections that are not in sight.
- The section of the page that opens is always unfolded, without changing what is saved.
- A destination that members can pin needs its `id` in `Favorite.openTo` in `../internal/biz/workspace_navigation.go` too, with the same rule as its `visibleTo`. Without it, the API refuses the favorite.

On a device that also has a touch screen, the star beside a link is always in sight. With a mouse alone it appears on the row.

The menu of the user holds the switch to the other dashboard, the preferences, the help for the keyboard and sign-out, and on a narrow screen the language. Content that opens from a button in the header closes the same way everywhere with `useDropdown()`.

The frame loads the profile again for every page. A page reads it with `useProfile()` and offers `refresh` when that failed.

A list of administration that comes in pages is a `<PagedList>`, which loads, pages and explains failures. An action on one of its rows is a `<RowAction>`: with a `question` it asks for confirmation in the page, and it shows a refusal beside its button. Give it `explain` for the codes of its page. Let the action call `reload`, so that the list shows what the API reports. `app/pages/admin/sessions.vue` uses both. A list with `refresh-on-return` is loaded again when the user comes back to the tab, and stays as it is when that fails. Start a page of administration with `<PageHeading>`.

`/choose`, the menu of the user and the commands change the identity with `useIdentitySelection()`, which calls `$session.selectIdentity()`. They share its `problem`, which the frame shows once. The last two offer it only while `availableIdentities` holds the other identity. A page that changes the identities of a user calls `$session.check()` afterwards, because that user may be the one who is signed in. The API then refuses the earlier access token, and `app/plugins/identity-data.ts` drops everything that `useAsyncData` and `useFetch` loaded. Data kept anywhere else has to be dropped there too.

### Commands and shortcuts

Cmd+K on an Apple device and Ctrl+K elsewhere open the list of commands in both dashboards, and so does the button "Commands" in the header. `useCommands(identity)` in `app/composables/useCommands.ts` holds every command. Screens in the registries above, switching workspaces and what the user can do with the open project, folder, list or page are commands already. To add another one, put an entry into `actions` there:

```ts
{
  id: "create-page",
  label: messages.value.createPage,
  icon: FilePlus,
  scope: "workspace",
  isAvailable: canCreatePages.value,
  singleKey: "p",
  run: () => navigateTo(newPagePath.value),
},
```

- A group with `isSearchOnly` appears only once the user types, for a group that can be long.
- The list, its search, the help and the keys follow. Bind a key only once its command exists.
- Type in the palette to [search the open workspace](../docs/api.md#workspace-search) as well as the commands.
  Use the up and down arrows and Enter to open a result. The empty field brings back the last ten results you opened.
  `useWorkspaceSearch()` remembers only their IDs in memory for the current session and workspace. Each opening,
  return to the tab or live change reads the results again. Selecting one checks access again before following the current link.
- `scope` says what the command is about: the `identity`, the open `workspace` or the `selection`. It is offered only while that is there. The selection is the work item that is selected in the list of the open page.
- A key can also be `enter` or `escape`. Enter never runs a command while a link or button has the focus. `hasFixedKey` keeps the key for users who turned single keys off, as for Escape.
- A command with a `scope` asks the API again before it runs, also for the permissions in the open workspace. When the user lost it since the list was shown, nothing opens and the list explains why. When they went elsewhere meanwhile, nothing happens. Leave `scope` out only for what changes the interface alone, such as the theme.
- Set `isAvailable` from the permissions in the profile, or from `can()` of `useWorkspacePermissions()` for something in the workspace. This only keeps the list short. The screen and the API check the access themselves.
- `singleKey` works with one press. It does nothing in a field or an editor, in an open dialog, with a modifier or while an input method composes a character. Users turn these keys off in the preferences.
- `modifiedKey` works together with Cmd or Ctrl, also in a plain field. An editor keeps it.
- Cmd/Ctrl+K also opens the list from an editor. An editor that needs the key itself calls `preventDefault()`.
- `showDialog()` of `useFrameDialogs()` opens the dialogs that a command can open, and the question before unsaved edits are left. One is open at a time, and closing it returns the focus to where it was before the first one. Give the content of such a dialog `@close-auto-focus="returnFocus"`.

### Several tabs

The tabs of a browser share one refresh cookie. Each refresh replaces it, and the API closes the session when an old one is used again. `app/utils/sharedSession.ts` therefore coordinates the tabs:

- One tab at a time signs in, signs out, refreshes or selects an identity, under a [Web Lock](https://developer.mozilla.org/docs/Web/API/Web_Locks_API). Each tab gets an access token of its own, so no token travels between tabs.
- Local storage holds the key `session` with a made-up id for each sign-in and whether that session is open or how it ended. Every tab follows it. An answer that arrives after its session ended or was replaced is ignored.
- The key `session-identity` holds what that session acts under, so that a tab opens the right dashboard before it has asked the API. When one tab switches, the others drop their access token, their data and the old page at once and open the new dashboard. A tab never sends a request that its page made under the earlier identity.
- With the identity goes its generation, which the API counts up with every change and puts in the claim `gen` of the access token. An answer with a lower generation than the noted one is out of date and is ignored, in whichever order the answers arrive.
- When another tab signs in while this one is signed in, this one reloads, so that nothing of the previous user stays on the screen.

Some situations still cost a session or some time:

- When the connection drops after the API replaced the cookie, the browser never receives the new one. The next refresh is refused and the user signs in again.
- When a tab is closed or reloaded while it refreshes, its request goes on. The next refresh waits up to 2 seconds for that answer. An answer that takes longer ends the session as above.
- A tab that cannot get its turn within 10 seconds reports that the server could not be reached. The user can try again.
- While a tab without work items stays open in front of the user and sends no request, it does not notice that its session was revoked or that its identities changed. On a page with work items, the [live connection](#live-updates) tells it. It also asks the API when the user comes back to it from another tab or window, once for each return, and a page can ask with `$session.check()`. The first tab that learns of the end of the session tells the others.
- Browsers have Web Locks only on HTTPS and localhost. On any other address, the tabs claim a refresh through a note in local storage, which adds 100 milliseconds to each. Two tabs can still use the same cookie, and end the session, when a refresh takes longer than 2 seconds.

## Registration

`/register` creates an account and continues at `/login`. It starts no session. When another tab signed in meanwhile, that session stays and `/register` confirms the new account itself. The web application does not know whether the API requires a verified email address, so the same build works when `EMAIL_VERIFICATION_ENABLED` changes. The API decides at sign-in: when it answers `AUTH_EMAIL_NOT_VERIFIED`, the sign-in page explains what to do and offers a new link.

Administrators choose [who may register](../docs/api.md#admission) at `/admin/authentication`. `/register` and `/login` ask `GET /api/v1/auth/admission` through `useAdmission()` and explain what is not possible instead of offering it. This only saves the visitor an attempt:

- Without an answer within 3 seconds, `/register` shows its form and the API decides. `/login` shows its form at once and removes it only when passwords are off.
- The policy can change while a form is open. The page then explains the refusal and keeps what the visitor entered.

## Emailed links

The API emails links to `/verify-email?token=...` and `/reset-password?token=...`. The token is as good as a password until it is used or expires, so:

- `definePageMeta({ middleware: "emailed-token" })` moves it out of the address before the page loads. The page gets it once from `takeEmailedToken()` and keeps it in memory. Never store or log it.
- A reload therefore loses the token. The page then asks the user to open the email again, where the link still works until it is used.
- `nuxt.config.ts` sets a referrer policy that keeps the address of a page out of every request.
- The first request for the page does carry the token, so it can appear in the access log of the static host.

`/verify-email` sends the token only when the visitor presses its button. Mail scanners open links too, and one that verified on load could use up the link or confirm an address that somebody else registered with.

`/forgot-password` and the form for a new verification link show the same answer for every address, because the API does not say whether an account exists. Keep it that way when you change the text.

Changing the password ends every session of the account, so `/reset-password` also ends the session in this browser and continues at `/login`. To confirm a finished step there, set `useSignInNotice()` before the navigation and add its text to `stepCompleted` in `app/messages/signIn.ts`.

## Invitations

On an installation [without a mail server](../docs/api.md#invitations), Administrators invite colleagues at `/admin/invitations`. The page builds the link `/accept-invitation#token=...` under the address that the Administrator is using. The token is as good as an account until it is used, revoked or expires, so:

- The API returns it once. The page keeps it in memory, shows it until the Administrator leaves, and never lists it.
- It is in the fragment of the link, which browsers keep out of every request. No access log can contain it.
- `definePageMeta({ middleware: "invitation-token" })` moves it out of the address before the page loads, and also when a second link is opened in the same tab. `/accept-invitation` reads it from `openedInvitationToken`, in memory only. A reload loses it, and the page then asks for the link again.

`/accept-invitation` creates the account, signs in and opens the Staff dashboard. A visitor who is signed in already has to choose to sign out first. When only the sign-in fails, the visitor continues at `/login`, because the invitation is used up.

The clipboard is missing on plain HTTP under any name but `localhost`. The copy button then selects the link instead.

## Storage

Administrators with the permission `storage:read` see at `/admin/storage` whether the storage of files works, what to do when it does not, and how much it holds. The API explains the numbers in [Storage diagnostics](../docs/operations.md#storage-diagnostics). Write sizes with `formatBytes(bytes, locale)`, which counts a megabyte as the settings of the server do.

## Workspaces

Administrators create workspaces at `/admin/workspaces`, for a Staff user who then owns them. Staff with the permission `workspaces:create` do so at `/workspaces/new`. Creating a workspace for somebody else gives the creator no access to it.

The address of a workspace is its first path segment, such as `/atlas`. `app/pages/[workspace].vue` finds the workspace for every page in `app/pages/[workspace]/`:

- A page there receives the workspace as the property `workspace` and inherits the layout and the dashboard. It sets its own title. Use the ID of the workspace in requests and in the keys of loaded data, because the address can change.
- `useWorkspaceAddress()` gives the same workspace to a component elsewhere on the page. After a change, call its `replaceWorkspace()` with the answer of the API.
- A former address is replaced by the current one, with the rest of the link. The page stays as it is when its workspace moves, and starts afresh for another workspace.
- An address without a workspace and one that the user may not open look the same, because the API does not tell them apart. A visitor who is not signed in goes to `/login` first, also for an address where nothing is.
- `useWorkspaceAccess()` asks for the open workspace again when the user goes to another page of it or comes back to the tab, and when the API answers `NOT_FOUND` to a request with its `workspaceId`. It never polls. Without a verdict of the API, for example after a network failure, the page stays. If the user is no longer a member, the page and everything it loaded give way to the same "not available" state. A page there needs no code for this. Start the keys of its data with `workspace:<id>:`.

The layout `staff` names the open workspace in the header, in `<WorkspaceSwitcher>`, which lists all workspaces of the user. The list loads each time it opens, so it needs no news of a change. Switching opens another address, and Nuxt then drops what the pages of the previous workspace loaded and the answers still on their way. That relies on `useAsyncData` with the default `getCachedData`, so keep workspace data nowhere else. The one exception is what the tree has in memory: see `useTreeMemory()` below.

`useWorkspacePermissions(workspace)` says what the user may do in the open workspace: `can("membership.invite")`, and separately `isOwner`. Everyone on the page shares one answer, which is loaded once for each workspace, and again when the user returns to the tab, opens the commands or runs one, after a refusal and when the owner changes. It only decides what a page offers. A page never compares names of roles.

Those with `workspace.update` change the name and address at `/atlas/settings`. Nobody else sees a link to it, and the page then says why.

Members see each other at `/atlas/members` and can leave there. `membership.invite` and `membership.remove` let a member invite and remove people on that page. No mail is sent: an invitation waits on the Staff dashboard of the account with that address. Someone without an account has to be [admitted to the installation](../docs/api.md#admission) first.

The owner cannot leave. On the same page they transfer the ownership to another member, stay a member and can then leave. The ownership and the permissions can change in another tab while the page still offers the controls for them. A page with such controls holds a `<WorkspaceAccessNotice>`. When the API answers `AUTH_FORBIDDEN` to a request about the workspace, that loads the workspace and the permissions again, which removes the controls, and says why.

A change of the name or address sends the `updatedAt` of the workspace that the edit started from, exactly as received. The API answers `WORKSPACE_CHANGED` when somebody changed the workspace since. `<WorkspaceSettingsForm>` then explains that and shows the current values. An edit in progress survives when the page loads the workspace again, and keeps its earlier `updatedAt`.

### Live updates

`$live`, in `app/utils/liveConnection.ts`, is the one connection of the tab to `GET /api/v1/live`. The [API guide](../docs/api.md#live-updates) lists the messages and close codes. It knows nothing about work items: whatever else follows changes in a workspace uses it too.

- `useLiveUpdates(workspaceId, listener)` listens for as long as the component is open. The connection is open only while somebody listens. In a workspace that is always so, because the frame listens for the counter of the [inbox](#inbox).
- A message has IDs and never values. Ask the API for those, through `createLiveReading()`: it merges messages that come together, waits when they would cost too many requests, and reads nothing in a tab that nobody sees. What it calls to read passes each request that it sends to `noteRequests()`. What was missed there is read once, when the user returns. `useLiveReload()` does that for one answer, `useLiveItems()` for a section that shows other work items, `useLiveComments()` for what a comment changes and `useLiveApprovals()` for the same about an [approval](#approvals), `useSourceAccess()` for the comment that is becoming a work item, and `useLiveWorkspace()` for the workspace, its permissions and its tree, which it also reads after a `pages` message. That one also takes the workspace away when the membership ends.
- Take away what `removed` names, and everything after `refused`, before you ask the API. Drop answers to requests from before that. A list that loads more pages on request holds them with `usePagedReading()`, which does so for its pages too: the discussion, the inbox, the reminders, the [approvals](#approvals) and the [automation runs](#automation) use it. `readAsMuchAgain()` beside it reads such a list from its start again, until as much is there as before. Whatever holds a work item itself, such as an open control or the choice for a bulk edit, uses `useItemAccess()`: it hears of a loss at once, and after a `refresh` or an interruption one request, or two when some are archived or gone, asks which of them the user may still view.
- Everything that the application reads by itself shares the budget in `app/utils/requestBudget.ts`, over all tabs of the browser: 30 requests at once and 42 a minute after that, of the 100 that the API allows. That includes retries and the return to a tab, for which a page uses `useReadOnReturn()`. What the user does never waits for it. What counts is what is sent: a read takes an estimate when it is planned, and the difference is taken or given back as soon as the read has noted its requests. The check after a change of the user's own counts too, but does not wait. What goes beyond the budget delays later reads by about 45 seconds at most, in addition to their own requests, and a tab that is hidden, closed or loaded again gives back what it has not sent. After a 429, nothing is read by itself for as long as `Retry-After` says, or else for a minute. Only the check of the session on each return is outside of this.
- `subscribed` comes after each connection. What was read before can be out of date. `untilSubscribed()` lets a first read wait for that, one second at most.
- Pages with settings do not listen themselves, because their forms compare what the user saw with what is there. They notice a lost membership with their next request.

`authenticateSocket()` of the session writes the access token into the connection, so that no other code sees it, and renews it before it expires. The connection ends with the session and with the identity, and a new one begins for the next. After an interruption it tries again after 2 to 30 seconds, at random, and at once when the network or the user returns. Meanwhile `<LiveNotice>` says that changes of others may be missing. Closing that returns the focus to where the user was. It checks every minute whether the API still answers, because the browser tells nobody about pings.

### Roles

`/atlas/roles` lists the roles of the workspace for those who manage roles or invite, and for those who assign roles anywhere, also in a single folder. With `workspace.manage_roles` they are also created, duplicated, edited and deleted. An owner can always do that, even without a role.

- `<RoleGrantEditor>` edits the grants of a role from the catalog that `useWorkspaceCatalog()` loads. A permission with `available: false` is shown but cannot be added. One that the role has already can be removed. `<RoleGrantSummary>` shows grants without controls.
- Transitions are grants for one target each, so "Select all" leaves them out. `<RoleTransitionOption>` adds one by its workflow and removes it, and `<TransitionGrantList>` shows them without controls. Both name them with `useTransitionNames()`, which asks for the workflows only when the user may read them. Everyone else, and everyone until the names are there, sees "A transition". Never show the IDs of a target.
- Names of permissions, groups and conditions are in `app/messages/workspacePermissions.ts`. After the API adds a permission, `pnpm typecheck` fails until it has a text in every language.
- The API answers `ROLE_CHANGED` when somebody changed the role since the edit started. `<WorkspaceRoleForm>` then loads the current role, puts the edit on top and leaves the decision to save to the user.
- `<LeaveConfirmation>` asks before the user leaves a page with unsaved edits, such as a role, also through a command, a favorite or the workspace switcher, or closes the tab. Opening the commands over the question means staying. It asks nobody who signed out, switched the dashboard or whose session ended. A page with several forms holds one, with `collectUnsavedEdits()`, and each form calls `reportUnsavedEdits()`, also one that creates something. Where the address of the open thing can change, or only the query names it, `is-still-shown` tells that from leaving. Its `ask()` asks without a navigation, with a `question` of its own. `save` adds an answer that keeps the input elsewhere, such as in a draft. `<EditControls>` has the buttons that save and discard an edit.
- Those with `membership.assign_roles` see the roles of each member at `/atlas/members` and change them there. `<MemberRolesForm>` can show the effect first, which the API works out without storing anything. It sends the roles that the edit started from as `expectedRoleIds`. When the API answers `ASSIGNMENTS_CHANGED`, the form loads the current roles and puts the edit on top, like `<WorkspaceRoleForm>`.
- The same people choose which roles an invitation confers. The preset Member is selected until they choose otherwise. The other inviters confer none. Projects and folders where the inviter assigns roles can be added, and `?scope=<id>` names one to start with. The preset Member is then no longer selected by default, because it would show the person more than that place.
- `useAssignerList()` loads every page of a list for those who assign roles, and again with each answer about their own permissions. `useWorkspaceRoles()` and `useWorkspaceAssignments()` use it. For roles in a project or folder, pass an `AssignmentScope`, which names it and what the user may do there. `<MemberRolesEditor>` and `<MemberRolesForm>` take the same. `<ScopeMembers>` puts them together for a project or folder: who holds roles in it, changing and removing these, and a first role for somebody else.
- `/atlas/access` explains what a member may do with a resource and which roles decide that. Without `membership.assign_roles`, members see only their own access. The chosen member is in the address as `?member=<id>`, so that a reload and Back show the same person. The resource is the workspace or a project or folder from the tree, in the address as `?resource=<id>`. Those who assign roles in only some places see the access of others there. `useAccessPlaces()` lists the places, says where the user assigns roles and gives `useAssignerList()` what it needs for them.
- A grant for one field without a key yet has the target `UNNAMED_FIELD`, which the API refuses, because an empty target means every field.

### Status categories

`/atlas/workflows/categories` shows the status categories of the workspace in their order to every member, each with its color, its flag and how reports count it. With `workflow.manage` they are also created, edited, deleted and arranged. `/atlas/workflows` links here.

- The page is a [catalog](#catalogs), `useStatusCategories(workspaceId)`, whose slots add the effect to the fields and the label.
- The API has three flags, of which at most one is set. The forms offer the four effects instead, and `toCategoryFlags()` translates the choice. Say how a category counts from its `effect`, never from its name.

### Catalogs

A catalog is a short list that work items or workflows choose from: status categories, work item types, priorities, kinds of relationships, estimation scales, custom fields, templates and the labels of a project. They share their components, their texts and how they handle a conflict:

- A composable such as `useWorkItemTypes()` returns a `Catalog`, described in `app/composables/useCatalog.ts`: the entries in one shared answer, the requests that change them, the limit and the codes of the API. Without `arrange`, users cannot order the entries. Pass the state after a change to `show()`, which also takes care of an older answer that is still on its way.
- `<CatalogSection>` shows all of it, and without `can-manage` only the entries. `<CatalogList>` and `<CatalogCreation>` are its parts. The slots `label` and `fields` take what a catalog has beyond a name, a color, an icon and a description.
- `describeCatalogInEnglish()` and `describeCatalogInIndonesian()` in `app/messages/catalogs.ts` write the texts from the name of an entry. Replace single ones where a catalog has more to say.
- When the API answers that an entry or the order changed, the form or list loads the current state, and `useRebasedEdit()` or `useCatalogOrder()` puts the edit on top. A catalog whose entries hold a list, such as options or the values of a scale, says with `rebase` how to do that part by part. `rebaseEntries()` in `app/utils/draftEntries.ts` does it for such a list.
- `<CatalogLabel>` shows an entry, wherever somebody chooses one.

### Work items

`/atlas/work-items` lists the work items of the workspace that the user can open, `/atlas/projects/ATL/work-items` those of a project, the page of a folder everything below it, and the page of a list its own. All four show `<WorkItemList>` with the tabs of its [saved views](#saved-views), and keep what is shown in the address. `/atlas/work-items/ATL-142` is the page of one, and a former key leads to the current address.

A list opens a work item over its own page, with `?item=ATL-142` in the address. Link to that with `toOpenWorkItem()`.

- `useWorkItemDisplay()` has what the account remembers: the presentation (side panel, dialog or full page), the order of the properties and the folded sections. A narrow screen always shows the work item on the full screen.
- `<WorkItemFrame>` shows it. The presentations differ only in their styles, so that switching keeps what the user typed. Do not give one of them elements of its own around `<WorkItemDetails>`.
- `useWorkItemBrowsing()` selects, opens and closes the work items of a list and moves through them, also into what is not loaded yet. It selects a place and not a work item, because one with several values is in several groups. It announces what is possible with `announceWorkItemNavigation()`, for the keys J, K, Enter and Escape in `useCommands()` and for `<DashboardFrame>`, which takes what is covered out of reach.
- Each section of `<WorkItemDetails>` is a `<WorkItemSection>` with a name in `WorkItemSectionName`. Its content stays on the page while it is folded. `useSectionReveal()` opens it from inside, as `findControls(key)` and an edit that is not saved do.
- A new property goes into `properties` of `<WorkItemProperties>`, under a key that the API knows, and into the template below. What the user can do with the whole work item goes into the header of `<WorkItemDetails>`.
- `useWorkItemSelection()` holds up to 100 work items that the user chose in a list, also when they are no longer on the page. Those that the user may no longer view leave it. `<WorkItemBulkActions>` has a button for each thing to do with them, in every layout, and `<ChosenWorkItems>` names them in its dialogs.
- `<WorkItemBulkEdit>` gives those work items the same values with one request, all or none, through `useWorkItemBulkEdit()`. `app/utils/workItemEdits.ts` says which properties it offers, what can be done with each, and how that becomes the request. To add a property, put it into `BULK_PROPERTIES` and `toChange()` there. A property is on offer once the user may change it in one of the work items. The API decides about the rest, and `useWorkItemEditRefusals()` explains each work item that stops the change. The values and the choice of work items stay, and the user goes on without the refused ones, loads the present state of the stale ones with one request, or accepts unfinished sub-items. A custom field is on offer only while it is a visible property, because the API tells whether it can change only then.
- `<WorkItemTaskDialog>` archives work items, brings them back or moves them to the Trash, for the open one as for those chosen in a list. `useWorkItemTask()` sends one request for each, parents first, and keeps the reason of each that failed. Those stay chosen. An archived work item is read only: `isReadOnly` of the open work item says so, because `editableFields` and `transitions` ignore it.

To edit and create them:

- `useOpenWorkItem(workspaceId, readKey)` owns the open work item: it finds it, sends its changes one after the other and loads the current state after a refusal. `<WorkItemDetails>` shows it. Both know nothing about the page, so the frame over a list uses them too. A cell of a list passes the work item that it has as `readKnown`, and nothing is loaded before a change needs it. Whoever holds them adds a `<LeaveConfirmation>` with `finishSaving`, which saves what the user was still typing and asks only about what cannot be saved.
- `useWorkItemEdit(openItem, fields)` edits fields that belong together, and `<WorkItemProperty>` is the frame around their controls. It saves once the focus leaves, or at once with `commit()`. An edit that the API refused stays, with the reason and the choice to save or discard it. After somebody else changed the same field, nothing is saved before the user decides.
- A field that is absent from the answer does not appear. One that is not in `editableFields` is text. A date is missing there while the user may not view the other date, and the primary assignee while they may not view the assignees.
- The value of a custom field stands beside the standard ones, under a name such as `customFields.effort`, which `toCustomFieldPath()` makes. `toWorkItemChange()` turns the names back into the object that the API takes. `<WorkItemCustomFieldProperty>` edits one.
- `<WorkItemStatusProperty>` offers only the `transitions` of the user. `move()` of the open work item first saves what somebody is still editing, and never sends a status together with a field. After `TRANSITION_REQUIREMENTS_UNMET` it lists what is missing and leads there: each `<WorkItemProperty>` registers its controls, and `findControls(key)` finds them while they are on the page. `useApprovalProgress()` follows an approval that was missing. When the move needs one, the user sees which fields end it, and gets a warning while `editedFields` of the open work item has one of them, because `move()` saves it first. `useBulkEditApprovals()` finds the same for an edit of several work items.
- `<WorkItemRelationships>` shows and changes the links to other work items, with `useWorkItemRelationships()`. A link gives both work items another `updatedAt`. Send such a change with `changeBeside()` of the open work item, which waits for the changes before it and loads the current state, so that no field reports a conflict. `findSectionControls(name)` leads to a section that edits no field.
- `<WorkItemAttachments>` lists the complete files and sends new ones, with `useWorkItemAttachments()` for the requests and `useAttachmentUploads()` for what is on its way. The bytes go straight to the object storage with `sendFile()`, never through `$api`. A signed address stays in the function that uses it: keep it out of state, attributes, messages and the console. A failed upload keeps its reservation, so that another attempt never attaches the file twice. `startDownload()` lets the browser save a file without leaving the page.
- `<WorkItemTime>` shows the recorded time, as [Time on work items](#time-on-work-items) explains.
- `<WorkItemApprovals>` asks for approvals and shows them, as [Approvals](#approvals) explains.
- `<WorkItemDiscussion>` shows the comments, as [Discussions](#discussions) explains.
- `<WorkItemParent>` and `<WorkItemSubItems>` show and change the hierarchy, with `useSubItems()` for the page of sub-items and how many of the visible ones are finished, which says nothing about the hidden ones, and `useParentChange()` for each change, sent with `changeBeside()`. `useWorkItemRights()` says what to offer there and for archiving and deleting, also to somebody whose roles count only for work items that they created or that are assigned to them. `usePlacePermissions()` asks for those roles, once for each project or folder. `useSectionOutcome()` says what came of a change in a section.
- `<WorkItemMove>` moves the open work item, or those chosen in a list, to another list. `useWorkItemMove()` loads the preview, keeps the decisions of the user and sends both. After a refusal it loads the preview again and asks for a new confirmation. Like every task of `<WorkItemTaskDialog>`, it takes a `WorkItemSource`: it saves the edits of the open work item first, and does not start while any input there is left.
- `<WorkItemPicker>` chooses other work items by title or key, all or those of one project, without those that `isOffered` refuses, and `useWorkItemReferences()` has the names for their IDs, which everyone on the page shares.
- `<WorkItemForm>` creates a work item in a list, wherever it stands, with its custom fields and the default assignee of the project. Without a workflow it shows `<ListWithoutWorkflow>`. With `parent-id` it creates a sub-item. Bind `entered` to keep the input while the user chooses another list. `start` is the draft or template to begin with, and `finish` is called with the new work item.
- `openCreation({ listId, values })` of `useWorkItemCreation()` opens `<WorkItemCreationDialog>` over any page of a workspace. Call it from every place where work comes up, such as a board, with the values that the place decides. Without a list, `findListToOffer()` takes the one that fits the open page. The key C, the menu "Create" and the commands call it too. With `source`, the work item comes from a comment, as [Follow-up of a comment](#follow-up-of-a-comment) explains.
- `useWorkItemCreationSession()` holds the input of that dialog, also while another dialog is open in its place, and decides what becomes of it: a work item, a draft or, after a question, nothing. When a draft or template is gone, its values become input of the user. A template fills in what the user did not enter, and a question decides about the rest.
- `/atlas/work-items/drafts` lists the drafts of the user, with `useWorkItemDrafts()`.
- `useAssignablePeople()` has the people who could be assigned in a list, `usePeopleForComment()` those for a comment there or on a page, `useWorkItemChoices()` what an existing work item can be, and `useWorkItemFieldErrors()` the text beside each refused field.
- `<WorkItemHistory>` shows the history, with the names of the time of each change. `<WorkItemAutomationRuns>` shows which [automation rules](#automation) the work item started, to those who may see the rules of its list.

### Time on work items

A project tracks time once its settings say so. The [API guide](../docs/api.md#time-on-work-items) has the rules and rights.

- `useOpenTimers(workspaceId)` holds the running and paused timers of the user and changes them. Everyone in the workspace shares them. `<OpenTimersMenu>` in the top bar loads them with `followOpenTimers()` and is absent without any. A work item on the full screen covers the bar, so `<WorkItemTimer>` also names the timer that runs elsewhere.
- `useWorkItemTime()` holds the entries of one work item with their totals. `<WorkItemTime>` lists them, without the open timer of the user, which `<WorkItemTimer>` shows. Offer only what the `can…` flags of an entry allow.
- The API alone measures time. `noteReading()` marks each answer with a moment of `performance.now()`, and `<TimerClock>` adds only what passed since then. Never compare a timestamp of the API with the clock of the device. After the device slept or its clock was set, `useClockJump()` reads again.
- `<TimeEntryForm>` records time and corrects it. `app/utils/timeEntries.ts` keeps the end and the duration of a period in line, in the time zone that the form began with. A time that the user did not change goes back exactly as it came. A time that the clocks skip is refused at its field, and in an hour that they repeat, the shortest duration counts. The input stays after every refusal, also when the entry is gone or the project stopped tracking.
- `useTimeEntryRefusals()` explains each refusal.

### Timesheets

`/atlas/timesheets` has the recorded time of a period for every member, as far as they may view it. The [API guide](../docs/api.md#timesheets) has the rules.

- `useTimesheetPeriod()` keeps the period and the filters in the address. `?period=` names a preset, which moves on with the days, and `?from=` and `?to=` name the days of a free period. `?show=days` gives a long period its days. The API refuses more than 366 days.
- `useTimesheet()` loads the report. Only the person who recorded time gets a live message about it, so the page also reads it again on each return to the tab and has a button for that.
- `listTimesheetColumns()` in `app/utils/timesheets.ts` gives a period of up to 31 days a column for each day, with the sum of each week. A longer one has only the weeks unless the user asks for the days too. `<TimesheetTable>` shows them by person and by project.
- Whoever has `time_entry.view_others` nowhere reads that timesheets show their own time. Never say that there is more, because the API tells nobody.
- `<TimesheetEstimates>` compares only estimates that the API gives as time. Never convert points or sizes.
- `useTimesheetExports()` lists the files of the user. No live message tells that one is ready, so it asks again while one is on its way and the tab is in sight. Each download asks for a link of its own, which belongs in no text or log. After `TIMESHEET_EXPORT_OUTDATED`, the page offers to create the file again.

### Formatted text

A description is restricted Markdown in a string: three levels of headings, bold, italic, strikethrough, code, lists, tasks, quotes, links and rules. Anything else, such as HTML, is text.

- `<RichTextField>` edits such a text and `<LazyRichText>` shows it. Both take a `surface`, which decides what formatting there is: a `comment` has no headings or rules. `mostCharacters` is the limit of the API, which counts the characters of the Markdown.
- `parseRichText()` in `app/utils/richText.ts` reads the Markdown for both, with markdown-it. The editor is Tiptap, and `app/utils/richTextSource.ts` writes its document with prosemirror-markdown. The Markdown support of Tiptap itself is not used, because it drops tables and images from the text and does not escape what somebody typed, such as `# 1`.
- The model changes only when the user edits something. Each block that they leave alone keeps its Markdown to the letter, so an older plain text stays as it is.
- The text names a person as `[@Name](mention:<user ID>)` and a file of the work item as `[name](attachment:<attachment ID>)`. Pass the names that the API gives for them as `mentions` and `attachments`. A reference without a name shows "someone" or "file", and never the name in the Markdown, which can be of somebody whom the user may not see. Never show the Markdown itself for the same reason.
- `mentionPlace` lets the user mention the people who could be assigned in the list, or with a `pageId` those who can open that page, and `files` refer to those files. `openAttachment` gets the ID of a file that the user wants to have.
- Tiptap is loaded with the first editor on the page. Import it only from the components of the editor, so that lists stay light.
- In a browser test, `descriptionOf()` and `fillDescription()` in `tests/support/richText.ts` find and fill in the editor.

A new work item can mention only people who can view its list, and has no files yet. `useNewDescription()` finds the other references, which a draft or template can have, and puts plain words in their place when the work item is created.

### Discussions

Work items and [pages](#discussions-of-pages) have the same discussion. `<WorkItemDiscussion>` is a section of the open work item, and `<PageDiscussion>` stands beside the text of a page. Each makes a `useDiscussion()`, which holds the threads and sends every change, and a `DiscussionSubject`, which says in what the two differ, such as the files and where to look for people (`readMentionPlace()`). `<DiscussionThreads>` shows them and gives both to the parts below with `provideDiscussionContext()`: `<DiscussionThread>`, `<DiscussionComment>` and `<CommentForm>`. These know nothing about work items or pages. `createWorkItemComments()` and `createPageComments()` in `app/utils/commentRequests.ts` have the addresses of the API.

- `?comment=<ID>` in the address of a work item, also beside `?item=ATL-142` over a list, leads to a comment or reply. Its thread then stands above the others with the replies around it, whichever page it is on. When the comment is not there for the user, the section says so without telling why. `toOpenWorkItem()` drops the parameter, because it belongs to one work item. `<LinkedDiscussionThread>` asks before the user leaves the thread while a file for it is on its way.
- The live message `comments` names work items whose discussions changed. As much is then loaded again as was shown: pages of threads, and for each thread the replies back to the first one that was there. A `comments` message changes no work item, so lists ignore it. The titles of work items that came from a comment follow `work_items`.
- `useCommentDrafts()` keeps what the user is typing apart from the forms, by its `DraftPlace`. A comment or thread that is deleted meanwhile keeps its place, without its text, until the user discards theirs.
- A form asks the user when somebody else changed the comment since the edit started. Saving then sends the present `updatedAt`, because the user saw what it replaces.
- The API says with `canEdit`, `canDelete`, `canReact`, `canPin`, `canResolve`, `canComment`, `canAssign`, `canComplete` and `canConvert` what to offer. Do not work that out from permissions.
- In a browser test, `discussionOf()` in `tests/support/comments.ts` finds the parts, and `createComments()` writes through the API.

#### Follow-up of a comment

The menu of a comment assigns it to somebody, with `<CommentAssignmentForm>`, and makes a work item of it. `<CommentFollowUp>` shows below the text who follows it up, whether that is done, and which work items came from it.

- `openCreation({ source: { itemId, commentId } })`, or with a `pageId`, opens the usual form for a new work item, from a comment as from its entry in the inbox. It reads the comment first, and starts with its first line as the title and its text as the description.
- The session makes one `conversionKey` when the form opens and sends it with each attempt, so that a retry after a lost answer creates nothing twice. A form that opens later has another one, and names the work items that came from the comment before.
- After a refusal, the session reads the comment again to tell whether that is gone or no longer the user's to convert, or whether the list or a value is the reason. The input stays either way. Once the comment is gone or out of reach, also before anybody sends the form, `useSourceAccess()` tells it: the form then loses the title and description that the user left as they were, says why, and can no longer be sent. There is no draft of such a form, because a draft cannot hold the link to the comment.
- `<WorkItemOrigin>` links the open work item back to its `sourceComment` or `sourcePage`, through `?comment=` or `?passage=`. Without either, the user may not see where it came from.
- `source` can also be a [passage](#discussions-of-pages) of a page. Only the title starts with its text then, because everybody who can view the work item reads that.

### Approvals

`<WorkItemApprovals>` is the section of a work item where users ask others whether it may take a transition. The [API guide](../docs/api.md#approvals) has the rules. `?approval=<ID>` in the address leads to one request, also when its page of the list is not loaded: it then stands above the others. `?approvalFor=<status ID>` leads to the approval that the work item needs for that status: to the request that says how far it is, or to the form for a new one.

- `useApprovalRequests()` holds the requests and reads them again with each answer about the work item, whose status decides who can do what, and after each `approvals` message. Send a change with its `change()`: after a refusal it loads the current state before it throws, so that the explanation stands beside that. `useApprovalCalls()` has the requests to the API.
- `<ApprovalRequestCard>` shows one request with what it waits for and whose turn it is. It offers what `canDecide`, `canWithdraw` and `canResubmit` allow. `<ApprovalSteps>` shows the steps of any submission with every decision and reason, and `<ApprovalEarlierSubmissions>` loads the former ones. Each button in it names the request for readers of screens, because every card has the same ones.
- `<ApprovalStepFields>` edits steps. It knows nothing about a work item: `offer` has the people and roles to choose from, and `known` the names of those who are no longer on offer. Give it the steps that were sent as `refused`, and what `findIncompleteSteps()` or `readApprovalStepProblems()` found in them as `problems`. Each error goes with the next edit of its step. A missing reviewer is marked at the people, or at the roles when there is nobody else to choose.
- `<ApprovalStepsForm>` is the form around it for a new request, in `<ApprovalRequestForm>`, and for another submission, in `<ApprovalResubmission>`, which begins with the former steps. It takes the focus when it opens, because the button that opened it is gone. When the status changes while somebody writes a request, they choose the next status again and keep their steps. When the transition [requires an approval](../docs/api.md#required-approvals), the form shows its steps with `<TransitionApproval>` instead of the editor and sends none, for both.
- An approval that ended without its reviewers shows why with `<ApprovalEnding>`, which names the changed fields that the user may view and counts the others. The same place tells when a transition used the approval up. `<ApprovalRequestCard>` also says what still ends an approval, and whether a role of the user allows the transition that it is for, because an approval is no permission.
- `<RequiredApprovalLink>` leads there with `?approvalFor=` from wherever a status change was refused: the board, the spreadsheet, the edit of several work items and the page that checks a transition. In the open work item, `findSectionControls("approvals")` does it without an address.
- `<ApprovalDecisionForm>` approves or rejects, on the work item as in the inbox. It sends the step that the user saw when they began to write a reason. The reason stays after a refusal, and when somebody else ends the turn of the user.
- `useApprovalTexts()` puts states, reviewers and refusals into words. A role whose name the API withholds is named as such and explained. After the API adds a state, `pnpm typecheck` fails until it has a text in `app/messages/approvals.ts` and a look in `app/utils/approvals.ts`.

### Inbox

`/atlas/inbox` has the notifications of the user in the workspace. The [API guide](../docs/api.md#inbox) says who gets which. Reading or clearing an entry changes no work. `<WorkItemFollowing>` on a work item and `<PageFollowing>` on a page let the user get the updates or stop them.

- `?view=` names one of `INBOX_VIEWS` in `app/utils/inbox.ts`. Each tab is a link with the unread notifications of its view.
- `useInbox()` holds the entries of the open view and follows the live connection. A change of the user's own shows at once, and then the list is read again, as long as it was. It sends `asOf` with each change of whole entries, so that nothing changes that the user has not seen. A work item or page that goes takes its entries away before the API is asked, and an answer from before that does not count.
- `followInboxCounts()` runs once, in the frame, and keeps the counts for the navigation and the tabs. `useInboxCounts()` reads them. It also knows when the first unread snooze ends, because the API sends no message then, and raises `wakeUps`. A snooze of something already read is known only in the tab that chose it.
- Opening the title of an entry marks the entry as read, and one of its other notifications marks that one. A comment opens through `?comment=`, as in [Discussions](#discussions), and an approval request through `?approval=`.
- A notification about an approval has `<InboxApproval>`, which shows the present state of the request and lets the reviewer [decide](#approvals) there. The page asks before a typed reason is lost: when the user leaves, opens another view, or marks as read, archives or snoozes an entry that then leaves the view. Each entry reports its input for that. While it has some, opening its title in the view "Unread" does not mark it as read.
- `useKeptFocus()` keeps the focus while rows move, and gives it to the row in the place of one that goes. The browser keeps the scroll position. What the user chose stays chosen as long as it is in the view.

To add a kind of notification, give it an icon in `INBOX_KINDS` in `app/utils/inboxKinds.ts` and a sentence in `useInboxTexts()`. If its entries offer something of their own, name a component as `actions` there, such as `<InboxConversion>`: it stands before the actions that all entries have, which `<InboxActions>` holds. It gets the latest notification of its kind, also when the entry has something newer. What needs more room goes below the text of the entry, as `panel`, such as `<InboxApproval>`. That also gets the `workspaceId`, and `reload` to read the inbox again. The page stays as it is.

#### Notification settings

`/atlas/notification-settings` has how the user hears of events in the workspace. The inbox links to it, and so does the menu of the user while a workspace is open. The [API guide](../docs/api.md#notification-settings) says what each choice does.

- `<NotificationWorkspaceForm>` holds the choices for the whole workspace with the times, and `<NotificationProjectForm>` those for one project. Each is saved on its own with `useRebasedEdit()`, and an edit stays when another device changes something meanwhile. Each channel of an event and each time of the quiet hours counts as a choice of its own.
- In a project, `null` stands for an event that follows the workspace. The row then says so, with what counts there, and has no controls. A project without any choice of its own is only a draft in the page.
- The API takes an event with all its channels, both quiet hours, and all choices for a project at once. `useNotificationSettings()` therefore asks for the stored ones right before it saves, and makes the edit in them. For a project, the request that brings the time zone of the device answers with them.
- When the choices for a project are removed elsewhere, its form stays as long as it has unsaved edits, and says so. Saving them chooses for the project again.
- A channel that the installation does not offer has no control, and a sentence says that it is missing. A stored choice for it stays as it is. Without email and push there are no times either.

To add a group of events, add it to `NOTIFICATION_EVENTS` and `mapEvents()` in `app/utils/notificationSettings.ts` and to the messages.

#### Browser push

`<BrowserPush>` in the notification settings turns push on in this browser, when the API has a [key for it](../docs/operations.md#browser-push). Only its button asks for the permission of the browser.

- `$push`, from `app/utils/browserPush.ts`, keeps the subscription in line with the session. It notes in local storage who turned push on here last, without any credential. A sign-in of the same user subscribes again. A sign-out ends the subscription and closes the notifications that still show, and so does the sign-in of somebody else. What fails is tried again on the next return to the tab.
- `public/push-worker.js` is the service worker. It shows messages and opens their source: in the window that already shows it, or else in a new one, because another page can hold unsaved edits. It has no cache and handles no requests. No build step touches it, so it is plain JavaScript.
- The browser needs a secure address: https, or localhost.

#### Reminders

The user sets private reminders, and nobody else sees one. The [API guide](../docs/api.md#reminders) says when they arrive. Say in the interface that they are private and that no due date changes.

- `openReminder()` of `useReminderForm()` opens `<ReminderDialog>` over any page of a workspace. `source` is what a new reminder is about, a work item, a page or a comment, and `reminder` is one to change. Without either, it stands alone and needs a note. A work item, the menu of a comment, the view "Reminders" of the inbox and a command call it.
- `useReminderSession()` holds the input and sends it. The time counts in the time zone of the preferences, or else that of the device, and the form names it. Whether a time is yet to come is up to the API, whose clock counts. A refusal keeps the input.
- `<ScheduledReminders>` lists those to come with `useReminders()`, which follows the live connection as `useInbox()` does. A reminder that arrived is an entry of the inbox, with its note as the title and a link to its source.
- `useReminderTexts()` says what a reminder is about. When a work item goes out of reach, the list, the inbox and the open form forget its key and title before they ask the API. The note and the time stay, because they are the user's own.
- A reminder has no seconds. In a browser test, `findNextMinute()` in `tests/support/reminders.ts` gives the next one to wait for.

### My Work

`/atlas/my-work` has the personal work of the user in the workspace, over all of its projects. The [API guide](../docs/api.md#my-work) says what is in each group. The page is `<WorkItemList>` with the place `{ inMyWork: true }`, so the filter, the order, the [saved views](#saved-views), the panel and the live updates are those of every list.

- `?work=` names one of `MY_WORK_GROUPS` in `app/utils/myWork.ts`, and without it the page begins with today. `myWork` is a part of the view, so a saved view keeps the group too. Views are always personal there, which `canShare` of `useOpenView()` says.
- `MY_WORK_LAYOUTS` names the layouts on offer. Calendar changes dates by dragging, by touch and with the keyboard. In List the button in the column for the due date does that, and in Board the open card.
- `useMyWorkCounts()` counts the work items of every group, whatever the filter is, and reads them again after each `work_items` message. A work item that the user moved to another day counts in its new group at once. Its row stays until the focus leaves it, as after every edit in a list.
- `useDayChange()` reads the counts and the open group again at midnight in the time zone of the user, and when they choose another one, because no message says that.
- It is not in the bottom navigation, whose four places are taken. On a narrow screen, the drawer, the commands and the favorites lead to it.

### Filters and queries

Work items always come from `POST …/work-item-query`, through `useWorkItemQuery()`, with or without a filter. `useWorkItemPages()` loads them for every [layout](#saved-views).

- `app/utils/workItemExpressions.ts` holds a filter without any interface: its type as the API takes and stores it, the tree that somebody edits, the address and the paths of a refusal. `app/utils/workItemQueryFields.ts` says which fields there are and how they compare. It repeats `internal/biz/work_item_query_field.go`, so change both.
- `<WorkItemFilterBuilder>` edits an expression wherever one is needed. The model changes when the user applies the edit. Give it the paths that `readQueryProblems()` finds in a refusal, and it marks these conditions and moves the focus there. A condition about a field that is gone, or that the user may not view, stays with its key until the user repairs or removes it.
- `useWorkItemQuery()` can add a condition of the page to every request, such as the cycle that it shows, which the user can neither see nor drop. `<PlannedItemPages>` gives it that for the work items of a cycle or module and for those to add, and takes the paths of a refusal back to the filter of the user. Set `has-fixed-condition` on `<WorkItemQueryControls>` too, because the condition counts towards the limits. Without a `layout`, these controls offer neither groups nor properties, and `useWorkItemQueryAddress()` keeps the filter and the order of such a page.
- `<WorkItemFilterFields>` is the same without a form and without the button that applies: the model is the tree of `startFilter()` and changes with every edit. Use it within a larger form, with `useFilterDraft()`, which keeps the expression of that form in step and finds the conditions of a refusal. `hasNoViewer` in the place leaves out Me, for an expression that nobody in particular looks through. `<WorkItemFilterSummary>` writes a filter in words.
- `<WorkItemSortFields>` edits the order, up to three fields.
- `useQueryFieldChoices()` has what a condition can name. It asks for the statuses at one list for each workflow, because not every member may list the workflows. Somebody who reaches only a folder of a project cannot find out its scale, so they can choose from the values of every scale of the workspace.
- In the address, `?filter=` holds the expression as JSON and `?sort=priority,-due_date` the order.

### Saved views

The first tab of a page of work items shows everything and is not saved. The others are the saved views of the place, in the order of the user. `?tab=<ID>` names the open one.

- `useOpenView()` owns the tabs of a page. `shown` is the saved view with the changes of the user on top. `edit()` changes a part of it for the user alone: the address holds each part that differs from what is saved, such as `?tab=…&view=board&group=status`, so a reload and a link show the same. Saving sends these parts on top of the present definition. When somebody else changed the view meanwhile, `isOutdated` says so before the user saves again.
- `app/utils/savedViews.ts` turns a view into the texts of the address and back. A new part of a definition needs a member of `ViewState` and `ViewTexts` there, and its place in `TEXT_OF` of `useOpenView()`. `toViewDefinition()` keeps what it does not know.
- `<WorkItemViewTabs>` shows the tabs, `useViewActions()` holds what the menu of the open one offers, `<WorkItemViewDialog>` asks for names, confirmations and the order, and `<WorkItemViewNotice>` says what is unsaved, out of date, broken or gone.
- The API lists the broken parts of a view in `problems` and refuses its query. `<WorkItemQueryControls>` marks each of them, for the filter, order and groups from the refusal and for the properties from `problems`.
- `app/utils/workItemProperties.ts` says which properties a list can show and which ones a layout shows by itself. Custom fields can be shown too. `describeProperty()` of `useWorkItemContext()` writes their values.

Each layout is a component in `WORK_ITEM_LAYOUTS` of `app/utils/workItemLayouts.ts`. To add one:

1. Write a component that takes `WorkItemLayoutProps`, sends `shown`, `failed` and `refused`, has the slots `failure` and `empty`, and exposes `WorkItemLayoutControl`. The element around each work item has its place as `data-place`. `<WorkItemListLayout>` is an example.
2. Register it in `WORK_ITEM_LAYOUTS`. Its name and icon are there already, and the switch above the work items offers it from then on.

A layout loads its work items with `useWorkItemPages()`, usually through `<WorkItemGroups>`, which also names the groups. The module holds each work item once and every group as a list of IDs:

- It starts with one request, also for all groups together, and goes on by cursor with `loadMore(group)`. The API allows 100 requests a minute, so call that only for what comes into sight.
- `replaceItem()` shows a newer state of a work item everywhere, `forgetItem()` takes one out, and `checkAgain()` loads again as much as is loaded. What the user has loaded and chosen stays. Calls that come while a check runs lead to one more check together. A check without an answer is made again. When the API refuses the query, because a field in it is gone or hidden, `failure` has the reason and nothing of the former work items stays, as at the start.
- It follows the live connection by itself, so a layout has nothing to do for that. As long as one request can load everything again, a message costs that one. Otherwise, one asks for the work items that changed last, with the present counts. It is enough when none of them has another place. One that is new or has another value in a field of the order takes 1 further request for each 100 rows down to its place, and one that disappeared, or is not among the 100 that changed last, up to 1. After a `refresh`, everything loaded is read again, which takes 20 requests for 2,000 rows.
- `holdPlace()` keeps a work item where it is while the user is at it, although it no longer matches the filter or belongs to another group since an edit. It moves once they leave. `useHeldPlace()` follows the focus for that.

The List is `<WorkItemRows>`. Only the rows near the screen are on the page, with `useWindowVirtualizer()` of `@tanstack/vue-virtual`, which measures rows of different heights and adds nothing to look at. The row that the user is at stays on the page wherever they scroll, so that it keeps the focus. The rows keep their place on the screen when something above them loads or changes its height. Without room for a column for each property, the values wrap below the title, so nothing scrolls sideways.

The Spreadsheet is `<WorkItemGrid>`, one grid for all groups, which scrolls by itself in both directions. The box, the key and the title stay in sight, and so do the names of the columns.

- `useWorkItemGridWindow()` decides which rows and columns are on the page, and where. All rows have the same height, which depends only on the pointer and the width of the screen. What comes or goes above the part in sight leaves that where it is.
- `useWorkItemGridFocus()` follows the ARIA grid pattern: the arrow keys, Home, End, Page Up and Page Down. Ctrl with Home or End goes to the first or last cell. One cell is a stop for Tab. The focus goes to the control in a cell, or to the cell without one, so Enter does what the control does, and in a cell that nobody edits it opens the work item. F2 edits, also the title. For the mouse and for fingers, the title has a button that does the same. The keys J and K move to the same column of another work item.
- The columns are the `properties` of the view in their order. Dragging the name of a column moves it, and so do its menu and Shift with an arrow key. `arrangeProperties()` of `useWorkItemContext()` puts the order into the view. The widths come from `findColumnWidth()`, because a view cannot store them yet.
- A layout with cells exposes `focusPlace()`, so that the focus returns to the same cell after the details close.

The Board is `<WorkItemBoard>`, one column for each group, which scrolls by itself. The order of the cards is that of the view, because the API keeps no order that somebody sets by hand, and a line above the columns says so.

- `useBoardField()` says which columns are there without cards: every status of the list, or of a place with only one workflow, every priority, type and option, every estimate where all projects have the same scale, and one for no value. People, labels, cycles, modules and dates have a column only while they have work items.
- `useBoardMoves()` gives a work item the value of another column. `toCardChange()` in `app/utils/workItemBoard.ts` says what that changes: of several assignees, labels or options, only the one of the column. The card is in its new column at once, on top of what `useWorkItemPages()` has. It goes back when the API refuses, with the reason on the card, and keeps the focus. What a transition still needs opens the editor of the status beside the card, with the move as its `attempt`.
- Nobody moves a card between projects, lists, parents, cycles or modules on the Board: `toColumnValues()` has nothing for them. Work goes into a cycle or module on the page of that or in the details.
- The interface marks the columns that the card cannot go to, but a drop there and Shift with an arrow key still ask the API, which decides. The menu of a card offers only the others.
- `useCardDrag()` drags a card with `usePointerDrag()`, and scrolls the Board and the column at their edges.
- `<WorkItemBoardCards>` has all cards of a column on the page up to 50, and of a longer one those near the part in sight. `<WorkItemBoard>` does the same for more than 20 columns. The card with the focus and the dragged one always stay.
- `<WorkItemBoardCreation>` creates in a column by title alone, with the defaults of the list, on the page of a list and where a new work item can start in that column. On a page with several lists, the button opens the form instead.

The Calendar is `<WorkItemCalendarLayout>`: the days of a month or week, a list for the chosen day and one for the work items without dates. The view keeps the scale in `definition.options.calendar`, and `?date=` names the period while that is not the present one, so a saved view opens at today. Weeks begin as the user likes it, and today is that of their time zone.

- `useShownPeriod()` reads the period from the address, for every layout over time. `useCalendarPeriod()` has the period and the day that the user is at. `<WorkItemCalendarGrid>` draws the days with one stop for Tab and the keys of the ARIA grid pattern, and `layOutWeek()` of `app/utils/workItemCalendar.ts` puts the bars into lanes. A narrow screen shows a number for each day in place of the bars. For a finger, the bars are higher, and a day has fewer of them before "more".
- `focusPlace()` of the layout finds a work item again wherever it is now: as a bar, in the list of its day or in that without dates. The focus follows a work item that gets other dates, also from somebody else.

The Gantt is `<WorkItemGantt>`: a row for each work item, below its group if there are groups, and the relationships that say an order as lines between them. Without a chosen order, whatever starts first comes first. The view keeps the scale and the drawn kinds in `definition.options.gantt`. A month has a column for each day, a quarter for each week and a year for each month.

- `useWorkItemDependencies()` asks for the links of the loaded work items and for the work items at the other ends that the view does not show. The API leaves out every link with a work item that the user may not view, and so does the page once it knows only one end. Nothing counts or hints at the others.
- `listDependencies()` in `app/utils/workItemDependencies.ts` says which end comes first. Without a choice in the view, these are the kinds with the fixed keys `blocks` and `depends_on`. An order is contradicted when the second work item starts before the last day of the first one. That gets another line, a sign and a text, and nobody is kept from it.
- `<WorkItemDependencies>` lists them for one work item, for fingers and screen readers too. The bar has the same as its description, in addition to its name.

The Timeline is `<WorkItemTimeline>`: a row for each value of the field that groups the work items, which are the assignees until somebody chooses another one, and a row for those without a value. The view keeps the scale in `definition.options.timeline`. A week has a column for each day, a month for each week and a quarter for each month.

- `listTimelineRows()` in `app/utils/workItemTimeline.ts` puts bars on the same days into lanes, and those that are too near each other to be told apart with the pointer. It counts the work items of each row in each column. One with several assignees counts for each of them, and once in the first row, which is about all.
- The numbers come only from what the API shows to the user. There are none until the first load has ended. After that they stay, with the list that somebody opened there, and `≥` or `?` stands where more work items exist than are loaded. While another period or query loads, all of them are `?`. The number of the whole period is that of the API.
- A work item whose assignees the user may not view is in the row without a value. Somebody who may view them nowhere gets that row alone, because the API refuses to group by them.
- Moving a bar changes dates and never the row. `<WorkItemTimelineItems>` lists a row with a button for the dates of each work item, for whoever does not drag.

A chart over time has three parts, of which another layout writes only the outer one:

- `<TimeChart>` draws `ChartRow`s from `app/utils/timeChart.ts` with bars over days. A row can have several bars, each in a lane. `useTimeChartWindow()` decides which rows and days are on the page. The slot `name` names a row, beside the days or above its bars on a narrow screen.
- `<TimeChartBar>` shows the status with `<StatusEffectIcon>` too, because color alone says nothing to many people. `useItemBarName()` has the name of a bar, also in the Calendar: key, title, status and dates. What a pointer hits is at least 24 pixels wide, and 44 for a finger, however short the bar is. The handles of the dates stand beside it, or over its ends where another bar is near. A short bar there has none.
- `<WorkItemScheduleChart>` puts the list of work items without dates beside it and changes dates: by dragging a bar or one of its ends, with `useKeyboardDates()` and with the editor. It exposes the whole `WorkItemLayoutControl`, which the layout hands on with `passLayoutControl()`.
- The layout calls `useWorkItemSchedule()`, with `readGroupBy` for groups, makes the rows and names them. `useChartPeriod()` has the shown period, its title and the way to the next one. The scales are in `GANTT_SCALES` and `TIMELINE_SCALES`. A row with `hasColumnTexts` has a line above its bars for the slot `column`.

On a bar, Shift with the left or right arrow moves both dates by a day, Alt and Shift with one of them only the due date, and Alt and Shift with the up or down arrow only the start date. Ctrl with an arrow is no choice, because macOS goes to another desktop with it, also with Shift. A live region says the dates once the presses pause, with `useSettledText()`, so a held key is announced once. Presses in quick succession are saved together after a pause, or at once when the user leaves, and Escape takes them back until then. The browser asks before it closes a tab in which a change still waits for the answer to the one before. F2 opens the editor, and Enter the work item.

These parts are for every layout that shows work items over time:

- `app/utils/civilDays.ts` counts with days, which are texts such as `2026-12-31` and never moments. Only `readToday()` in `app/utils/dates.ts` asks for a time zone. `app/utils/workItemSchedule.ts` says what happens to the dates of a work item: a shift moves every date that is set, so the length stays and one date stays one date.
- `useWorkItemSchedule()` loads the work items in a range of days and those without dates, on top of `useWorkItemPages()` for each. It loads up to 500 of the range by itself. `hasMoreDated` says that there are more, and the layout has to say so. A work item has the same place key with and without dates.
- `useWorkItemReschedule()` saves other dates. They show at once, and a refusal brings back the stored ones and puts the reason into `refusals`, for `<WorkItemRescheduleNotices>`, where the user tries again on the present state. A change of the dates that the user did not see is never replaced.
- `useScheduleChanges()` holds the open editor, goes along with a work item that leaves the shown days and says where the focus goes.
- `<WorkItemScheduleEditor>` changes dates without dragging, `<WorkItemScheduleList>` shows work items with a button for it, `<WorkItemUndatedList>` those without dates, and `usePointerDrag()` drags anything with a mouse or a finger. Both ways end in `reschedule()`.
- A button that shows more of a list, such as work items, goes with the last ones. `useShowMore()` then moves the focus to the first one that came.

`<WorkItemCell>` shows one property of a work item, for a row as for a spreadsheet, and opens `<WorkItemCellEditor>` for whoever may change it. That holds the editor of the details in a popover, through `<WorkItemPropertyEditor>`. Closing it saves, and an edit that was refused keeps it open with the reason, the input and the present value.

`useWorkItemContext()` has what the page knows of single work items: which one is selected or chosen, the names behind their IDs, and what the user may change. `<WorkItemEntry>` shows one as a card on the Board with all of that.

### Recurring work items

`/atlas/recurring-work-items` lists the schedules on which lists get new work items, for everybody with `recurring_work_item.manage` in the workspace or in one of its places. `/atlas/lists/<list ID>/recurring-work-items` has those of one list. The [API guide](../docs/api.md#recurring-work-items) has the rules.

- `app/pages/[workspace]/recurring-work-items.vue` is the frame: it checks the permission and hands the tree to the pages below it. `[schedule].vue` loads one schedule for its page and its form. What belongs to a schedule besides is a section of `[schedule]/index.vue`.
- `useRecurringWorkItemRequests()` holds every request, `useRecurringWorkItemErrors()` puts a refusal beside its field, and `useRecurringWorkItemRefusals()` explains the others.
- The form keeps the inputs of every pattern, so that nothing is lost when the user tries another one. `toRecurrence()` sends only what the chosen pattern uses, because the API refuses the rest.
- Only the API knows the dates. `useRecurrencePreview()` asks for them when the input rests. `formatLocalDateTime()` writes them as the clocks of the schedule show them, never in the time zone of the user.
- `<WorkItemValueFields>` edits what work items start with, for a schedule and for a [template](#work-item-settings). With a `list`, it offers what that takes from the user. `<RecurringWorkItemValues>` names the values that another list does not take and leaves them out only when the user says so.
- `<ScheduleOccurrences>` shows what became of the dates of a schedule, with a page of them at a time, and tries a failed one again. No live message tells of them, so `useReadAfter()` reads them again after the next date, a few times while the tab is in sight, besides when the user returns to the tab. `<ScheduleFailureLink>` leads there from the lists, with the number of dates that failed.
- `<WorkItemScheduleSource>` says on a work item for which date of which schedule it was created. The link needs the right to manage that schedule.
- `findScheduleObstacle()` says why the user can do less with a schedule: its project is archived, its list is in the Trash, or they may not create work items there.

### Work item settings

`/atlas/work-item-settings` holds the types, `/atlas/work-item-settings/priorities` the priorities, `/atlas/work-item-settings/estimation` the [estimation scales](#estimation) and `/atlas/work-item-settings/templates` the templates of the workspace. Every member may read them, and those with `work_item.configure` change them and find the page in the navigation. The order of the priorities is their rank. `app/pages/[workspace]/work-item-settings.vue` is the frame: to add a page, put it into the directory beside it and give it a line in `screens`.

The settings of a project choose which types it offers, hold its labels and preview the choices. `useProjectWorkItemSettings()` loads all of that in one answer, `useTypeSelection()` edits the selection and `useProjectLabels()` is the catalog of the labels. The selection shares the `updatedAt` of the project with the other settings, so `<ProjectWorkItemSettings>` loads the one again after a change of the other.

The templates of a project are in its settings. `<WorkItemTemplateSettings>` shows either kind as a [catalog](#catalogs), `useWorkItemTemplates()`, to those who manage them. A value that is absent in a template leaves the form as it is, and an empty one empties the field.

### Estimation

- `useEstimationScales()` is the [catalog](#catalogs) of the scales of a workspace. A value keeps its ID when its label changes, so the work items keep their estimate. The API refuses to remove a value that work items have or to change its amount.
- `<ProjectEstimation>` chooses the scale of a project, or none, in its settings. It shares the `updatedAt` of the project with the types and labels.
- The estimate of a work item is the field `estimateId`, with the key `estimate`. The item has the label too, in `estimateLabel`, because somebody who reaches only a folder may not read the scale.
- `<ItemProgressSummary>` shows an `ItemProgress` of the API, which can be about any set of work items. `<ProjectProgress>` loads that of a project for its overview, and `<ItemProgressLine>` puts one in a line of a list.

### Cycles

- `/atlas/projects/WEB/cycles` lists the cycles of a project by state, plans new ones and holds the setting for parallel cycles. `/atlas/projects/WEB/cycles/<id>` is the page of one. `useCycles()`, `useCycle()`, `useCycleMembership()` and `useCycleSettings()` hold the requests, and `useCycleRefusals()` explains what the API refuses.
- Somebody who reaches only a folder of a project knows neither its name nor its identifier. For them, the address has the ID of the project instead, and only the pages with `definePageMeta({ isOpenToPart: true })` open. These pages take a `PlanningProject`. For everybody else, such an address changes to the one with the identifier.
- `<PlannedItems>` shows the work items of something with which a project plans, adds several from any list and takes them out. Its filter and order are in the address. `<PlannedItemsAddition>` offers what the plan does not have yet, with a search, a filter and an order of its own, and `useWorkItemSelection()` keeps the choice over the pages. `useFieldEditing()` decides whether to offer that: it asks for the roles of the user in the project and then in one folder after the other, until one of them allows it. Both know nothing of cycles: the page gives them the requests, the key of the field that somebody has to be able to edit, and the texts of refusals.
- The lists and the numbers of the page follow the live connection. While the user closes the cycle, only the answer to that changes the page, because it says what came of it.
- `useCycleReport()` loads the workload and the scope changes, which `<CycleWorkload>` and `<CycleScopeChanges>` show. For a closed cycle, these and the progress are as they were at the closure, and `<CycleResults>` takes the place of `<PlannedItems>`, because the live list is not the result.
- `<CycleClosure>` closes an active cycle, or transfers the unfinished work of a closed one, which is possible once. When another tab was faster, the page loads the cycle again and says so. An open form stays then, and work items chosen to be added are named, so that no input is lost. Only the answer to these requests has the numbers of moved and hidden work items, so they are gone after a reload.
- `<WorkItemCyclesProperty>` shows the cycles in the editor of a work item. `<WorkItemPlansProperty>` and `<WorkItemPlanAddition>` hold what it shares with the modules. Their changes are requests of their own, through `changeBeside()`, and no edit of a field.

### Modules

- `/atlas/projects/WEB/modules` lists the modules of a project and creates new ones. `?show=archived` lists the archived ones instead. `/atlas/projects/WEB/modules/<id>` is the page of one. `useModules()`, `useModule()` and `useModuleMembership()` hold the requests, and `useModuleRefusals()` explains what the API refuses.
- The page of an archived module is read-only until somebody with `module.manage` restores it. An open form stays when somebody else archives the module, so that its input is not lost.
- Modules use `<PlannedItems>`, a `PlanningProject` and `isOpenToPart` as [cycles](#cycles) do.

### Intake

- `/atlas/projects/WEB/intake` is the first of its pages that the user can use: the queue for those with `intake.view`, the forms to fill in for those with `intake.submit`, or the management of the forms. The others are at `/submit` and `/forms` below it, and `/requests/<id>` shows one request to its author and to reviewers.
- Somebody who may use only the intake finds the project in the tree as a path with its name, and nothing below it but the intake. The API answers the address of the project with `isLimited`, and `[identifier].vue` then opens only the pages with `isOpenToIntake` in their meta. The author of a request who has no permission left opens it at the ID of the project, where `useIntakeProject()` asks what they may do.
- `useIntakeSubmission()` keeps an open form with `useIntakeDraft()`, with the key of its request, in the storage of the tab until the user leaves it. After a request without an answer, the form stays locked until the same request was sent again, so that there is never a second one.
- A request with files goes on at its own page, where `<IntakeRequestFiles>` adds them and hands it over. Until then, `useUnsubmittedRequests()` lists it for its author beside the forms.
- `<IntakeSubmissionFields>` holds the title and the questions for members and the public alike. `<IntakeQuestionInputs>` takes the answers, `<IntakeAnswers>` shows them and `<IntakeRequestDetails>` says who made a request and for what. None of them makes a request about intake. `toQuestionField()` presents a question as a custom field, so that they share its inputs and texts.
- `<AttachmentPanel>` lists, sends and downloads the files of any `OwnerAttachments`. Work items use it too.

#### Triage

- A [triage status](../docs/api.md#triage) has a fixed `kind`. Decide by the kind, and show its name and color with `<TriageStatusMark>`. `/atlas/settings/triage-statuses` changes them for those with `intake.manage`. It is an `EditableCatalog`, whose entries nobody adds or deletes.
- `<IntakeReview>` offers what `nextStatuses` of the request names. `<IntakeDecisionForm>` takes what a decision needs, and `<IntakeAcceptance>` the list and the values for the work item. `app/utils/intakeAcceptance.ts` finds the place of each answer in the form of the list, and puts those without one into the description. An answer for a field that the user may not view or fill in never goes there: `<IntakeKeptAnswers>` names it, and the acceptance sends `null` for it only once the user left it out.
- A decision names the `updatedAt` of the request. When somebody else was faster, the open form stays with its input and a notice says what the status is now. The next attempt is about that state.
- `<IntakeDiscussion>` and `<IntakeHistory>` show the same to reviewers and to the author.
- The queue shows the requests with a kind in `OPEN_TRIAGE_KINDS` until the user chooses another status, which the address keeps as `?status=`.
- To mark a duplicate, `useIntakeRequestSearch()` finds the requests of a project by a part of the title. `<IntakeRequestPicker>` offers every project whose intake the user may view.

### Custom fields

`/atlas/custom-fields` holds the fields that the workspace defines. Every member may read them, and those with `field.manage` change them and find the page in the navigation. It is a [catalog](#catalogs), `useCustomFields(workspaceId)`. The form suggests a free key from the name. `RESERVED_KEYS` in `app/utils/customFields.ts` repeats the keys that the API keeps for itself. The key and the type are fixed once the field exists.

A project chooses its fields in its settings and a list at `/atlas/lists/<id>/fields`. Both show `<FieldSettings>`:

- `useFieldConfiguration()` loads what counts in the place, and `useFieldActivations()` edits what the place itself decides. A list follows its project for every field that it does not decide about.
- The configuration has a `revision` of its own, apart from the `updatedAt` of the project or list. When the API answers `FIELD_CONFIGURATION_CHANGED`, the edit moves on top of the current state, field by field.
- `<FieldFormPreview>` shows the form for a new work item, with the edit that is not saved yet.

Enter a value with `<CustomFieldInput>` wherever a work item has one. It takes the `field`, the value as the API writes it, with `null` for none, and an `error`. With `listId`, it offers the people who could be assigned in that list, otherwise every member. `describeInvalidValue()` of `useCustomFieldTexts()` has the text for a value that the API refused, and `useFieldValueTexts()` writes a value for reading. Read a value from the API with `readFieldValue()`. Write a day without a time with `formatCalendarDate()` of `useDates()`, because `formatDate()` can show the day before.

### Workflows

`/atlas/workflows` lists the workflows of the workspace, `/atlas/workflows/<id>` is the designer of one with its statuses and transitions, `/atlas/workflows/<id>/permissions` the matrix of who may use the transitions, and `/atlas/workflows/<id>/check` checks one with a work item that nobody stores. With `workflow.manage` they are also created, changed and deleted. `WORKFLOW_READING_PERMISSIONS` in `app/utils/workflows.ts` names who else may read them, and `useWorkflowReading()` tells whether the user may.

- `app/pages/[workspace]/workflows/[workflow].vue` finds the workflow for every page in the directory beside it. A page there receives `workspace`, `workflow`, `change` and `reload`. To add one, give it a line in `screens` there, which the links between the pages and the breadcrumbs follow.
- One `updatedAt` covers a workflow with everything in it, and each change of a part answers the whole. `useWorkflow()` therefore holds the open workflow in one place. Every section of the designer is a component that receives `workflow` and `change`. It sends its requests with `change((current) => ...)`, one after the other, and never keeps an `updatedAt` itself.
- When the API answers `WORKFLOW_CHANGED`, `change` loads the current workflow. `useRebasedEdit()` puts the unsaved edit of a form on top and tells which fields somebody else changed too. `useArrangement()` does the same with an order.
- A status keeps its ID when it is renamed. Say how it counts from its `effect`, next to its color.
- A project has a default workflow, in its settings and when it is created, or none. "Choose workflow" in the list of actions gives a list its own, or lets it follow the project again. `useWorkflowList()` loads the choices for `<WorkflowField>`.
- Every page of a list shows the workflow that counts there with `<ListWorkflowSummary>`. It asks at the list, because not everybody who reaches a list may read `/workflows`. `<ListTransitions>` in it says which transitions the user may make there, from the `conditions` that the API adds to each.

`<WorkflowTransitions>` holds the parts of the designer that are about transitions:

- `<WorkflowDiagram>` draws them. `layOutWorkflow()` in `app/utils/workflowDiagram.ts` places the statuses in their order, with transitions to a later status on the right and to an earlier one on the left. Nothing of the layout is stored. `useTransitionDrag()` draws a new one with a mouse, or with a finger from the handle of a status, because a finger scrolls elsewhere.
- Readers of screens skip the drawing, so whatever it can do needs an equal beside it: `<WorkflowTransitionCreation>` adds a transition with two lists, and `<WorkflowTransitionList>` selects one.
- `<WorkflowTransitionPanel>` shows the selected transition. More about a transition belongs in its slot, as a section of its own, like `<TransitionRequirements>`.
- `useRequirementEdits()` holds the unsaved requirements of every transition, so that the user can select another one in between. The API replaces all requirements of a transition at once and gives them new IDs, so tell them apart with `toRequirementSubject()`. A requirement for a custom field names one that the workspace defines.
- `<TransitionApprovalFields>` edits the approval that a transition requires: the steps with `<ApprovalStepFields>`, and the fields whose change needs another review. It is one of the requirements, so it is kept, moved on top of a newer state and saved with the others. `app/utils/approvalPolicies.ts` compares it as the API does. Only when it differs from what is stored, the form warns that saving ends the reviews and unused approvals of the transition. The API refuses every change of the requirements while the approval names a deleted account or role, so the editor names them as such and asks for a replacement.
- A new transition belongs to no role, not even a preset. The panel says so and leads to the matrix.

A change that takes statuses away from work items first shows its impact and asks for replacements. That is the removal of statuses in the designer, another default workflow in the settings of a project, and another workflow for a list:

- `useImpactPreview()` loads the impact, always anew. `<WorkflowImpactSummary>` shows it, and `<StatusReplacementFields>` chooses a replacement for each status with work items, one by one or the same for all. What the user cannot open is only a number. It also names the [automation rules](#automation) about the statuses that go, which need a repair afterwards.
- Each status has `replacementIds`, the statuses that the user may choose. Without `workflow.manage`, these are the ones that reports count in the same way. `<StatusReplacementFields>` names the others and says who may choose them.
- The replacements are stored as the user chose them. Read them with `readReplacement()` and `listReplacements()` in `app/utils/workflowImpact.ts`, which leave out what is no longer possible. The choices therefore survive every reload of the impact.
- Send the `impactRevision` of the impact that the user saw. When the API answers `IMPACT_CHANGED`, `STATUS_REPLACEMENT_REQUIRED` or `STATUS_EFFECT_MISMATCH`, load the impact again, explain it with `useImpactRefusals()` and wait for a new confirmation.
- `<WorkflowStatusRetirement>` removes statuses. When the workflow changes while it is open, it loads the impact again. Unsaved edits elsewhere in the designer stay, except those of what was removed.
- `useWorkflowSwitch()` does all of this for the choice of a workflow, with `<WorkflowSwitchImpact>` below the `<WorkflowField>`. That shows nothing when no list gets other statuses. A list with work items cannot end without a workflow, so `canSave` is false then. When the chosen workflow turns out to be deleted, it loads the offered ones again.

Requirements and decisions about a transition read the same for a temporary and a real work item:

- `useRequirementTexts(workspaceId)` puts a requirement into words, with the names that the workspace gave to its kinds of relationships, and `<TransitionRequirementList>` shows several, with whether each is met. The texts are in `app/messages/transitionRequirements.ts`. Never show the `errors` of the API, which are in English only.
- When the API refuses a change of a status with `TRANSITION_REQUIREMENTS_UNMET`, `readUnmetRequirements()` reads what is missing for that list. For an approval, it also has the `approvalState`, which the list puts into words.
- `<TransitionOutcome>` explains a whole decision. A hidden requirement is "a field you may not view", without its key.
- The page `check` offers only what the chosen transition asks for, and marks its result as outdated once something is different. Only a stored work item can have an approval, so the user can name one when the transition requires it. A confirmation is a check of its own with `confirmed`. With a list, `useCheckedWorkflow()` asks what counts there. Whoever may not read the workflows opens the page from a list, as `check?list=<id>`.

`<TransitionMatrix>` changes the grants of all roles and saves them together, up to `MOST_GRANT_CHANGES` at once. "Set several at once" applies to what the lists above the matrix leave in it, so to one role, one transition or everything. The designer, the matrix and the editor of a role change the same grants. `useTransitionGrants()` loads them for the first two. When the API answers `ROLE_CHANGED`, the page loads the current grants, and `useRebasedEdit()` puts the edits on top. `DELEGATION_EXCEEDED` also meets the owner, who has to give a transition to a role of their own first, and save that before passing it on.

### Automation

The workspace, each project, each folder and each list have a page `automation`, such as `/atlas/lists/<id>/automation`. Those with `automation.view` or `automation.manage` there find it in the navigation of the place. The [API guide](../docs/api.md#automation-rules) describes the rules themselves.

- `<AutomationRules>` is that page for any place: its own rules, those from above, and `<AutomationEventPreview>`, which says what each rule would do about an event of one work item. It offers the statuses of the list of that work item, and its answers go once a rule changes. A rule from above can be excluded from the open place there, and included again. One with `isHidden` says where it comes from and that its details are left out.
- Every rule has its own page at `/atlas/automation/<id>`, wherever it belongs. `/atlas/automation/new` writes a new one, for the place that `?project=`, `?folder=` or `?list=` names. `useAutomationPlaces()` names these places, finds their addresses and says whether the user may manage rules there.
- `<AutomationRuleFields>` holds everything that users edit of a rule. `<AutomationRuleCreation>` and `<AutomationRuleForm>` are the forms around it, and `useRuleRefusals()` keeps and explains what the API refuses in either. `app/utils/automations.ts` turns a rule into the `AutomationContent` that these edit and back. To add an action or an event, give it its texts, its fields in `<AutomationActions>` or `<AutomationEventFields>`, and its cases there, which the type check then lists.
- `readRuleProblems()` sorts the positions of a refusal and those in the `problems` of a stored rule alike, such as `definition.actions.0`. Each marks its part until the user edits that.
- `<AutomationEventSummary>` and `useAutomationActionTexts()` put events and actions into words. Give the event the place of its rule, because a rule from above can wait for a status that the open place does not have. Until the names of statuses, fields and people are loaded, both say only the kind. Never call a name gone before that, and show a `<LoadFailure>` when it cannot be loaded.
- `listMissingGrants()` says which permissions a rule needs for what it does and does not have, and `<AutomationGrants>` adds them with one button. It repeats `internal/biz/automation_check.go`, and `OPEN_QUERY_FIELDS` repeats which fields need no permission, so change both.
- When the API answers `AUTOMATION_RULE_CHANGED`, the form loads the current rule, and `useRebasedEdit()` puts the edit on top. An exclusion changes the rule too, but is saved at once, is read out and disturbs no edit.
- Whoever may not view everything that a rule names gets it with `withheld`. The form then shows `<AutomationDefinitionSummary>` in place of the fields and never sends the definition, which would delete the missing part.
- `<AutomationMatches>` shows the work items that a rule would act on now. With unsaved edits it asks about the draft, and otherwise about the stored rule, because only the API knows the exclusions that the user cannot open. No preview runs anything, and the page says so.
- What rules did is in their runs. `useAutomationRuns()` holds those of a rule or about a work item, page by page, and `<AutomationRunList>` shows them in `<AutomationRuleRuns>` on the page of the rule and in `<WorkItemAutomationRuns>` in the details of a work item. A deleted rule keeps its runs at its address. The live message `automation_runs` names work items and no rules, so the history of a rule reads again after each.
- `<IncomingWebhook>` lets a rule manager bind an enabled `webhook.received` rule to one work item by its key. The bearer credential appears once. The run overview shows the event UUID. See [incoming webhooks](../docs/api.md#incoming-webhooks).
- Every run has its own page at `/atlas/automation/runs/<id>`: the event, who started it and which automation identity acted, the result of each action, the runs that caused it, every attempt and the rule as it was. It follows the live connection until the run has ended and after that. Of a hidden rule the API gives none of the details, so the page leaves their sections out instead of saying that there was nothing.
- `useAutomationRunTexts()` puts states and reasons into words, and `RUN_STATE_LOOKS` and `RUN_REASON_LOOKS` in `app/utils/automationRuns.ts` give each its icon for `<StateMark>`. After the API adds one, `pnpm typecheck` fails until it has a text in every language. An older build shows a text for unknown ones. The refusal of an action has its text in `actions.refusals` of `app/messages/automationRuns.ts`, or else a general one.
- `<AutomationSourceNote>` stands below everything that a rule made, which is an entry of the history, a comment or a notification, and says who started the rule. It links to the run only for those who may see automation in the list of the work item, which `useAutomationAccess()` knows. A notification does not name the list, so `useItemAutomationAccess()` asks for it, and only for somebody who may see automation anywhere. The page of a run explains itself to everybody else.

### Projects

`/atlas/projects` lists the projects that the user can open, and with `?show=archived` the archived ones. Those with `project.create` create one at `/atlas/projects/new`, also from the menu "Create". It gets the time zone of the device and a first list, named in the language of the user. The form offers a private project only to those who also have `membership.assign_roles` in the workspace, and tells the others why not.

`app/pages/[workspace]/projects/[identifier].vue` finds the project for every page in the directory beside it:

- A page there receives the properties `workspace` and `project`. Use the ID of the project in requests and in the keys of loaded data, because the identifier can change. Start the keys with `workspace:<id>:`.
- `useProjectAddress(workspaceId)` gives the same project to a component elsewhere on the page. After a change, call its `replaceProject()` with the answer of the API.
- A former identifier and one in small letters are replaced by the current one, with the rest of the link.
- `useProjectAccess()` asks for the project again when the user goes to another page of it or comes back to the tab, when the API answers `NOT_FOUND` to a request about it, and when the tree shows a change of it. A page whose project was gone finds it as soon as that is back.
- `<ArchivedNotice>` stands on every page of an archived project, and of its folders and lists. The pages then offer no change except unarchiving, deleting and who has access to the project and its folders. `<ProjectLifecycle>` archives and deletes in the settings.
- `project.permissions` says what the user may do in the project, which can be more or less than in the workspace. A page with controls holds a `<ProjectAccessNotice>` for the case that the user loses one of them.
- `app/router.options.ts` makes the address `projects/new` match only in small letters, so that a project can have the identifier `NEW`.

`PROJECT_FEATURES` in `app/utils/projectFeatures.ts` names every feature of a project, with its icon. The API decides which are available. To give a feature a screen, add its `path` there, after the address of the project. The overview and the sidebar link to the features that are available and enabled, in the order of the project. The settings list all of them.

A change of the settings sends only the edited fields and the `updatedAt` that the edit started from. When the API answers `PROJECT_CHANGED`, `<ProjectSettingsForm>` loads the current project and puts the edit on top, like `<WorkspaceRoleForm>`.

### Folders, lists and pages

A folder is at `/atlas/folders/<id>`, a list at `/atlas/lists/<id>` and a [page](#pages) at `/atlas/pages/<id>`. The address stays the same when it is renamed or moved. `<TreeNodePage>` is the frame of all three, and of the further pages below a folder or list, which `<FolderNavigation>` and `<ListNavigation>` link to.

`useWorkspaceTree()` holds the projects, folders, lists and pages of the open workspace that the user finds there, in one shared answer. The sidebar, the drawer, the breadcrumbs, the pages and the dialogs all read it:

- `tree.find(id)`, `childrenOf(id)` and `ancestorsOf(id)` look things up. Keep the ID, never an entry, because each answer replaces the whole tree and with it drops what is gone.
- An entry with `isPathOnly` only leads to something that the user may see. It has no name and no address. `nameEntry()` of `useTreeNames()` calls it "Project", "Folder" or "Page" in the language of the user.
- `useTreeUpdates()` loads the tree again when the user goes to another page of the workspace or comes back to the tab, after each change of a project, folder, list, page, role or assignment and of the Trash, after a change of the grants of a workflow and a deletion of its transitions or statuses, which takes them from the roles, and when the API refuses something as hidden or forbidden. The request of such a change ends only after that. A component therefore needs no code to refresh the tree or to restore it after a refusal. When a change below another path matters to the tree, add the path to `TREE_CHANGE_PATHS` there. When the tree could not be loaded after a change, `isOutdated` says so and `<TreeNotice>` offers to try again.
- `useTreeRequests()` creates, changes and moves, and `useTreeErrors()` explains the refusals. A form that changes an entry sends itself with `useTreeSubmission()`, which keeps the `updatedAt` that the edit started from. Where no form is open for that, `<TreeNotice>` shows what `useTreeNotice()` was told, and reads out what worked. A notice belongs to one workspace and never shows in another. For something that can end after the user has left, pass the ID of its workspace.
- `useTreeMemory()` holds what no answer of the API has: moves on their way, notices and the branches that a page opened. `app/plugins/identity-data.ts` drops it when the session ends or changes its identity, and what the user has seen of a workspace when they leave that.
- `useTreeActions()` lists what the user can do with an entry. The menu in the tree, the buttons and the menu on its page, and the commands for the open page all show this one list. To offer something new, add it there. `isFrequent` gives it a button of its own on the page. `<TreeDialog>`, which `openTreeDialog()` opens, holds the forms. The open page stays after most of them. A new page opens, and when the open one goes to the Trash with an entry, `moveToTrash()` of `useTreeTrash()` returns the address of the nearest thing above it that is still there.
- `isRestricted` of an entry says that only roles in it count there: a private project, a restricted folder, or a private or restricted page. `<RestrictedMark>` shows it. "Share" in the list of actions opens `<FolderSharing>` or `<PageSharing>`, and "Restrict access" and "Lift restriction" open `<TreeRestrictForm>`. In an archived project, roles in folders can still change, but nobody can share a page: `canSharePage()` says so, and the API refuses it.
- The API names places where roles count only by their ID. `nameScope()` of `useTreeNames()` finds the name in the tree, or says "a folder you cannot open".
- `isOpenPlace()` and the functions beside it in `app/utils/treeMoves.ts` say where something can go. The API refuses a place directly before a sibling that is path only, so none is offered.
- `useTreeMoves()` sends every move, whether it comes from the dialog, "Move up" and "Move down" or from dragging. The last two show the result at once: the tree has it on top of the saved one until the API has answered, so a failure brings back the saved order, and nothing that is gone from the tree meanwhile. A move during another one waits for its end. When one fails, those that wait are dropped and named in the notice. When the user leaves the workspace, the move on its way still ends, and the notice names the others once they come back. When the move turns out to have cost the user the project, it says so and leaves a page that is gone.
- `useTreeLinks()` gives a link to everything in the tree with the way to it. The search of the sidebar and the favorites use it.

`<NavigationTree>` shows the tree in the sidebar and the drawer, one line for each row of `useTreeRows()`. Tab leads to one row and its buttons, and the keys of a tree move between the rows. A right click, the menu key, Shift+F10 and the button after the name open the menu. "Rename" there edits the name on its line. `useTreeDrag()` drags a row with a mouse, or with a finger that holds it for a moment. An archived project is left out unless it is open.

`useTreeBranches()` alone knows which branches are open. The account remembers what the user opened and closed, up to 500 branches for each workspace, also those that are not in the tree at the moment. What a page or a move opens stays in memory, so opening a page sends nothing.

`TREE_ICONS` in `app/utils/treeIcons.ts` holds the icons that a project, folder, list or page can have, with their names in both languages. The API stores only the name. Show an entry with `findEntryIcon()`, which has the default icon for a name that is not in the list. `<TreeIconField>` chooses one.

### Pages

A page is an entry of the tree like a folder, of the kind `page`, so its row, menu, move, favorite, icon and Trash need no code of their own. What differs:

- `childrenOf()` gives the pages after the folders and lists. The two have separate orders, which `sharesOrder()` tells apart. Pages hold only pages, and one without any has no button to unfold it.
- `canAdd()` and `canEdit()` in `app/utils/workspaceTree.ts` know the permissions of each kind. A page can move to another project, and `isOpenPlace()` leaves out a place that changes who can open it unless the user may share it.
- `usePageCreation()` opens the form for a new page from the menu "Create" and the commands. `<PagePlacePicker>` searches the projects, folders and pages that can hold one, in the tree, which already has every title that the user may know.
- `<PageSharing>` chooses who can open a page and what each selected person may do. `useRebasedEdit()` puts the edit on top of what somebody else saved, person by person. `findAudiencePage()` says which page above decides for one that inherits.
- `useRecentPages()` records each page that opens. It keeps only the IDs, and the tree has the titles, so a page that the user loses leaves the list too.
- `hidePages()` of `useWorkspaceTree()` drops what the live message `pages` names in `removed`, before the tree is read again. The open page then says that it is not available, like one that never existed.

#### The text of a page

`<PageText>` shows and edits the text, which the API keeps as a Yjs document. The [API guide](../docs/api.md#writing-on-pages) explains the messages, refusals and close codes.

- `createPageSession()` in `app/utils/pageSession.ts` keeps the document of the tab in step with the API. It opens the connection again by itself, joins the keystrokes of 50 ms and has one edit on its way at a time. The document is the queue: after an interruption or a refusal, the next message carries everything that the API lacks. `hasUnsavedEdits` turns false only when the API says that the edits are stored.
- That file, `pageProtocol.ts`, `pageAuthors.ts` and `pageExtensions.ts` import nothing from Vue or Nuxt, and name each other with `.ts`, as does `socketUpkeep.ts`, so Node.js runs them as they are. Keep it so: tests outside `web/` load them.
- `listPageExtensions()` is everything that a page can contain. Add a node, mark or attribute to `internal/biz/page_schema.go` first, because the API refuses an edit with anything else. A tab with an older version of the application ends its editor when it receives something unknown, which the editor would otherwise delete for everybody.
- Never call `setContent` on a page. It would replace what others write.
- `usePageText()` ties the session to the component, to the network and to the signed-in session. `$authenticatePage` sends the access token, so no other code sees it. The text goes away as soon as the user may not view the page or acts under another identity. A user who only loses the right to edit keeps the text, and can copy it when something in it is unsaved.
- A document can be replaced, for example when its Yjs client ID belongs to somebody else. `<PageTextEditor>` belongs to one document and has its ID as `key`.
- `createSocketCheck()` and `createRetryDelays()` in `app/utils/socketUpkeep.ts` renew the token, find out whether the other side is still there and decide when to try again, for this connection and for `$live`.
- `findPageStatus()` decides which state the user sees. Before the text is there, `trouble` of the session and the network of the device tell why it does not come, and `<PageText>` offers another attempt after a few seconds. `<PageStatusLine>` reads out problems and their end, and not each save.
- `useRichTextLinks()`, `<RichTextLinkForm>` and `<RichTextToolbar>` serve this editor and `<RichTextEditor>`.
- Keep a single copy of Yjs in the build. `dedupe` in `nuxt.config.ts` does that.

#### The blocks of a page

`app/utils/pageNodes.ts` has the tables, task lists, sections, callouts, diagrams, files and references of a page, with the Markdown to type for them. `<PageTextEditor>` draws them.

- To add a block, add its node there, what draws it to `VIEWS` in `app/utils/pageNodeViews.ts`, its line to the menu in `usePageBlocks()` and its controls to `<PageBlockControls>`. A pasted attribute has to be one that the API accepts, so each `parseHTML` checks its value. A width, a name or an address from elsewhere is left out.
- A reference or file holds only its ID. `usePageReferences()` asks the API what this reader may know of it, again after each message of the live connection that can change that, and once a new reference is saved. Until then, a node shows the name that the user just chose. Never write a name into the document.
- Every component that draws a node gets the names, files and rights from `usePageResources()`. It stands outside the tree of components, so `useId()` gives the same ID in each.
- `usePageAttachments()` and `useWorkItemAttachments()` share `useAttachments()` and the uploads. `usePageFiles()` puts a file into the text once it is attached. It keeps the place as a position that moves with the edits of others.
- A link to a file ends after 60 seconds. `useFileLink()` gets another one when the browser cannot load the present one any more, and `<PageMedium>` goes on with a video where it stopped. Files are loaded from the storage, so a content security policy in front of the application has to allow its address in `img-src` and `media-src`, and `data:` in `img-src` for the diagrams. `nginx.conf.template` sets no policy.
- Mermaid and the highlighter are loaded with the first diagram or the first code block with a language. A diagram is shown as an `<img>` with a data address, where nothing in it can run, load anything or change the page. It cannot choose its theme, because it has to be readable in both.
- `<PageBlockControls>` shows what the user can do with the block at the cursor. Tab moves between the cells of a table, so `Alt+F10` leads from the text to these buttons and Escape back.
- Whether a section is open is stored in the page, so it is so for everybody. Somebody who may only read opens it for themselves.

#### Discussions of pages

`<OpenPage>` holds the text and the discussion of a page. The discussion stands beside the text when both have room, and below it otherwise. A thread can be about a passage: a text that somebody selected. The [API guide](../docs/api.md#discussions-of-pages) says how it follows its text.

- `usePagePassages()` is all that the text and the discussion know of each other: which passages to mark, what the user is commenting on, and where to go in the text. It has no Yjs, because the text loads apart from the page.
- `app/utils/pagePassages.ts` turns a selection into the anchor that the API takes (`findText()`, `toAnchor()`), and the `place` that it answers into positions of the editor (`toRange()`). Node.js can import it, as well as `pagePassageMarks.ts`.
- `PagePassageMarks` marks the passages for this reader alone. Never put a passage into the document, and add nothing to the schema for it. It moves them with the edits of the user, which keeps them when a paragraph is split, and follows those of others by their anchors. When such an edit takes away a part of a passage, or brings back its text, `outdated` rises and the discussion asks the API, which also finds passages by their words.
- The marks differ by their line, and not only by color: dotted for a thread, a full line for the one that the user is looking at, dashed for the text of a comment that is not sent yet. Resolved threads are marked only while the user looks at them.
- `<PagePassageMenu>` stands below the selection, because phones put their own menu above it. It comments, creates a work item, and opens the threads at the cursor. Ctrl+Alt+M comments too, Ctrl+Alt+N creates a work item, and Ctrl+Alt+Enter leads into the menu and back with the selection as it is, because Tab is taken in tables and lists. An Apple device has ⌘ in place of Ctrl. `findPassageAction()` in `app/utils/keyboard.ts` has these keys, and `<ShortcutHelp>` lists them. The menu listens before the editor, which claims each Enter and Escape. Somebody who may not edit has no cursor, so for them the arrow keys choose words and blocks (`moveChoice()`).
- The API takes an anchor only once it has the text. The form for a comment opens at once and waits with sending, for a moment. The user keeps what they wrote when the text is not saved by then.
- `?comment=<ID>` leads to a comment, and beside the text also to its passage. `?passage=<ID>` leads to a passage alone, such as the one that a work item came from, and says so when its text is gone. Closed sections around it open for this reader only.
- Only people who can open the page are offered for mentions, in its text and its comments, and for assignment. `useMentionablePeople()` asks the API for each part of a name that the user types after `@`. Somebody can lose the page after that: the API then refuses the comment or assignment, and a mention in the text says "somebody".
- All threads are loaded at once, because the text marks every open one and the filters are about all of them.
- The text never asks for a new right to comment: `canComment` comes with the threads, which are read again after `pages`, `page_comments` and `refresh`.

#### Exports of a page

"Export as Markdown or PDF" in `useTreeActions()` opens `<PageExportForm>` for everybody who can open the page. `usePageExport()` does the work. The [API guide](../docs/api.md#exports-of-pages) lists what the files leave out, which the form sums up.

- The file comes through `$api` with the access token and stays in the memory of the tab until the browser saves it. Never link to the address of the export, which answers only with a token. `startDownload()` is for the signed links of attachments.
- `receiveFile()` and `saveFile()` in `app/utils/fileDownload.ts` serve any reply of the API that is a file. `readFileName()` takes the name from `Content-Disposition`.
- A file has what is saved. `announcePageText()` tells the frame about the edits of the open page, and the export waits for those on their way. When edits stay unsaved, the user has to choose to export without them.
- Closing the dialog stops the export.

#### Page templates

`usePageTemplates()` is the [catalog](#catalogs) of a project or the workspace, which `<PageTemplateSettings>` shows at `/atlas/settings/page-templates` and in the settings of the project. A further page of the workspace settings needs a line in `screens` of `settings.vue`. The text of a template always comes from a page, as a copy. `<PageTemplateForm>` makes one from the open page, wherever `usePageTemplatePlaces()` finds the right to it. `<PageCreateForm>` offers the templates of the chosen place, from `useOfferedPageTemplates()`.

#### Public pages

"Public access" in `useTreeActions()` opens `<PagePublication>` for everybody who can open the page, also from the sharing dialog. `/public/page#token=...` shows a published page to everybody with its link, signed in or not. `/admin/public-sharing` has the switch of the installation. The [API guide](../docs/api.md#public-pages) says who may publish, what closes a link and what readers get.

- `<PublicationPanel>`, `<PublicationBadge>` and what they contain know nothing about pages. To publish another kind of resource, add it to `PublicationKind` in `app/utils/publications.ts` and to `kinds` in `app/messages/publications.ts`, give its four requests to `usePublication()` as `usePagePublication()` does.
- No message tells that an Administrator turned the switch, so `usePublication()` reads the state again on each return to the tab, and the panel when it opens.
- `obstacles` says why the user cannot publish it, and `publishedParts` what the confirmation tells about this resource in particular.
- A public page is outside `[workspace]`, has no `dashboard` in its `definePageMeta()`, and calls only operations below `/api/v1/public`, with `WITHOUT_SESSION`, so that a member gets what everybody else gets. `usePublicReading()` reads what the link leads to and `<PublicFrame>` shows every state around the content. All refusals look the same there. Keep it so: a reader must not learn whether something exists.
- The token of a link stays in the fragment, where a reload finds it. Send it in the body of a request only, and keep it out of titles, keys of data, logs and storage.

#### Public views

"Public access" in the menu of a [saved view](#saved-views) opens `<ViewPublication>` for everybody who finds the view, except in My Work. `/public/view#token=...` shows a published view. The [API guide](../docs/api.md#public-views) says which fields are public and what closes a link.

- The publication is a part of the saved view, so `publication` of `useOpenView()` needs no request of its own and follows the live messages about `views`. `closesLink` there says that the user may not publish the view and saving their changes would close its link, which `<WorkItemViewNotice>` warns about.
- `app/utils/publicViews.ts` explains `publicationProblems` and tells in advance which columns readers see. Those come from `publicColumns` of the view, so the application has no list of public fields of its own.
- `<PublicViewReading>` shows a board as columns with `<PublicViewBoard>`. The other layouts have no form for readers: `list`, `spreadsheet`, `calendar`, `gantt` and `timeline` all show their work items as the rows of `<PublicViewTable>`, with the dates as columns. The scale of a layout over time has no effect there.
- `usePublicViewParts()` loads more of one group. When the API no longer knows the page, the whole view is read again from the start.
- Work items have no ID and no link there. Name fields and values with `usePublicViewTexts()`, because the composables for members ask the API for the workspace.

#### Public intake forms

"Public access" on the page of an [intake form](#intake), and the badge of each form in the list, open `<IntakeFormPublicationDialog>` for those with `intake.manage` or `intake.publish`. `/public/form#token=...` takes requests through a published form. The [API guide](../docs/api.md#public-intake-forms) says what people see and what closes a link.

- The publication is a part of the form, so `publication` of `useIntakeForm()` needs no request of its own and follows the same live messages.
- `usePublicIntakeSubmission()` sends the answers, then each file, then `finish`. Each attempt goes on where the last one stopped, with the same `requestKey`. What it returns as `outcome` is what a refusal means for the whole request: a 404 is a closed form only when the form cannot be read either.
- `useIntakeDraft()` keeps the input and the `requestKey` in the storage of the tab, for members too. The name of that entry has only a hash of the token, and neither the token nor the `draftToken` is ever stored. Files do not survive a reload, so a request that waited for them starts anew then.
- `<PublicIntakeClosed>` shows what somebody entered when the form is closed meanwhile.
- A request from there has `isAnonymous`. Show it as such, and promise no answer or notification to its author.

#### Page versions

`/atlas/pages/<id>/versions` lists the versions of a page, `versions/<id>` shows one and `versions/compare?from=<id>&to=<id>` compares two. Without `to`, the later state is the page as it is now. "Versions" in `useTreeActions()` leads there. `usePageVersions()` has the requests, `usePageVersionTexts()` the names and refusals, and `<PageVersionFrame>` the frame and rights of all three pages. The [API guide](../docs/api.md#page-versions) explains kinds, retention and refusals.

- `<PageReading>` draws a text of a page that nobody edits: a version, and a comparison. It has the nodes of the editor, without Yjs. Give it the `references` of the reply, which say what this reader may know of everything in the text at that moment. `files` is where it gets the files. Use it for any other stored text of a page, always as `<LazyPageReading>` where the editor is not loaded yet.
- `mergeComparison()` in `app/utils/pageComparison.ts` puts both states into one text, with the places of the changes. `createPageChangeMarks()` draws these: each block gets a label, each piece of text a line below or through it and words for screen readers, and a former format or type stands beside it. Color is never the only sign. A section with a change inside is open, and a diagram with another source shows as that source.
- A restoration starts from a comparison with the page as it is now, so that the user has seen what it takes away. `toRevision` goes along as `revision`. After `PAGE_CHANGED`, the user compares again, or restores anyway, which leaves `revision` out. The API keeps what was there just before as a version in any case. An open editor receives the restored text through its session like any edit.
- `<RetentionForm>` changes for how many days something is kept. `/atlas/trash` has it for deleted items and for page versions.

### Trash

`/atlas/trash` lists what was deleted in the workspace, as far as the user may restore it or delete it for good. `useTrashRequests()` reads and changes it.

- `<TrashItem>` first restores to the former place. When the API answers `RESTORE_PARENT_UNAVAILABLE`, refuses that place with `AUTH_FORBIDDEN` or `PAGE_OWNER_EXCLUDED`, or rejects `parentId`, because the user no longer reaches it, `<TrashRestoreForm>` offers the other places in the project, from `listRestorePlaces()` in `app/utils/trash.ts`. A work item returns only to its own list, so `<TrashItem>` says what has to be restored first.
- The page follows the tree, so it shows what is deleted from the sidebar meanwhile, and links to what was restored once the tree has it.
- `useTrashSettings()` says how long the workspace keeps what was deleted. `<TreeTrashForm>` and `<WorkItemTaskDialog>` name the date before a deletion, with `useTrashDeadline()`, and `<TrashRetention>` lets those with `trash.purge` in the whole workspace change the period.

A new page directly in `app/pages` hides a workspace of the same name, so add its name to `reservedSlugs` in `../internal/biz/workspace.go`. A Go test fails otherwise.

## Languages

The interface is in English and Bahasa Indonesia. The language of the account decides, else the one chosen on this device without signing in, else the first language of the browser that has a translation, else English. `<html lang>` follows it. Every request to the API names it in `Accept-Language`, so that the emails which a request causes are in the same language.

Messages are in `app/messages`, one file for each part of the interface, with every language side by side. To add some, extend a file or write a new one:

```ts
// app/messages/invitations.ts
export const invitationMessages = defineMessages({
  en: { title: "Invitations", sentTo: (email: string) => `Sent to ${email}.` },
  id: { title: "Undangan", sentTo: (email: string) => `Dikirim ke ${email}.` },
});
```

```vue
<script setup lang="ts">
import { invitationMessages } from "~/messages/invitations";

const messages = useMessages(invitationMessages);
useHead({ title: () => messages.value.title });
</script>

<template>
  <h1>{{ messages.title }}</h1>
</template>
```

- English sets the shape. A message that another language lacks fails `pnpm typecheck`.
- `messages` is a computed value. Read it in a template, a `computed` or a function, so that the text follows a change of language. Never copy it into a constant.
- `useApiErrorMessages()` explains the failures that any request can have. Put the codes of one page in that page's own messages.
- Write dates with `useDates()`, which follows the language, the time zone and the formats of the user. Never call `toLocaleDateString` and the like in a page.
- `app/messages/startup.ts` holds what the browser shows before the application runs. `nuxt.config.ts` writes it into the HTML shell.
- To add a language, add it to `LOCALE_NAMES` and to `defineMessages` in `app/utils/locale.ts`. The type check then lists every file to translate.

## Preferences

A dialog holds the preferences of the user. It opens from the menu of the user in a dashboard and from the button beside the language on every other page. Without signing in it offers only the appearance. `usePreferences()` holds them and changes them, and `useLocale()` the language:

```ts
const { preferences, setPreferences } = usePreferences();
setPreferences({ theme: "dark" });
```

- Signed in, they follow the account. The choices of a visitor stay on the device, in local storage under `preferences`, and never move to an account.
- `createAccountSettings()` in `app/utils/accountSettings.ts` keeps preferences, workspace sidebars and the display of work items in line with the account. A change applies at once and is saved after a moment, or when the user leaves the page. Only changed fields are sent. The settings load at sign-in and when the user comes back to the tab.
- The API takes changes to a workspace sidebar only while Staff is active. In the Administrator dashboard they wait on the device, without a notice, and are saved when the user is back in Staff.
- Local storage has a copy below `account:`, for the first paint and the other tabs. It names its sign-in, counts for no other one and is removed when that ends. It also holds changes that are not saved yet.
- When saving fails, the choice stays and `<UnsavedNotice>` offers to try again. It floats over the page, so a dialog that changes settings needs one of its own, with `is-inline`. The next change, a return to the tab and a reload try again too.
- When the API refuses the favorites, only what the user added to them is given up. The order, removed favorites and all other changes are saved, and `<TreeNotice>` says so.
- When a page finds an unsaved change from before a reload, and the account got another value for it meanwhile, the choice stays on the screen but is not sent. `<UnsavedNotice>` then lets the user try again, so that their choice wins, or go back to the saved setting.

### Appearance

- The choices of the appearance are attributes of `<html>`, such as `data-theme` and `data-font-size`, and `app/assets/css/main.css` turns them into tokens. No page needs a class for any of them.
- A script in the head of the HTML shell, from `app/utils/startupScript.ts`, applies them before the first paint, so that no other theme flashes.
- Colors come from the tokens in `main.css`, each as `light-dark(<light>, <dark>)`. `--primary` is the accent color, with a value for each `data-accent`. `--sidebar` is behind the sidebar. Text needs a contrast of 4.5:1. Borders of controls, which use `--input`, and the outline of the focus need 3:1. `findFaintParts` in `tests/support/contrast.ts` measures a page.
- The outline of the focus is set once for all elements. Do not replace it in a component.
- `dark:` and `motion-reduce:` follow the choice as well as the system setting.
- The interface uses system fonts.

## Browser tests

`make test-feature` in the project root builds and starts everything these tests need, then runs them. To run only them, use `go test -count=1 -v ./tests/browser` there. Specs directly in `tests/` run with the default settings. Specs for other API settings go in a directory of their own, with a group in `../tests/browser/browser_test.go`.

To run them by hand instead:

The Playwright tests in `tests/` run against the static build and a real, seeded API. They start neither. These variables say where everything is, and the run stops at once when one is missing:

| Variable                                 | Value                                             |
| ---------------------------------------- | ------------------------------------------------- |
| `E2E_WEB_URL`                            | Address of the static build.                      |
| `E2E_API_URL`                            | Address that the browser uses for the API.        |
| `E2E_MAILPIT_URL`                        | Address of Mailpit's web interface.               |
| `E2E_ADMIN_EMAIL` / `E2E_ADMIN_PASSWORD` | The seeded administrator, from `../.env`.         |
| `E2E_STORAGE_URL`                        | Address that the browser uses for file transfers. |

Use the same host name for both applications, such as `localhost`. The browser treats `localhost` and `127.0.0.1` as different sites and withholds the refresh cookie. The API needs the web address in `WEB_APP_URL` and `CORS_ORIGINS`, higher limits than usual, and its worker running, because the tests follow links from real emails. Set `AUTH_THROTTLE_LOGIN`, `AUTH_THROTTLE_REGISTER`, `AUTH_THROTTLE_MAIL` and `AUTH_THROTTLE_RESET` to, for example, `1000/1m`, and `THROTTLE_LIMIT` to `100000`.

With one address for both, give `E2E_API_URL` the value of `E2E_WEB_URL`. For a host each, use names below `localhost`, such as `http://app.grindstone.localhost:3000` and `http://api.grindstone.localhost:8001`.

The specs in `tests/proxy` need no API. They run against the production image with `tests/support/echoUpstream.ts` as its upstream, which echoes requests and WebSocket messages:

```sh
docker network create web-proxy
docker run -d --name echo --network web-proxy -e HOST=0.0.0.0 -v "$PWD:/web:ro" -w /web \
  node:26.15.1-slim node tests/support/echoUpstream.ts 8000
docker run -d --name web --network web-proxy -e API_UPSTREAM=echo:8000 -p 127.0.0.1:3000:8080 \
  grindstone-web:latest
pnpm test:e2e tests/proxy
```

The specs in `tests/public-sharing` turn public sharing on and off for the whole installation, so run them alone too. Their project in `playwright.config.ts` has a single worker, so the files there run one after the other.

The specs in `tests/admission` change who may register and open registration again after each test. Run them alone, because the other specs need open registration. Run those in `tests/last-administrator` alone too: they disable the Administrator identity of everyone but the seeded administrator. For those in `tests/local-mail`, which also cover invitations, start the API with `MAIL_MODE=local` and an empty `SMTP_ADDR` after registration was opened.

Those in `tests/replicas` need a second API process with the same database, Redis and settings, on a port of its own. `E2E_SECOND_API_URL` has its address.

The specs in `tests/short-access-token` wait for access tokens to expire, so they need an API with `ACCESS_TOKEN_TTL=3s`. The others pass with that setting too.

The specs in `tests/push` need an API with a `VAPID_PRIVATE_KEY`, such as the output of `openssl rand -hex 32`, and `NOTIFICATION_INTERVAL=1s`. Chromium without a window has no push service and shows no notifications, so `tests/support/browserPush.ts` stands in for the service and hands the worker its messages.

Those in `tests/resource-fixture` need a server where roles can give every permission. Build it with `go build -tags resourcefixture ./cmd/server`.

```sh
pnpm exec playwright install --only-shell chromium
NUXT_PUBLIC_API_BASE_URL="$E2E_API_URL" pnpm build
pnpm serve:static 3000 # keeps running; use another terminal for the next command
pnpm test:e2e 'tests/[^/]+\.spec\.ts$'
```

That runs the tests directly in `tests/`, which need `EMAIL_VERIFICATION_ENABLED=true` and [open registration](../docs/api.md#admission). To run those in a directory, restart the API with the settings of its group in `../tests/browser/browser_test.go` and name the directory, such as `pnpm test:e2e verification-off`.

Tests share the administrator and the admission policy and must not change them, except as above. `tests/support/accounts.ts` creates an account for one test, and `tests/support/mail.ts` finds the links it was sent.

`pnpm serve:static` takes the port as its argument or from `PORT`, listens on `HOST` (`localhost` by default) and fails when the port is taken.

## Components

The interface uses Tailwind CSS, shadcn-vue and Lucide icons. Copy in another shadcn-vue component with:

```sh
pnpm dlx shadcn-vue@2.9.0 add card
```

This can add dependencies. Commit `package.json` and `pnpm-lock.yaml` with the new component. Then remove its own focus ring, such as `outline-none focus-visible:ring-3`, and move its text into `app/messages`.

`<TextField>` is a labelled input with its hint and error, `<TextAreaField>` the same for several lines, `<ChoiceGroup>` a named group of radio buttons, `<Checkbox>` a checkbox without its label, `<NativeSelect>` a drop-down list and `<SelectField>` one with its label, hint and error. `<ColorField>` chooses a color with the picker of the browser or by its code, and `<ColorMark>` shows one beside the text that says the same. `<SectionNavigation>` links the pages of one thing, such as a project or a workflow. `<ArrangeableList>` puts items in order with buttons, unless it `is-fixed`, and `<OrderControls>` below it saves or discards that order. A `<DialogContent>` brings its own close button and needs a `<DialogTitle>`.

## Deployment

`make web-image` in the project root builds an image that serves the files with nginx, configured by `nginx.conf.template`. The same image serves both arrangements:

- **One address.** Leave `NUXT_PUBLIC_API_BASE_URL` empty and set `API_UPSTREAM` to the API. nginx forwards `/api` and everything below it, with the path and query unchanged. Set `WEB_APP_URL` in the API to this address.
- **A subdomain each**, for example `https://app.example.com` and `https://api.example.com`. Set `NUXT_PUBLIC_API_BASE_URL` to the API's address, and `WEB_APP_URL` and `CORS_ORIGINS` in the API to the exact origin of the web application. Requests from any other origin fail, and the pages then say that the server could not be reached. Both must be on the same site: the refresh cookie is `SameSite=Strict`, so the browser withholds it from an API on an unrelated domain.

About the forwarding:

- `API_UPSTREAM` is an IP address or a name that the container's DNS server knows. Names from `/etc/hosts`, such as those of `--add-host`, and names on Docker's default network do not work.
- The container starts without the API and finds it again under a new address. Until then `/api` answers 502.
- With `TRUST_PROXY=true`, the API takes the client address from nginx, which replaces what the client sends with the address that connected to it.
- Behind another proxy, such as one that handles HTTPS, that address is the proxy's, so all clients share one login throttle and the audit trail names the proxy. Set `TRUSTED_PROXIES` to the address that nginx sees for the proxy, such as `TRUSTED_PROXIES=10.0.0.5,172.16.0.0/12,2001:db8::/32`. Requests through a port that Docker publishes can arrive from the gateway of the Docker network instead.
  - From a listed proxy, the client is the last address in `X-Forwarded-For` that is not listed itself, so list every proxy on the way. nginx also passes on its `X-Forwarded-Proto` when that is `http` or `https`. The proxy must set both headers itself.
  - From any other address, these headers are ignored. List only proxies, because a listed address can claim to be any client.
  - A malformed list stops the container with a message.
- The log names failed API requests without their query string. nginx's own error messages for requests are off, because they would quote it.
- nginx closes a WebSocket after 60 seconds without a message in either direction.

To use another static host, upload the contents of `.output/public`. Configure it to answer every path that is not a file with `200.html` and status 200, without a redirect, so that links into the application open directly and keep their query string. Unless the build has the API's address, the host must also forward `/api`. For nginx, the first part is:

```nginx
location / {
  try_files $uri /200.html;
}
```

Answer `/push-worker.js` with `Cache-Control: no-cache`, so that browsers find a new version of it at once.

A host that cannot do this but serves `404.html` for missing files, such as GitHub Pages, also loads the application, with status 404.
