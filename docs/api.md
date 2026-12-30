# API guide

What the operations of the API do, who may use them and how they fail. The [OpenAPI specification](development.md#api-documentation-and-generation) lists every request and response.

## Request and response conventions

Import `buf/validate/validate.proto` for request rules. The server normalizes
email, owner email, name, description, search and approved domains before validation. Use optional int32
fields for `page` and `limit` so missing values default to 1 and 20.
For updates, use optional scalars and wrap each repeated field in a message
with a single repeated field called `values`. HTTP clients send a plain array.
Omitting the field leaves it unchanged. Sending `[]` clears it.

Responses containing only a repeated `items` field become bare JSON arrays.
Use wrapper types for nullable fields. HTTP failures include `statusCode`,
`errorCode` and `message`. Validation adds `details` sorted by field path.
`TRANSITION_REQUIREMENTS_UNMET` adds one entry with a `requirement` for each [requirement](#workflows) that is not met,
and `MOVE_MAPPING_REQUIRED` one for each decision that a [move](#moves) lacks.

## Calling the versioned API

Choose a workspace from `GET /api/v1/workspaces` and keep its `id`. Use that ID in
`/api/v1/workspaces/{workspaceId}`, even when a browser link uses the workspace slug.
Keep the IDs of lists and work items too. Moving a folder changes which filters match
its descendants. Their addresses stay the same. Every request checks current access.

For example, the following requests use synthetic IDs. Send the [authorization header](#authentication)
on each request and `Content-Type: application/json` for a JSON body.

```http
POST /api/v1/workspaces/0193f0a1-0000-7000-8000-000000000001/work-items

{"listId":"0193f0a1-0000-7000-8000-000000000002","title":"Review design"}
```

A successful creation returns 201 with a work item. Use the returned `id` for reads and edits.
For example, if the response includes `"id":"0193f0a1-0000-7000-8000-000000000003"`,
the following read returns 200 and the fields the caller may see.

```http
GET /api/v1/workspaces/0193f0a1-0000-7000-8000-000000000001/work-items/0193f0a1-0000-7000-8000-000000000003
```

Send the latest `updatedAt` with a [change](#work-items) to that address.
A successful PATCH returns 200. On 409 `WORK_ITEM_CHANGED`, read the item again before
deciding whether to retry. The API enforces the same field grants and transition
requirements as the dashboard. These operations work with every webhook disabled.

### Personal access tokens

Open the account menu inside a workspace and select **Personal access tokens**. A Staff
session can also issue a token directly. Keep the workspace ID for the tool.

```http
POST /api/v1/workspaces/0193f0a1-0000-7000-8000-000000000001/personal-tokens

{"name":"Release tracker","actions":["projects.read","items.read"],"expiresAt":"2031-01-01T00:00:00Z"}
```

The 201 reply contains `token` with a safe ID and `secret` shown once. Save the secret
privately and send it as `Authorization: Bearer <secret>`. An empty selection, unknown
action or past expiry fails with 400 `VALIDATION_FAILED`.

| Action | Operations in this workspace |
| --- | --- |
| `projects.read` | List, get and find projects |
| `items.read` | List, query, get and find work items, list sub-items and activity |
| `items.create` | Create a work item |
| `items.update` | Update one work item, including workflow transitions |
| `comments.read` | List and get work item threads and list replies |
| `comments.create` | Add a work item comment or reply |

These actions place limits on the member's current rights. A write can return the
resulting record with its visible fields. The token cannot manage roles, start a
dashboard session or issue credentials. Other workspaces and operations outside
its selection return 403 `AUTH_FORBIDDEN`. The usual visibility, field and workflow
checks still apply. Losing membership removes the credentials permanently.

With the same Staff session, GET the collection for a 200 page of your tokens in
this workspace, newest first. Each row includes `lastUsedAt` (null until first
authentication) and up to five recent operations with their times and outcomes.
Valid attempts count even when access was denied. Use DELETE on
`personal-tokens/{id}` to revoke a token (204, or 404 `NOT_FOUND` for an unknown,
already revoked or someone else's token). Expired and revoked secrets receive
401 `AUTH_UNAUTHENTICATED` on the next protected request.

### Service accounts

Open **Members → Service accounts** in a workspace. To create one, select at least
one role at workspace, project or folder scope and at least one action from the
[personal token list](#personal-access-tokens). No role is selected by default.
The manager needs `membership.invite` in the workspace and `membership.assign_roles`
at every selected scope. The same delegation limits apply as for invitations.
An excessive assignment rejects the whole request with 403 `DELEGATION_EXCEEDED`.

```http
POST /api/v1/workspaces/0193f0a1-0000-7000-8000-000000000001/service-accounts

{"name":"Release tracker","actions":["items.read"],"expiresAt":"2031-01-01T00:00:00Z",
 "assignments":[{"scopeId":"0193f0a1-0000-7000-8000-000000000002","roleIds":["0193f0a1-0000-7000-8000-000000000003"]}]}
```

Save the bearer `secret` from the 201 reply immediately. The safe `token.id` also
identifies this member in role assignments. Adjust the roles there as needed.
Requests use the account's current roles and selected actions, including normal
field and workflow checks. The account has no sign-in provider, password recovery,
dashboard or ownership rights. Its address ending in `@service.invalid` is a label.

Managers with `membership.invite` can GET the collection (200, `page` and `limit`)
for last use and the latest five outcomes. DELETE `service-accounts/{id}` revokes
its only credential (204, or 404 for an unknown or already revoked credential).
Expired and revoked credentials return 401 on the next protected request. Revocation
keeps the member for attribution. Removing the member deletes its credential.
The audit trail records issuance, use and revocation under `service_account`.

### Incoming webhooks

Open an enabled [automation rule](#automation-rules) with the trigger
`{"kind":"webhook.received"}`. Under **Incoming webhook**, enter the key of
one work item and create a credential. You need `automation.manage` at the
rule, authority to delegate each of its grants and access to the item.
The item must be in the rule’s scope. Ordinary internal rules need no webhook.

The binding path is
`/api/v1/workspaces/{workspaceId}/automation-rules/{ruleId}/incoming`.
POST there as Staff with `{"itemId":"0193f0a1-0000-7000-8000-000000000003"}`
to create or replace the credential. Save the `secret` from the 201 response
now. The server keeps only its digest. Managers see `incomingBound` on the
rule. DELETE the binding to revoke it (204). Revocation or replacement also
stops any remaining actions from the former binding. Changing away from the
webhook trigger revokes the credential. Disabling the rule pauses acceptance.

Send the credential only in the Authorization header over HTTPS. Use a fresh
UUID for each event. The sender supplies no other fields or query parameters.

```http
POST /api/v1/workspaces/0193f0a1-0000-7000-8000-000000000001/automation-rules/0193f0a1-0000-7000-8000-000000000002/incoming/events
Authorization: Bearer gs_in_example
Content-Type: application/json

{"eventId":"bed7dc67-49b0-467a-8be2-cf60d944bb01"}
```

A 200 response contains `runId`. It confirms receipt. To check the result,
open the rule’s run history or GET `/api/v1/workspaces/{workspaceId}/automation-runs/{runId}`
as an authorized member. The run shows `incomingEventId`, the automation
identity and action results. Its `activityId` is a generated receipt ID.
The worker checks the current rule, binding, scope, grants and conditions before
each action. Repeating the same event UUID for the rule returns the original
run ID while the run exists, even after credential replacement.

Invalid JSON or extra fields return 400 `BAD_REQUEST`, an invalid UUID returns
400 `VALIDATION_FAILED`, and missing, forged or revoked credentials return
401 `AUTH_UNAUTHENTICATED`. A disabled rule or missing action grant returns
403 `AUTH_FORBIDDEN`.

### Outgoing webhooks

Open **Members → Outgoing webhooks** as a Staff member with `workspace.update`.
Under `/api/v1/workspaces/{workspaceId}`, POST to `webhooks` with the receiver URL
and one or more distinct event groups. For example, to follow Atlas entering
Ready to Test, use the project ID and the destination status ID from its workflow.

```http
POST /api/v1/workspaces/0193f0a1-0000-7000-8000-000000000001/webhooks

{"url":"https://receiver.example.test/events","groups":["transition"],
 "projectId":"0193f0a1-0000-7000-8000-000000000002",
 "statusId":"0193f0a1-0000-7000-8000-000000000003"}
```

Save the `id` and signing `secret` from the 201 reply. The subscriber can POST to
`webhooks/{id}/rotate` to replace the key immediately (200, also shown once).
The server encrypts the address and signing key with `OUTBOX_ENCRYPTION_KEY`.
An HTTP or HTTPS URL containing credentials, a query or a fragment returns
400 `INVALID_WEBHOOK_URL`. A status outside this workspace or supplied without
`transition` returns 400 `INVALID_WEBHOOK_STATUS`.

| Group | Change | Resource ID |
| --- | --- | --- |
| `work_item` | Work item activity, including creation and visible edits | Work item |
| `transition` | Status change, including a replacement | Work item |
| `approval` | Request, decision outcome, withdrawal or invalidation | Work item |
| `comment` | New or edited comment, thread change or removal | Comment |
| `project` | Creation or settings change | Project |
| `cycle` | Creation, edit, start, closure or deletion | Cycle |
| `page` | Creation, title or content edit, move or visibility change | Page |
| `membership` | Member joins or leaves | User |
| `time_entry` | Manual entry or timer created, edited or deleted | Time entry |
| `automation` | Run finishes, fails or skips | Run |

Omit `projectId` to include all visible projects and workspace membership.
A project filter excludes membership. The optional `statusId` filters only
transitions. Each matching change commits with its pending event. The subscriber
must still have workspace management authority and access to the resource.
Hidden field edits alone produce no event. Titles, comments, descriptions,
credentials and automation details stay out of event history.

GET `webhooks` for URL origins, filter IDs and enabled state. GET
`webhooks/{id}/events` for stable event IDs, group, resource, action, state and
time. Both return 200 with `items`, `total`, `page` and `limit`, newest first.
History counts only events both the subscriber and current reader may still
see. DELETE `webhooks/{id}` permanently disables the receiver and cancels
pending events (204). Removing the subscriber removes the subscription.
A missing subscription returns 404. A member without `workspace.update` gets 403.

#### Signing and retries

Use a public HTTPS endpoint on port 443. The worker checks the resolved IP at
connection time, ignores proxies and never follows redirects. HTTP, nonstandard
ports and private destinations appear as `blocked` attempts. Each request has a
five-second deadline. A matching event arrives as a JSON POST such as

```json
{
  "id": "0193f0a1-0000-7000-8000-000000000004",
  "workspaceId": "0193f0a1-0000-7000-8000-000000000001",
  "group": "transition",
  "resourceId": "0193f0a1-0000-7000-8000-000000000005",
  "projectId": "0193f0a1-0000-7000-8000-000000000002",
  "statusId": "0193f0a1-0000-7000-8000-000000000003",
  "action": "transitioned",
  "createdAt": "2031-01-01T12:00:00Z"
}
```

The project and status IDs are omitted when absent. Verify
`X-Grindstone-Signature` before parsing. Compute HMAC-SHA256 over the raw
request bytes using the issued secret exactly as text. Compare `sha256=`
followed by the lowercase hexadecimal digest with the header in constant time.
Keep the event `id` with the business effect so duplicate requests can return
success without repeating it. Rotation applies to the next attempt, including
a retry. A request already in flight can still arrive under the old key.

Return 2xx to acknowledge. A timeout, connection failure, HTTP 408, 429 or 5xx
retries after 10, 20, 40 and 80 seconds. Other responses end delivery. In
**Event history**, select **Refresh** to see progress. Each event includes
`attempts` oldest first with a distinct ID, start time, outcome, HTTP status
(zero without a response) and whether the delivery was manually requested.
Receiver bodies and headers stay private.

POST `webhooks/{id}/events/{eventId}/redeliver` without a body to queue the
same event again (204). A pending delivery returns 409 `WEBHOOK_PENDING`.
A disabled receiver or invisible event returns 404. The subscriber must still
be able to see the event when each attempt starts. If access has been lost,
delivery stops. Disabling a subscription cancels queued retries and leaves
completed history intact.

### Reading collections

```http
GET /api/v1/workspaces/0193f0a1-0000-7000-8000-000000000001/work-items?folderId=0193f0a1-0000-7000-8000-000000000004&query=review&limit=10
```

The 200 response contains `items`, `total`, `page`, `limit` and, when more work items
follow, `nextCursor`. The newest come first. Combine `projectId`, `folderId` and `listId`
to narrow results. A folder includes all its descendants. The total counts all matching
items visible now, including those before the cursor.

- For work items, Inbox, comment threads and activity, pass the returned `nextCursor`
  as the URL-encoded `cursor` parameter, keeping the filters unchanged. Stop when
  `nextCursor` is absent. Treat cursors as opaque. Reusing a work item cursor with
  different filters returns 400 `VALIDATION_FAILED` with a detail for `cursor`.
- For administration and configuration, use numbered pages. For example,
  `GET /api/v1/users?identity=staff&page=2&limit=10` and
  `GET …/workflows?page=2&limit=10` skip the first ten matches. These replies
  contain `items`, `total`, `page` and `limit`. The simple work item list still
  accepts numbered pages. Omit `page` when following a cursor, in which case
  the response reports the default page of 1.

## Authentication

Send the seeded email and password as JSON to `POST /api/v1/auth/login`.
Use `Authorization: Bearer <accessToken>` for `GET /api/v1/auth/me` and
`POST /api/v1/auth/logout`. Logout ends only that login. HTTP sets an
HttpOnly refresh cookie and clears it on logout. Use HTTPS in production.

Call `POST /api/v1/auth/refresh` with the cookie or a JSON `refreshToken`.
Replace the stored pair on success. Coordinate a single refresh across
tabs and requests. Replaying any earlier token, even in a concurrent retry,
revokes the entire login. Sign in again after losing a refresh response.
Each refresh restarts the sliding lifetime up to the absolute limit.

List devices with `GET /api/v1/auth/sessions`. Use `DELETE` on that path
to revoke all other devices, or append `/{id}` to revoke one device.
Administrators [see and end the sessions of others](#managing-identities-and-sessions).

Register with `POST /api/v1/auth/register`. New accounts get the Staff
identity and the `user` role. With `EMAIL_VERIFICATION_ENABLED` (the default) registration mails a
link to `WEB_APP_URL/verify-email?token=...` and login refuses the account
until the frontend posts that token to `/api/v1/auth/email/verify`.
`POST /api/v1/auth/email/resend` mails a new link and voids the earlier
ones; it answers 202 whether or not the address belongs to an unverified
account. Both endpoints work while verification is disabled. Links work
once and expire after `EMAIL_VERIFICATION_TTL` (24h).
[Admission](#admission) decides who may register.

`POST /api/v1/auth/password/forgot` answers 202 for any address and mails
a link to `WEB_APP_URL/reset-password?token=...` only when an account uses
it. The frontend posts that token with the new password to
`/api/v1/auth/password/reset`, which signs the account out everywhere and
verifies its email. Reset links work once, void earlier ones and expire
after `PASSWORD_RESET_TTL` (1h). Signed-in users change their password with
`POST /api/v1/auth/password/change` and their current one; other devices
are signed out and the account gets a notification mail.

Set `ACCESS_TOKEN_TTL` (15m), `REFRESH_TOKEN_TTL` (30d) and
`SESSION_ABSOLUTE_TTL` (90d) in whole seconds or larger units.
Each protected request checks Redis and the database. An unavailable
check returns `SERVICE_UNAVAILABLE`. Declare access on each RPC with
`(api.policy.v1.access)`. Undeclared operations deny access.

### General settings

An Administrator reads the installation policy with `GET /api/v1/settings/general`
(`settings:read`) and replaces it with `PUT` (`settings:update`). A fresh or
upgraded installation starts with these values.

```json
{"emailNotifications":true,"pushNotifications":true,"trashDays":30,"versionDays":90}
```

- The notification switches allow members to use configured email and browser push
  providers. They leave personal choices, the inbox, invitations, password recovery
  and verification mail alone. Workers check again before sending, including for
  daily digests. A delivery blocked at that check expires without sending.
- New workspaces copy `trashDays` and `versionDays` for Trash and unnamed page
  versions. Existing workspaces retain their own settings. Both values are
  whole days from 1 through 3650.
- Supply all four fields. A missing or invalid value returns 400
  `VALIDATION_FAILED` and leaves the policy intact. The audit event
  `settings.general_update` records only the four policy values in its details.

### Admission

An installation admits nobody before the first seed and by invitation only after
it, also after an upgrade. Administrators read and replace the policy with
`GET` and `PUT /api/v1/settings/admission`, which need `settings:read` and
`settings:update`:

```json
{"registrationMode": "approved_domains", "approvedDomains": ["example.com"], "localSignInEnabled": true}
```

| `registrationMode` | Visitors who register | Needs |
| --- | --- | --- |
| `invitation_only` | 403 `AUTH_REGISTRATION_CLOSED` | nothing |
| `open` | get an account | `MAIL_MODE=smtp` |
| `approved_domains` | get an account when the domain of their address is listed, else 403 `AUTH_EMAIL_DOMAIN_NOT_ALLOWED` | `MAIL_MODE=smtp` and `EMAIL_VERIFICATION_ENABLED` |

- A domain covers no subdomain. Add each one, up to 100. Case does not matter.
- A mode without what it needs answers 409 `REGISTRATION_MODE_UNAVAILABLE`. When a
  restart takes that away, the saved mode stays but visitors cannot register.
  A mail server that is down changes neither the mode nor the verification rule.
- `localSignInEnabled: false` refuses new sign-ins with a password, registration and
  password recovery with 403 `AUTH_LOCAL_SIGN_IN_DISABLED`. It needs another
  provider through which an active Administrator can sign in, else it answers 409
  `SIGN_IN_PROVIDER_REQUIRED`. No provider other than `local` exists yet.
- Sessions that exist keep working when local sign-in ends. Revoke them to end
  them sooner.

`GET /api/v1/auth/admission` tells visitors the mode in force, `closed` before the
seed, and whether passwords work. It does not name the domains.

### Public sharing

Members can publish [pages](#public-pages) and [boards and other saved views](#public-views) to readers without an account, and open [intake forms](#public-intake-forms) to
their requests. Whether that works at all is a decision for the
installation, which starts with it off, also after an upgrade. `GET` and `PUT /api/v1/settings/public-sharing` with `{"enabled": true}`
need `settings:read` and `settings:update`, and the audit trail records each change:

```json
{"enabled": false, "publicationCount": 3}
```

- Turning it on publishes nothing by itself. It opens the links again that members published before and did not withdraw. `publicationCount`
  says how many these are, so ask for it before. It can be too high by views whose filter names an option of a [field](#custom-fields) that is gone, whose links stay closed.
- Turning it off closes every public link for the next request and withdraws none. Links to files that readers got before end
  [by themselves](#attachments) within a minute.
- Members use what they published as before in both cases. The intake for people who signed in does not depend on it.

### Invitations

Without a mail server, in [`MAIL_MODE=local`](operations.md#without-a-mail-server), an Administrator admits a new
colleague by handing them a private invitation:

1. `POST /api/v1/invitations` with `{"email": "colleague@example.com"}` answers with the invitation and
   its `token`. The token is shown only this once, because the database keeps its digest alone.
2. The Administrator hands `WEB_APP_URL/accept-invitation#token=...` to the colleague. The part after
   `#` never reaches a server, so no access log holds the token.
3. The colleague chooses a name and password, which the page posts with the token to
   `POST /api/v1/auth/invitations/accept`. This creates a Staff user with the role `user`.

`GET /api/v1/invitations` lists invitations, the newest first, as `open`, `expired`, `accepted` or
`revoked`, and `DELETE /api/v1/invitations/{id}` revokes an open one. These operations need
`invitations:read`, `invitations:create` and `invitations:revoke`.

- An invitation works once and expires after `INVITATION_TTL` (7d). Another one for the same address
  revokes the earlier one. A token that no longer works answers 400 `AUTH_INVALID_TOKEN`.
- It never touches an existing account: issuing and accepting answer 409 `USER_EMAIL_TAKEN` when one
  uses the address.
- The email address stays unverified. In local mode invited users sign in all the same; other
  unverified accounts do not. After a change to `MAIL_MODE=smtp` with `EMAIL_VERIFICATION_ENABLED`, their next
  sign-in needs a verified address too, whether or not the mail server answers.
- With `MAIL_MODE=smtp`, issuing and accepting answer 409 `INVITATION_UNAVAILABLE`. Listing and
  revoking still work.

### Identities

A user holds the `administrator` identity, the `staff` identity or both, and a
session acts under one of them at a time. It can use the enabled identities of
the user that its sign-in provider permits. `local`, email and password, is the
only provider and permits both.

- With one identity available, signing in activates it.
- With two, `activeIdentity` is empty until the user
  [chooses](#choosing-and-switching). The profile,
  sessions, password change and logout work. Operations that need a permission
  answer 403 `AUTH_IDENTITY_REQUIRED`.
- With none, signing in answers 403 `AUTH_NO_IDENTITY`.

The replies of login, refresh and `GET /api/v1/auth/me` hold `activeIdentity`
and `availableIdentities`. The roles and permissions of the profile are those of
the active identity. `internal/biz/role.go` sets the identities each permission
works under: `workspaces:create` works under both, and all others need
`administrator`, so Staff cannot use them even when a role grants them.

Each protected request checks the identities again. When the active one is no
longer available, access tokens fail with 401 `AUTH_UNAUTHENTICATED`. A refresh
then activates the only identity left, or ends the session when there is none.

#### Choosing and switching

`POST /api/v1/auth/identity` with `{"identityType": "staff"}` or `"administrator"`
chooses the identity of the current session, and later switches it without
another sign-in. The reply holds a new access token and the profile under that
identity.

- A change voids every earlier access token of the session, so an old tab gets
  401 `AUTH_UNAUTHENTICATED` until it refreshes. It cannot switch back with its
  old token either. Selecting the active identity again voids nothing.
- The refresh token and its cookie stay valid, and a refresh keeps the choice.
- An identity that is not available answers 403 `AUTH_IDENTITY_UNAVAILABLE` and
  changes nothing.

#### Roles and identities

Assigning roles through `roleIds` also sets the identities:

- `admin` and roles with a grant that only an Administrator can use belong to
  `administrator`, other roles to `staff`. A role with `workspaces:create` alone
  therefore lets Staff create workspaces. The `user` role always belongs to
  `staff`, and to both while it has a grant only an Administrator can use.
- A custom role that gets its first grant of that kind or loses its last one takes its users
  along: their assignments move to `administrator` or to `staff`, by the rules below.
  Who loses `administrator` gets 401 on the next request and continues as Staff
  after a refresh. Who gains it can switch to it.
- Editing the grants of the `user` role changes no existing assignment, because it
  would make every registered user an Administrator. Those only an Administrator
  can use apply to users who are assigned the role afterwards through `roleIds`.
  `workspaces:create` applies to every holder at once.
- An assignment adds a missing identity but never enables a disabled one. A
  user left without an administrator role loses that identity, unless it is
  disabled, and a user left without any becomes Staff.
- Editing a role reactivates nobody: a holder whose identities are all disabled
  receives the new one disabled too.

`00008_user_identities.sql` applies the same rule to existing accounts, with
every grant of that time belonging to `administrator`. IDs,
passwords, roles and sessions stay. Undoing it removes the roles of disabled
identities, so a disabled Administrator does not regain them. The former schema
cannot disable an account, so users with both identities disabled can sign in
again, without those roles.

#### System health and recent audit events

An Administrator with `settings:read` can call `GET /api/v1/system-health` for
the application version, check time, PostgreSQL and Redis availability, active
consumer count and outbox totals. Pending includes queued jobs. Scheduled
counts those waiting for a future attempt. An absent consumer count means
the inspector could not check Redis. Zero means it found no active consumer.
The dashboard requests storage separately with `storage:read`.

With `audit:export`, `GET /api/v1/audit-events` returns the latest 25 events,
newest first. Each gives the time, action, outcome, actor ID and request ID.
IDs are empty when unknown. For older events use [audit exports](file-exports.md#installation-audit).
Staff cannot use either endpoint.

#### Background jobs

With an active Administrator identity and `settings:read`, `GET /api/v1/jobs`
lists 25 outbox and maintenance jobs per page, newest first. Use `page` from 1 and
optionally filter by `state` (`scheduled`, `pending`, `processing`, `completed`,
`failed`, `expired` or `cancelled`). Counts cover all retained jobs. Absent
states count as zero. Attempt results are safe codes, with the start time,
duration in milliseconds and a marker for the first manually retried attempt.
`previousAttempts` counts earlier attempts without individual results. The first
listed attempt is numbered one higher. Maintenance jobs appear when a worker
starts them. The queue controls their retries and neither manual action applies.

With `settings:update`, send `{"action":"cancel"}` or `{"action":"retry"}`
to `POST /api/v1/jobs/{id}` when `canCancel` or `canRetry` allows it.
The response gives the resulting state. The server checks eligibility again
on write. A stale or ineligible action returns 409 `JOB_CHANGED`.
See [background processing](operations.md#background-processing) for retention and eligibility.

#### Managing identities and sessions

An Administrator manages other users with these operations. A Staff session gets
403 `AUTH_FORBIDDEN` on each, one without a choice 403 `AUTH_IDENTITY_REQUIRED`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET /api/v1/users?identity=staff` | `users:read` | Lists the users who hold the identity, enabled or not. Combines with `search` |
| `PUT /api/v1/users/{id}/identities/{identityType}` with `{"enabled": false}` | `users:update` | Disables or enables an identity, and adds one the user lacks |
| `GET /api/v1/sessions?page=1&limit=20` | `sessions:read` | Lists the live sessions of all users with their `user`, the newest first, up to 100 per page |
| `DELETE /api/v1/users/{id}/sessions/{sessionId}` | `sessions:revoke` | Ends a session: its access and refresh tokens stop at once |

- Disabling an identity keeps its roles. Sessions that act under it get 401 on
  their next request, and a refresh moves them to the identity that is left.
  Enabling it again revives no earlier access token.
- Disabling `staff` pauses the running [timers](#time-on-work-items) of the user in all workspaces.
- Disabling both identities deactivates the account.
- An identity added this way has no roles, so it grants nothing yet.
- The owner of a workspace stays: deleting that user or disabling their `staff`
  identity answers 409 `WORKSPACE_OWNER_PROTECTED` and changes nothing until they
  [transfer the ownership](#ownership). Changing roles never takes the `staff`
  identity away, and the `administrator` identity of an owner can be disabled.

The last active Administrator stays. Deleting that user, taking the `admin` role,
disabling the identity or marking the address unverified answers 409
`USER_LAST_ADMINISTRATOR` and changes nothing, also when two requests arrive at
the same moment. An active Administrator holds the `admin` role under an enabled
`administrator` identity and can sign in: through an enabled provider that permits
the identity, and with a verified address while `EMAIL_VERIFICATION_ENABLED` is on.
In `MAIL_MODE=local` an invited user counts without one, as they can sign in there.
A custom role with every permission does not count.

A change that could remove an Administrator must go through `keepAdministrator` in
`internal/data/settings.go`, before its transaction locks anything else.
`lockSettings` there documents the order in which transactions lock rows.

### Preferences

`GET /api/v1/auth/me/preferences` answers how the caller likes the application to
look and to write dates. `PATCH` changes the given fields and leaves the others as
they are, so two devices can save different fields at the same moment. Both need a
session but no choice of an identity. Without a saved choice a field has its default:

| Field | Values, the default first |
| --- | --- |
| `theme` | `light`, `system`, `dark` |
| `accent` | `black`, `indigo`, `violet`, `blue`, `teal`, `green`, `orange`, `rose` |
| `density` | `standard`, `compact`, `comfortable` |
| `fontSize` | `medium`, `small`, `large` |
| `motion` | `system`, `reduced` |
| `sidebarAppearance` | `neutral`, `accent` |
| `language` | `""` (the device decides), `en`, `id` |
| `timeZone` | `""` (the device decides) or an IANA name such as `Asia/Jakarta` |
| `dateFormat` | `medium` (31 Dec 2026), `dmy` (31/12/2026), `mdy` (12/31/2026), `iso` (2026-12-31) |
| `timeFormat` | `24h`, `12h` |
| `firstWeekday` | `monday`, `saturday`, `sunday` |
| `singleKeyShortcuts` | `true`, `false` |

The defaults are in `internal/biz/preferences.go`. These settings and the
[navigation of a workspace](#navigation) are personal, so they leave no audit events.

### Workspaces

A workspace separates the members and information of one organization from those
of another. It has one owner, who is always a member, and an address (`slug`) such
as `atlas`.

| Operation | Who | Does |
| --- | --- | --- |
| `POST /api/v1/workspaces` with `{"name": "Atlas", "slug": "atlas", "ownerEmail": "owner@example.com"}` | `workspaces:create` | Creates a workspace with its owner as the first member |
| `GET /api/v1/workspaces` | Staff | Lists the workspaces the caller is a member of, by name |
| `GET /api/v1/workspaces/{workspaceId}` | Member | Shows a workspace |
| `PATCH /api/v1/workspaces/{workspaceId}` with `{"updatedAt": "<updatedAt>", "name": "Atlas", "slug": "atlas"}` | `workspace.update` | Changes the given fields, unless [somebody changed the workspace](#concurrent-edits) |
| `POST /api/v1/workspaces/{workspaceId}/transfer-ownership` with `{"successorId": "<user ID>"}` | Owner | [Makes another member the owner](#ownership) and returns the workspace |
| `GET /api/v1/workspace-addresses/{slug}` | Member | Finds a workspace by its current or a former address |
| `GET /api/v1/admin/workspaces` | `workspaces:read` | Lists every workspace with its owner, without content or members |

- An Administrator has to name the owner. For Staff, `ownerEmail` defaults to
  their own account. The owner needs an account with an enabled `staff` identity,
  otherwise the answer is 409 `WORKSPACE_OWNER_INELIGIBLE` and nothing is stored.
- To let Staff create workspaces, give them a role with `workspaces:create` as its
  only grant.
- Creating a workspace for somebody else gives no access to it. Members and the
  owner need a session under `staff`: under `administrator`, member operations
  answer 403 `AUTH_FORBIDDEN`, even to somebody who is also a member.
- To anyone who is not a member, a workspace answers 404 `NOT_FOUND`, like one that does
  not exist. A member without the [permission](#roles-of-a-workspace) gets 403
  `AUTH_FORBIDDEN`.
- An address has 2 to 40 lower-case letters, digits and single dashes between them.
  Names of pages and server routes answer 409 `WORKSPACE_SLUG_RESERVED`: add
  the first path segment of a new page or route to `reservedSlugs` in
  `internal/biz/workspace.go`.
- After a rename the former address keeps leading to the workspace, whose ID never
  changes. No other workspace can take it, so it answers 409 `WORKSPACE_SLUG_TAKEN`
  there. The workspace itself can return to it.

#### Concurrent edits

A change of a workspace has to say what it started from: `updatedAt` is the value of
the workspace as the client loaded it, sent back exactly as received. Every change,
a transfer of the ownership included, gives the workspace a later `updatedAt`. When
the two differ, somebody changed the workspace in between: the answer is 409
`WORKSPACE_CHANGED` and the first change stays. Load the workspace again before
another attempt. A request without `updatedAt` answers 400 `VALIDATION_FAILED`.

#### Members and invitations

Members with `membership.invite` invite Staff users, who then join under their own
account. One person can be a member of several workspaces.

| Operation | Who | Does |
| --- | --- | --- |
| `GET /api/v1/workspaces/{workspaceId}/members` | Member | Lists the members by name |
| `DELETE /api/v1/workspaces/{workspaceId}/members/{userId}` | `membership.remove` | Removes a member |
| `POST /api/v1/workspaces/{workspaceId}/leave` | Member | Ends the caller's own membership |
| `GET /api/v1/workspaces/{workspaceId}/invitations` | `membership.invite` | Lists the invitations, the newest first, as `open`, `expired`, `accepted` or `revoked`, with the roles they confer |
| `POST /api/v1/workspaces/{workspaceId}/invitations` with `{"email": "colleague@example.com", "assignments": [{"scopeId": "<scope ID>", "roleIds": ["<role ID>"]}]}` | `membership.invite`, and `membership.assign_roles` at each scope | Invites a person, without `assignments` as a member without roles |
| `DELETE /api/v1/workspaces/{workspaceId}/invitations/{invitationId}` | `membership.invite` | Withdraws an open invitation |
| `GET /api/v1/workspace-invitations` | Staff | Lists the open invitations the caller can accept |
| `POST /api/v1/workspace-invitations/{invitationId}/accept` | The invited user | Joins the workspace and returns it |

- No mail is sent, in any `MAIL_MODE`: invited users find the invitation after
  signing in. Somebody without an account first joins the installation, through
  [registration](#admission) or a [private invitation](#invitations).
- When an account has the address, only that account can accept, even after its
  address changes. Deleting the account deletes the invitation. Otherwise the
  invitation is for the address: a user who has it can accept once it is
  verified, or when their account came from a private invitation for that same
  address. Anyone else gets 404 `NOT_FOUND`. The answer to the issuer never tells
  whether there is an account.
- An invitation works once and expires after `INVITATION_TTL` (7d). Another one for
  the same workspace and address revokes the earlier one. The invited user gets
  409 `WORKSPACE_INVITATION_CLOSED` for one that no longer works.
- Inviting a member answers 409 `WORKSPACE_MEMBER_EXISTS`.
- Accepting confers exactly the [roles](#roles-of-a-workspace) the invitation names, as
  they are by then. Somebody who became a member in the meantime keeps the roles
  they have and receives none. The issuer may have lost their own rights since.
- Removing a member and leaving take effect on the next request, end every role
  of that person in the workspace and revoke the open invitations into it for them.
  Other memberships stay. Somebody who joins again starts without roles.
- The owner cannot leave or be removed: 409 `WORKSPACE_OWNER_PROTECTED`.

#### Ownership

A workspace has exactly one owner, whom no role makes or replaces, whatever it is
called. The ownership itself gives the owner only this:

- Transferring the ownership, and protection from being removed.
- Managing roles, and assigning any role in the scope of the whole workspace. An
  owner without roles assigns one to themselves this way. This ends at the
  workspace: where roles assigned at a project or folder decide, the owner hands
  out no more than they hold there, also when editing a role that is held there.

Everything else, such as renaming the workspace, inviting and removing members,
takes a [role](#roles-of-a-workspace) as it does for others.

- Only the owner can transfer the ownership. The successor is a member with an
  enabled `staff` identity, named by user ID. Anyone else, and the owner, answers 409
  `WORKSPACE_SUCCESSOR_INELIGIBLE`.
- The successor receives the preset role for owners in the whole workspace, and the
  former owner the one for members instead. Their other roles stay. When the
  workspace deleted its preset for owners, no role changes.
- The former owner stays a member and can then leave, be removed, be disabled or
  be deleted. Invitations they issued stay open.
- Of two transfers at the same moment one succeeds. The other gets 403
  `AUTH_FORBIDDEN`, because its caller is no longer the owner.

#### Navigation

`GET /api/v1/workspaces/{workspaceId}/navigation` answers how the caller arranged the
sidebar of that workspace, and `PATCH` changes the given fields. Every member has a
navigation of their own in each workspace, which ends with the membership.

| Field | Default | Rules |
| --- | --- | --- |
| `sidebarWidth` | `316` | 200 to 480 CSS pixels |
| `collapsed` | `false` | |
| `collapsedGroups`, `hiddenSections`, `sectionOrder` | `[]` | Up to 100 different names each, which the web application chooses: up to 64 letters, digits, `.`, `_`, `:` and `-` |
| `favorites` | `[]` | Up to 50 different `{"type": "destination", "id": "home"}`, in the order of the member. The other types are `project`, `folder`, `list` and `page`, with a UUID as the ID |
| `expandedBranches` | `[]` | The IDs of up to 500 different projects, folders and pages that are open in the sidebar |

- A list replaces the former one, and `[]` clears it.
- The destinations are `home`, `inbox`, `my-work`, `projects`, `timesheets`, `members`, `access` and `trash` for every member, `roles` for
  whoever may [read the roles](#roles-of-a-workspace), `workflows` for whoever may
  [read the workflows](#workflows), `work-item-settings` for whoever holds `work_item.configure`,
  `custom-fields` for whoever holds `field.manage`,
  `recurring-work-items` for whoever holds `recurring_work_item.manage` anywhere,
  and `settings` for whoever holds `workspace.update` in the whole workspace. Being the owner is not enough for `settings`.
- A project, folder, list or page can be a favorite of whoever can open it. A list follows the
  folder or project it is in, also after a move.
- Answers leave out favorites that the caller may not open now. They stay saved and
  return with the access. Saving one answers 400 `VALIDATION_FAILED` on
  `favorites`, exactly like one that does not exist.
- `expandedBranches` says nothing about access. The API keeps the IDs as they are, also
  those that no longer exist or never did.
- A new type of favorite adds its check to `Favorite.openTo` in
  `internal/biz/workspace_navigation.go`.

#### Roles of a workspace

Each workspace has its own roles, apart from [those of the installation](#roles-and-identities).
Neither kind can be assigned as the other, and equal names mean nothing.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET /api/v1/workspaces/{workspaceId}/permissions` | Member | Lists what roles can grant |
| `GET /api/v1/workspaces/{workspaceId}/roles`, `GET …/roles/{roleId}` | `workspace.manage_roles` or `membership.invite` in the whole workspace, or `membership.assign_roles` at any scope | Shows the roles by name |
| `POST …/roles` with `{"name": "Developer", "grants": [{"permission": "membership.invite", "condition": "ALL", "target": ""}]}` | `workspace.manage_roles` | Adds a role |
| `POST …/roles/{roleId}/duplicate` with `{"name": "QA"}` | `workspace.manage_roles` | Copies a role |
| `PATCH …/roles/{roleId}` with `{"updatedAt": "<updatedAt>", "name": "Engineer"}` | `workspace.manage_roles` | Changes the given fields for everyone who holds the role |
| `DELETE …/roles/{roleId}` | `workspace.manage_roles` | Deletes a role that nobody holds and no open invitation names, otherwise 409 `ROLE_IN_USE` |
| `GET …/scopes/{scopeId}/assignments` | `membership.assign_roles` at the scope | Lists who holds roles there |
| `PUT …/scopes/{scopeId}/assignments/{userId}` with `{"roleIds": ["<role ID>"], "expectedRoleIds": []}` | `membership.assign_roles` at the scope | Replaces the roles of a member there |
| `GET …/members/{userId}/effective-permissions?resourceKind=project&resourceId=<ID>` | `membership.assign_roles` at the resource, or oneself | Shows what a member may do with a resource, and which roles decide |
| `POST …/members/{userId}/effective-permissions` with `{"resourceKind": "project", "resourceId": "<ID>", "proposed": {"scopeId": "<scope ID>", "roleIds": []}}` | The same, and `membership.assign_roles` at the proposed scope | Shows it for roles that a member does not hold yet. It stores nothing and fails as the change itself would |

- A new workspace starts with the presets Owner, Admin, Member and Guest and
  assigns Owner to its owner. They are ordinary roles that can be edited, renamed
  and deleted. `make db-seed` adds them once to workspaces from before they
  existed, and never changes a workspace that received them.
- A scope is the whole workspace, a project or a folder. That of the whole workspace has
  the ID of the workspace. The nearest scope where a member holds roles decides
  alone, with the grants of all roles there. A role without grants therefore denies.
  Above a [private project](#projects) or a restricted folder nothing counts.
- A grant has a condition, `ALL`, `CREATED_BY_ME` or `ASSIGNED_TO_ME`, and may name one
  target, such as a field. A permission with `"available": false` belongs to an action
  that does not exist yet: a role that has it keeps it, and adding it answers 409
  `PERMISSION_UNAVAILABLE`. `work_item.transition` names a [transition](#workflows), and adding
  one that no workflow of the workspace has answers 400 `VALIDATION_FAILED` on `grants`.
- Nobody hands out more than they hold. When a change would give anyone, in any
  scope, a grant that neither they nor the caller hold there, it answers 403
  `DELEGATION_EXCEEDED` and changes nothing. The owner is exempt only
  [within the whole workspace](#ownership). That includes editing a role that others
  hold, removing roles that kept a member from inheriting more, and inviting. An open
  invitation counts as somebody who holds its roles already.
- A project or folder where the caller has no permission at all answers 404
  `NOT_FOUND`, like an unknown one.
- `updatedAt` and `expectedRoleIds` say what a change started from. When somebody else
  was faster, the answer is 409 `ROLE_CHANGED` or `ASSIGNMENTS_CHANGED`.

A new operation on a workspace declares `staff: true` as its access and
checks the rest itself. Start reads at `memberWorkspaces` in
`internal/data/workspace.go` and changes at `lockWorkspaceFor` in
`internal/biz/workspace.go`, with a permission from
`internal/biz/workspace_permission.go`. It locks the caller before the workspace,
so that disabling them takes effect wholly before the change or after it. Name any
other user whose membership or roles change, and it locks them in the same step.
Decisions read the database each time, so a change of roles counts on the next
request. Do not cache them.

#### Projects

A project groups work within one workspace. It starts with one list and is a scope
where [roles](#roles-of-a-workspace) can be assigned, which is what membership of a
project means. The paths below follow `/api/v1/workspaces/{workspaceId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/projects?archived=false` | Member | Lists the projects that the caller reaches, by name |
| `POST …/projects` with `{"name": "Atlas", "identifier": "ATL"}` | `project.create` in the whole workspace, and `membership.assign_roles` there for a private one | Creates a project with the list General |
| `GET …/projects/{projectId}` | Reaching it | Shows a project |
| `GET …/project-addresses/{identifier}` | Reaching it, or a permission for its [intake](#intake) | Finds a project by its current or a former identifier, in any case |
| `PATCH …/projects/{projectId}` with `{"updatedAt": "<updatedAt>", "name": "Atlas"}` | `project.update` in the project, and `membership.assign_roles` there for `visibility` | Changes the given fields |

- Somebody reaches a project when they may view all folders, pages or work items in it.
  For everybody else, the owner of the workspace included, it is in no list or count and answers
  404 `NOT_FOUND`, like an unknown one. `Decision.Reaches` in `internal/biz/access.go`
  is the only place that decides this.
- `permissions` names what the caller may do in the project without a condition.
- `POST …/projects/{projectId}/archive` and `/unarchive` with `{"updatedAt": "<updatedAt>"}` set a project
  aside and end that. Both need `project.update` in the project. An archived project stays readable and
  never expires. Every change in it answers 409 `PROJECT_ARCHIVED`, except a deletion and an assignment of
  roles. `Project.requireActive` in `internal/biz/project.go` is the check for a new operation.
- An identifier has 2 to 10 capital letters and digits and starts with a letter. One that
  another project of the workspace has or had answers 409 `PROJECT_IDENTIFIER_TAKEN`.
  Another workspace can use the same.
- `visibility` is `workspace` or `private`. In a private project only roles assigned in it
  count. Whoever creates one or makes one private keeps the roles that decided for them
  so far, as an assignment in the project. Opening it lets everybody inherit again,
  so it answers 403 `DELEGATION_EXCEEDED` when somebody would receive more than the
  caller holds there. Only permissions that mean something in a project or its folders
  count, so `workspace.manage_roles` does not keep an Admin from opening what they closed.
- `timeTracking` lets people [record time](#time-on-work-items) in the project. A new project does not.
- `leadId` and `defaultAssigneeId` name members with an enabled `staff` identity who reach
  the project, or are empty. Anybody else answers 400 `VALIDATION_FAILED`. They give no
  authority. They are checked when they change and when the visibility does.
  Leaving the workspace clears them.
- `workflowId` is the default [workflow](#workflows) of the project, empty for none. Anything but a
  workflow of the workspace answers 400 `VALIDATION_FAILED`.
- `features` lists every feature once, in the order of the project. A feature can be
  ordered and enabled before it is `available`. `internal/biz/project_feature.go` says which are.
- `updatedAt` says what an edit started from, as for [a workspace](#concurrent-edits). The
  conflict is 409 `PROJECT_CHANGED`.

#### Folders and lists

A project arranges its lists in folders of any depth. The paths follow
`/api/v1/workspaces/{workspaceId}`. Those of lists work like those of folders, with
`list` in the place of `folder`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/tree` | Member | Shows every project, folder and list that the caller finds, with the number of lists in each, and their [pages](#pages) |
| `GET …/projects/{projectId}/lists` | Reaching the project | Lists the lists that the caller sees at any depth, in the order of the tree |
| `POST …/projects/{projectId}/folders` with `{"name": "Design", "parentId": "<folder ID>"}` | `folder.create` at the parent | Creates a folder, last among its neighbors. Without `parentId` it is at the root |
| `GET …/folders/{folderId}` | Reaching it | Shows a folder with its ancestors |
| `PATCH …/folders/{folderId}` with `{"updatedAt": "<updatedAt>", "name": "Design"}` | `folder.update` at it | Changes the given fields |
| `POST …/folders/{folderId}/move` with `{"updatedAt": "<updatedAt>", "parentId": "", "beforeId": "<ID>"}` | `folder.update` at it and at the parent it leaves, `folder.create` at another parent | Moves it. An empty `parentId` is the root, and without `beforeId` it becomes the last |
| `PUT …/folders/{folderId}/restriction` with `{"updatedAt": "<updatedAt>", "restricted": true}` | `membership.assign_roles` at it | Restricts it, or lets people inherit there again |

- A folder is a [scope](#roles-of-a-workspace). A list belongs to the folder or project it is in, so
  whoever reaches that sees the list, and permissions on the list are those there.
- A list has a `workflowId`, which is empty while it uses the default [workflow](#workflows) of its project. A folder
  has none. Creating a list with one needs `list.update` at the parent as well.
- What only leads to something that the caller reaches is a path: `pathOnly` is true, and
  the answer gives its ID, kind and place alone. Its own address answers 404 `NOT_FOUND`. A project whose
  [intake](#intake) alone the caller may use is a path too, with its name and what the intake needs.
- A move keeps every ID and the roles assigned in the folder and below. Inherited access
  follows the new place on the next request.
- In a restricted folder and below it, only roles assigned there count. Restricting and
  opening it follow the rules for the `visibility` of [a project](#projects): whoever restricts it
  keeps their roles, and opening it can answer 403 `DELEGATION_EXCEEDED`. A folder that is as
  asked already stays unchanged, `updatedAt` included. To share one folder,
  [assign a role](#roles-of-a-workspace) at it, or name it in an invitation.
- A parent has to be a folder that the caller reaches, or the request answers 400
  `VALIDATION_FAILED` on `parentId`. One in another project answers 409
  `MOVE_OUTSIDE_PROJECT`, and the folder itself or one below it 409 `MOVE_INTO_DESCENDANT`.
- `updatedAt` says what an edit, move or restriction started from. The conflict is 409 `TREE_CHANGED`,
  also for a `beforeId` that the caller does not see at the destination. A move
  changes `updatedAt` of what moved, not of its neighbors.

#### Pages

A page lies directly in a project or folder, or below another page, at any depth. Its ID never changes, so a link keeps working after a
move. The paths follow `/api/v1/workspaces/{workspaceId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/pages?query=plan` | Member | Finds pages by a part of their title or of the [text on them](#writing-on-pages), in the order of the titles. The text is a few seconds behind |
| `POST …/pages` with `{"title": "Plan", "parentKind": "folder", "parentId": "<ID>"}` | `page.view` and `page.create` at the parent | Creates a page that the caller owns, last among its neighbors. `parentKind` is `project`, `folder` or `page`. With `"visibility": "private"` nobody else ever sees it, and with a `templateId` it starts as a copy of a [template](#page-templates) |
| `GET …/pages/{pageId}` | `page.view` | Shows a page with its ancestors and with what the caller may do in `permissions` |
| `GET …/pages/{pageId}/mentionable-members?query=ada` | `page.comment` or `page.edit` | Lists the members who can view the page now, by name: those whom its text and comments can mention, and to whom a comment there can be assigned. `query` is a part of the name or address |
| `PATCH …/pages/{pageId}` with `{"updatedAt": "<updatedAt>", "title": "Plan"}` | `page.edit` | Changes the given fields |
| `POST …/pages/{pageId}/move` with `{"updatedAt": "<updatedAt>", "parentKind": "page", "parentId": "<ID>", "beforeId": "<ID>"}` | `page.edit` on it, `page.view` and `page.create` at another parent | Moves it with everything below, also to another project. Without `beforeId` it becomes the last |
| `GET …/pages/{pageId}/sharing` | `page.share` | Shows who can open it |
| `PUT …/pages/{pageId}/sharing` with `{"updatedAt": "<updatedAt>", "visibility": "restricted", "people": [{"id": "<user ID>", "permissions": ["page.edit"]}]}` | `page.share` | Chooses who can open it |
| `DELETE …/pages/{pageId}` | `page.delete` on it and each page below | Moves it to the [Trash](#trash) with everything below |
| `GET …/recent-pages`, `PUT …/recent-pages/{pageId}` | Member, `page.view` | Lists the pages that the caller opened, the latest first, and remembers one. Nobody else sees them |

| `visibility` | Who can open the page |
| --- | --- |
| `inherited` | Whoever can open the page above it, when that or one further up is private or restricted. Otherwise whoever holds `page.view` in the folder or project |
| `private` | The owner alone. No role helps, nor does being the owner of the workspace |
| `restricted` | The owner and the members in `people`, whatever roles they or others hold |

- `page.view`, `page.create`, `page.comment`, `page.edit`, `page.share` and `page.delete` are separate, in a role as well as for a person
  selected in `people`. Everybody selected may view the page, and whoever may edit it may also add pages below. The owner may do everything with
  a page that they can open. [Publishing](#public-pages) has a permission of its own, `page.publish`, which only roles give: `permissions` does not list it, `people` cannot have
  it, and an owner needs it as well.
- A page that the caller may not view answers 404 `NOT_FOUND`, like an unknown one. A page that they may view without the permission they
  need answers 403 `AUTH_FORBIDDEN`.
- The nearest page that is private or restricted decides alone, for itself and everything below that inherits, whoever wrote it. A page below
  can choose another audience, also a wider one. Its readers see a hidden page above as a path: `pathOnly` is true, without a title.
- A person selected needs no role where the page lies. The project and the folders above are paths for them then. They have to be a member with
  an enabled `staff` identity, and the end of the membership ends the selection.
- A move keeps the `visibility` of the page and the people selected for it. A page that inherits follows what is above it at the new place. When
  others can view it there, or not all who could, the move needs `page.share` as well. The reason can be a private or restricted page, a restricted
  folder, other roles or another project. Between places with the same readers `page.edit` is enough, unless a private or
  restricted page decides at one of them and gives somebody other rights.
- A move by somebody else that would take the view of a page from its owner, or that of a page below from theirs, answers 409
  `PAGE_OWNER_EXCLUDED`. Select them for the restricted page there first, or give them a role in the folder.
- Nobody hands out more than they hold on the page: 403 `DELEGATION_EXCEEDED`. This also counts what members get back from their roles when a page
  inherits again. Only the owner can make a page private. Somebody else who restricts it and is not in `people` keeps what they hold.
- A parent that the caller cannot open answers 400 `VALIDATION_FAILED` on `parentId`, and the page itself or one below it 409
  `MOVE_INTO_DESCENDANT`. Pages have an order of their own beside folders and lists, which `beforeId` cannot name.
- `updatedAt` says what an edit, move or share started from. The conflict is 409 `PAGE_CHANGED`, also for a `beforeId` that the caller does
  not see at the destination. A change leaves `updatedAt` of the pages around and below alone.
- The audit trail names a page by its ID only, because its readers may not know the title.

`RequirePage` in `internal/biz/page.go` says what somebody may do on a page now, by the rules of `DecideOnPage`. Everything that shows or changes a page, or
something that belongs to one, asks there. A list, count or search starts at `VisiblePages` in `internal/data/page.go`, which repeats these
rules in SQL. `settleBranch` there keeps the project, the scope and the audience of a branch up to date.

#### Writing on pages

`GET …/pages/{pageId}/content` reads what is on a page for whoever holds `page.view`: `content` in the JSON form of the
[Tiptap](https://tiptap.dev) editor, `text` with one line for each block, and the `revision`. Every stored edit adds one to the revision,
and a page that nobody wrote on has 0. Edits do not change `updatedAt`, on which changes of the title build. They are not in the audit trail.

People write through a WebSocket at `GET …/pages/{pageId}/live`, one for each open page. Several can write at once and offline. The content is a
[Yjs](https://docs.yjs.dev) document with the root `default`, as Tiptap's Collaboration extension uses it.

**Messages.** Each is one binary frame: a type as a variable-length integer, then the content. The types and encodings are those of
y-websocket with Yjs updates in format V1, and the authentication and acknowledgement of Hocuspocus without its document name.

| Type | Message | Direction | Content |
| --- | --- | --- | --- |
| 0 | Sync | both | y-protocols sync step 1 (0), step 2 (1) or update (2) |
| 1 | Awareness | both | y-protocols awareness update |
| 2 | Authentication | to the server | 0 and the access token |
| 2 | Authentication | to the client | 2 and `read-write` or `readonly` |
| 8 | Status | to the client | 1 for a stored edit. 0 and a reason as a string for a refused one |

1. The client sends its access token within 5 seconds and before anything else. The token belongs there only, never in the address.
2. The server answers with the scope. It asks an editor for what it lacks with step 1.
3. The client sends its own step 1 and its awareness state, and gets step 2 with what it lacks.
4. An editor answers the step 1 of the server with step 2, and only then sends updates. It computes that before it applies anything that the server
   sent later, such as its step 2: a Yjs document forgets the text in a block that is gone, and the server could no longer
   [recover](#page-versions) it.
5. The server answers each step 2 and update of the client with one status, in the order in which they came.

**Saved or not.** An edit counts as unsaved until its status 1, which means that PostgreSQL has committed it. When a connection ends, treat edits
without a status as unsaved. The next step 2 carries them again, and one that is stored already changes nothing.

**Refused.** After a status 0 the server refuses every update until it gets a step 2 with everything it lacks. Compute that from the vector of its
last step 1. The document of the client keeps what was refused.

| Reason | Meaning | What a client does |
| --- | --- | --- |
| `READ_ONLY` | The user may not edit the page now, or its project is archived | Shows it as unsaved. A new scope follows, and with `read-write` a step 1 |
| `RESYNC` | The server lacks an earlier edit | Sends step 2, at the latest when the server asks for it |
| `INVALID_CONTENT` | The page would have something that the editor does not know | Says that it cannot be saved. Undo it and send step 2, or load the page again |
| `PAGE_TOO_LARGE` | The page would take more than `PAGE_MAX_SIZE_KB` | Says so. Sends step 2 after the user deleted something |
| `CLIENT_ID_TAKEN` | The Yjs client ID belongs to another author of the page | Copies what is unsaved into a document of its own |

- The server sends the scope again whenever it changes. Make the editor read-only with `readonly`.
- Send a new access token on the open connection before the former one expires. The answer is the scope. The token has to belong to the same session
  and identity.
- An awareness state keeps its `cursor` only. The server adds `user` with the `id`, `name` and `color` of the session, so nobody can pose as another.
  There are no profile pictures. Raise the clock of the own state after a reconnect, or the others ignore it. Readers take part too.
- A client ID belongs for good to whoever wrote under it first on a page. Yjs would take the edits of a second one for repeats and drop them.
- `biz.pageNodes` and `biz.pageMarks` list the nodes, marks and attributes that a page can have. An extension of the editor needs an entry there first,
  and one in `kinds` of the [page editor tests](development.md#page-editor-tests).
- Join the keystrokes of about 50 ms into one update. Each is a transaction.

| Close code | Meaning | What a client does |
| --- | --- | --- |
| 4400 | A message has no meaning, or an update cannot be read or has new content of more than 100 Yjs client IDs | Nothing: this is a mistake in the client |
| 4401 | No valid access token in time, it expired, or it belongs to another session or identity | Refresh the token and connect again |
| 4403 | The session ended, changed its identity, or lost the account | Connect again only with a token issued afterwards |
| 4404 | The user may not view the page, it is in the Trash, or there is none | Close the page |
| 4408 | The client reads too slowly | Connect again |
| 4409 | Another user holds the Yjs client ID of an awareness state | Connect again with a new document |
| 4429 | The user has 20 pages open on this replica, or the connection sent more than `PAGE_MESSAGE_LIMIT` | Connect again after a minute. What is unsaved goes with the next step 2 |
| 4503 | The server stops, or cannot reach the database | Connect again after a growing, random delay |
| 1009 | A message is longer than `PAGE_MAX_SIZE_KB` and 64 KiB, or than 16 KiB before the authentication | Says that the edit is too large |

**Storage.** `page_updates` holds numbered updates and `page_documents` a snapshot of the earlier ones. The rights and the session are checked in the
transaction that stores an edit, so a revocation that is committed stops every later one, even when Redis is down. An edit waits for each change of the
workspace that asked before, so people who write without a pause cannot put a revocation off. Nobody gets an edit before it is
committed. Other replicas learn from `live:changes` that a page has a new revision and read it from PostgreSQL. Every 5 seconds a replica compares its open
pages with the database, for lost announcements and expired sessions. `live:presence` carries participants, which nothing stores.

`biz.PageContents` is how the rest of the application gets at the content. `Read` returns it at one revision. `Write` makes another content current as one
more change, which open editors receive. It leaves the blocks at the top alone that stay the same. When it removes others, it keeps the document from before
in `page_replacements`, with which `internal/biz/page_recovery.go` brings back what somebody still writes there. `internal/document` is the only
package that knows the Yjs library, `github.com/Deln0r/ygo`. Run `make -C prototypes/collaboration compare` before you upgrade it. This edits 1,000
random pages in Yjs and fails when the library, set up as `internal/document` does, shows another content. It takes about a minute and needs Node.js and pnpm.

#### What a page can hold

The nodes have the names and attributes of Tiptap 3.35.3 where it has them. A client sends no attribute that is null.

| Node | Holds | Attributes |
| --- | --- | --- |
| `paragraph`, `heading` | inline nodes | `heading`: `level` 1–6 |
| `bulletList`, `orderedList` | `listItem`, which holds blocks | `orderedList`: `start`, `type` |
| `taskList` | `taskItem`, which holds blocks | `taskItem`: `checked`, a boolean |
| `table` | `tableRow` with `tableHeader` and `tableCell`, which hold blocks | Of a cell: `colspan` and `rowspan` 1–1000, `colwidth` as a list of 0–10000, `align` as `left`, `center` or `right` |
| `details` | `detailsSummary` with text and `detailsContent` with blocks | `open`, a boolean |
| `callout` | blocks | `kind`: `info`, `success`, `warning` or `danger` |
| `blockquote`, `horizontalRule` | blocks, nothing | |
| `codeBlock` | text without marks | `language` |
| `diagram` | text without marks: the source that the browser draws | |
| `image`, `video` | nothing | `attachmentId`, `alt`, `width` in pixels 1–10000 |
| `file` | nothing | `attachmentId` |
| `mention`, inline | nothing | `id` of a user, `mentionSuggestionChar`: `@` |
| `pageReference`, `workItemReference`, inline | nothing | `id` |

- An ID is a UUID in lower case. There is no attribute for a name, a title or an address: it would grow stale, and tell readers what they may not
  know. A `mention` with a `label` and an `image` with a `src` are refused as `INVALID_CONTENT`.
- `GET …/pages/{pageId}/references` names what the content refers to, for whoever holds `page.view`. Each entry has a `kind` (`user`, `page`,
  `work_item` or `attachment`), the `id` and `available`. What the caller may see now also has its present `name`, a work item its `key` and a file its
  `contentType` and `sizeBytes`. Everything else is only not available, and an ID that nothing has looks the same.
- A page or work item is available to whoever may view it. A person is while they can open the page, as in the
  [texts of work items](#text-with-mentions-and-files). A file is when it belongs to the page, so the ID of a file elsewhere leads nowhere.
- No reference gives access to anything. Read the references again after `pages`, work item and `refresh` messages of the [live updates](#live-updates).
- `text` has `@…` for a mention, `…` for a page or work item and the `alt` of an image or video.

Files of a page follow the rules of the [attachments](#attachments) of a work item, under `…/pages/{pageId}/attachments`. Seeing them needs
`page.view`. Adding one needs `page.edit` or, for the [discussion](#discussions-of-pages), `page.comment`, and `attachment.create` as well while the roles decide
about the page. The audience of a private or restricted page replaces the roles, so there the first is enough. A page has up to
200 files. Those of people who may not edit it now can be at most 100 of them, all together, so there is always room for whoever writes the page. Beyond either limit adding
fails with 409 `ATTACHMENT_LIMIT`. A file that is removed from the text stays with the page until its purge, because an
undo or an earlier version can bring it back.

`resolvePageReferences` in `internal/biz/page_references.go` is the only way from an ID on a page to a name.

#### Public pages

Whoever may, publishes one page to everybody who has its link. Both gates have to be open for each request: [public sharing](#public-sharing) in the
installation, and the publication of this page.

| Operation | Permission | Does |
| --- | --- | --- |
| `POST …/pages/{pageId}/publish` | `page.view` and `page.publish` | Publishes the page and shows it. A page whose link works keeps it. Answers 409 `PUBLIC_SHARING_DISABLED` while the installation lets nobody in |
| `POST …/pages/{pageId}/withdraw` | `page.view` and `page.publish`, or being its owner | Ends the link for good, also while public sharing is off and in an archived project |
| `GET …/pages/{pageId}/publications` | `page.view` | Lists who published and withdrew it and when, the latest first, for the last 100 publications |
| `POST /api/v1/public/pages/read` with `{"token": "<token>"}` | None | Shows the page: `title`, `content` and `attachments` |
| `POST /api/v1/public/pages/download-link` with `{"token": "<token>", "attachmentId": "<ID>"}` | None | Answers with a link to a file, like that of an [attachment](#attachments) |

Every view of a page tells its members in `publication` who else can read it: `isPublished`, `publishedBy`, `publishedAt`, `isSharingEnabled`, and in
`isOpen` whether the link lets readers in now. `canPublish` and `canWithdraw` are the rights of the caller. Whoever can withdraw also gets the `token`.
Publishing and withdrawing are [live updates](#live-updates) of the page. A change of public sharing is none, so read the page again before you rely on `isOpen`.

Who may publish:

- `page.publish` counts where the page lies, and the presets Owner and Admin have it. No other right on a page includes it, and neither does
  being its owner.
- Where a private or restricted page decides who may open a page, only the owner of that page can publish, with `page.publish` as well. Somebody
  selected there holds what the owner gave them, which is never this. Whoever wrote a page below may not either, because the audience is not theirs.
- To withdraw only takes readers away, so the owner of the page and that of the deciding page need no permission for it.

What closes a link besides a withdrawal:

- A page in the Trash, also with its project or folder, is closed. A restoration opens it again with the same link, and a purge deletes the publication and its history.
- When somebody makes the page, or one above it, private or restricted, the link is closed unless the owner of the page that decides
  published it under this audience. A choice to keep a page to some people counts more than an earlier one to show it to everybody. `isPublished`
  stays true and `isOpen` is false. The link works again if the page returns to roles or to that audience, and publishing it again withdraws the old
  link and makes a new one.
- When the project becomes private, or the folder of the page or one above it restricted, the link is closed for the same reason, whatever the audience of the page is. It stays open
  if that project or folder decided at the publication already: whoever published the page there meant it. The link works again without the restriction. A page that was published
  before the server recorded this place, and that is in a private or restricted one now, has to be published again.
- A move closes nothing by itself, to another folder or project neither: the link belongs to the page. Below a private or restricted page, or into a private project or restricted
  folder, the previous rules apply.
- A private or restricted page is closed once its owner is no longer a member, because there might be nobody left who could withdraw it.
- An archived project stays readable, and so do its public pages. Nobody can publish there.
- A publisher who loses the permission, leaves or has their account deleted leaves the publication as it is. `publishedBy` is absent then.
- Workspaces cannot be deleted. The rows would go with one.

What readers get:

- The title and what is on the page at that moment, so every later edit is public at once. Nothing tells them about ancestors, neighbors, pages below,
  comments, passages, versions, authors, the workspace or the project.
- `mention`, `pageReference` and `workItemReference` have no `id`, whatever they lead to, also to another public page. Show them as not
  available. That a reference stands there is all that a reader learns.
- `attachments` are the files that the content shows now and that belong to the page. A file that was added for the discussion or is gone from the
  text is no part of it: its nodes have no `attachmentId`, and asking for it answers 404.
- What stays readable is what the authors wrote themselves: text, names of files, the `alt` of images and the addresses of links, which can name the workspace.
  The `id` of a shown file is that of the attachment. It gives access to nothing and tells when somebody added the file. The address of a download has the
  internal name of the file in the storage in the same way.
- Every refusal is the same 404 `NOT_FOUND`: a token that nobody issued, a withdrawn or closed page, public sharing that is off, and a file that the page
  does not show. All replies have `Cache-Control: no-store` and `X-Robots-Tag: noindex`.
- A download link is made for each request after both gates were checked, and takes requests for 60 seconds at most. One that a reader has already keeps working for that long
  after a withdrawal.
- Each address can open `PUBLIC_THROTTLE_READ` pages, 120 in a minute, and as many files.

The token is 32 random bytes. The server keeps it as it is, unlike those of invitations and mails, so that a publisher can copy the link again. A digest
would force them to make a new link and break the one that they sent. Whoever can read the token in the database finds the page there too. It leaves the row with the
withdrawal, so no former link can ever work again. It travels in the body of requests and not in an address, because addresses end up in logs. Keep it out of those
of a client as well.

`internal/biz/publication.go` is the mechanism for everything that can be published. `requirePublic` there checks both gates in the snapshot from which the
reader gets their answer, and `publishedKinds` in `internal/data/publication.go` says when a link still leads to something. The comment on `PublicationKind` lists
what another kind of resource needs.

#### Discussions of pages

A page has the [discussion](#comments) of a work item, with [follow-ups](#follow-up-of-a-comment), under `/api/v1/workspaces/{workspaceId}/pages/{pageId}`: the same
operations, bodies, replies and conflicts, from `GET …/comment-threads` to `POST …/comments/{commentId}/work-items`. These differ:

- Everything needs `page.view`. Taking part, reacting and assigning need `page.comment`, where a work item asks for `comment.create`.
- Moderating means to change or delete what others wrote, to pin, and to resolve the threads of others. While the roles decide about the page it needs `comment.moderate` there, and
  on a private or restricted page `page.delete`. The owner of the page always may.
- A page has no history, and its discussion leaves `updatedAt` alone. Only 409 `PROJECT_ARCHIVED` closes it.
- A work item from a comment names a `sourcePage` with `id`, `title` and `comment` instead of a `sourceComment`, for whoever may view the page now.

**Selected text.** `POST …/comments` with `"passage": {"start": "<Base64>", "end": "<Base64>"}` starts a thread about a selection. Each end is a position in the Yjs document of the
page: the bytes of `Y.encodeRelativePosition`, in standard Base64. With y-prosemirror that is
`Y.encodeRelativePosition(absolutePositionToRelativePosition(selection.from, fragment, mapping))`, and the same for `selection.to`. Create it only once the text is
[saved](#writing-on-pages): 400 `VALIDATION_FAILED` on `passage` tells that the stored page has no text between the two.

| Of `passage` in a thread | Meaning |
| --- | --- |
| `quote` | The first 1000 characters of what was selected. It stays whatever becomes of the page |
| `place` | Where the text is now. Absent once it is gone |
| `place.revision`, `place.from`, `place.to` | Positions in the `content` of that revision, as ProseMirror counts them |
| `place.start`, `place.end` | The same as relative positions, for an open editor. They follow the text without another request |
| `place.text` | The first 1000 characters of the passage as it is now |

- A passage follows its text through edits before, inside and after it, by everybody and after a restart. Text beside it stays outside. When a part is deleted, the rest is the passage.
- Yjs loses a position when an editor writes a block anew, which it does to split a paragraph, and when an earlier version comes back. Then the passage is
  where its words stand with the same 32 characters before or after them, and with the same nearest word on the other side. Spaces and the ends of blocks do not count. Where the page
  began or ended beside the passage, that alone proves nothing. The [upkeep](operations.md#upkeep-of-pages) keeps these up to date and ties the passage to its new block. When the
  words are gone, or stand in several such places, there is no `place`, until they come back.
- Similar text is not taken for the passage. With "The budget is TBD today" and "The owner is TBD today" on the page, the "TBD" of one could pass for that of the other, so all 32 characters on both sides have to be
  the same. That also holds once the upkeep noticed that a passage is gone. When a place has all of that on one side already, as in a repeated table row, only the Yjs positions lead to the passage. The upkeep notes
  which of these applies, so a similar text that somebody writes and the deletion of the passage in the same `PAGE_UPKEEP_INTERVAL` can still mislead it.
- Up to 500 threads of a page can be about a text of it, and up to 500 work items can come from one. Beyond that a selection fails with 400 `VALIDATION_FAILED` on `passage`, and a
  thread without a passage still works. Deleting a thread or purging a work item makes room.
- `GET …/pages/{pageId}/passages/{passageId}` answers one passage alone. That of a thread has the ID of its first comment.
- `POST …/pages/{pageId}/work-items` creates a work item from a selection, with the body of a [conversion](#follow-up-of-a-comment) and the `passage`. It needs `page.view` and what the
  creation needs in the list, and leaves the page as it is. The `conversionKey` works as for a comment. The work item names the `sourcePage` with `id`, `title` and `passage`,
  which has an `id` and the `quote`, for whoever may view the page now. The description gets nothing by itself, so that nobody copies the text for other readers by accident.

**News.** `PUT …/pages/{pageId}/subscription` makes the caller follow a page, `DELETE` ends that, and `GET` tells `isFollowing`. All need `page.view`. Whoever creates a page, comments on it, is assigned
to a comment or is mentioned there follows it already, unless they stopped. Followers hear of comments and resolved threads, and not of edits. The [inbox](#inbox) names the `page` instead of
an `item`. The settings for the project of the page count.

A mention in the text of a page tells the person once, although each keystroke is saved. The upkeep compares the mentions with those of its last round, and records a `page.mentioned` event for whoever the
page mentions more often than before. So moving or splitting a block brings no news, and a second mention does. Removing a mention and writing it again after a round counts as a new one. The author is
whoever wrote the node. A mention from a template or an earlier version has none. Whoever cannot open the page at that moment never hears of it.

`internal/biz/subject.go` says what a work item and a page have in common here, and both share one use case, `CommentUsecase`. Their comments share the table `work_item_comments`.

#### Exports of pages

`GET …/pages/{pageId}/export?format=markdown` or `format=pdf` downloads the page for whoever holds `page.view`. The reply is the file itself, with a
name from the title in `Content-Disposition`. It has every edit that an editor was told is stored. Nothing is stored for it, so there is no link that
could outlive the access.

- References are resolved for the caller at that moment, as in `/references`. Whatever they may not see is only `(not available)`: no name, key,
  ID or alternative text.
- Pages, work items and files lead to the application, which asks for a sign-in and checks the access again. A file leads to the address of its page,
  because a signed link to its bytes would expire after 60 seconds.
- The words that a file adds are English or Indonesian, as the caller chose in the preferences, or else in `Accept-Language`.

| On the page | Markdown (GitHub Flavored) | PDF |
| --- | --- | --- |
| Table | One line for each row, with `<br>` between the lines in a cell. A merged cell has its text in the first place that it covers, the others are empty | Merged cells as on the page. With more columns than fit, the cells go below each other |
| Callout | An alert, such as `> [!WARNING]` | A colored box with its kind |
| Collapsible section | A bold title and a quote | A bold title and its content, always open |
| Diagram | Its source as `mermaid` code, with a line that says so | Its source as code, with a line that says so |
| Image | Its name | The image. AVIF, a broken image and one beyond the limits are named with the reason |
| Video, file | Its name | Its name |
| Underline | Left out, for Markdown has none | Shown |

Text is escaped, so nothing on a page becomes other Markdown, HTML or a link. Where Markdown cannot express bold or italic text, as in the middle of
some words, the format goes and the text stays.

The PDF embeds [DejaVu](https://dejavu-fonts.github.io), whose license is in `internal/export/LICENSE-DejaVu`, and in the production image in
`/app/licenses/LICENSE-DejaVu`. The font has Latin, Greek, Cyrillic,
Armenian, Georgian and many symbols. A character of another script, such as Chinese, Arabic, Hebrew or an emoji, stands there as its Unicode code, for
example `[U+4E2D]`, and the file begins with a line that says so. Markdown has every character as written.

`PAGE_EXPORT_TOO_LARGE` (409) refuses a file above `PAGE_EXPORT_MAX_MB`, or one that takes longer than `REQUEST_TIMEOUT`. `PAGE_EXPORT_BUSY` (503, with
`Retry-After`) refuses one while the server writes `PAGE_EXPORT_CONCURRENCY` others. A new node of the editor needs a case in `block` of both
`internal/export/markdown.go` and `internal/export/pdf.go`, and in `flat` of the former for cells.

#### Page templates

A template is what new pages can start with, in the whole workspace or in one project. The paths follow
`/api/v1/workspaces/{workspaceId}/page-templates`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …?parentKind=folder&parentId=<ID>` | `page.view` and `page.create` at the parent | Lists the templates of the workspace and of the project, by name. Without the parent those that the caller manages |
| `GET …/{templateId}/content?parentKind=folder&parentId=<ID>` | The same | Reads the `content` with its `references` |
| `POST …/{templateId}/attachments/{attachmentId}/download-link` with `{"parentKind": "folder", "parentId": "<ID>"}` | The same | Answers with a link for a file of the template |
| `POST …` with `{"projectId": "<project ID>", "name": "Requirements", "description": "", "pageId": "<page ID>"}` | `project.update` there, or `workspace.update` without `projectId`, and a view of the page | Adds a template with a copy of what is on the page now. Without `pageId` it is empty |
| `PATCH …/{templateId}` with `{"updatedAt": "<updatedAt>", "name": "Needs", "pageId": "<page ID>"}` | The same | Changes the given fields. `content` in place of `pageId` replaces the document |
| `DELETE …/{templateId}` | The same | Deletes the template |

- A page from a template is a document of its own. Later changes of the page, of the template and of the page behind that do not reach each other.
- A template and each page from it get attachments of their own, which share the bytes. The [cleanup](operations.md#cleanup-of-the-object-storage) removes these
  with the last one, and they count once for the quota.
- Whoever can start a page can read the template, also when it came from a page that is private. What it refers to stays as an ID, which tells each
  reader no more than on a page.
- `content` can use the files that the template has. Those that it no longer names leave the template. To add one, attach it to a page and name that.
- A `templateId` that the place does not offer answers 400 `VALIDATION_FAILED`, like the 101st template of a project or workspace on `name`. The
  conflict of an edit is 409 `PAGE_TEMPLATE_CHANGED`. The [audit trail](operations.md#audit-records) records changes of templates.
#### Page versions

A version is a state of a page that people can read, compare and restore. It holds the content itself, so nothing that happens to the stored
updates changes it. The paths follow `/api/v1/workspaces/{workspaceId}`. What a caller may not view answers 404.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/pages/{pageId}/versions` | `page.view` | Lists the versions, the latest first, with `page` and `limit` |
| `POST …/pages/{pageId}/versions` with `{"name": "Draft"}` | `page.edit` | Names what is on the page now, with every edit that has status 1 |
| `GET …/pages/{pageId}/versions/{versionId}` | `page.view` | Reads a version: `version`, `content`, `text` and `references` |
| `PATCH …/pages/{pageId}/versions/{versionId}` with `{"name": "Final"}` | `page.edit` | Renames a version. An empty name takes it away |
| `DELETE …/pages/{pageId}/versions/{versionId}` | `page.delete` | Removes a version for good |
| `POST …/pages/{pageId}/versions/{versionId}/restore` with `{"revision": 12}` | `page.edit` | Makes the content of a version current |
| `GET …/pages/{pageId}/comparison?from=<versionId>&to=<versionId>` | `page.view` | Says what changed. Without `to` it compares with the page as it is now |
| `GET …/page-version-settings` | membership | Shows how many days versions without a name stay |
| `PATCH …/page-version-settings` with `{"retentionDays": 30}` | `workspace.update` in the whole workspace | Changes that, 1 to 3650 days, also for versions that exist |

- `kind` is `automatic`, `named`, `restored` or `recovered`. `restoredFrom` names the version that a restored one repeats. `authors` wrote since the
  version before. `revision` is that of the page when it had the content.
- **Automatic versions.** A worker makes one `PAGE_VERSION_AFTER` after the first edit that no version has, or after `PAGE_VERSION_AFTER_EDITS` edits. A
  page with the content of its latest version gets none.
- **Naming.** When the latest version holds what is on the page, that one gets the name, so a repeated request changes nothing. If it has another name
  already, the answer is 409 `PAGE_VERSION_NAMED`: rename it instead.
- **Restoring.** The former content becomes one more change of the page, which open editors receive. What was there before stays as the version before,
  with every edit that was stored until then. Blocks that are the same in both stay as they are, with the cursors and edits in them.
- **Late edits.** Somebody who does not know of a restoration yet, or is offline, can still write in a block that it replaced. The page does not
  show that. It goes into a version of the kind `recovered`: the page as it was before the restoration, with these edits. One such version gathers the
  late edits of everybody after one restoration, so its content and `revision` can still change. `authors` are those who wrote them. Once
  somebody names or restores it, it stays as it is, and later edits get another one with everything gathered so far, also after
  somebody deleted it. It is never the latest version. Its
  retention counts from the last edit in it.
- A late edit is only recovered within the retention after the restoration. A block that a person deletes takes simultaneous edits with it, as always
  in Yjs. A character that a late author typed and deleted again in a later message can still be in the recovered version.
- `revision` is optional and says what the caller decided on. When the page has another one, the answer is 409 `PAGE_CHANGED`. A page that has the content
  already stays as it is, so a repeated request gets the version that the first one made.
- **References.** A version and a comparison have the `references` that `/references` has for the page: what the version, or either side of the
  comparison, refers to, for this caller at this moment. A file that the text no longer names is still available, because it stays with the page.
- 409 `PAGE_VERSION_UNUSABLE` means that a page cannot hold the content any more, for example after `PAGE_MAX_SIZE_KB` was lowered.
- **Retention.** A version with a name stays until somebody deletes it, and so does the latest one. Any other goes once the retention is over, 90 days
  by default. That counts from the moment when a later version replaced it as the latest, or when it lost its name after that. `expiresAt` tells when.
- An archived project refuses changes with 409 `PROJECT_ARCHIVED`, and its versions stay readable. The Trash keeps the versions of a page, and a purge
  removes them.
- Every change is in the audit trail, with IDs and without names. Viewers get the live message `pages` when the versions of a page change.

**Comparison.** `blocks` lists the blocks of both states in their order. `change` is `unchanged`, `added`, `removed` or `changed`. The `node` of a changed
block has its type and attributes, and `former` the earlier ones when they differ. What it holds is in `children` when that is blocks, such as
the rows of a table or the items of a list, and in `text` otherwise. `text` has pieces with a `change` of their own, word by word. `changed` there means
the same text in another format, which `former` shows. `simplified` is true when the states differ too much to compare them wholly in a short time. Some
blocks then count as removed and added although parts of them are the same. `toRevision` is the later revision. Send it with a
restoration to restore only what the user saw.

#### Trash

A deletion moves a project, folder or list to the Trash with everything in it, a work item with its sub-items, and a [page](#pages) with the pages below. It can be restored until the
retention of the workspace is over or somebody purges it. The paths follow `/api/v1/workspaces/{workspaceId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `DELETE …/projects/{projectId}`, `…/folders/{folderId}`, `…/lists/{listId}` | `project.delete`, `folder.delete` or `list.delete` there | Moves it to the Trash |
| `DELETE …/work-items/{itemId}` | `work_item.delete` on it and each sub-item | Moves it to the Trash |
| `DELETE …/pages/{pageId}` | `page.delete` on it and each page below | Moves it to the Trash |
| `GET …/trash` | Member | Lists the deletions that the caller may restore or purge, the latest first |
| `POST …/trash/{deletionId}/restore` with `{"parentId": "<folder ID>"}` | That of the deletion, and `folder.create`, `list.create` or `page.create` at the parent, or `work_item.create` at the list | Brings it back. Without `parentId` it returns to its former place |
| `DELETE …/trash/{deletionId}` | `trash.purge` there | Removes it for good |
| `GET …/trash-settings` | Member | Shows for how many days the workspace keeps deletions, 30 at first |
| `PATCH …/trash-settings` with `{"retentionDays": 14}` | `trash.purge` in the whole workspace | Changes that, 1 to 3650 days, also for what is in the Trash already |

- What is in the Trash answers 404 `NOT_FOUND` everywhere else. It is in no tree, list, count or favorite, and an
  invitation that names it confers nothing there. The roles assigned in it stay and decide who finds it
  in the Trash, so a role that only somebody there holds is still 409 `ROLE_IN_USE`.
- One deletion takes what was not in the Trash yet. What was deleted earlier keeps a deletion of its own, so a
  restore brings back exactly what went together, with its IDs, order, roles and restriction.
- Something returns between its former neighbors, also when others were added or moved since. With another
  `parentId`, which can be empty for the root, it becomes the last there.
- While the parent is in the Trash too, a restore answers 409 `RESTORE_PARENT_UNAVAILABLE` and
  needs another folder of the same project.
- A purge also removes what was deleted earlier inside. Only then are the identifiers of a project free again,
  unless it ever gave a work item a [key](#work-items). Those stay reserved for good.
- `purgeAt` is when the cleanup removes it, see [Cleanup of the Trash](operations.md#cleanup-of-the-trash).
- A work item is listed with its `key` for whoever may view it. A deletion, restore or purge needs its right, and the view, on every
  work item that it takes. A sub-item without them answers 409 `WORK_ITEM_HIDDEN_SUB_ITEMS`, which does not say which.
  The history of each gets an entry `deleted` or `restored`. One that went with its list gets none.
- A work item returns to its own list. While that is in the Trash, or the list of a sub-item that comes along, the restore
  answers 409 `RESTORE_PARENT_UNAVAILABLE`.
- A page is listed for whoever may view it, by its audience as it is now. Its `parentId` can be a folder or another page of the same project. A
  restore to another parent that changes who can view it needs `page.share`, and none takes the view from an owner, as for a [move](#pages). A purge
  needs `trash.purge` in the folder or project.
- A page is only deleted by somebody who may view and delete every page below it that is not in the Trash yet. Otherwise the answer is 409
  `PAGE_HIDDEN_SUB_PAGES`, which does not say which. The deletion of a folder or project takes hidden pages along, and so does a purge.
- A purge of a work item leaves alone what was deleted separately. When a purged list held only a part of a deletion, the rest
  stays in the Trash with deletions of its own, as old as the former one.

A query on projects starts at `currentProjects`, one on folders and lists at `projectNodes` and one on pages at `currentPages`, in
`internal/data`. All leave the Trash out, and so do `ActorAccess`, `ActorWorkspaceAccess` and
`VisibleRecords`. `actorAccess` below them does so only when its condition says it.

#### Status categories

The status categories of a workspace group the statuses of its workflows for reports. The paths follow
`/api/v1/workspaces/{workspaceId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/status-categories` | Member | Lists all categories in their order |
| `POST …/status-categories` with `{"name": "Verification", "color": "#0091ff", "isStarted": true}` | `workflow.manage` | Adds a category as the last one |
| `PATCH …/status-categories/{categoryId}` with `{"updatedAt": "<updatedAt>", "name": "Review"}` | `workflow.manage` | Changes the given fields |
| `PUT …/status-categories/order` with `{"ids": ["<category ID>"], "expectedIds": ["<category ID>"]}` | `workflow.manage` | Orders them. Both lists name every category once |
| `DELETE …/status-categories/{categoryId}` | `workflow.manage` | Deletes a category |

- The flags `isStarted`, `isCompleted` and `isCancelled` alone decide how work counts, never the name.
  `effect` says it in one word: `in_progress`, `completed`, `cancelled`, or `not_started` without a flag.
  At most one can be true. Otherwise the answer is 400 `VALIDATION_FAILED` on all three, for a change judged on
  its result.
- A new workspace starts with Backlog, Unstarted, Started, Completed and Cancelled. They can be edited, ordered and
  deleted like any other. `make db-seed` adds them once to workspaces from before they existed, and never
  changes the categories of a workspace that received them.
- A workspace has up to 100 categories. One more answers 400 `VALIDATION_FAILED` on `name`. A name that
  another category has answers 409 `STATUS_CATEGORY_NAME_TAKEN`.
- `updatedAt` and `expectedIds` say what a change started from. The conflict is 409 `STATUS_CATEGORY_CHANGED`. An order
  leaves the `updatedAt` of the categories as it is.
- A category cannot be deleted while a status of any [workflow](#workflows) is in it. That answers 409
  `STATUS_CATEGORY_IN_USE`.

#### Work item types and priorities

The work items of a workspace take their type and priority from two catalogs. The paths follow
`/api/v1/workspaces/{workspaceId}`. Those of priorities work like those of types, with `work-item-priorities`
in the place of `work-item-types`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/work-item-types` | Member | Lists all types in their order |
| `POST …/work-item-types` with `{"name": "Incident", "icon": "flag", "color": "#0091ff", "description": "Something broke"}` | `work_item.configure` | Adds a type as the last one |
| `PATCH …/work-item-types/{typeId}` with `{"updatedAt": "<updatedAt>", "name": "Outage"}` | `work_item.configure` | Changes the given fields |
| `PUT …/work-item-types/order` with `{"ids": ["<type ID>"], "expectedIds": ["<type ID>"]}` | `work_item.configure` | Orders them. Both lists name every type once |
| `DELETE …/work-item-types/{typeId}` | `work_item.configure` | Deletes a type |

- The order of the priorities is their rank, the most urgent first. A priority has no description. Names confer nothing.
- A new workspace starts with the types Task, Bug, Feature, Epic, Improvement and Research and the priorities Urgent,
  High, Medium, Low and None. `make db-seed` adds them once to workspaces from before they existed, as for
  [status categories](#status-categories).
- A workspace has up to 100 types and 50 priorities. One more answers 400 `VALIDATION_FAILED` on `name`.
- The conflicts are 409 `WORK_ITEM_TYPE_CHANGED` and `WORK_ITEM_TYPE_NAME_TAKEN`, and for priorities
  `WORK_ITEM_PRIORITY_CHANGED` and `WORK_ITEM_PRIORITY_NAME_TAKEN`.
- A type or priority that a work item has cannot be deleted, nor can the only type that a restricted project offers. The
  Trash counts too. That answers 409 `WORK_ITEM_TYPE_IN_USE` or `WORK_ITEM_PRIORITY_IN_USE`.

The kinds of [relationships](#relationships) between work items are a third catalog:

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/relationship-kinds` | Member | Lists all kinds, the oldest first |
| `POST …/relationship-kinds` with `{"name": "Tests", "inverseName": "Tested by", "isDirectional": true}` | `work_item.configure` | Adds a kind |
| `PATCH …/relationship-kinds/{kindId}` with `{"updatedAt": "<updatedAt>", "name": "Checks"}` | `work_item.configure` | Changes the given names |
| `DELETE …/relationship-kinds/{kindId}` | `work_item.configure` | Deletes a kind that nothing uses |

- A workspace starts with Blocks / Blocked by, Relates to, Duplicates / Duplicated by and Depends on / Required by, up to 50
  kinds. The seed that adds the types adds them too. When a name is taken by then, the seeded kind gets a number.
- `isDirectional` never changes. Only a directional kind has an `inverseName`, which the work item at the other end reads.
- `outwardKey` and `inwardKey` name the two readings in the requirements of [transitions](#workflows). The server chooses
  them, and another name leaves them as they are.
- The conflicts are 409 `RELATIONSHIP_KIND_CHANGED`, `RELATIONSHIP_KIND_NAME_TAKEN` for a name that another kind has in
  either direction, and `RELATIONSHIP_KIND_IN_USE` while a relationship has the kind, in the Trash too, or a transition
  requires it.

A project chooses among the types and has labels of its own:

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/projects/{projectId}/work-item-settings` | Reaching the project | Shows all types with `isAvailable`, the priorities, the labels and the `estimationScale` |
| `PUT …/projects/{projectId}/work-item-types` with `{"updatedAt": "<updatedAt>", "restricted": true, "typeIds": ["<type ID>"]}` | `project.update` there | Offers only these types. With `"restricted": false` and no `typeIds`, every type again |
| `POST …/projects/{projectId}/labels` with `{"name": "Backend", "color": "#0091ff"}` | `project.update` there | Adds a label |
| `PATCH …/projects/{projectId}/labels/{labelId}` with `{"updatedAt": "<updatedAt>", "name": "API"}` | `project.update` there | Changes the given fields |
| `DELETE …/projects/{projectId}/labels/{labelId}` | `project.update` there | Deletes a label |

- Without a restriction a project offers every type, also later ones. A restriction names at least one type of the
  workspace, otherwise the answer is 400 `VALIDATION_FAILED` on `typeIds`.
- The `updatedAt` of the settings is that of the project, so the conflict of a selection is 409 `PROJECT_CHANGED`.
  Labels have an `updatedAt` of their own, with 409 `LABEL_CHANGED`, and leave that of the project as it is.
- A project has up to 500 labels. A name that another label of the project has answers 409 `LABEL_NAME_TAKEN`.

#### Estimation

A workspace defines the scales with which its projects can estimate work. Each project uses one of them, or none, which is
the default. The paths follow `/api/v1/workspaces/{workspaceId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/estimation-scales` | Member | Lists all scales with their values, in their order |
| `POST …/estimation-scales` with `{"name": "Risk", "kind": "CUSTOM", "values": [{"label": "Low", "amount": "1"}, {"label": "High", "amount": "5"}]}` | `work_item.configure` | Adds a scale as the last one |
| `PATCH …/estimation-scales/{scaleId}` with `{"updatedAt": "<updatedAt>", "values": [{"id": "<value ID>", "label": "Lowest", "amount": "1"}]}` | `work_item.configure` | Changes the name or the whole list of values |
| `DELETE …/estimation-scales/{scaleId}` | `work_item.configure` | Deletes a scale that nothing uses |
| `PUT …/projects/{projectId}/estimation` with `{"updatedAt": "<updatedAt>", "scaleId": "<scale ID>"}` | `project.update` there | Lets the project estimate with the scale, or not at all with an empty `scaleId` |
| `GET …/projects/{projectId}/progress` | Reaching the project | Counts the work items by the effect of their status and sums their estimates |

- `kind` is `FIBONACCI`, `LINEAR`, `T_SHIRT`, `HOURS`, `DAYS` or `CUSTOM` and never changes. Every value has an `amount`, a
  decimal string from 0, except for `T_SHIRT`, where none has one, and `CUSTOM`, where all or none do. `unit` says what the
  amounts count: `POINTS`, `HOURS` or `DAYS`, and nothing for the other two.
- A new workspace starts with one scale of each kind but `CUSTOM`. `make db-seed` adds them once to workspaces from before
  they existed, except those whose name is taken.
- A workspace has up to 50 scales, and a scale 1 to 50 values. A label that is there twice, an `id` that the scale does not
  have and an amount that does not fit the kind answer 400 `VALIDATION_FAILED` on a member such as `values.2.label`.
- `values` in an edit are all values after it. One with its `id` stays the same, whatever its label and place, so work items
  keep it. One without is new. To leave out a value that a work item has, or to give it another amount, answers 409
  `ESTIMATION_VALUE_IN_USE`.
- A scale that a project uses or whose values work items have cannot be deleted, which answers 409 `ESTIMATION_SCALE_IN_USE`.
  Both conflicts count the Trash and estimates in a former scale of a project. The others are 409 `ESTIMATION_SCALE_CHANGED`
  and `ESTIMATION_SCALE_NAME_TAKEN`, and `PROJECT_CHANGED` for the choice of a project.
- A work item has its estimate in `estimateId`, with the label in `estimateLabel`. The field has the key `estimate` in grants
  and requirements. A value that is not one of the scale of the project answers 400 `VALIDATION_FAILED` on `estimateId`. While the
  project does not estimate, both members are absent and every value is refused.
- When a project chooses another scale, the work items keep their estimates in the former one. Nobody sees or counts them
  until the project uses that scale again. A move to another project keeps the estimate only when both use the same scale.
- The progress counts only the work items that the caller may view, without the archived ones. `estimates` leaves out the cancelled
  ones, and those whose estimate the caller may not view. It is absent when that leaves nothing to tell or the project does not
  estimate. Only a scale with amounts has a `total` and a `completed` sum.

#### Analytics and saved reports

Staff members run queries with `POST …/analytics` and save or list their own definitions at `…/reports` in a workspace.
`GET …/reports/{reportId}` checks current access before returning the definition and result.
See [Analytics](analytics.md) for the measures, date windows, grouping and supporting work items.

#### Cycles

A cycle is a period for which a project plans work. The paths follow
`/api/v1/workspaces/{workspaceId}/projects/{projectId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/cycles`, `GET …/cycles/{cycleId}` | Reaching the project or a part of it | Lists the cycles by their dates, or shows one |
| `POST …/cycles` with `{"name": "January", "description": "", "ownerId": "<user ID>", "startDate": "2027-01-04", "endDate": "2027-01-15"}` | `cycle.manage` | Plans a cycle |
| `PATCH …/cycles/{cycleId}` with `{"updatedAt": "<updatedAt>", "endDate": "2027-01-22"}` | `cycle.manage` | Changes the given fields |
| `DELETE …/cycles/{cycleId}` | `cycle.manage` | Deletes a cycle that nobody started |
| `POST …/cycles/{cycleId}/start` | `cycle.manage` | Makes a planned cycle active, whatever its dates are |
| `POST …/cycles/{cycleId}/close` with `{"destinationId": "<cycle ID>"}` or without a body | `cycle.manage` | Closes an active cycle and records its results. With a destination it transfers the unfinished work too |
| `POST …/cycles/{cycleId}/transfer` with `{"destinationId": "<cycle ID>"}` | `cycle.manage` | Puts the unfinished work of a closed cycle into another one, once |
| `GET …/cycles/{cycleId}/report` | As for the cycle | Shows the workload by assignee and the changes of the scope since the start |
| `GET …/cycles/{cycleId}/results` | As for the cycle | Lists the work items of a closed cycle as they were at its closure, the newest first |
| `GET …/cycles/{cycleId}/items` | As for the cycle | Lists its work items as they are now, the newest first |
| `POST …/cycles/{cycleId}/items` with `{"itemIds": ["<work item ID>"]}` | `work_item.edit_field` for `cycles` on each | Adds up to 100 work items, all of them or none |
| `DELETE …/cycles/{cycleId}/items/{itemId}` | `work_item.edit_field` for `cycles` | Takes the work item out |
| `GET …/cycle-settings` | Reaching the project | Shows `allowsParallelCycles` with the `updatedAt` of the project |
| `PUT …/cycle-settings` with `{"updatedAt": "<updatedAt>", "allowsParallelCycles": true}` | `project.update` | Lets cycles overlap, or ends that |

- `state` is `PLANNED`, `ACTIVE` or `CLOSED`. Both dates belong to the cycle. A missing date and an end before the start answer
  400 `VALIDATION_FAILED`. `ownerId` is a member who can see the project, empty for nobody and the caller when it is absent. It
  gives no authority, and leaving the workspace clears it.
- Cycles of a project that are not closed may not share a day, which answers 409 `CYCLES_OVERLAP`, and one is active at a time,
  otherwise 409 `CYCLE_ALREADY_ACTIVE`. `allowsParallelCycles` lifts both rules. It cannot end while cycles need it, which answers 409
  `PARALLEL_CYCLES_IN_USE`. A project has up to 200 cycles that are not closed.
- A work item can be in several planned cycles but in one active cycle, also with parallel cycles. A start or an addition against
  that answers 409 `WORK_ITEM_IN_ACTIVE_CYCLE`. `conflictingItems` in its detail names the work items whose cycles the caller may view and counts the
  others. One in the Trash counts too, because it can return.
- The cycles of a work item are the field `cycles` in grants. The work item shows those that are not closed, and its history tells the
  changes. A caller without a view of the field finds the work item in no cycle and cannot change its cycles. No transition can
  require the field.
- A work item of another project, one in the Trash or one that the caller may not view answers 400 `VALIDATION_FAILED` on
  `itemIds`, and an archived one 409 `WORK_ITEM_ARCHIVED`. A move within the project keeps the cycles. A move to another project ends them.
- The progress is that of the [estimation](#estimation), for the work items of the cycle whose cycles the caller may view.
- Somebody who reaches only a part of the project finds the cycles with a work item whose cycles they may view, with `"isLimited": true`
  and without the description. Every other cycle is 404 `NOT_FOUND`. A part is a folder, or a work item that the project has now. A
  closed cycle keeps work that moved to another project, but whoever sees it only there finds nothing of the former project.
- `items` of a closed cycle is the present state: work items as they are now, without those that somebody archived, deleted or
  purged since the closure, and with one that came back from the Trash. `results` is the history: what the cycle had at its closure, as it was then.
- The closure copies the facts about each work item: key, title, status, category with its effect, estimate and assignees, and whether it
  was there at the start. `progress`, the report and the results of a closed cycle come from these copies, so no later change of a
  status, category, scale, estimate or name alters them. Only a purge of a work item takes its facts away. Who may see the
  facts is decided by the rights of now, also for work items in the Trash, in the archive or in another project.
- Before the closure the same report comes from the work items as they are, without archived ones. The closure records archived ones as
  well, and nothing that is in the Trash at that moment.
- `scope` counts what came and went after the start. A work item that came and left again is in `added` and in `removed`.
  `initialCount` and `added` without `removed` are what the cycle has. A transfer after the closure removes nothing.
  `isTrashed` marks one that is in the Trash now, as in the results.
- In `workload` a work item with several assignees counts in full for each of them. Those whose assignees the caller may not view are in no
  share, and an estimate that the caller may not view is in no sum.
- A transfer takes the work items that were neither completed nor cancelled at the closure and are not so now. It leaves behind and only counts
  what is archived, in the Trash, in another project or in another active cycle. What the destination has already stays there
  once. The caller needs no right for the work items. `transfer` in the answer counts all of them and how many are hidden from the caller.
- The destination is a cycle of the project that is not closed and starts after the closed one starts. Any other answers 400
  `VALIDATION_FAILED` on `destinationId`, and then the cycle is not closed either.
- A repeated closure or transfer answers as the first one did and changes nothing. A closure that names a destination after one without it
  does the transfer. Another destination answers 409 `CYCLE_ALREADY_TRANSFERRED`, until the cycle that got the work is deleted.
- The other conflicts are 409 `CYCLE_CHANGED`, `CYCLE_NOT_ACTIVE` for the closure of a planned cycle, `CYCLE_NOT_CLOSED` for the transfer or
  results of a cycle that is not closed, `CYCLE_NOT_PLANNED` for the start or deletion of a cycle that was started, `CYCLE_CLOSED`,
  `PROJECT_CHANGED` and `PROJECT_ARCHIVED`.

#### Modules

A module is a deliverable by which a project groups work, whatever the lists and cycles of the work items are. The paths follow
`/api/v1/workspaces/{workspaceId}/projects/{projectId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/modules`, `GET …/modules/{moduleId}` | Reaching the project or a part of it | Lists the modules by name, only the archived ones with `?archived=true` and otherwise the others, or shows one |
| `POST …/modules` with `{"name": "Payments", "description": "", "leadId": "<user ID>", "memberIds": ["<user ID>"], "status": "PLANNED", "startDate": "2027-01-04", "dueDate": "", "links": [{"title": "Brief", "url": "https://example.com"}]}` | `module.manage` | Adds a module. Only the name is required |
| `PATCH …/modules/{moduleId}` with `{"updatedAt": "<updatedAt>", "status": "PAUSED"}` | `module.manage` | Changes the given fields. `memberIds` and `links` replace the whole list |
| `POST …/modules/{moduleId}/archive` and `/unarchive` with `{"updatedAt": "<updatedAt>"}` | `module.manage` | Sets the module aside, or brings it back |
| `DELETE …/modules/{moduleId}` | `module.manage` | Deletes the module, also an archived one, and leaves its work items |
| `GET …/modules/{moduleId}/items` | As for the module | Lists its work items, the newest first |
| `POST …/modules/{moduleId}/items` with `{"itemIds": ["<work item ID>"]}` | `work_item.edit_field` for `modules` on each | Adds up to 100 work items, all of them or none |
| `DELETE …/modules/{moduleId}/items/{itemId}` | `work_item.edit_field` for `modules` | Takes the work item out |

- `status` is `BACKLOG`, `PLANNED`, `IN_PROGRESS`, `PAUSED`, `COMPLETED` or `CANCELLED`. People set it, and the work items do not
  change it. Both dates can be empty. A due date before the start answers 400 `VALIDATION_FAILED`, and so does a link that is no http
  or https address. A module has up to 100 members and 50 links, and a project up to 200 modules that are not archived.
- The lead and the members are members who can see the project. `leadId` is empty for nobody and the caller when it is absent.
  Neither gives any authority, and leaving the workspace ends both.
- A work item can be in several modules and counts in each. The modules of a work item are the field `modules` in grants, with
  the rules of the field `cycles`. The work item shows those that are not archived.
- An archived module stays readable. Every other change of it, also adding or removing work items, answers 409 `MODULE_ARCHIVED`,
  except its deletion. Its work items stay as they are, and show it again after `/unarchive`.
- A move within the project keeps the modules. A move to another project ends them, also the archived ones.
- Somebody who reaches only a part of the project finds the modules with a work item whose modules they may view, with
  `"isLimited": true` and without the description, members and links. Every other module is 404 `NOT_FOUND`.
- The other conflicts are 409 `MODULE_CHANGED`, `PROJECT_ARCHIVED` and `WORK_ITEM_ARCHIVED`.

#### Intake

A project takes requests through intake forms and keeps them in a queue for review. A request never creates a work item by itself. The
paths of forms and of the queue follow `/api/v1/workspaces/{workspaceId}/projects/{projectId}`, and those of one request
`/api/v1/workspaces/{workspaceId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/intake-forms`, `GET …/intake-forms/{formId}` | `intake.submit`, `intake.view` or `intake.manage` | Lists the forms by name, only the archived ones with `?archived=true` and otherwise the others, or shows one |
| `POST …/intake-forms` with `{"name": "Bug report", "listId": "<list ID>", "attachments": "optional", "questions": [{"type": "long_text", "label": "Steps", "isRequired": true}, {"fieldId": "<custom field ID>", "label": "Severity"}]}` | `intake.manage` | Adds a form. Only the name and the list are required |
| `PATCH …/intake-forms/{formId}` with `{"updatedAt": "<updatedAt>", "name": "Defect"}` | `intake.manage` | Changes the given fields. `questions` replaces the whole list |
| `POST …/intake-forms/{formId}/archive` and `/unarchive` with `{"updatedAt": "<updatedAt>"}` | `intake.manage` | Closes the form, or opens it again |
| `POST …/intake-forms/{formId}/requests` with `{"requestKey": "<UUID>", "title": "Sign-in fails", "answers": {"<question ID>": "Open the page"}, "withAttachments": false}` | `intake.submit` | Makes a request |
| `POST …/intake-requests/{requestId}/submit` | `intake.submit`, for one's own request | Hands over a request that waited for its files |
| `GET …/projects/{projectId}/intake-requests` | `intake.view`, or none with `?mine=true` and `?unsubmitted=true` | Lists the submitted requests, or one's own, the newest first. `query` keeps those with a text in the title, `formId` those of one form, and `statuses`, which can come several times, those with one of these [statuses](#triage). `unsubmitted` lists one's own that still wait for their files |
| `POST …/intake-forms/{formId}/publish`, `POST …/intake-forms/{formId}/withdraw`, `GET …/intake-forms/{formId}/publications` | See [public intake forms](#public-intake-forms) | Lets people without an account send requests through the form, ends that, and lists both |
| `GET …/intake-requests/{requestId}` | `intake.view`, or none for one's own request | Shows a request with its answers |
| `…/intake-requests/{requestId}/attachments` and below | See the files below | The operations on [attachments](#attachments) |

- Owner and Admin start with all three permissions, Member with `intake.submit` and Guest with none. Each is enough to find the
  forms of the project, also for somebody who sees nothing else there. The [tree](#folders-and-lists) shows them the project as a path with its name, and its address
  answers with `"isLimited": true`: the name, identifier, icon, visibility and dates, and of its features and permissions those of the intake. Whoever holds `intake.submit` alone finds only the open forms.
- `destination` is the list for which requests are meant. Only whoever reaches the place of that list learns of it, so a form can lead to a
  restricted folder. A manager chooses among the lists of the project that they reach. Any other list answers 400 `VALIDATION_FAILED` on `listId`.
- A form is open while neither it nor the project is archived and its list is there. `isOpen` tells. A request through a closed form answers 409
  `INTAKE_FORM_ARCHIVED`, `PROJECT_ARCHIVED` or, while the list is in the [Trash](#trash) and after its purge, `INTAKE_DESTINATION_UNAVAILABLE`.
  Another `listId` opens the last kind again. A project has up to 200 forms that are not archived. A list shows up to 500
  forms, the archived ones those that were archived last.
- A form has up to 50 questions. One is of the form alone, with the `type` `text`, `long_text`, `select`, `number` or `date` and a `config`
  like that of a [custom field](#custom-fields). Or it has the `fieldId` of a custom field that the list has, once per form, and takes the type and
  the configuration from there. A field about people or work items cannot be asked, because its choices would show what the
  author of a request may not see. The manager has to be able to view a field to ask for it, and everybody who finds the form then reads its options.
- An `id` keeps a question through a change, and a new one gets its ID from the server. What is wrong with a question answers 400
  `VALIDATION_FAILED` on it, such as `questions.2.fieldId`. A field that a form asks for cannot be deleted, 409 `CUSTOM_FIELD_IN_USE`. While the list
  goes without it, `isAsked` is false, the question is left out for submitters and nobody has to answer it.
- `answers` are by the ID of the question, in the form of the values of custom fields. A question that is left out gets its `defaultValue`, and `null` is no answer. A
  required question without an answer, an answer that does not fit and a question that the form does not ask answer 400 `VALIDATION_FAILED` on
  `answers.<question ID>`, all of them at once.
- A request keeps the title, the answers, the questions with their options, the names of the form and the list and its author as they were. No later change of any of
  these reaches it, and neither does its [review](#triage). An author always reads their own request, also after they lost `intake.submit`. A deleted account leaves the request without `submittedBy`, which a request without an account
  never had: `isAnonymous` tells the two apart. A purged list leaves its name without an `id`.
- The client makes a `requestKey` for each request and repeats it with a retry, which answers the first request with 201 whatever else it says, also when
  both arrive at once. It counts for one person.

A form asks for files with `attachments`: `none`, `optional` or `required`. A request with files takes two steps, so that nobody reviews one whose files are on their way:

1. `POST …/requests` with `"withAttachments": true` answers with a request that has no `submittedAt`. Nobody but its author finds it, and no list has it.
2. The author adds the files as to a work item, below `…/intake-requests/{requestId}/attachments`, and confirms each.
3. `POST …/intake-requests/{requestId}/submit` hands it over. It can be repeated. An upload that is not confirmed by then does not come along.

- A form that requires a file answers 409 `INTAKE_ATTACHMENT_REQUIRED` to a request without `withAttachments`, and to `submit` until one file is confirmed. No
  file can be added or removed after the submission, so a request in the queue always has it.
- Whoever may read a request may download its files. Adding one afterwards answers 403 `AUTH_FORBIDDEN`.
- What the form said at the first step counts, but the form has to be open at the last one. A request that nobody submits within 24 hours goes with the
  [cleanup](operations.md#cleanup-of-the-object-storage). An installation without object storage answers `withAttachments` with 503 `SERVICE_UNAVAILABLE`.

#### Public intake forms

A published form takes requests from everybody who has its link, without an account. Both gates have to be open for each step: [public sharing](#public-sharing) in the
installation, and the publication of this form. The paths for members follow `/api/v1/workspaces/{workspaceId}/projects/{projectId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `POST …/intake-forms/{formId}/publish` | `intake.publish`, and one of `intake.submit`, `intake.view` and `intake.manage` to find the form | Publishes the form and shows it. A form whose link works keeps it. Answers 409 `PUBLIC_SHARING_DISABLED` while the installation lets nobody in, and `PROJECT_ARCHIVED`, `INTAKE_FORM_ARCHIVED` or `INTAKE_DESTINATION_UNAVAILABLE` for a form that takes no requests |
| `POST …/intake-forms/{formId}/withdraw` | `intake.publish` or `intake.manage` | Ends the link for good, also while public sharing is off and for an archived form or project. The requests stay |
| `GET …/intake-forms/{formId}/publications` | Finding the form | Lists who published and withdrew it and when, as for a [page](#public-pages) |
| `POST /api/v1/public/intake-forms/read` with `{"token": "<token>"}` | None | Shows the form |
| `POST /api/v1/public/intake-forms/submit` with `{"token": "<token>", "requestKey": "<UUID>", "title": "Sign-in fails", "answers": {"<question ID>": "Open the page"}, "withAttachments": false}` | None | Makes a request |
| `POST /api/v1/public/intake-forms/create-upload` with `{"token": "<token>", "draftToken": "<draftToken>", "name": "trace.txt", "contentType": "text/plain", "sizeBytes": 5}` | None | Reserves room for a file and answers with the link for its bytes |
| `POST /api/v1/public/intake-forms/confirm-upload` with `{"token": "<token>", "draftToken": "<draftToken>", "id": "<upload ID>"}` | None | Adds the file to the request once its bytes are there |
| `POST /api/v1/public/intake-forms/finish` with `{"token": "<token>", "draftToken": "<draftToken>", "requestKey": "<UUID>"}` | None | Submits a request that waited for its files |

Every form tells its members in `publication` who else can use it, with the members of a [page](#public-pages). Publishing and withdrawing are [live updates](#live-updates). The presets Owner and
Admin have `intake.publish`.

**What people see.** The name and the description of the form, the questions that it asks now with their help, defaults and choices, and whether it takes files. The answer names neither the project nor the list,
not even when the list is gone, and no custom field: a question that is for one has its type and what limits an answer, such as the options with their IDs and names, but no `fieldId`. The publication covers those options, the limits and the currency
too, so look at them before you publish. Questions that are not asked now are left out without a trace.

**What they learn of a request.** `{"isSubmitted": true}` and nothing else. No answer has an ID of a request, no operation reads one, the queue, a file or another form without an account, and there is no download link for a
file, their own included. Nobody can ask them anything either, because nothing leads back to them: ask for an address in a question if you need one.

- The answers follow the rules of [members](#intake), and so do the refusals about `title`, `answers.<question ID>` and `withAttachments`. A question that the form stopped asking answers like one that it never asked.
- One submission makes one request, which reviewers find in the same private queue with `isAnonymous` and no `submittedBy`. They decide about it, discuss it among themselves and accept it like any other.
- `requestKey` counts for one form. A repetition answers with the receipt of the first request and makes no other, as long as the link works. Make it up at random: until the request is submitted, it leads to the `draftToken`
  for whoever also has the link.
- Each operation asks for both gates in the transaction that stores something, with the switch, the publication and the form locked. A request from a page that was read before a withdrawal, or before the end of public sharing, is refused and leaves nothing.
- Every refusal about the link is the same 404 `NOT_FOUND`: a token that nobody issued or that is for a page or a view, a withdrawn or closed form, public sharing that is off, and a `draftToken` that is unknown, spent or from another form.
  All replies have `Cache-Control: no-store` and `X-Robots-Tag: noindex`.

**Files.** With `"withAttachments": true` the request waits, and the answer has `"isSubmitted": false` and a `draftToken`. This secret alone leads to the request, together with the link:

1. `create-upload` answers with `url` and `headers` for one `PUT` request with the bytes. The link takes it for 5 minutes.
2. `confirm-upload` checks what arrived. It fails like that of an [attachment](#attachments).
3. `finish` submits the request and spends the `draftToken`. Repeat it with the same `requestKey` if the answer got lost.

- `fileLimits` of the form has the limits: 10 files, and the size and the types of the installation. It is absent for a form without files, and while the installation has no object storage. `submit` answers `withAttachments` with 503
  `SERVICE_UNAVAILABLE` then, and a form that requires a file cannot be used.
- All files of anonymous requests in a workspace fill a quarter of its quota at most, also after the submission, so members can always add theirs. Files of requests through one form that nobody
  submitted fill a quarter of what the others leave of that, 640 MB of the 10 GB of an unchanged installation, so nobody can keep the other forms from files by starting requests. Submitting a request
  gives this room back to the form, as does the end of a reservation or the cleanup. Beyond either limit `create-upload` answers 409 `ATTACHMENT_QUOTA_EXCEEDED`.
- A link for an upload that somebody got before a withdrawal can still take bytes until it ends. They reach no request, because `confirm-upload` and `finish` answer 404, and the
  [cleanup](operations.md#cleanup-of-the-object-storage) removes them. It also removes a request that nobody finished within 24 hours.

**What closes a link.** `isPublished` stays true and `isOpen` is false, and the public sees the same 404 as after a withdrawal:

- An archived form or project, a list in the [Trash](#trash) or purged, and a project in the Trash. The same link works again when that ends.
- An edit by somebody without `intake.publish`: of the name, the description, a question, the files or the list. Otherwise they could ask the public for anything in the name of the publisher, or send its requests elsewhere. The link
  works again when the form is as it was, and publishing it makes a new link. An edit by somebody who may publish the form goes public at once, unless the link was closed.
- A change of the options, the limits or the currency of a custom field that the form asks for, and one of the project or the list that begins or ends the use of such a field. Whoever makes it
  need not know of the form, so this closes the link even if they may publish. It works again when the field is as it was, and publishing the form makes a new link. The name and the
  description of a field, and one that is not asked, change nothing. A form with such questions from before the server compared this has to be published again.
- A project that became private since the publication, as with a [page](#public-pages).

A publisher who loses the permission, leaves or has their account deleted leaves the publication as it is.

**Abuse.** Each address can read `PUBLIC_THROTTLE_READ` times, call `submit` and `finish` `PUBLIC_THROTTLE_SUBMIT` times each, and `create-upload` and `confirm-upload` `PUBLIC_THROTTLE_UPLOAD` times each. Besides, one form takes
`PUBLIC_THROTTLE_FORM` anonymous requests from everybody together, counted from what is stored, with those that wait for files and without repetitions. All answer 429 `RATE_LIMITED`. Members are not counted there, so nobody can keep them out. A request can have 1 MiB, also
with 50 long answers. A larger one answers 400 `BAD_REQUEST`. There is no test that a person sends the requests, so withdraw a form that gets too many. Nobody can delete a request alone.

`internal/biz/public_intake.go` has all of it. `lockPublic` in `internal/biz/publication.go` takes the place of `LockForChange` for whoever has no account.

#### Triage

Reviewers decide about submitted requests, and discuss them with their authors. The paths of one request follow
`/api/v1/workspaces/{workspaceId}/intake-requests/{requestId}`, and the others `/api/v1/workspaces/{workspaceId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/triage-statuses` | Member | Lists the statuses in their order |
| `PATCH …/triage-statuses/{statusId}` with `{"updatedAt": "<updatedAt>", "name": "Being read", "color": "#3451b2"}` | `intake.manage` in the whole workspace | Changes the given fields |
| `PUT …/triage-statuses/order` with `{"ids": ["<status ID>"], "expectedIds": ["<status ID>"]}` | `intake.manage` in the whole workspace | Orders them. Both lists name every status once |
| `POST …/triage` with `{"updatedAt": "<updatedAt>", "status": "needs_information", "message": "Which browser?"}` | `intake.triage` | Gives the request another status |
| `POST …/accept` with `{"updatedAt": "<updatedAt>"}` | `intake.triage`, and those of the [creation](#work-items) in the list | Creates the work item |
| `GET …/messages`, `GET …/history` | Reading the request | Lists the discussion, the oldest message first, or the last 200 changes of the status, the newest first |
| `POST …/messages` with `{"body": "Firefox"}` | `intake.triage`, or none for the author of the request | Adds a message |

Owner and Admin start with `intake.triage`. It says nothing about reading, so a reviewer needs `intake.view` too.

A workspace has seven triage statuses, one of each `kind`: `submitted`, `under_review`, `needs_information`, `snoozed`, `duplicate`, `rejected` and `accepted`. The kind alone says
what a status means, and members choose its name, color and place. There is exactly one status of a kind, because each change of a request names the kind and has to lead to one
status. So nobody adds or deletes any. The seed gives them only to a workspace that lacks them and keeps every customization. The conflicts are 409
`TRIAGE_STATUS_CHANGED` and `TRIAGE_STATUS_NAME_TAKEN`.

| From | To |
| --- | --- |
| `submitted`, `under_review`, `needs_information` | Each other, `snoozed`, `duplicate`, `rejected` and `accepted` |
| `snoozed`, `duplicate`, `rejected` | `under_review` |
| `accepted` | Nothing |

- `nextStatuses` of a request says what the caller can choose now. Any other status answers 409 `INTAKE_TRANSITION_NOT_ALLOWED`. Send the `updatedAt` of the request that the
  caller saw: once somebody else changed the status, also the author by an answer, a decision answers 409 `INTAKE_REQUEST_CHANGED`.
- `message` is required for `needs_information`, where it joins the discussion as a question, and for `rejected`. It is the reason for any other status. The author of the request
  reads it in the history, so keep out what they may not know.
- `snoozed` needs a `snoozedUntil` to come. The request is `under_review` again as soon as a reviewer says so or that time comes, which every worker checks each `REMINDER_DISPATCH_INTERVAL`.
  It happens once with any number of workers and after a crash. In an archived project or one in the [Trash](#trash) a request sleeps on until the project returns.
- `duplicate` needs either a `duplicateRequestId` or a `duplicateItemId`, of any project of the workspace, that the reviewer can see. A request that repeats itself, also through others, answers 409
  `INTAKE_DUPLICATE_CYCLE`. `duplicateOf` shows the other one to whoever may see it, and is absent for anybody else and once that is deleted.
- Whoever reads a request reads its status, discussion and history, its author included. The history has no list, duplicate or work item in it. Neither the discussion nor the history can be edited, and a
  deleted account leaves its entries without a name.
- A message is allowed under every status. When the author writes while the request is `needs_information`, that is the answer, and the request is `under_review`. Messages have
  no threads, mentions or files.

Accepting a request creates exactly one work item, as an ordinary creation by the reviewer with all its rules, and gives the request the status `accepted`. Either both happen or neither does:

- The work item gets the title, the list and the answers for [custom fields](#custom-fields) from the request. The call can name a `title`, a `listId` of the project, a `statusId`, a
  `description` and `customFields` by key, which count instead. `null` leaves an answer out. That is always a decision of the reviewer, which the audit trail
  keeps: an answer for a field that they may not fill in, or that the list goes without, stops the acceptance until the call names it. The request keeps what its author wrote. Answers to questions without a field go nowhere by themselves, so a client offers them for the description.
- Each answer for a custom field tells whoever decides about the request, in `canViewField` and `canEditField`, whether they may view and fill in the field in the destination, or in the project when
  they do not reach that. Offer to leave out what they may not fill in, and do not put it into the description unasked, where more people can read it. Another list can give other rights, which its
  [fields](#custom-fields) and the acceptance itself tell. Others do not get the two members, and neither does a question without a field or with one that is deleted.
- A repeated or competing call answers with the accepted request and `"isCreated": false`, whatever else it says. `workItem` shows the work item to whoever may view it.
- A failure names what to change and leaves the request as it was: 409 `INTAKE_DESTINATION_UNAVAILABLE` when the list of the request is gone or the reviewer may not create work items there, 400 `VALIDATION_FAILED` on
  `listId` for the same about a list that the call names, on `statusId`, and on `customFields.<key>` for a value that is missing, that the field no longer takes, that the list has no field for or that the
  reviewer may not set, and 409 `LIST_WITHOUT_WORKFLOW` and `PROJECT_ARCHIVED`.
- From then on the two are apart. The work item follows the workflow of its list while the request stays `accepted`. Whoever may view the work item sees its `sourceRequest` with `id`, `projectId` and `title` only if
  they may read the request as well. The files stay with the request, for those who may read it, and are no attachments of the work item.
- A work item in the Trash or purged leaves the request `accepted` without a `workItem`, which returns with a restoration. The request never becomes another one. A purge of the project of the
  request removes the request with its review and leaves work items in other projects alone.
- Outbox events of the kind `intake.reviewed` hold IDs. The [inbox](#inbox) tells the author of questions and decisions, and the reviewers who took part of what the author writes.

#### Custom fields

A workspace defines fields of its own for work items, and each project and list chooses among them. Another field needs
no migration. The paths follow `/api/v1/workspaces/{workspaceId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/custom-fields`, `GET …/custom-fields/{fieldId}` | Member | Shows the definitions, by name. They say nothing about values |
| `POST …/custom-fields` with `{"key": "environment", "name": "Environment", "type": "select", "config": {"options": [{"name": "Staging", "color": "#0091ff"}]}}` | `field.manage` | Defines a field |
| `PATCH …/custom-fields/{fieldId}` with `{"updatedAt": "<updatedAt>", "name": "Target"}` | `field.manage` | Changes the name, the description or the whole `config` |
| `DELETE …/custom-fields/{fieldId}` | `field.manage` | Deletes a field that nothing uses |
| `GET …/projects/{projectId}/fields`, `GET …/lists/{listId}/fields` | Reaching the project or list | Shows the fields that count there |
| `PUT …/projects/{projectId}/fields`, `PUT …/lists/{listId}/fields` with `{"revision": "<revision>", "fields": [{"fieldId": "<field ID>", "isEnabled": true, "isRequired": true, "defaultValue": "<option ID>"}]}` | `project.update` or `list.update` there | Replaces what the project or list itself decides |

- The `key` names the field in grants, requirements and values. It has up to 64 lower-case letters, digits and
  underscores, starts with a letter and is none under which every work item shows something, such as `priority` or
  `parent`. Like `type` it never changes. A workspace has up to
  200 fields.
- `config` holds the `options` of `select` and `multi_select`, the `currency` of `currency`, and `decimals`, `min` and `max`
  of `number`, `currency` and `percentage`. Anything else answers 400 `VALIDATION_FAILED` on that member. An option sent
  with its `id` stays the same option under another name, and one without is new.
- A value is a string for `text` (up to 1,000 characters), `long_text` (50,000), `url` (http or https) and `email`, a
  decimal string such as `"12.5"` for numbers, `YYYY-MM-DD` for `date`, RFC 3339 for `date_time`, a boolean for `checkbox`
  and an ID for `select` and `user`. `multi_select` and `users` hold up to 50 IDs and `work_items` 20. The limit counts
  what a request sends, not the references that its sender may not see. Those that are there can be sent back or taken away
  above it, up to 50. More than 50 entries answer 400 for every type, before any right counts. `null`, `[]` and a
  blank text are no value. `CustomField.value` in `internal/biz/custom_field_value.go` is the only place that decides this.
- A list uses the fields of its project. What it decides itself wins for that field, also with `"isEnabled": false`, and
  `source` says which of them counts. The fields of the project come first, in its order.
- A default has to fit the field, and a user has to be somebody who could be assigned there. Otherwise the answer is 400
  `VALIDATION_FAILED` on `fields.0.defaultValue`. Work item references have no default. A default that stops being valid,
  as when the member leaves, is left out.
- Who may not view a field with `work_item.view_field` sees neither that a project or list uses it nor its default, unless
  they hold `field.manage`. Their changes leave it as it is.
- The conflicts are 409 `CUSTOM_FIELD_KEY_TAKEN`, `CUSTOM_FIELD_CHANGED`, and `FIELD_CONFIGURATION_CHANGED` when `revision` is
  no longer that of the project or list. In a list it covers the fields of the project too.
- 409 `CUSTOM_FIELD_IN_USE` refuses to delete a field that a project or list enables, a work item has a value in, a
  transition requires or an [intake form](#intake) asks for, and to remove an option, narrow a limit or change a currency that a value or default needs. What is
  in the Trash counts too.
- Deleting a field ends the grants of `work_item.view_field` and `work_item.edit_field` for its key in every role. A later
  field with that key starts without them, and without what templates held for the former one.

#### Work items

A work item belongs to one list and has a key that is unique in its project, such as `ATL-142`. The paths follow
`/api/v1/workspaces/{workspaceId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/lists/{listId}/work-item-form` | `work_item.create` there | Shows what a new work item can be, and what it gets without a choice |
| `GET …/lists/{listId}/assignable-members?query=ada` | Reaching the list | Lists the members who could be assigned there |
| `POST …/work-items` with `{"listId": "<list ID>", "title": "Sign in fails"}` | `work_item.create` there, and `work_item.edit_field` for any value but the title, type and status | Creates a work item |
| `GET …/work-items?projectId=<project ID>&listId=<list ID>&query=sign&archived=false` | Member | Lists the work items that the caller may view, the newest first, without descriptions |
| `POST …/work-item-query` with a [query](#queries-of-work-items) | Member | Finds the work items that the caller may view by any field, with an order and groups |
| `GET …/work-items/{itemId}` | `work_item.view` | Shows a work item |
| `GET …/work-item-addresses/{key}` | `work_item.view` | Finds a work item by a current or former key, in any case |
| `PATCH …/work-items/{itemId}` with `{"updatedAt": "<updatedAt>", "priorityId": "<priority ID>", "customFields": {"environment": "<option ID>"}}` | `work_item.edit_field` for each field that changes | Changes the given fields, all or none |
| The same with `"expectedStatusId": "<status ID>", "statusId": "<status ID>"` | `work_item.transition` for that transition too | Moves the work item to another status, together with the given fields |
| `GET …/work-items/{itemId}/activities?cursor=<nextCursor>` | `work_item.view` | Shows the history, the newest entry first |
| `GET …/work-item-display`, `PUT …/work-item-display` with `{"presentation": "modal", "propertyOrder": ["status"], "collapsedSections": ["activity"]}` | Member | Shows or replaces how the caller likes to see work items |

- A field that the caller may not view with `work_item.view_field` is absent. The title, key, status, place, creator and
  dates of the record need only `work_item.view`. `editableFields` names what the caller may change, with `list` for a move, and `transitions` the
  ones from the present status that they hold a grant for.
- A right counts for the work item as it was before the change, and for a new one with the caller as its creator. One that is
  missing refuses the whole request. A field that has the value already needs none, unless the caller may not view it.
- Some fields are judged together: `start_date` with `due_date`, and `assignees` with `primary_assignee`. To change one of a stored
  work item also needs `work_item.view_field` for the other one, or the answer would tell its value. Without it the answer is
  403 for every value, and `editableFields` leaves the field out. Whoever changes a field that they may not view can
  keep nothing there that could not be chosen now, such as an assignee who lost access.
- Whoever holds the right for a change can make it without viewing the work item. The answer then has only `id` and
  `updatedAt`. Without the right for any part the work item does not exist for them, and with some it is 403.
- Work starts in a status that counts as `not_started`. Only a workflow without one starts at its first status. A list
  without an [effective workflow](#workflows) holds no work items and answers 409 `LIST_WITHOUT_WORKFLOW`.
- `assignees` are up to 50 user IDs, and `primaryAssigneeId` is one of them. New ones have to be members with an enabled Staff
  identity who could view the work item then. Losing access later leaves an assignment, and leaving the workspace ends it.
  Without `assignees` a new work item goes to the default assignee of the project, if they could view it, and with `[]` to nobody.
- Dates are written as `YYYY-MM-DD`, with `dueDate` not before `startDate`. An empty text or list ends a value.
- `customFields` holds a value for each [custom field](#custom-fields) that the list enables, `null` for none, and for every
  other one that has a value. The latter can only be taken away. A new work item starts with the defaults. A value that the
  field cannot hold, and no value in a required field, answer 400 `VALIDATION_FAILED` on `customFields.<key>`. A work item that
  lacked one before stays editable. References lead to work items that the caller may view. The others are left out of the
  answer, and a change of the field keeps them.
- Another status needs a [transition](#workflows) of the workflow of the list. `expectedStatusId` is the one that the caller
  saw. The requirements judge the values after the change, so one request can add the review link and move the work item.
- The conflicts are 409 `STATUS_CHANGED` when the work item left `expectedStatusId`, and `WORK_ITEM_CHANGED`. Every change adds one entry to the history and an outbox event of the kind
  `work_item.changed`, in the same transaction. Entries hold the names of their time. A change of a field that the reader
  may not view now is left out. What a deleted custom field held is only there for those who may view every field, also
  when another field has its key now. Work items, lists and projects that the reader may not view now appear as `{"isHidden": true}`, and
  so do the cycles and modules of a former project of which they reach nothing. A deleted one is hidden unless they reach a part of every
  project that had the work item. The [audit trail](operations.md#audit-records) records only the refused attempts.
- A key is never given twice, whatever is purged, and a former identifier of the project works in it too.
- `POST …/work-items/{itemId}/archive` and `/unarchive` with `{"updatedAt": "<updatedAt>"}` set a work item aside and end that, with
  `work_item.archive` on it and each sub-item that comes along, as in the [Trash](#trash). What was archived earlier keeps its
  `archivedAt` and does not return with the rest. An archived work item is in no list without `archived=true`, but still at its key and below its
  parent. Every change of it answers 409 `WORK_ITEM_ARCHIVED`, except a deletion, a status that changes with the workflow
  and a move of its parent to another project.
- A display is personal, for each workspace, and ends with the membership. `presentation` is `panel`, `modal` or `page`.
  `propertyOrder` has up to 250 keys of fields, `status.effect` included, and one that names no property is left out of the answer. `collapsedSections` has up to 50
  names of the web application.
- Start a query for work items at `VisibleRecords` with `workItemAccess` in `internal/data/work_item.go`, so that counts and
  pages hold nothing that the caller may not view.

#### Queries of work items

`POST /api/v1/workspaces/{workspaceId}/work-item-query` finds work items and changes nothing. Every member of the request can be
left out:

```json
{
  "projectId": "<project ID>",
  "filter": {
    "all": [
      {"condition": {"field": "assignees", "operator": "is_any_of", "operands": [{"me": true}]}},
      {
        "any": [
          {"condition": {"field": "due_date", "operator": "on_or_before", "operands": [{"relativeDate": {"unit": "week", "offset": 0}}]}},
          {"condition": {"field": "environment", "operator": "is_empty"}}
        ]
      }
    ]
  },
  "sorts": [{"field": "priority"}, {"field": "due_date", "descending": true}],
  "groupBy": "status",
  "timeZone": "Asia/Jakarta",
  "limit": 50
}
```

The answer has `items` as the list of work items shows them, `total`, `groups` with a `value` and `count` each, and `nextCursor`
unless it is the last page. The next page is the same request with that as `cursor`.

To show custom fields too, and to fill groups without one request for each, add these members:

```json
{"groupBy": "status", "groupLimit": 20, "fields": ["environment", "related"]}
```

```json
{
  "items": [],
  "total": 31,
  "groups": [
    {
      "value": "<status ID>",
      "count": 30,
      "items": [{"id": "<work item ID>", "key": "ATL-142", "customFields": {"environment": null, "related": ["<work item ID>"]}}],
      "nextCursor": "<cursor>"
    }
  ],
  "references": [{"id": "<work item ID>", "key": "ATL-7", "title": "Sign in fails"}]
}
```

- The place is at most one of `projectId`, `folderId`, which includes everything below the folder, and `listId`. `query` and
  `archived` are those of the list.
- A node of `filter` is one of `all`, `any` and `condition`. A condition can be inside up to 5 groups, and there can be 100.
- An operand is one of `text`, `boolean`, `"me": true` and `relativeDate`. The text is an ID, a text, a decimal number, a date as
  `YYYY-MM-DD` or a moment in RFC 3339.

| Fields | Operators |
| --- | --- |
| `title`, `description`, `review_link` and custom texts, in any case | `contains`, `does_not_contain`, `equals`, `does_not_equal` |
| `status`, `status.effect`, `type`, `priority`, `estimate`, `labels`, `cycles`, `modules`, `project`, `list`, `parent`, custom selects and work items | `is_any_of`, `is_none_of` |
| `assignees`, `primary_assignee`, `created_by` and custom people, also with `me` | `is_any_of`, `is_none_of` |
| `start_date`, `due_date`, `created_at`, `updated_at` and custom dates | `equals`, `does_not_equal`, `before`, `after`, `on_or_before`, `on_or_after`, `between` |
| Custom numbers | `equals`, `does_not_equal`, `less_than`, `less_than_or_equal`, `greater_than`, `greater_than_or_equal`, `between` |
| Custom checkboxes | `equals`, `does_not_equal` |
| Any of these that can lack a value | `is_empty`, `is_not_empty` |

- `is_none_of`, `does_not_contain` and `does_not_equal` also find what has no value.
- `relativeDate` is a whole day, week or month, `offset` units after the present one. `equals` is within it, `before` before it
  starts and `after` once it is over. A date compared with a moment is a whole day too, also when the clocks change at its
  midnight. The time zone and the first day of the week are those in the preferences of the caller. `timeZone` counts while
  they leave it to the device, and without both it is UTC.
- Up to 3 `sorts` order the work items. What has no value comes last either way, and equal ones the newest first. Priorities,
  types and options come in their order, statuses in that of their workflow, estimates in that of the scales and then of their
  values, and people, labels, cycles, modules and places by name.
  A project, folder or list that the caller does not reach has no name for them, and neither have its labels. The order does not
  tell it: such values come last either way like missing ones, and their groups follow the named ones by ID.
- `groupBy` counts the work items by any field but texts, numbers and moments. One with several labels, cycles, modules or people is in each of
  their groups, and `total` counts it once. `group` with the `value` of one shows only its items, and leaves `total` and `groups` as they are.
- `groupLimit`, up to 100, gives each of the first 50 groups its first `items`, and a `nextCursor` when more follow, which continues the same query
  with the `value` as `group`. The other groups have only their `count`. The `items` beside `groups` are empty then, and `limit`
  counts for nothing. It needs `groupBy`, and neither `group` nor `cursor`.
- `schedule` keeps the work items with a place in some days, and is either `{"from": "2026-03-01", "to": "2026-03-31"}`, both included and at
  most 400 days, or `{"undated": true}`. A work item is on every day from its start to its due date, or on the day of the only date. One without
  either is undated.
- `itemIds` are 1 to 100 work items, and the query finds no others. One that does not match, that is gone or that the caller may not view is just
  missing. After a [live update](#live-updates) this tells which of the changed ones are in a view now.
- `myWork` keeps one group of the [personal work](#my-work) of the caller.
- These three narrow the query like `filter`: for `total`, `groups` and every page, and together with all other members.
- `fields` are the keys of up to 50 custom fields. Each work item then has `customFields` with these as `GET …/work-items/{itemId}` shows
  them: `null` for no value, and none that the caller may not view there or that the list does not enable, unless it has a value. `editableFields` includes
  those of them that the caller may change. `references` names the work items in the values. The names of people are those of the members,
  and the names of options are in the definition of the field.
- `estimate` takes the ID of a value of an estimation scale. Only an estimate in the present scale of the project counts, so there is none
  while the project does not estimate. `cycles` and `modules` take the IDs of those that have the work item now, also of closed cycles and
  archived modules, but only of the project where the work item is. A closed cycle of a former project does not count. With several IDs `is_any_of` finds a work item once, whatever number of them has it.
- A field that the caller may not view on a work item counts as having no value there, in the filter, the schedule, the order, the groups and
  every count. With a hidden start date a work item is only on the day when it is due, and with both dates hidden it is undated. So does a reference to a work item that they may not view.
- 400 `VALIDATION_FAILED` names everything that is wrong at its position, such as `filter.all.1.any.0.condition.field` or `fields.0`. A field that
  does not exist, that was deleted and that the caller may view nowhere get the same answer there. `operator` and `operands.0` stand for an
  operator that the field does not have and a value that it cannot have. A wrong range fails on `schedule`, `schedule.from` or `schedule.to`.
- `cursor` belongs to one caller and one query. Only `limit` and `fields` may differ. Any other one fails on `cursor`.

#### My Work

Everybody finds their own work of a workspace in eight groups, over all projects that they reach. `myWork` in a [query](#queries-of-work-items) names one, and
every other member of the query works with it.

| `myWork` | Finds |
| --- | --- |
| `today`, `overdue`, `upcoming`, `no_due_date` | Open work items that are assigned to the caller, by their due date |
| `completed` | Completed ones that are assigned to the caller, without cancelled ones |
| `created` | Open ones that the caller created |
| `subscribed` | Open ones that the caller [follows](#following-a-work-item) |
| `delegated` | Open ones to which the caller assigned somebody else who is still assigned |

- `GET /api/v1/workspaces/{workspaceId}/my-work/counts?timeZone=Asia/Jakarta` answers how many work items each group has: `today`, `overdue`, `upcoming`,
  `noDueDate`, `created`, `subscribed`, `delegated` and `completed`.
- A day begins at midnight in the time zone of the preferences, or in `timeZone` while they leave it to the device. So a work item can be in another group after midnight
  without a [live update](#live-updates).
- Open is what is neither completed nor cancelled. Archived work items are in no group, unless the query asks for them with `archived`.
- A field that the caller may not view on a work item has no value there. With a hidden due date the work item is in `no_due_date`, and with hidden assignees only in
  `created` and `subscribed`.
- Whoever creates a work item assigned its first assignees, also the default one of the project. An assignee who stays through later edits keeps who assigned them. For
  assignments from before this version the history tells it, as far as it knows.
- To plan a work item for another day, [change](#work-items) its `dueDate`. Nothing in the [inbox](#inbox) changes the groups, except following a work item.
- [Saved views](#saved-views) with `inMyWork` keep personal selections.

#### Workspace search

Send `POST /api/v1/workspaces/{workspaceId}/search` as a Staff member of the workspace.
With `{"query":"rapat hari"}` the response gives `results` and the `total` visible to the caller.
The first 30 matches come back, with an exact work item key first, names before passages and comments,
then title and ID within each group. Use a current or former project identifier or work item key in any case.
For text, type up to 200 characters. PostgreSQL matches consecutive words in order, with a prefix for
the last word, using the same `simple` configuration for English and Indonesian.

Search covers project, folder, list, member, cycle, module and saved view names, work item and page titles,
current page text and the comments and replies on both kinds of document. The Trash, old versions and
deleted comments stay out. A result gives its `kind`, `id`, `title`, current `key` where applicable,
and a plain-text `snippet` for a passage or comment. Treat every string as text. A comment names its
current subject, a view its place, a member its position in the list, and a cycle or module its project.
The page worker indexes text after an edit. An older revision stops matching immediately.

Send `{"recentIds":["<result ID>"]}` without a query to check up to ten distinct results again in the
order given. Both forms use the caller's current permissions in one snapshot for titles, excerpts,
destinations and the count. The API keeps no history of search terms.

#### Saved views

A saved view is a tab over the work items of the workspace, a project, a folder or a list, or over [My Work](#my-work). It holds a
[query](#queries-of-work-items) and how to show the result, never work items, and gives access to none. The paths follow
`/api/v1/workspaces/{workspaceId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/work-item-views?listId=<list ID>` | Reaching the place | Lists the shared views there and those of the caller, in the order of the caller |
| `POST …/work-item-views` with `{"listId": "<list ID>", "name": "Urgent", "visibility": "shared", "layout": "board", "definition": {"groupBy": "status"}}` | Reaching the place | Adds a view, a personal one without `visibility` |
| `GET …/work-item-views/{viewId}` | Finding it | Shows a view |
| `PATCH …/work-item-views/{viewId}` with `{"updatedAt": "<updatedAt>", "name": "Now"}` | Being the owner, or for a shared one `workspace.update`, `project.update`, `folder.update` or `list.update` at its place | Changes the given fields. `definition` replaces the whole former one |
| `POST …/work-item-views/{viewId}/duplicate` with `{"name": "Mine"}` | Finding it | Adds an independent personal copy to the same place |
| `DELETE …/work-item-views/{viewId}` | That of a change | Deletes the view for everybody |
| `POST …/work-item-views/{viewId}/publish`, `POST …/work-item-views/{viewId}/withdraw`, `GET …/work-item-views/{viewId}/publications` | See [public views](#public-views) | Lets readers without an account in, ends that, and tells who did |
| `PUT …/work-item-views/order` with `{"listId": "<list ID>", "ids": ["<view ID>"]}` | Reaching the place | Arranges the tabs of the place for the caller alone |

- The place is at most one of `projectId`, `folderId` and `listId`, and the workspace without them. It never changes, but a folder
  or list that moves takes its views along, and the access to them follows. A place that the caller does not reach
  answers 404, also when they can view a single work item there. Every member reaches the workspace.
- `"inMyWork": true` instead of these, or `?inMyWork=true`, is the place of [My Work](#my-work). Every member has views of their own there, and a shared one
  answers 400 `VALIDATION_FAILED` on `visibility`.
- `visibility` is `personal` or `shared`, and `layout` is `list`, `board`, `calendar`, `spreadsheet`, `gantt` or `timeline`. Nobody but
  its owner can find a personal view, whatever they hold. `canEdit` says whether the caller may change the view.
- `definition` has the members `query`, `archived`, `myWork`, `filter`, `sorts` and `groupBy` of a query, and `properties`, the keys of the fields to
  show in their order, which are those of a query. Without `properties` the layout decides. `me` and relative dates stay as they are, so a view means something
  else for each viewer. Send these members with the place to `work-item-query` to get its work items.
- `options` in the definition has the settings of single layouts. Each member can be left out, and stays while the view has another layout:

| Member | Holds |
| --- | --- |
| `"spreadsheet": {"columnWidths": {"title": 300}}` | Widths of 60 to 800 pixels by the key of a field, as in `properties` |
| `"calendar": {"scale": "month"}` | `month` or `week` |
| `"gantt": {"scale": "week", "links": [{"kindId": "<kind ID>", "first": "outward"}]}` | `day`, `week` or `month`, and the directional [kinds](#relationships) to draw, each once |
| `"timeline": {"scale": "month"}` | `week`, `month` or `quarter`. The rows are the groups of `groupBy` |

- `first` is the end that comes first in time: `outward` for the work item that reads the `name` of the kind. Without `links` the client chooses: of
  the kinds of a new workspace it draws the one with the `outwardKey` `blocks`, `outward` first, and the one with `depends_on`, `inward` first. These keys stay
  when somebody renames the kinds. An empty `links` draws none.
- A definition is validated when it is saved: 400 `VALIDATION_FAILED` on positions such as
  `definition.filter.all.0.condition.field`, `definition.sorts.0.field`, `definition.groupBy`, `definition.properties.0`, `definition.options.spreadsheet.columnWidths.cost`
  and `definition.options.gantt.links.0.kindId`, and on `definition` for more than 64 KiB.
- What a view names can be gone later, or hidden from another viewer. `problems` lists the positions that the caller cannot use now,
  without telling these two apart. The definition stays whole, and its query fails while a problem is in `filter`, `sorts` or `groupBy`. An
  edit may leave such a part as it is or take it away, so a view can be renamed and repaired one part at a time. Anything that is new or
  different has to be possible.
- Views that the caller did not arrange come last, the oldest first. An order ignores IDs of views that the caller does not find.
- Somebody else who ends the sharing leaves the view to its owner. That answers 400 `VALIDATION_FAILED` on `visibility` when
  the owner left the workspace. Personal views and orders end with the membership. Shared views stay, and have no `owner` once the account is deleted.
- The Trash hides the views of a place and brings them back with it, and a purge deletes them. In an archived project every
  change but an order answers 409 `PROJECT_ARCHIVED`.
- A view can be added while the caller finds fewer than 100 in the place, and it has up to 100 shared ones. The conflict of an edit is 409
  `SAVED_VIEW_CHANGED`. The [audit trail](operations.md#audit-records) records changes of shared views, but nothing about personal ones.

#### Public views

A board is a saved view with the layout `board`. Each view that is `shared` at a project, a folder or a list can be published on its own, to everybody who has
its link. Both gates have to be open for each request: [public sharing](#public-sharing) in the installation, and the publication of this view.

| Operation | Permission | Does |
| --- | --- | --- |
| `POST …/work-item-views/{viewId}/publish` | `view.publish` at the place, the right to change the view, and to view everything that readers get | Publishes the view and shows it. A view whose link works keeps it. Answers 409 `SAVED_VIEW_NOT_PUBLISHABLE` while `publicationProblems` has a position, and 409 `PUBLIC_SHARING_DISABLED` while the installation lets nobody in |
| `POST …/work-item-views/{viewId}/withdraw` | `view.publish` at the place, or the right to change the view | Ends the link for good, also while public sharing is off and in an archived project |
| `GET …/work-item-views/{viewId}/publications` | Finding the view | Lists who published and withdrew it and when, as for a [page](#public-pages) |
| `POST /api/v1/public/views/read` with `{"token": "<token>"}` | None | Shows the view with its work items |

Every view tells its members in `publication` who else can read it, with the members of a [page](#public-pages). `publicationProblems` names what keeps the view from
being public, whoever asks, and `publicColumns` the columns that readers will get, the title first. Publishing and withdrawing are [live updates](#live-updates) of the views. The presets Owner and Admin have `view.publish`.

**Fields.** Readers see the title and the columns of the view, as far as this table allows them. Any other column is left out without a trace, and does not stop a publication.
A view without a choice of its own shows `status`, `type`, `priority`, `due_date` and, unless it is of one list, `list`. The field of the groups is a column too, and so are
`start_date` and `due_date` in the layouts `calendar`, `gantt` and `timeline`. A board without `groupBy` has the groups of the status.

| Field | Public | Because |
| --- | --- | --- |
| `title`, `status`, `status.effect`, `type`, `priority`, `labels`, `start_date`, `due_date`, `created_at` | Yes | They are what a roadmap is about. A status, type, priority and label come with their name and color |
| `estimate` | Yes, as its label | It is a plain size, and only there when the view shows it |
| `list` | Yes, its name | It is a part of the published place. The folders around it are not named |
| Custom numbers, amounts, percentages, dates, moments, checkboxes and selects | Yes | Their values have a fixed form |
| Custom texts, long texts, links and addresses | No | They can hold anything, also what is about a person |
| `assignees`, `primary_assignee`, `created_by` and custom people | No | Nobody asked these people, so readers learn no name, and not that somebody is assigned |
| `parent` and custom work items, relationships and the `links` of a `gantt` | No | They lead to work items that can be anywhere |
| `cycles`, `modules`, `project`, `review_link` | No | They are something else, which nobody published |
| `updated_at` | No | It also tells about changes of what readers do not see |
| `description`, comments, history, files, hours, approvals | No | The team wrote them for itself |
| The key of a work item, such as `ATL-142` | No | It names the project and tells how many work items there are |

**What is hidden tells nothing.** A view can be found, ordered and grouped only by columns that readers see. So a filter or a sort by any other field is a problem at its
position, such as `definition.filter.all.0.condition.field` or `definition.sorts.0.field`, and so are `me`, which needs a person, `definition.archived` and `definition.myWork`.
Show the field as a column, or take the part away. Whoever sees the `status` also gets its effect, so that one is fine. A `query` finds titles alone, because the key is no column. Where the sorts make
no difference the newest come first, as for members.

**Work items.** Readers get those in the place of the view and below, neither archived nor in the Trash. They are somebody who holds nothing but the right to view this place and
the public columns, whoever published it. So a private project or restricted folder below stays closed, and its work items are in no row, number, group or order. Publishing a view of a
restricted folder itself opens that one. No later change of the rights of a member, not even of the publisher, changes what readers get. That is why a publisher needs the right
to view all of it when they publish, in every folder below that does not stand for itself.

Who can change what readers see later:

- New and changed work items are public at once if the view finds them. So is another name of the view, status, list, label or option.
- After a change of `layout` or `definition` the link goes on if whoever made it could publish the view as it is now. A change by anybody else closes it, whatever it is, so an edit without
  `view.publish` never shows more. `isPublished` stays true and `isOpen` is false. The link works again when the view is as it was, and publishing the view makes a new link. `options` only
  say how to draw the columns and close nothing.
- A definition that cannot be public closes the link too, and so does the deletion of a custom field that readers see. That one is for good: another field can get the key of the
  former one and has other values, so publish the view again. A view with custom fields from before the server compared them needs that too.
- To make the view personal withdraws it, because only its owner would find it then. Sharing it again publishes nothing. A copy is a view of its own, and to delete a view ends its link and its history.

What else closes a link, as for a [page](#public-pages):

- A place in the Trash. A restoration opens the link again, and a purge ends it with the view.
- A restriction of the folder of the view, or one above it, or of the project, unless it was there at the publication: to keep a place to some people counts more than an earlier choice to show it to everybody. A move
  below a restricted folder does the same, and any other move changes nothing. The link works again without the restriction. A restriction further below only takes work items away.
- An archived project stays readable, and so do its public views. Nobody can publish there.
- A publisher who loses the permission, leaves or has their account deleted leaves the publication as it is.

A reader gets:

```json
{
  "name": "Roadmap", "layout": "board", "groupBy": "status", "total": 2,
  "columns": [{"key": "title", "kind": "text", "isPercentage": false}, {"key": "status", "kind": "choice", "isPercentage": false},
    {"key": "cost", "kind": "number", "name": "Cost", "currency": "IDR", "isPercentage": false}],
  "options": {"columnWidths": {}},
  "groups": [{"value": "<opaque>", "choice": {"name": "Pending", "color": "#8b8d98", "effect": "not_started"}, "count": 2, "nextCursor": "<cursor>",
    "items": [{"title": "Offline mode", "values": {"status": {"choices": [{"name": "Pending", "color": "#8b8d98", "effect": "not_started"}]}, "cost": {"text": "12.5", "choices": []}}}]}],
  "items": []
}
```

- `kind` is `text`, `choice`, `date`, `moment`, `number` or `flag`. An amount of money has a `currency`, and `isPercentage` says that 40 means 40 %. A value has `choices`, a `text` or a `flag`. A work item without a value in a column has no entry in `values`.
- A view with groups answers with the first 20 work items of each of the first 50 groups and with the number of the others, and one without groups with the first 50 `items`. `"group"` with the
  `value` of a group shows 50 `items` of it alone, and `"cursor"` with a `nextCursor` goes on, for a group together with its `group`. Any other member of the request fails with 400
  `VALIDATION_FAILED`, whatever the token is. Relative dates are in UTC with weeks from Monday, because the reader has no say in them.
- There is no filter in the answer, and no ID of a work item. Where members get an ID, the `value` of a group is text that only the server can read, and so is every cursor.
  Both mean something for this publication alone and stay the same between two answers. They need the
  [`OUTBOX_ENCRYPTION_KEY`](operations.md#configuration) of the server, so with another key a reader starts again.
- Every refusal is the same 404 `NOT_FOUND`: a token that nobody issued or that belongs to a page, a withdrawn or closed view, public sharing that is off, and a `group` or `cursor` that the view does not
  have now. Read the view from the start after one. All replies have `Cache-Control: no-store` and `X-Robots-Tag: noindex`, and each address can read `PUBLIC_THROTTLE_READ` times.
- A view has no files, so no operation gives a download link for its token, before or after a withdrawal: the one of [public pages](#public-pages) answers 404.

`internal/biz/saved_view_publication.go` has the fields and the rules about them, and `internal/biz/public_view.go` the reading. A new field stays hidden until somebody adds it to `publicFields` or `PublicFieldTypes`.

#### Automation rules

An automation rule says what happens to a work item after an event: a trigger, a filter and actions in their order. It belongs to the workspace, a
project, a folder or a list, and applies there and to everything below. A worker [runs](#automation-runs) the enabled ones. The paths follow
`/api/v1/workspaces/{workspaceId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/automation-rules?listId=<list ID>` | `automation.view` or `automation.manage` at the place | Lists the rules that apply there, from the workspace down |
| `POST …/automation-rules` with `projectId`, `name`, `enabled`, `definition`, `grants` and `exclusions` | `automation.manage` at the place, and every grant | Adds a rule, disabled without `enabled` |
| `GET …/automation-rules/{ruleId}` | `automation.view` or `automation.manage` at its place | Shows a rule |
| `PATCH …/automation-rules/{ruleId}` with `{"updatedAt": "<updatedAt>", "enabled": true}` | `automation.manage` at its place, and the grants described below | Changes the given fields. `definition` and `grants` replace the whole former ones |
| `DELETE …/automation-rules/{ruleId}` | `automation.manage` at its place | Deletes the rule |
| `PUT …/automation-rules/{ruleId}/exclusions` with `{"folderId": "<folder ID>"}`, `DELETE …/automation-rules/{ruleId}/exclusions?folderId=<folder ID>` | `automation.manage` at the branch, or at the place of the rule. `DELETE` also needs every grant of the rule at the branch | Keeps the rule away from a branch, or lets it back |
| `POST …/automation-rules/preview` with `projectId`, `filter`, `grants` and `exclusions` | `automation.manage` at the place | Finds the work items of a rule that nobody saved |
| `GET …/automation-rules/{ruleId}/matches?limit=20` | `automation.view` or `automation.manage` at its place | Finds the work items of a saved rule |
| `POST …/work-items/{itemId}/automation-preview` with `{"event": {"kind": "status.entered", "toStatusId": "<status ID>"}}` | `automation.view` or `automation.manage` at the list, and a view of the work item | Tells what each rule there would do about the event |

- The place is at most one of `projectId`, `folderId` and `listId`, and the workspace without them. It never changes, but a folder or list that moves takes its
  rules along. A move stays in its project, so these rules reach the same work items as before. The rules above the new place apply there as the roles do. The presets Owner and Admin hold both permissions.
- `definition` is for example:

```json
{
  "trigger": {"kind": "status.entered", "toStatusId": "<status ID>"},
  "filter": {"all": [{"condition": {"field": "priority", "operator": "is_any_of", "operands": [{"text": "<priority ID>"}]}}]},
  "actions": [{"kind": "assign", "userIds": ["<user ID>"]}, {"kind": "set_due_date", "days": 1}],
  "timeZone": "Asia/Jakarta"
}
```

| `trigger` | Needs | Waits for |
| --- | --- | --- |
| `webhook.received` | An [incoming binding](#incoming-webhooks) | A new event UUID for the bound item |
| `work_item.created` | Nothing | A new work item |
| `status.entered` | `toStatusId`, and `fromStatusId` unless any former status will do | A transition |
| `field.changed` | `field`, the key of a standard or custom field that people edit | Another value |

- `filter` is that of a [query](#queries-of-work-items), without `me`, because a rule has no viewer. Relative dates and days count in `timeZone`. Without
  a choice it is that of the project, and UTC for the workspace.
- A rule acts under an automation identity of its own, whoever caused the event. The identity is no user and no member: it cannot sign in and is in no list of people.
  It holds the `grants` of the rule in its place and below, as those of a role there. They end at a private project and at a restricted folder below the place, and those
  of a list rule count in that list alone.
- A grant has the form of one in a role, with the condition `ALL`. `work_item.view`, `work_item.view_field`, `work_item.edit_field` and `comment.create` are possible, and the
  rule has to hold what it needs:

| For | Grants |
| --- | --- |
| Every rule | `work_item.view` |
| Each field in the filter and the trigger that not everybody sees | `work_item.view_field` for it |
| `assign` with `userIds` | `work_item.edit_field` for `assignees` and `work_item.view_field` for `primary_assignee` |
| `comment` with `text` | `comment.create` |
| `notify` with `userIds` | Nothing |
| `set_due_date` with `days` after the event | `work_item.edit_field` for `due_date` and `work_item.view_field` for `start_date` |

- Nobody can delegate more than they hold. A grant that is new to a rule needs the same grant of the caller, at the place and wherever the rule reaches below it. Another
  `definition` needs all that the rule holds afterwards, so nobody can borrow the grants of a rule. The same goes for enabling a rule, and for letting it back into a branch, where the
  caller needs them. Otherwise it answers 403 `DELEGATION_EXCEEDED`. Taking grants away, disabling, excluding and deleting a rule need only `automation.manage`.
- Whatever a rule names has to be there and visible to the caller: fields, statuses, people, projects, lists and everything else with an ID. 400 `VALIDATION_FAILED` names everything that is
  wrong at its position, such as `definition.trigger.toStatusId`, `definition.filter.all.0.condition.operands.0`, `definition.actions.1` or `grants`. What is hidden, of another workspace or
  unknown gets the same answer.
- What a rule names can be gone later. `problems` lists the positions then, also of missing grants, and the rule does nothing until somebody repairs it. The
  [impact](#workflows) of retiring a status names the rules about it as `automationRules` and counts those that the caller may not see in `hiddenAutomationRules`.
- A rule from a place where the caller may not see any is in the list with `isHidden`, its ID and its state alone, so that they can still exclude their branch. `withheld` lists the parts
  of a definition that are missing because they name something the caller may not view.
- `isExcluded` in the list says that the rule leaves out the place that the caller asked about.
- A preview changes nothing and leaves no trace: no history, no notification and no audit record. It finds only work items that both the rule and the caller may view, with every field in the
  filter. For an event it judges the filter by the work item as it is now and answers `matched`, `disabled`, `excluded`, `broken`, `other_event`, `conditions_not_met` or, when the
  answer would tell something hidden, `withheld`.
- A place has up to 100 rules. The conflict of an edit is 409 `AUTOMATION_RULE_CHANGED`, and an exclusion counts as a change. In an archived project every change answers 409
  `PROJECT_ARCHIVED`. The Trash hides the rules of a place and brings them back with it. The [audit trail](operations.md#audit-records) records every change.

##### Automation runs

A change of a work item and the runs of the rules that wait for it are committed together. A refused change starts nothing: it needs the rights of whoever makes it, whatever a rule could do
afterwards. For each rule that waits for it where the work item is, the change records a run, and an outbox event of the kind `automation.run`, which a [worker](operations.md#background-processing) carries out.
A rule that is disabled or leaves out the place gets no such event: its run is skipped at once.

- `status.entered` waits for a transition, also in an edit of several work items. A status that is replaced with a change of the workflow or of the list starts no rule. `field.changed` waits for every other
  way in which a field gets another value.
- The actions happen in their order, each in a transaction of its own that also stores its result. A run that is taken up again goes on with the first action without a result, so no action has
  its effect twice, however often a worker fails or stops.
- Before each action the rule is judged as it is then. The rest is skipped when the rule was deleted, disabled or got another definition, lacks a grant or names something that is gone, when its place or an exclusion
  no longer lets it reach the work item, when the work item or its project is archived or in the Trash, and when the filter no longer chooses it. The filter does not count for what only the run itself changed.
- An action that the work item refuses, such as a due date before its start date, fails for good, and the next ones still happen. After any other error the event is delivered again, as every
  [event](operations.md#background-processing) is.
- The days of `set_due_date` count from the event in the time zone of the rule, also when the run comes late.
- What a rule does can start other rules. One that ran since the change by a person does not run again, no more than 10 follow one another, and one change by a person causes up to 100 runs.
- Everything that a rule does goes through the same checks as the change of a person, under the grants of the rule at that moment. The history names `{"kind": "automation"}` with the identity and the name of
  the rule as the `actor`, a comment has no `author` and a notification no `actor`. All three have `automation` with `ruleId`, `ruleName`, `identityId`, `runId` and the `initiator`, who made the change that
  began it. This is there for everybody who may view the entry, keeps the name of that time and stays when the rule is deleted. Without the `initiator` their account is deleted. Only who can open the place of
  the rule learns which one it was. For everybody else, and for all once the place is gone or in the Trash, `automation` has `isHidden` without `ruleId`, `ruleName` and `identityId`, the `actor` has neither `id` nor
  `name`, and a mail or push message says "An automation".
- Only who holds `comment.moderate` can edit or delete the comment of a rule, and resolve its thread.
- `notify` puts a notification of the kind `automation` into the [inbox](#inbox) of each of the people who may view the work item, also of the initiator. It cannot be muted. Followers and new assignees hear of the
  other actions as of any change.

##### History of automation runs

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/automation-rules/{ruleId}/runs?limit=20&cursor=<nextCursor>` | `automation.view` or `automation.manage` at the place of the rule | Lists the runs of a rule, the newest first |
| `GET …/work-items/{itemId}/automation-runs?limit=20&cursor=<nextCursor>` | `automation.view` or `automation.manage` at the list, and a view of the work item | Lists the runs of all rules about a work item |
| `GET …/automation-runs/{runId}` | One of the two, and a view of the work item | Shows a run in full. `runId` is that of `automation` in the history, a comment and a notification |

- A run has the rule and its definition as they were at the event, the event as `activityId` with `happenedAt`, the `initiator`, the automation identity as `identityId`, and its `state`:

| `state` | Means |
| --- | --- |
| `pending` | A worker still has to finish it |
| `done` | Every action had its effect |
| `failed` | An action was refused, or every attempt met an error: `attempts_exhausted` |
| `skipped` | It ended before the first action or between two, for its `reason` |
| `withheld` | The outcome would tell the caller about a field that they may not view on the work item |

| `reason` of a skipped run | Means |
| --- | --- |
| `rule_disabled`, `excluded` | The rule was disabled, or left out the place of the work item, at the event or later. Without `attempts` it was at the event |
| `conditions_not_met` | The filter did not choose the work item, or no longer |
| `loop`, `chain_limit` | The rule ran before in the same chain, or the chain got too long |
| `rule_deleted`, `rule_changed`, `rule_broken`, `missing_grant` | The rule is gone, has another definition, names something that is gone, or lacks a grant |
| `out_of_place`, `work_item_unavailable` | The work item left the place of the rule, or is archived or in the Trash |

- `chain` has the runs that led to this one, the first one first. It is empty when a person made the change.
- `actions` has the result of each action at its position in the definition: `pending`, `done`, `failed` with the code of the refusal, or `skipped`. `attempt` is the number of the attempt that took it.
- `attempts` keeps every attempt with its times and its `outcome`: `finished`, `error`, `interrupted` when the worker stopped, `lost` when it was killed, or `running`. `stoppedAtAction` is the position of the
  action that it did not get past. The next attempt goes on there and changes nothing about the earlier ones, so there is no other way to repeat a run. When no attempt is left the run fails, also when
  the last worker was killed.
- Every request applies the rights that the caller has then. A run about a work item that they may not view is missing, and so is one that a change of a field started which they may not view there. Both answer 404.
  A definition loses the parts in `withheld`, as that of a [rule](#automation-rules) does. When the caller may not view a field in the filter, all results are hidden. The result of `assign` and `set_due_date` is hidden from who
  may not view both fields that decide about it: the assignees and the primary one, or the start and the due date.
- A rule from a place where the caller may not see any is hidden in the runs of a work item, with its outcome. In a `chain` such a rule is hidden as well.
- Who may view a work item but no automation gets 403, and knows of a run what `automation` in the history says.
- The runs stay when the rule is deleted, with `isDeleted`, for whoever has the permission at its former place. Once that place is gone too, the rule is hidden from everybody. A run goes with its work item.
  Nothing else ends it: the history has no retention, and a disabled rule adds a skipped run with a copy of its definition for each event that it waits for. So `automation_runs` grows with the work.

#### Live updates

`GET /api/v1/live` opens a WebSocket that tells a client what to read again. It carries IDs and never values: the client
reads those through the operations above, which apply its rights. Every message is a JSON object with a `type`.

| The client sends | The server answers |
| --- | --- |
| `{"type":"authenticate","accessToken":"<access token>"}`, within 5 seconds and before anything else | `{"type":"ready"}` |
| `{"type":"subscribe","workspaceId":"<workspace ID>"}` | `{"type":"subscribed","workspaceId":"…"}`, or `{"type":"refused","workspaceId":"…"}` for a workspace where the caller is no member who acts as Staff, and for a sixth one. Both repeat the ID as the client wrote it, and so do later messages |
| `{"type":"unsubscribe","workspaceId":"<workspace ID>"}` | Nothing |

| The server sends | When |
| --- | --- |
| `{"type":"work_items","workspaceId":"…","changed":["<ID>"],"removed":["<ID>"]}` | Work items changed. The viewer may view those in `changed`, and no longer those in `removed`, which moved, lost an assignee, or are in the Trash or purged |
| `{"type":"pages","workspaceId":"…","changed":["<ID>"],"removed":["<ID>"]}` | [Pages](#pages) changed: their title, their place or what the viewer may do there. The viewer may view those in `changed`, and no longer those in `removed`. A page shows the titles of those above it, so read it again when one of its ancestors is in `changed` |
| `{"type":"comments","workspaceId":"…","changed":["<ID>"]}` | The [discussion](#comments) of these work items changed, and with it their history, but nothing else about them. The viewer may view each |
| `{"type":"approvals","workspaceId":"…","changed":["<ID>"]}` | An [approval request](#approvals) of these work items is new or changed, and with it their history. The viewer may view each |
| `{"type":"automation_runs","workspaceId":"…","changed":["<ID>"]}` | An [automation run](#history-of-automation-runs) about these work items began or went on. The viewer may view each, and the automation rules at its place or above |
| `{"type":"page_comments","workspaceId":"…","changed":["<ID>"]}` | The same for the [discussion](#discussions-of-pages) of these pages |
| `{"type":"inbox","workspaceId":"…"}` | The [inbox](#inbox) or the [reminders](#reminders) of the viewer changed there, in any tab or by a worker. Nobody else gets this message |
| `{"type":"views","workspaceId":"…"}` | A shared [saved view](#saved-views) changed in a place that the viewer reaches, or who else can read it |
| `{"type":"refresh","workspaceId":"…"}` | Read everything again: roles, members, projects, folders, lists, workflows, fields, catalogs, estimation scales, cycles, modules, triage statuses or [intake forms](#intake) changed, somebody submitted an [intake request](#triage), decided about it or wrote in its discussion, more than 100 work items or pages did at once, those that show them included, or messages were lost |
| `{"type":"refused","workspaceId":"…"}` | The membership ended, and with it the subscription |

- Subscribe first and read afterwards, so that nothing is missed in between. A message can arrive twice, late and after a newer
  one, and one message can stand for several changes. After a reconnect, read everything again.
- Whoever begins to [follow](#following-a-work-item) a work item or a page or stops gets it in `changed`, in all of their connections. Nobody else does.
- The same goes for whoever has [time](#time-on-work-items) on a work item that changes. Others with a right to it learn of it when they read again.
- Work items that get an estimate, or go into or out of a cycle or module, are in `changed`. A cycle that starts, closes or hands
  its work on is a `refresh`, because it changes what others count.
- A work item is in `changed` as well when it shows another one that got a new title or key, went to the Trash or came back:
  its parent, or one in a custom field.
- A client may send 60 messages at once, and one more for each second that passes. One that sends more is closed with 4429.
  Subscribing again to a workspace changes nothing and is answered with `subscribed`.
- Send `authenticate` with a new access token before the former one expires. The answer is `ready` again and the subscriptions stay.
  The token has to belong to the same session and identity.
- The access token belongs in that message only. The address, headers and logs never hold it. A browser page needs an origin that may
  [call the API](operations.md#one-address-or-two-hosts), or gets 403.
- Rights count as they are in the database when a message is sent. Whoever loses a grant gets `refresh`, and nothing more
  about what it covered. While Redis or the database does not answer, nothing is sent.
- A message has at most 16 KiB. The server pings every 25 seconds.

| Close code | Meaning | What a client does |
| --- | --- | --- |
| 4400 | A message is no JSON or has an unknown type | Nothing: this is a mistake in the client |
| 4401 | No valid access token in time, it expired, or it belongs to another session or identity | Refresh the token and connect again |
| 4403 | The session ended, changed its identity, or lost the account | Connect again only with a token issued afterwards |
| 4408 | The client reads too slowly. One that reads nothing for 5 seconds loses the connection without a code | Connect again |
| 4429 | The user has 20 connections to this replica, or this one sent too many messages | Close another connection or send less, and connect again after a minute |
| 4503 | The server stops, or cannot reach Redis or the database | Connect again after a growing, random delay |
| 1009 | A message is too long | Nothing, as for 4400 |

Every API replica and worker announces its changes in the Redis channel `live:changes` once they are committed, and every API replica
listens there. Who may view a work item is read from the database when a replica delivers the change, not when it is announced.
`recordingPool` in `internal/data/recording.go` sees each statement of the application. An operation that writes
a table which `tableEffects` does not list there causes a `refresh`, so describe a change more precisely where that is too much. One that
changes sessions names them with `noteSessions`, or else every replica checks all of its connections. A
new kind of event gets a field in `biz.WorkspaceChange` and its meaning for a viewer in `liveEvents`. What an [automation rule](#automation-runs) changes is announced like the change of a person, and its runs are in `automation_runs`. Changes made with `psql` announce
nothing.

#### Drafts and templates

A draft keeps a work item that somebody has not created yet, and a template holds what new ones can start with. Neither
gives a right. The paths follow `/api/v1/workspaces/{workspaceId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/work-item-drafts`, `GET …/work-item-drafts/{draftId}` | Member, for their own | Lists the drafts without descriptions and custom fields, the last changed first, or shows one |
| `POST …/work-item-drafts` with `{"listId": "<list ID>", "templateId": "<template ID>", "values": {"title": "Sign in fails"}}` | Member | Saves a draft. Every member can be left out |
| `PATCH …/work-item-drafts/{draftId}` with `{"updatedAt": "<updatedAt>", "values": {"title": "Sign in"}}` | Member, for their own | Changes the given fields. `values` replaces all former ones |
| `DELETE …/work-item-drafts/{draftId}` | Member, for their own | Deletes a draft |
| `POST …/work-items` with `"draftId": "<draft ID>"` | That of the creation | Creates the work item from the request and ends the draft |
| `GET …/work-item-templates?listId=<list ID>` | `work_item.create` there, or managing them | Lists the templates of the workspace and of the project. Without `listId` those that the caller manages |
| `POST …/work-item-templates` with `{"projectId": "<project ID>", "name": "Bug report", "description": "", "values": {"title": "Bug"}}` | `project.update` there, or `work_item.configure` without `projectId` | Adds a template for the project or the workspace |
| `PATCH …/work-item-templates/{templateId}`, `DELETE …/work-item-templates/{templateId}` | The same | Changes the given fields, or deletes the template |
| `GET …/lists/{listId}/work-item-form?draftId=<draft ID>` or `?templateId=<template ID>` | `work_item.create` there | Shows what the draft or template offers in this list |

- `values` has the members of a creation besides `listId`, each optional, and up to 256 KiB together in one request.
- Nobody but its user can reach a draft, whatever they hold, and it ends with the membership. It takes values that are not
  valid now, and stays readable when its list is gone. A member has up to 100 in a workspace.
- One draft becomes one work item. A second submission answers 409 `WORK_ITEM_DRAFT_USED`, and a refused creation keeps the draft.
- A template is validated when it is saved: 400 `VALIDATION_FAILED` on a member such as `values.typeId`. It has no parent and names no
  work items, and only one of a project has labels and an estimate. What it names can be gone later. An edit can send that back unchanged.
  The workspace and each project have up to 100.
- Who may not view a field does not see its value in a template. Their change leaves it as it is.
- The form answers in `values` only what the caller may set in this list now, with the names in `people` and `items`. `dropped`
  names the rest by `key` and present `name`, and `hasHiddenDropped` says that something is missing that they may not know.
- The conflicts of an edit are 409 `WORK_ITEM_DRAFT_CHANGED` and `WORK_ITEM_TEMPLATE_CHANGED`. The
  [audit trail](operations.md#audit-records) records changes of templates, but not of drafts.

#### Recurring work items

A schedule gives a list new work items, each with its own key, status and history. It needs `recurring_work_item.manage` at the list, which the presets Owner and Admin hold.
The paths follow `/api/v1/workspaces/{workspaceId}`.

| Operation | Permission besides | Does |
| --- | --- | --- |
| `GET …/recurring-work-items?listId=<list ID>` | | Lists the schedules by name. Without `listId` those of every list where the caller manages them |
| `GET …/recurring-work-items/{scheduleId}` | | Shows one with its `next` date |
| `POST …/recurring-work-items/preview` | Creating the work item | Shows the next 10 dates from now for the members of a creation, and saves nothing. `name` is not one of them, and `values` can be left out |
| `POST …/recurring-work-items` with `{"listId": "<list ID>", "name": "Servers", "recurrence": {"pattern": "weekly", "weekdays": ["monday"]}, "timeZone": "Asia/Jakarta", "startDate": "2027-03-01", "timeOfDay": "09:00", "values": {"title": "Check the servers"}}` | Creating the work item | Adds a schedule. `endDate` is optional |
| `PATCH …/recurring-work-items/{scheduleId}` with `{"updatedAt": "<updatedAt>", "timeOfDay": "10:00"}` | Creating the work item | Changes the given fields. `recurrence` and `values` replace all of the former ones, and an empty `endDate` removes the end |
| `POST …/recurring-work-items/{scheduleId}/pause` with `{"updatedAt": "<updatedAt>"}` | | Pauses it. Everything else about it stays |
| `POST …/recurring-work-items/{scheduleId}/resume` with `{"updatedAt": "<updatedAt>"}` | Creating the work item | Goes on with the next date from now |
| `DELETE …/recurring-work-items/{scheduleId}` | | Deletes it. Its work items stay |
| `GET …/recurring-work-items/{scheduleId}/occurrences?limit=20&cursor=<nextCursor>` | | Shows what became of its dates, the latest first. `failedOccurrences` of the schedule counts those that still have a failure |
| `POST …/recurring-work-items/{scheduleId}/occurrences/{occurrenceId}/retry` | | Tries a failed date again and answers with the result |

- A `recurrence` has a `pattern` and what that needs, and nothing else:

  | Pattern | Needs | Falls on |
  | --- | --- | --- |
  | `daily` | | Every day |
  | `weekly` | `weekdays` | These days of each week |
  | `monthly` | `day` | This day of each month |
  | `quarterly` | `quarterMonth`, `day` | This day of the first, second or third month of each quarter |
  | `custom` | `interval` and `unit`: `day`, `week` with `weekdays`, or `month` with `day` | Every so many units from the start date. The first week begins on that date, and the first month is that of the calendar |

- In a month without the `day` its last one counts. The dates and the time count in `timeZone`, whatever anybody prefers. A time that a clock change skips comes as if the clocks
  had not changed, so 02:30 becomes 03:30, and of a time that comes twice the first one counts.
- `values` are those of a [template](#drafts-and-templates), but need a `title`. They have to be possible in the list when somebody saves or resumes the schedule: otherwise the answer is that of the creation of a
  work item, on a member such as `values.typeId`. A schedule without any date from now on answers 400 `VALIDATION_FAILED` on `endDate`.
- Whoever saves or resumes a schedule becomes its `responsible` person and has to hold every right for its work items. Without a right to view a value they only learn from `hasHiddenValues` that there is one. It stays in
  their change, but answers 403 `AUTH_FORBIDDEN` when they could not set it, when it is not possible any more, or when they name another list.
- Every change counts from now. What was due during a pause does not come later, and work items that are there stay as they are.
- An edit, a pause and a resume of a former state answer 409 `RECURRING_WORK_ITEM_CHANGED`. To pause a paused schedule or to resume one that runs changes nothing.
- A schedule stays when its list goes to the Trash, with `isAvailable` false, and can get another list. It goes when the list is purged. In an archived project it can only be paused. A list has up to 100.
- The [audit trail](operations.md#audit-records) records every change.

Every `RECURRENCE_DISPATCH_INTERVAL` each worker looks in PostgreSQL for schedules that are due. It locks the workspace, looks again, and stores the work item, its first history entry, the
occurrence and the next date in one transaction. So several workers and restarts create each work item once. When no worker ran for a while, every date that passed gets its own, the oldest first.

- A work item is created with the access of the `responsible` person at that moment and under the rules of an ordinary creation. Its history begins with `created_by_schedule`, and it shows the schedule in `sourceSchedule`:
  the name and date of that time, for whoever may view the work item, and an `id` as long as the schedule exists, for whoever manages it.
- An occurrence is `created` with its `item`, or `failed` with a `failure`. A failure leaves no work item and takes no key, and the schedule goes on with its next date. `item` is missing once the work item is deleted and for callers who may not view it.

  | `reason` | Repair |
  | --- | --- |
  | `RESPONSIBLE_DELETED`, `RESPONSIBLE_NOT_MEMBER` | Somebody else saves the schedule and becomes responsible. The second one is also about a missing Staff identity |
  | `PERMISSION_LOST` | Give the responsible person the rights to manage schedules in the list and to create the work item with every value, or have somebody else save the schedule |
  | `LIST_UNAVAILABLE` | Restore the list from the Trash, or choose another one |
  | `PROJECT_ARCHIVED` | Unarchive the project |
  | `LIST_WITHOUT_WORKFLOW` | Choose a workflow for the list or the project |
  | `VALUES_REFUSED` | Change the values in `fields`. `isMissing` is a required field without a value. `hasHiddenFields` says that there are fields that the caller or the responsible person may not view |

- A retry uses the schedule as it is now, and its responsible person stays. It answers 200 also when it fails again. A date that got its work item keeps it, so a second retry creates nothing. While the schedule is paused, a retry answers 409 `RECURRING_WORK_ITEM_PAUSED`.
- A fault such as a lost database connection is no failure of the schedule. It leaves nothing, and the next round tries again.

#### Changes of several work items

Up to 100 work items of any lists and projects get the same changes together, all or none. The path follows
`/api/v1/workspaces/{workspaceId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `POST …/work-item-edits` with `{"items": [{"id": "<item ID>", "updatedAt": "<updatedAt>", "expectedStatusId": "<status ID>"}], "changes": {"priorityId": "<priority ID>"}}` | That of the same change of each work item | Changes the given fields of all |

- `changes` takes what a change of one work item does, custom fields, `statusId` and `confirmed` included. `expectedStatusId` belongs
  to each work item and is only needed with `statusId`.
- `estimateId` has to be a value of the scale with which the project of each work item estimates, or empty for none.
- `labelIds` and `assignees` name the only ones afterwards. `addLabelIds`, `removeLabelIds`, `addAssigneeIds` and `removeAssigneeIds` leave
  the others alone instead. A work item has up to 50 of each. The primary assignee cannot go unless `primaryAssigneeId` names another one or nobody.
- Each work item is judged on its state before all of the changes. Only a sub-item that gets the status in the same request counts with
  it, so a parent can be completed together with its sub-items, in any order and at any depth. This needs `work_item.view` on both, and
  a sub-item that cannot change itself does not count: its parent then names its unfinished sub-items as well.
- The reply has the work items in `items` in the order of the request, and in `changedCount` how many are different now. Each of those has
  an entry of its own in its history.
- A work item that cannot change stops all with 409 `WORK_ITEM_EDITS_REFUSED`. `details` names every one of them by its position from 0, such
  as `items.2` or `items.2.typeId`, with the `errorCode` that its change alone would get. One that the caller may not view is `NOT_FOUND`,
  like one that does not exist. The [audit trail](operations.md#audit-records) records which ones were forbidden.

```json
{
  "statusCode": 409,
  "errorCode": "WORK_ITEM_EDITS_REFUSED",
  "message": "Conflict",
  "details": [
    {"field": "items.0", "errors": ["You may not make this change here"], "errorCode": "AUTH_FORBIDDEN"},
    {"field": "items.2.typeId", "errors": ["Name a type that the project offers"], "errorCode": "VALIDATION_FAILED"}
  ]
}
```

#### Relationships

A relationship links two work items of a workspace, also of different projects. It moves nothing and gives nobody access.
The paths follow `/api/v1/workspaces/{workspaceId}/work-items/{workItemId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/relationships` | `work_item.view` | Shows the relationships as this work item reads them, grouped by kind and direction |
| `POST …/relationships` with `{"kindId": "<kind ID>", "direction": "outward", "itemId": "<other item ID>"}` | `work_item.edit_relationships` on both, and `work_item.view` on the other one | Links the two |
| `DELETE …/relationships/{relationshipId}` | The same | Ends the relationship, from either work item |

- With `outward` this work item reads the `name` of the kind and the other one the `inverseName`. `inward` turns that round.
- `hiddenCount` tells how many more there are with work items that the caller may not view. Such a work item answers a change
  like one that does not exist: 400 `VALIDATION_FAILED` on `itemId`, and 404 for ending the relationship.
- The conflicts are 409 `RELATIONSHIP_EXISTS`, for a kind that is not directional from either side, and `PROJECT_ARCHIVED` or
  `WORK_ITEM_ARCHIVED` when one of the two or its project is archived. A work item takes up to 200 relationships.
- A change gives both work items a later `updatedAt` and an entry in their history, `linked` or `unlinked`, with the name
  that each reads. Who may not view the other work item sees `{"isHidden": true}` in its place.
- While one of the two is in the [Trash](#trash), the relationship is not there and meets no requirement. It returns with the
  work item, and a purge ends it.

`POST /api/v1/workspaces/{workspaceId}/work-item-link-query` with `{"itemIds": ["<item ID>"]}` reads the links of up to 500 work items at once, for
every member:

```json
[{"id": "<relationship ID>", "kindId": "<kind ID>", "fromId": "<item ID>", "toId": "<other item ID>", "canDelete": true}]
```

- The answer has the links of directional kinds with at least one of the work items at an end, each once and the oldest first. `fromId` reads the
  `name` of the kind and `toId` the `inverseName`.
- A link is there only when the caller may view both work items and neither is in the Trash. Nothing tells of the others, not even a number, and
  an unknown ID is ignored. The other end can be in another project or archived. A [query](#queries-of-work-items) with `itemIds` shows it.

#### Attachments

A work item can have files, whose bytes are in the [object storage](operations.md#object-storage). The browser sends them there itself.
The paths follow `/api/v1/workspaces/{workspaceId}/work-items/{itemId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/attachments` | `work_item.view` | Lists the completed files, the newest first, and the `limits` for the next one |
| `POST …/attachments` with `{"name": "notes.txt", "contentType": "text/plain", "sizeBytes": 5}` | `work_item.view` and `attachment.create` | Reserves room for a file and answers with a link for it |
| `POST …/attachments/{attachmentId}/confirmation` | The same, for one's own upload | Checks what arrived and shows the file to everybody |
| `POST …/attachments/{attachmentId}/upload-link` | The same, for one's own upload | Answers with another link, to try the transfer again |
| `DELETE …/attachments/{attachmentId}` | `work_item.view`, for one's own upload | Cancels an upload that is not complete |
| `POST …/attachments/{attachmentId}/download-link` | `work_item.view` | Answers with a link for the bytes of a completed file |

- Send the bytes to `url` with a PUT request and the given `headers` before `linkExpiresAt`, at most five minutes later. The
  store refuses another type or size. Confirm before `expiresAt`, which `STORAGE_UPLOAD_EXPIRY` decides.
- The confirmation keeps a copy that no link can change. A second one answers with the same file and changes nothing.
- `limits` holds `maxFileBytes`, `allowedTypes` and the `availableBytes` of the workspace. It is absent when the caller cannot
  add a file, which `canAdd` tells, and in an installation without object storage. Adding answers 503 `SERVICE_UNAVAILABLE` there.
- A file counts for the quota of its workspace from the reservation on, and as long as its bytes are stored. A
  reservation that expires or fails the check stops counting at once.
- Files stay with their work item when it moves, is archived or lies in the [Trash](#trash). Who sees them follows from the
  work item as it is now. After a purge the [cleanup](operations.md#cleanup-of-the-object-storage) removes them, and then their room is free.
- A reservation fails with 400 `ATTACHMENT_TYPE_NOT_ALLOWED` or `ATTACHMENT_TOO_LARGE`, and with 409 `ATTACHMENT_QUOTA_EXCEEDED` or, for
  more than 200 files of a work item, `ATTACHMENT_LIMIT`. A confirmation fails with 409 `ATTACHMENT_NOT_UPLOADED` while the
  file is not there, `ATTACHMENT_MISMATCH` for another size or type, which ends the reservation, and `ATTACHMENT_EXPIRED`.
  Both fail with 409 `PROJECT_ARCHIVED` or `WORK_ITEM_ARCHIVED`.
- To try an interrupted transfer again, ask for another link instead of another reservation, so the work item gets one file.
  The reservation still ends at `expiresAt`. A link fails with 409 `ATTACHMENT_EXPIRED` after that, and with
  `ATTACHMENT_COMPLETE` once the file is confirmed.
- A cancelled upload frees its room at once, also in an archived work item or after the caller lost `attachment.create`.
  The bytes that were sent go with it. What the store
  does not remove at that moment, or gets through a link that still works, goes with the [cleanup](operations.md#cleanup-of-the-object-storage).
  Cancelling it again answers 204 too, until then. A completed file stays and answers 409 `ATTACHMENT_COMPLETE`.
- A download link works for 60 seconds, and a transfer that started by then may finish. Every link needs a view of the work item at that moment, so
  whoever loses it gets no more of them. The browser saves the file under its name instead of showing it. A file that
  is not complete answers 404 `NOT_FOUND`, and an archived work item keeps its files readable. While the store does not
  answer, or when it lacks the bytes, there is no link but 503 `SERVICE_UNAVAILABLE`. The log then names the file by its ID,
  with `a complete file has no object` for lost bytes.
- Whoever has a link can use it. The replies with one carry `Cache-Control: no-store`, and the log never shows it.
- A completed file adds one entry `attached` to the history. The work item keeps its `updatedAt`.
- The copy happens within `REQUEST_TIMEOUT`. Raise that with `STORAGE_MAX_FILE_MB` when the store copies slowly.

#### Text with mentions and files

The description of a work item and the body of a comment are Markdown, and HTML in them is text. Two kinds of links have a meaning of their own:

- `[@Ada](mention:<user ID>)` mentions somebody who can view the work item or page: a member with an enabled Staff identity.
- `[notes.txt](attachment:<attachment ID>)` refers to a completed file of the same work item or page.

A new reference that leads nowhere answers 400 `VALIDATION_FAILED` on `description` or `body`, whether or not what it names exists elsewhere. One in
code, between backticks or in a fence, is only text, and one that the text had already may stay. An indented line is no code. A draft or template keeps any text, and the creation of the work item
checks it. A new work item has no files yet, so its description refers to none. The [conversion of a comment](#follow-up-of-a-comment) turns such references into words.

The replies hold `mentions` with `{"userId", "name"}` and `attachments` with `{"attachmentId", "name"}`, and for the description
`descriptionMentions` and `descriptionAttachments`. They name what the text refers to and what can be seen now, by its present name. Show no name for any
other reference: the label in the text is only what its author wrote.

#### Comments

The discussion of a work item consists of threads: a comment with its replies, one level deep. [Pages](#discussions-of-pages) have the same. The paths follow
`/api/v1/workspaces/{workspaceId}/work-items/{workItemId}`. Everything needs `work_item.view` there as well.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/comment-threads?limit=20&cursor=<nextCursor>` | | Lists the threads, the pinned ones first and otherwise the newest first, each with its 5 latest replies |
| `GET …/comments/{commentId}/thread` | | Shows the thread of a comment, for a reply with up to 10 others on each side |
| `GET …/comments/{commentId}/replies?limit=20&cursor=<cursor>` | | Lists the replies of the thread that this comment started, the oldest first |
| `POST …/comments` with `{"body": "Ready?", "threadId": "<comment ID>"}` | `comment.create` | Replies in a thread, or starts one without `threadId` |
| `PATCH …/comments/{commentId}` with `{"updatedAt": "<updatedAt>", "body": "Ready"}` | `comment.create` for one's own, or `comment.moderate` | Changes the text |
| `DELETE …/comments/{commentId}` | The same | Deletes the comment |
| `PUT …/comments/{commentId}/reactions/{reaction}`, `DELETE …/comments/{commentId}/reactions/{reaction}` | `comment.create` | Adds a reaction of the caller, or takes it away |
| `PUT …/comments/{commentId}/resolution`, `DELETE …/comments/{commentId}/resolution` | `comment.create` for a thread that one started, or `comment.moderate` | Resolves the thread, or opens it again |
| `PUT …/comments/{commentId}/pin`, `DELETE …/comments/{commentId}/pin` | `comment.moderate` | Pins the thread, or ends that |

- `previousCursor` leads to the replies before a page and `nextCursor` to those after it. A cursor is a place and no comment, so a deletion between two
  pages does not matter.
- A deleted comment loses its text, author and reactions. While its thread has replies it stays in their place with `isDeleted`, and the last
  reply takes it along. Without replies it is gone at once.
- The reactions are `thumbs_up`, `thumbs_down`, `smile`, `celebrate`, `confused`, `heart`, `rocket` and `eyes`. Each person has each of them once. Repeating a
  reaction, a pin or a resolution changes nothing.
- A text has up to 20000 characters. The conflict of an edit is 409 `COMMENT_CHANGED`. A comment keeps its `updatedAt` through reactions, a pin
  and a resolution, and the work item keeps its own through all of this.
- The discussion follows the work item to another list or project, where the rights of that place count. It is read only while the work item or its project is
  archived: 409 `WORK_ITEM_ARCHIVED` or `PROJECT_ARCHIVED`. The [Trash](#trash) hides it and brings it back, and a purge ends it.
- The history gets `commented`, `comment_deleted`, `thread_resolved` and `thread_reopened`, and what a [follow-up](#follow-up-of-a-comment) adds, without any text. Outbox events of the kinds `comment.created`,
  `comment.edited`, `comment.deleted`, `comment.resolved` and `comment.assigned` hold IDs, and those of the people newly mentioned. They fill the [inbox](#inbox).
- The presets Owner and Admin hold `comment.moderate`. The [audit trail](operations.md#audit-records) records refused changes, and the edit or deletion of a comment of somebody else.

#### Follow-up of a comment

A comment, also a reply, can ask one person to follow up. A comment can become work items as well. The paths follow
`/api/v1/workspaces/{workspaceId}/work-items/{workItemId}/comments/{commentId}`, and everything needs `work_item.view` there.

| Operation | Permission | Does |
| --- | --- | --- |
| `PUT …/assignment` with `{"userId": "<user ID>"}`, `DELETE …/assignment` | `comment.create` | Assigns the comment, instead of to whoever had it before, or ends that |
| `PUT …/assignment/completion`, `DELETE …/assignment/completion` | `comment.create`, or to be the assignee | Marks the assignment as done, or as open again |
| `POST …/work-items` with `{"conversionKey": "<UUID>", "listId": "<list ID>", "title": "Check"}` | The same, and that of a creation in the list | Creates a work item from the comment |

- Only a member with an enabled Staff identity who may view the work item can be assigned. Anybody else answers 400 `VALIDATION_FAILED` on `userId`, whatever the reason.
  The assignee gets an `assigned_comment` in the [inbox](#inbox) and follows the work item, unless they stopped.
- The assignment is independent of the thread, the notification and the work items. Resolving, archiving or converting leaves it as it is. Another
  assignee starts anew. It stays when the assignee loses the view, and ends with their membership and with the comment.
- A comment tells its `assignment`, with `completedAt` once it is done, and what the caller may do: `canAssign`, `canComplete` and `canConvert`.
- A conversion takes the values of `POST …/work-items` except a draft, and makes all its checks: the rights in the list, the workflow and the required fields. A
  refusal changes nothing. Without a `description` the new work item gets the text of the comment, and an empty one needs no right for the description. A
  reference that leads nowhere at the new work item becomes its label: a file always does, and so does somebody who may not view it.
- The client makes a `conversionKey` for each conversion and repeats it with a retry, which answers the first work item with 201 whatever else it says, also when both arrive at once. It
  answers 404 `NOT_FOUND` once the caller may not view that work item or its source. A refused conversion leaves its key free. A new key converts the comment again,
  because one comment can hold several tasks.
- The comment lists its `convertedItems`, and a single work item names its `sourceComment` with `id`, `threadId`, `itemId`, `itemKey` and `itemTitle`. Each shows only to whoever may view the
  other side now. A deleted comment keeps the link while its place in the thread is there.
- The history of the source gets `comment_assigned`, `comment_unassigned`, `comment_assignment_completed`, `comment_assignment_reopened` and
  `comment_converted`. They name neither the comment, the assignee nor the new work item.

#### Time on work items

People record the time that they spend on a work item, by hand or with a timer, in projects whose `timeTracking` is on. The paths follow
`/api/v1/workspaces/{workspaceId}`, and everything needs `work_item.view` on the work item.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/work-items/{workItemId}/time-entries?limit=20&cursor=<nextCursor>` | `time_entry.view_others` for more than one's own | Lists the entries, the newest first, with what is recorded in all of them |
| `GET …/timers` | | Lists the running and paused timers of the caller in the workspace, the running one first |
| `POST …/work-items/{workItemId}/time-entries` with `{"description": "Call", "intervals": [{"startedAt": "2027-03-01T09:00:00Z", "endedAt": "2027-03-01T09:30:00Z"}]}` | `time_entry.create` | Records time that has passed |
| `POST …/work-items/{workItemId}/timers` with `{"description": "Review"}` | `time_entry.create` | Starts a timer. The description can wait |
| `POST …/time-entries/{entryId}/pause` with `{"updatedAt": "<updatedAt>"}` | Being its person | Pauses the timer |
| `POST …/time-entries/{entryId}/resume` with `{"updatedAt": "<updatedAt>"}` | The same, and `time_entry.create` | Runs it again |
| `POST …/time-entries/{entryId}/stop` with `{"updatedAt": "<updatedAt>", "description": "Review"}` | Being its person, or both rights for the time of others | Records the time |
| `PATCH …/time-entries/{entryId}` with `{"updatedAt": "<updatedAt>", "description": "Long call", "intervals": […]}` | `time_entry.create` for one's own, or both rights for the time of others | Corrects the given fields. `intervals` replaces all of them |
| `DELETE …/time-entries/{entryId}` | The same | Deletes the entry or the open timer |

- The paths with an entry continue `…/work-items/{workItemId}`.
- The rights for the time of others are `time_entry.view_others` and `time_entry.edit_others`. Without the first, an entry of somebody else answers 404 `NOT_FOUND`, and no number tells that
  there is one: `recordedSeconds` adds up only what the caller may view. The presets Owner and Admin hold both, and Member holds `time_entry.create`.
- An entry is `running`, `paused` or `recorded`, and only the last counts in totals. Its `intervals` leave the pauses out. The server measures a timer in whole seconds by the clock of
  the database. `elapsedSeconds` is as of the reply, so a client that counts on from there shows the time and never decides it.
- A person has at most one open timer on a work item, or gets 409 `TIMER_ALREADY_OPEN`, and one that runs in a workspace, or gets 409 `TIMER_ALREADY_RUNNING`.
- Stopping a recorded entry again answers 200 with the entry as it is, whatever the request says. Every other change of a former state answers 409 `TIME_ENTRY_CHANGED`, except a deletion. What the
  state does not allow answers `TIMER_NOT_RUNNING`, `TIMER_NOT_PAUSED` or `TIMER_NOT_STOPPED`, which stands for new intervals of an open timer. None changes anything.
- The intervals of an entry end after their start, do not overlap and are over. Anything else answers 400 `VALIDATION_FAILED` on `intervals`.
- While a project does not track time, new time and `resume` answer 409 `TIME_TRACKING_DISABLED`. What is there can still be read, stopped, corrected and deleted.
- A running timer pauses when its project stops tracking or is archived, when its work item is archived, goes to the Trash or moves to a project that does not track time, and when its
  person leaves the workspace, loses the account or has the [`staff` identity](#managing-identities-and-sessions) disabled. Enabling that again leaves it paused.
- A timer goes on when its person may no longer view the work item. It is missing in their `GET …/timers`, and every operation on it answers them 404 `NOT_FOUND`. It pauses when they start or
  resume another timer in the workspace, and whoever has the rights for the time of others there can stop, correct or delete it. If they may view the work item again while it runs, all of that time counts.
- Time follows its work item when that moves, and goes when it is purged. The entries of a deleted account stay without a `person`.
- The history and `updatedAt` of the work item tell nothing about time, because their readers may not view it. The [audit trail](operations.md#audit-records) records refused changes, and
  those of the time of somebody else.

#### Work item, report and audit exports

See [work item, report and audit exports](file-exports.md) for workspace and installation permissions, formats, report schedules, history and download operations.

#### Timesheets

A timesheet adds up the recorded time of a period by day and week, for each person and project, and compares it with the estimates. The paths follow
`/api/v1/workspaces/{workspaceId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/timesheet?from=2027-03-01&to=2027-03-31&projectId=<project ID>&personId=<user ID>&timeZone=Asia/Jakarta` | `time_entry.view_others` for more than one's own time | Shows the report. Only `from` and `to` are needed, at most 366 days with both |
| `POST …/timesheet-exports` with `{"format": "xlsx", "from": "2027-03-01", "to": "2027-03-31"}` | `timesheet.export` | Asks for the same report as a `csv`, `xlsx` or `pdf` file |
| `GET …/timesheet-exports` | The same | Lists the caller's exports, the newest first, each `pending`, `ready` or `failed` |
| `POST …/timesheet-exports/{exportId}/download-link` | The same, and a view of everything in the file | Answers with a link that works for 60 seconds |

- Only what the caller may view now counts: their own time and, with `time_entry.view_others`, that of others, on work items that they may view. Nothing tells that there is more, so a
  `projectId` or `personId` that they may not view answers like one without time. The time of deleted accounts has no `person`.
- An interval across midnight counts for both days. Days are those of the time zone in the preferences of the caller, and weeks start on their first weekday. `timeZone` counts while the
  preferences leave the zone to the device. The first week can begin before the period, and has only what lies in it.
- `items` compares each work item with its estimate. `seconds` is what the report counts, and `recordedSeconds` all time on the work item that the caller may view, whatever the period. Only estimates in
  hours and days are times, with 8 hours for a day (`hoursPerDay`), and have `seconds` and `differenceSeconds`. Points, sizes and custom values are shown as they are and never converted. An estimate that the
  caller may not view is missing, as if there were none.
- A report with more than `TIMESHEET_MAX_ROWS` rows answers 409 `TIMESHEET_TOO_LARGE`. One row is the time of one person in one project on one day, or one work item.
- `timesheet.export` counts in the whole workspace. The presets Owner and Admin hold it. The [audit trail](operations.md#audit-records) records each export and refusal as `timesheet.export`.
- A worker generates the file with the access that its owner has then, in the language of their preferences, or of `Accept-Language`. It shows when it was generated, and a later correction needs a new export. `failure` is
  `TOO_LARGE`, `ACCESS_LOST` or `GENERATION_FAILED`, which also ends an export that waited for an hour.
- Nobody else sees an export. A person has up to 20 in a workspace, of which one more replaces the oldest, and up to five that wait, or gets 409 `TIMESHEET_EXPORT_LIMIT`. An export goes after `TIMESHEET_EXPORT_TTL`, and
  with the membership.
- A link answers 409 `TIMESHEET_EXPORT_NOT_READY` without a file, and `TIMESHEET_EXPORT_OUTDATED` once its owner may no longer view a person, a work item in its project, the time of others on it or an
  estimate in the file. A new export leaves these out.
- Texts in CSV and XLSX files are never formulas. A CSV file has a `'` before each `=`, `+`, `-` or `@` at the start of a text or after a `;` in it, because some programs separate cells there. Hours are decimal numbers.
- A PDF embeds [DejaVu Sans and GNU Unifont](../internal/timesheet/fonts), which have a shape for nearly every character below U+10000. An emoji and other characters beyond that become `�`. Letters of Arabic stay unconnected, and so do
  the joined signs of Indic scripts.
- Without object storage the report works and an export answers 503 `SERVICE_UNAVAILABLE`.

#### Following a work item

`PUT …/work-items/{workItemId}/subscription` makes the caller follow a work item and `DELETE` ends that. Both answer `{"isFollowing": …}`, repeat without
effect and need `work_item.view`. A single work item tells `isFollowing`, and a list leaves it out.

Whoever creates a work item, is assigned to it or to a comment, comments on it or is mentioned there follows it already. A mention in a description that somebody may not view
does not count. Whoever stopped stays out until they follow it
again themselves. The subscription ends with the membership.

#### Approvals

Somebody can ask others whether a work item may take a transition from its present status. The reviewers decide in ordered steps, and every round stays with its decisions. Where the transition
[requires an approval](#required-approvals), only an approved request opens the way. Anywhere else a request gates nothing. Whoever takes the transition needs its [grant](#workflows) and everything else that it requires, with or without an approval. The paths follow
`/api/v1/workspaces/{workspaceId}/work-items/{workItemId}`. Everything needs `work_item.view` there as well.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/approval-requests?limit=20&cursor=<nextCursor>` | | Lists the requests, the newest first, each with its latest `submission` |
| `GET …/approval-requests/{requestId}` | | Shows a request |
| `GET …/approval-requests/{requestId}/submissions?limit=20&cursor=<nextCursor>` | | Lists every submission with its decisions, the latest first |
| `GET …/approval-reviewers?query=ada&page=1&limit=20` | `approval.request` | Offers the people and roles that a request can name |
| `POST …/approval-requests` with `{"fromStatusId": "<status ID>", "toStatusId": "<status ID>", "steps": [{"threshold": 2, "userIds": [], "roleIds": []}]}` | `approval.request` | Requests an approval. Leave `steps` out when the transition requires one |
| `POST …/approval-requests/{requestId}/decisions` with `{"submission": 1, "step": 0, "decision": "rejected", "reason": "Notes are missing"}` | To be a reviewer of the open step | Decides |
| `POST …/approval-requests/{requestId}/submissions` with `{"submission": 1, "steps": []}` | `approval.request` | Submits a rejected, withdrawn or invalidated request again. Without `steps` the former ones count |
| `PUT …/approval-requests/{requestId}/withdrawal` with `{"submission": 1}` | `approval.request`, or to be who asked | Ends a pending submission |

- A request has up to 10 steps, which open one after the other. In a step the reviewers decide in any order. It is over once `threshold` different people approved, and the last one approves the submission. One rejection,
  which needs a `reason`, ends the submission.
- The reviewers of a step are the people in `userIds` and whoever holds one of the `roleIds` where the work item is: in the [nearest scope](#roles-of-a-workspace) with roles of theirs. That is judged when they decide, so a role that somebody
  got or lost since the request counts, and who left the workspace or may not view the work item any more decides nothing. What they decided before stays.
- A person decides once in each step, also when they are a reviewer by name and by role. Whoever requested the approval or submitted it last cannot decide about it, whatever roles they hold.
- A request names the status that the caller saw. It is refused with 409 `STATUS_CHANGED` in another one, and with 400 `VALIDATION_FAILED` on `toStatusId` when the workflow does not lead there, on a person or role that
  `approval-reviewers` does not offer, such as `steps.0.userIds.1`, and on a `threshold` that the people who could decide now cannot reach.
- A work item has one pending request for each transition, otherwise 409 `APPROVAL_OPEN`.
- `submission` and `step` say what the caller saw. A decision answers 409 `APPROVAL_ALREADY_DECIDED` for a second one in a step, 409 `APPROVAL_STEP_NOT_OPEN` before the earlier steps are over, and 409 `APPROVAL_CHANGED`
  when the step or the submission is over. Every other change answers `APPROVAL_CHANGED` as well unless the submission is the latest one and in the right state.
- `isCurrent` is false once the work item left the status, its workflow lost the transition, or it is archived. Then nobody can decide: 409 `STATUS_CHANGED`, `WORK_ITEM_ARCHIVED` or `PROJECT_ARCHIVED`. The request stays pending and goes on when the
  work item returns, or can be withdrawn meanwhile unless it is archived. It ends as `invalidated` when the work item can never return: once the transition is deleted, one of its statuses is retired, or the list of the
  work item gets another workflow, also by a [move](#moves). Its `invalidation` has the `reason` `transition_gone`.
- The states of a submission are `pending`, `approved`, `rejected`, `withdrawn` and `invalidated`, and those of a step `waiting`, `open`, `approved`, `rejected` and `closed`, which got no result. `canDecide`, `canWithdraw`, `canResubmit` and, in the list,
  `canRequest` tell what the caller can do now.
- Everybody who may view the work item sees its requests with the names of the people, the decisions and the reasons. The name of a role shows only to who may request approvals there, may read the [roles](#roles-of-a-workspace) or holds it. For
  others it has `isHidden`. Without a view of the work item a request answers 404, like one that does not exist, and so it does in the [Trash](#trash).
- When a step opens, those who can decide in it then get an [inbox](#inbox) notification, as their [settings](#notification-settings) for `approvals` say, and who asked gets one with the result. Somebody who becomes a reviewer later finds
  the request on the work item. Followers hear nothing of a review.
- When a submission is invalidated, everybody who decided about it and those who could decide in its open step get a notification. It names neither a field nor a value, and whoever asked gets none.
- The history of the work item gets `approval_requested`, `approval_granted`, `approval_rejected`, `approval_withdrawn` and `approval_invalidated`, without a reason. Outbox events of the kinds `approval.opened`, `approval.decided` and `approval.invalidated` hold IDs.
- The work item keeps its `updatedAt`. Decisions, submissions and changes of a work item wait for the same lock, so each sees the result of the one before.
- The presets Owner, Admin and Member hold `approval.request`. The [audit trail](operations.md#audit-records) records refused changes.

##### Required approvals

Whoever holds `workflow.manage` lets a transition require an approval with the [requirement](#workflows)
`{"kind": "approval", "approval": {"steps": [{"threshold": 1, "userIds": [], "roleIds": []}], "materialFields": [{"kind": "custom_field", "key": "acceptance_criteria"}]}}`, at most one for each transition.

- `steps` are those of every request for the transition. A request that names others answers 400 `VALIDATION_FAILED` on `steps`. The policy can name members with an enabled Staff identity and roles of the workspace, and a step without
  roles needs at least as many people as approvals. Who can see a certain work item is only known there: a request answers 409 `APPROVAL_OUT_OF_REACH` when too few people besides whoever asks could decide in a step now.
- `materialFields` are the fields whose change needs another review. The `kind` `field` takes `title`, `description`, `type`, `priority`, `estimate`, `labels`, `assignees`, `primary_assignee`, `start_date`, `due_date` and `review_link`, and
  `custom_field` every custom field of the workspace, which cannot be deleted meanwhile. Cycles, modules, the parent, relationships, files, the list and the status have operations of their own and are refused.
- Only an approved request for this very transition, with its present steps and material fields, meets the requirement. It replaces neither the grant nor another requirement, and counts alike for a form, the board, a change of several work items and the
  API. An [automation rule](#automation-runs) takes no transition.
- A change of a material field ends every pending or approved submission about the work item in the same transaction, whoever makes it: an edit, a change of several, a rule, a [move](#moves) that loses a value, a deleted label,
  another estimation scale for the project, an assignee who leaves the workspace or whose account is deleted, or the [purge](#trash) of a work item that a custom field named. While a work item is in the Trash its reviews wait. When it comes
  back, those end whose material fields changed meanwhile. The submission becomes `invalidated` and keeps its decisions. `invalidation` has the `reason` `material_change`, the changed `fields` that the
  caller may view, and the `hiddenFieldCount` of the others. Another name of a label, a type or a person is no change of the work item, and neither is a comment. Going back to the former value does not bring the approval back.
- `RequireTransition` compares the values once more with those that the reviewers saw, after the other changes of the same request. So a request that changes a material field and takes the transition is refused and changes nothing. Every
  change of a request compares them as well. If a submission should have ended before, it ends then for good, although the change is refused.
- Taking the transition uses the approval up, which `usedAt` tells. Coming back to the status needs a new one. An approval that is not used yet stays while the work item takes another transition and returns, as long as no material field changes. While the work item has
  it, another request answers 409 `APPROVAL_ALREADY_MET`.
- Other steps or material fields, and the first or last requirement of an approval, end all pending requests and unused approvals for the transition, with the `reason` `policy_change`. A change of only the other requirements, or of the order of
  reviewers and fields, leaves them. A finished request that gated nothing stays as it is and never meets a later requirement. A transition that is deleted and drawn again is another one.
- A change of a workflow and a move into a list with another one replace a status without a transition, so they ask for no approval, as for no other requirement. They only end what was under review.
  This is a limit of what a requirement can enforce: whoever may move a work item into a list with another workflow and back again can map it to the status behind the transition, without the approval and without the grant of the transition. The status has to
  [count in reports](#workflows) as the former one does, unless they hold `workflow.manage` in the whole workspace. The history tells of both moves, and [ADR 0007](adr/0007-reuse-workflows-and-configure-status-categories.md) explains the choice.
- The answers explain an unmet approval with `approvalState`: `missing` without a request, after a withdrawal and once it was used, `pending`, `rejected` or `invalidated`. A transition check knows `met` as well, for the work item in
  `itemId`, which the caller has to see. It judges the stored work item and not the values that it is sent. Whoever may move a work item without seeing it learns no `approvalState`.
- Whoever may read the workflow sees the steps with the names of the people. A role shows its name as in a request, and a material field that the caller may not view is `{"kind": "field", "isHidden": true}`. Whoever holds `workflow.manage` sees everything.
- A reviewer who leaves the workspace decides no more, and what they decided stays. A role that the policy names can be deleted like any other. When too few reviewers are left, a pending request can only be withdrawn, and new ones answer
  `APPROVAL_OUT_OF_REACH` until somebody changes the policy, which ends the pending ones.

#### Inbox

Every member has an inbox in each workspace. Workers fill it from the committed changes of others, without mail or any other service:

| `kind` | Who gets it |
| --- | --- |
| `automation` | Whom an [automation rule](#automation-runs) notifies |
| `approval_requested` | Whoever can decide in a step of an [approval request](#approvals), when it opens |
| `approval_decided` | Whoever requested the approval or submitted it last, once the reviewers approved or rejected it |
| `approval_invalidated` | Whoever decided about an [approval](#required-approvals), or could decide in its open step, once a change ended it |
| `assigned_item` | Whoever is newly assigned to a work item |
| `assigned_comment` | Whoever a comment is newly assigned to |
| `mention` | Whoever a comment, a description or the text of a page newly mentions |
| `reply` | Those who wrote in the thread and follow the work item or page |
| `status` | Those who follow a work item that got another status |
| `subscribed` | Those who follow a work item, for any other change, comment or resolved thread, and those who follow a page for the last two |
| `reminder` | Whoever set a [reminder](#reminders) for themselves |
| `intake_message` | The author of an [intake request](#triage), about a message of a reviewer, and the reviewers who took part in the review, about one of the author |
| `intake_decided` | The author of an intake request that is accepted, rejected, marked as a duplicate or opened again |
| `due` | Whoever is assigned to an open work item, when its due date [comes near](#approaching-due-dates) |

One event gives one person at most one notification, of the most specific kind that concerns them and that they did not [mute](#notification-settings): `automation`, `approval_requested`, `approval_decided`, `approval_invalidated`, `assigned_item`, `assigned_comment`,
`mention`, `reply`, `due`, `status`, then `subscribed`. Nobody hears of what they did themselves, and a reopened thread is no news.

| Operation | Does |
| --- | --- |
| `GET /api/v1/workspaces/{workspaceId}/inbox?view=all&limit=20&cursor=<nextCursor>` | Lists the entries of a view |
| `GET …/inbox/counts` | Counts the unread notifications of each view |
| `PATCH …/inbox` with `{"notificationIds": [], "groupKeys": [], "view": "all", "until": "<asOf>", "isRead": true}` | Changes single notifications and whole entries: `isRead`, `isArchived`, and `snooze` with `{"until": "<moment>"}`, or `{}` to end it |
| `POST …/inbox/read-all` with `{"view": "all", "until": "<asOf>"}` | Marks everything in the view as read |

- The views are `all`, `unread`, `mentions`, `replies`, `assigned_comments`, `assigned_work_items`, `reminders`, `snoozed` and `archived`. Only the last two hold what is
  set aside. A snooze ends by itself, and the notification comes back as the newest one.
- An entry has the notifications of the view about one thread, one approval request, or the others about one work item or page, or one reminder: `count` of them, `unreadCount` and the latest 5. `groupKeys`
  concern the ones in `view`, so name `archived` to bring an entry back.
- `asOf` is the moment up to which a list and its further pages reach. Send it as `until`, and what arrived later stays as it is.
- A change ignores what the caller does not find, and answers the new counts. Work items, assignments and discussions stay as they are, and so does everybody else's inbox.
- A notification stores only what it is about. The key, title, names and `excerpt` are those of now, and the change names only fields that the caller may view.
  Without access to the source the notification is in no list and no count, except a [reminder](#reminders), which stays without its source. It returns with the access, also from the [Trash](#trash). It ends with its comment, its
  work item or page, or the membership. A mention without a `comment` is in the text of the `page`.
- `approval` holds the `requestId`, the `submission`, its present `state`, the names of both statuses and, for `approval_requested`, the `step` and whether the caller `canDecide` in it now. So a client can offer the decision in the inbox.
- `intakeRequest` holds the `id`, `projectId`, `title` and the kind and name of the present status, `statusKind` and `statusName`, for the kinds `intake_message` and `intake_decided`. The notifications about one request are an entry. They always arrive
  in the inbox and nowhere else, so there is no [setting](#notification-settings) for them.
- The access counts at the delivery as well: whoever has none then gets nothing, also not later.
- Every notification passes `Notifier.Notify` in `internal/biz/notification.go`, which stores it once for each recipient and `eventKey`. The [notification settings](#notification-settings)
  of the recipient decide there where it goes.
- Clients read the inbox again after an `inbox` [message](#live-updates), and after `work_items`, `pages`, `comments`, `page_comments`, `approvals` and `refresh`, which can change what an entry shows or whether it is there.

#### Reminders

A member can remind themselves of something in a workspace. Workers put the reminder into their [inbox](#inbox) at its time, without mail or any other service.

| Operation | Does |
| --- | --- |
| `GET /api/v1/workspaces/{workspaceId}/reminders?limit=20&cursor=<nextCursor>` | Lists the caller's reminders that did not arrive yet, the next one first |
| `POST …/reminders` with `{"note": "Ask again", "localTime": "2027-03-14T09:30", "timeZone": "Asia/Jakarta", "source": {"itemId": "<item ID>", "commentId": "<comment ID>"}}` | Sets one |
| `PATCH …/reminders/{reminderId}` | Changes the given members. `"source": {}` ends the link |
| `DELETE …/reminders/{reminderId}` | Cancels one |

- `note` is plain text of up to 1,000 characters. It and `source` are optional. A source is a work item or a page that the caller may view, with `itemId` or `pageId`, or a comment of it with both IDs.
  Any other one answers 400 `VALIDATION_FAILED` on `source`, whether it exists or not.
- `localTime` counts in `timeZone`, and `remindAt` is the moment that the two mean. It has to be yet to come. Of a time that a clock change repeats the first one counts.
  One that it skips counts as much later as the clock moves: when it goes from 02:00 to 03:00, 02:30 becomes 03:30, while `localTime` stays 02:30.
- The moment is decided when the time is chosen. Another time zone in the [preferences](#preferences) and a new time zone database move no reminder.
- Nobody else can reach a reminder, administrators and the owner of the workspace included. It is in no history, audit event or log, and only the connections of its
  owner get an `inbox` [message](#live-updates) when it changes. The work item, its due date and the discussion stay as they are.
- The access to the source counts at the creation and at every read, so also when the reminder arrives. While the caller has none, or it is in the [Trash](#trash) or deleted, `source`
  has only its `kind` and `"isAvailable": false`, without an ID, key, title or excerpt. The reminder still arrives and counts, and its owner keeps the note and the time,
  because these are their own words. The rest returns with the access.
- In the inbox a notification of the kind `reminder` holds the `reminder`, and has no `item`, `page`, `comment` or `excerpt` of its own. Each one is an entry by itself.
- Once a reminder arrived, a change or cancellation answers 409 `REMINDER_DELIVERED`. Snooze or archive its notification instead.
- Reminders end with the membership. While the Staff identity of their owner is disabled they wait, and arrive once it is enabled.

Every `REMINDER_DISPATCH_INTERVAL` each worker looks in PostgreSQL for reminders that are due. It locks the workspace, looks again, and stores the notification and the end of the
reminder in one transaction. So a reminder arrives once with any number of workers and after a crash, one that was due during a downtime arrives late, and one that was changed or
cancelled before never arrives at the former time. For another kind of source `ReminderSourceKind` in `internal/biz/reminder.go` names the places to extend.

#### Notification settings

Every member chooses for each workspace how they hear of events. Without a choice everything arrives in the inbox and nothing leaves the application.

| Operation | Does |
| --- | --- |
| `GET /api/v1/workspaces/{workspaceId}/notification-settings` | Shows the choices with their defaults, and the `channels` that the installation offers |
| `PATCH …/notification-settings` with `{"events": [], "quietHours": {"hours": {"from": "22:00", "until": "07:00"}}, "digestHour": 8, "timeZone": "Asia/Jakarta"}` | Changes the given parts. `"quietHours": {}` ends the quiet hours |
| `PUT …/notification-settings/projects/{projectId}` with `{"events": []}` | Replaces the choices for one project. An empty list ends them |

A choice is `{"event": "mentions", "inbox": true, "email": "daily", "push": "immediate"}`:

| `event` | `kind` in the inbox |
| --- | --- |
| `assignments` | `assigned_item`, `assigned_comment` |
| `mentions` | `mention` |
| `replies` | `reply` |
| `status_changes` | `status` |
| `due_dates` | `due` |
| `approvals` | `approval_requested`, `approval_decided`, `approval_invalidated` |
| `followed_items` | `subscribed` |

- A choice for a project comes before the one for the workspace.
- When an event concerns somebody for several reasons, the most specific one that is not muted counts. With `assignments` muted, a new assignee whom the same change mentions gets the `mention`. With
  `status_changes` muted, a transition that also changes the title arrives as `subscribed` and names only the title.
- What is muted never comes back under another name: whoever mutes `mentions` hears nothing of a comment that only mentions them, also on a work item that they follow.
- `inbox: false` mutes the events: no notification is stored, so mail and push have nothing to carry, and nothing is made up for later.
- `email` is `off`, `immediate` or `daily`, and `push` is `off` or `immediate`. `channels.email` is true with `MAIL_MODE=smtp` and `channels.push` with a
  [key for push](operations.md#browser-push). A choice for a channel that is not offered is kept without effect.
- Quiet hours pass midnight when they end before they begin. Mail and push messages wait until the hours are over, and a digest whose hour is in them leaves
  when they end. The inbox fills as always. An end that a clock change repeats or skips is always a moment to come.
- Hours and days are in the time zone of the [preferences](#preferences). While those leave it to the device, the last `timeZone` that a client sent here counts, and then UTC. Clients send that
  of the device with each change. The language of mail and push follows the same order, with the `Accept-Language` header of that change.
- Reminders have no choice. They always arrive in the inbox, and only there.

Mail and push messages are outbox events that name the notification and nothing else. A worker checks when each leaves whether the recipient is still a member with an enabled Staff identity, may
view the source, wants the channel and has the notification unread, neither archived nor snoozed. Otherwise the event ends as `expired`. They contain the key of the work item, who did what and a link, and
mail also the title, but never text of a comment or description.

The daily digest is one mail for each member, workspace and local day, made at `digestHour`, or at the end of the quiet hours in which that is. It has what arrived since the one before, by work item, as far as the same conditions hold when it is
sent, and it is not sent when nothing is left. Changing the hour brings no second one on the same day.

##### Approaching due dates

Every `NOTIFICATION_INTERVAL` a worker looks for open work items that are due tomorrow or today in the time zone of an assignee, or in that of the project while nobody knows it. So the notification comes at
the start of the day before the due date, or as soon as a nearer date or a new assignee appears. Each assignee gets one for each date. Another date starts anew, and the notification of the former date
disappears. Archived projects are left out. An assignee who may not view the due date gets nothing. A worker looks at them again every tenth round, in case they may by then.

#### Sub-items

A work item can be nested below another one of its project, in any list and at any depth. Each keeps its own key, list,
fields, status and assignees. The paths follow `/api/v1/workspaces/{workspaceId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `POST …/work-items` with `{"listId": "<list ID>", "title": "Sign in fails", "parentId": "<item ID>"}` | That of the creation, and `work_item.edit_sub_items` on the parent | Creates a sub-item |
| `PUT …/work-items/{itemId}/parent` with `{"updatedAt": "<updatedAt>", "parentId": "<item ID>"}` | `work_item.edit_sub_items` on the work item, its present parent and the next one | Nests the work item with everything below it. An empty `parentId` ends the parent |
| `GET …/work-items/{itemId}/sub-items` | `work_item.view` | Lists the direct sub-items that the caller may view, the oldest first |

- A work item shows its `parent` with `id`, `key` and `title`, or only `{"isHidden": true}` when the caller may not view it.
- In a list of sub-items, `finishedCount` tells how many of `total` are completed or cancelled, and `hiddenCount` how many more
  there are that the caller may not view, without saying whether they are finished. Archived ones are among them.
- A parent of another project and one that the caller may not view answer 400 `VALIDATION_FAILED` on `parentId`, like an
  unknown one. The work item itself and those below it answer 409 `WORK_ITEM_CYCLE`.
- The work item and both parents get a later `updatedAt` and an entry `parent_changed` in their history, with the field `parent`
  or `sub_items`.
- While the parent is in the [Trash](#trash), a work item shows none, and has it again when it is restored. It still counts for
  a cycle, because it can return. Any change of the parent ends the former one, which needs no right there, and so does an
  empty `parentId`. A purge makes what remains top-level, with an entry in its history. Archiving, deleting and moving a
  hierarchy stop at a sub-item in the Trash: what is below that one stays where it is.
- Unfinished sub-items decide about completing their parent, see `childrenPolicy` under [Workflows](#workflows).

#### Moves

Up to 100 work items move together to another list of the workspace, all or none. The paths follow
`/api/v1/workspaces/{workspaceId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `POST …/work-item-moves/preview` with `{"listId": "<list ID>", "itemIds": ["<item ID>"]}` | That of the move | Shows what the move asks for and what gets lost |
| `POST …/work-item-moves` with `{"revision": "<revision>", "listId": "<list ID>", "items": [{"id": "<item ID>", "updatedAt": "<updatedAt>"}]}` | `work_item.view` and `work_item.edit_field` for `list` on each, and `work_item.create` at the destination | Moves the work items |

- Within a project a work item keeps its key, its parent and its sub-items where they are. In another project it gets the next
  key there, or its former one when it was there before. Every former key leads to the work item for whoever may view it now.
- To another project the sub-items at any depth come along to the same list and stay nested. They need the same rights, and one that the
  caller may not view answers 409 `MOVE_HIDDEN_SUB_ITEMS`. The parent of the work item ends, which answers 409 `WORK_ITEM_ARCHIVED`
  while that is archived. Sub-items in the Trash stay
  in their project and lose their parent.
- A preview names in `statuses` and `types` what the destination does not have. The move sends a replacement for each in
  `statusReplacements` and `typeReplacements`, by the rule for the [effect of a status](#workflows). `fields` need a value in
  `fieldValues`, with `work_item.edit_field` for the key at the destination. A required field with a default gets that.
- `discarded` names the labels, open cycles and modules of another project, an estimate in another scale than that of the destination, assignees who could not view the work item there, and values in custom fields
  that the destination does not enable. `hiddenDiscarded` counts the fields that the caller may not view. The move needs
  `"acceptDiscarded": true` for either. A type that the caller may not view counts as lost and becomes the first one offered.
- 409 `MOVE_MAPPING_REQUIRED` names in `details` each member of the request that lacks a decision. The other conflicts are
  `WORK_ITEM_CHANGED`, `IMPACT_CHANGED` when anything of the preview changed, `STATUS_EFFECT_MISMATCH`, `LIST_WITHOUT_WORKFLOW` and
  `PROJECT_ARCHIVED` for either project.
- Each work item gets one entry `moved` with the list, project, key and every value that changed. A list or project that the reader
  does not reach is `{"isHidden": true}`. `items` in the answer are those of the request, and `movedCount` counts the sub-items too.

#### Workflows

A workflow is an ordered set of statuses that projects and lists of the workspace can use together. The paths
follow `/api/v1/workspaces/{workspaceId}`.

| Operation | Permission | Does |
| --- | --- | --- |
| `GET …/workflows` | Reading workflows, see below | Lists the workflows by name, with their statuses |
| `GET …/workflows/{workflowId}` | Reading workflows | Shows a workflow |
| `POST …/workflows` with `{"name": "Delivery", "statuses": [{"name": "Pending", "color": "#3e63dd", "categoryId": "<category ID>"}]}` | `workflow.manage` | Creates a workflow |
| `PATCH …/workflows/{workflowId}` with `{"updatedAt": "<updatedAt>", "name": "Delivery", "childrenPolicy": "block"}` | `workflow.manage` | Changes the name, the description or the policy for unfinished sub-items |
| `DELETE …/workflows/{workflowId}` | `workflow.manage` | Deletes a workflow that nothing uses |
| `POST …/workflows/{workflowId}/statuses` with `{"updatedAt": "<updatedAt>", "name": "Testing", "color": "#0091ff", "categoryId": "<category ID>"}` | `workflow.manage` | Adds a status as the last one |
| `PATCH …/workflows/{workflowId}/statuses/{statusId}` with `{"updatedAt": "<updatedAt>", "name": "Verifying"}` | `workflow.manage` | Changes the given fields of a status |
| `PUT …/workflows/{workflowId}/status-order` with `{"updatedAt": "<updatedAt>", "ids": ["<status ID>"]}` | `workflow.manage` | Orders the statuses. The list names every one once |
| `POST …/workflows/{workflowId}/retirement-preview` with `{"statusIds": ["<status ID>"]}` | `workflow.manage` | Shows what retiring statuses would touch |
| `POST …/workflows/{workflowId}/retirement` with `{"updatedAt": "<updatedAt>", "impactRevision": "<impactRevision>", "statuses": [{"statusId": "<status ID>", "replacementId": "<status ID>"}]}` | `workflow.manage` | Removes statuses, all or none, and moves the work items in them to the replacements |
| `POST …/workflows/{workflowId}/transitions` with `{"updatedAt": "<updatedAt>", "fromStatusId": "<status ID>", "toStatusId": "<status ID>"}` | `workflow.manage` | Draws a transition from one status to another |
| `DELETE …/workflows/{workflowId}/transitions/{transitionId}` | `workflow.manage` | Deletes a transition with its grants |
| `PUT …/workflows/{workflowId}/transitions/{transitionId}/requirements` with `{"updatedAt": "<updatedAt>", "requirements": [{"kind": "custom_field", "key": "qa_engineer"}, {"kind": "review_link"}]}` | `workflow.manage` | Replaces what a work item needs before the transition |
| `POST …/workflows/{workflowId}/transition-checks` with `{"fromStatusId": "<status ID>", "toStatusId": "<status ID>", "item": {"reviewLink": "https://example.com/pull/1"}}` | Reading workflows, or reaching the list in `listId` | Judges a transition of a work item that exists only in the request |
| `GET …/workflows/{workflowId}/grants` | `workspace.manage_roles` or `workflow.manage` | Shows all roles, and which of them grant which transitions |
| `PUT …/workflows/{workflowId}/grants` with `{"changes": [{"roleId": "<role ID>", "transitionId": "<transition ID>", "conditions": ["ALL"], "expectedConditions": []}]}` | `workspace.manage_roles` | Changes up to 500 grants, all or none |
| `GET …/projects/{projectId}/workflow-impact?workflowId=<workflow ID>` | `project.update` there | Shows what another default would touch |
| `GET …/lists/{listId}/workflow-impact?workflowId=<workflow ID>` | `list.update` there | Shows what another workflow for the list would touch |
| `GET …/lists/{listId}/workflow` | Reaching the list | Shows the effective workflow of a list, with the `conditions` under which the caller holds each transition there |

- The effective workflow of a list is its own `workflowId`, otherwise that of its project, otherwise none. `source`
  says which: `list`, `project` or `none`. Another default therefore moves only the lists without a workflow of
  their own. `Project.effectiveWorkflowID` in `internal/biz/workflow.go` is the only place that decides this.
- `POST …/projects` with `workflowId` chooses the default and needs only `project.create`, as for every other setting
  at the creation.
- `PATCH …/projects/{projectId}` with `workflowId` chooses the default and needs `project.update`.
  `PATCH …/lists/{listId}` chooses that of a list and needs `list.update`. An empty `workflowId` ends the choice.
- Workflows can be read by whoever holds `workflow.manage` or `project.create` in the whole workspace, may
  [read the roles](#roles-of-a-workspace), or holds `project.update`, `list.update` or `automation.manage` anywhere. Others receive 403.
- A status keeps its ID when its name, color, category or place changes. `effect` is that of its
  [category](#status-categories). A workflow has up to 100 statuses, and one more answers 400 `VALIDATION_FAILED` on
  `name`.
- Retiring a status needs a replacement when work items are in it, otherwise the answer is 409
  `STATUS_REPLACEMENT_REQUIRED`. The replacement is a status of the same workflow that stays, or the answer is 400
  `VALIDATION_FAILED` on `statuses`. The transitions of the retired status end with their grants, and the replacement
  receives neither. A workflow can lose its last status.
- Another `workflowId` for a project or list needs `statusReplacements`, such as `[{"statusId": "<former>",
  "replacementId": "<next>"}]`, for each status with work items that the next workflow does not have. Lists with a workflow
  of their own keep their work items as they are when the default changes. Without a next workflow the work items have
  nowhere to go, so the change is refused.
- A replacement has to have the same `effect` as the status it replaces, otherwise the answer is 409
  `STATUS_EFFECT_MISMATCH`. Only `workflow.manage` in the whole workspace allows another one. A status without work items is no
  matter. `replacementIds` in an impact names what the caller may choose for each status. `AccessState.mayReplaceStatus` in
  `internal/biz/workflow_impact.go` is the only place that decides this.
- An impact names the projects, lists, statuses with their number of work items, and transitions with the roles that grant
  them. What the caller does not reach and what is in the Trash is only a number in `hiddenProjects` and `hiddenLists`. Work
  items there are counted and moved too. `roles` is empty for whoever may not read the grants.
  `automationRules` names the [automation rules](#automation-rules) about the statuses that the work loses, and `hiddenAutomationRules` counts those that the caller may not see.
  A rule about a retired status does nothing until somebody repairs it, and never matches another status.
  [Reviews](#approvals) of a lost transition end, which an impact does not count.
- `impactRevision` stands for everything in an impact. When something of it changed since, the change answers 409
  `IMPACT_CHANGED`: look again and decide again. A retirement needs it, and a project or list compares it when present.
- The history of a work item records such a move with the names of both statuses, the actor and the time. Earlier entries
  keep the names of their time.
- One `updatedAt` covers a workflow with its statuses, transitions and requirements, and every change of them makes it
  later. The conflict is 409 `WORKFLOW_CHANGED`. Grants belong to the role and change its `updatedAt` instead.
- A transition leads in one direction between two different statuses of the workflow. The way back is another one. A
  second one between the same statuses answers 409 `TRANSITION_EXISTS`. A workflow has up to 1000 transitions, and one
  more answers 400 `VALIDATION_FAILED` on `toStatusId`.
- Drawing a transition gives nobody the right to take it, and no preset receives it. A role gets it as the grant
  `work_item.transition` with the target `<from status ID>:<to status ID>`. The operations on `grants` and those on
  [roles](#roles-of-a-workspace) edit this same grant, under the same rules: nobody hands out more than they hold.
  Renaming a status keeps it. Deleting the transition or the workflow removes it from every role, and drawing the
  transition again starts without grants.
- `conditions` replace those that the role has for the transition, and `[]` ends the grant. When the role does not have
  `expectedConditions`, the answer is 409 `ROLE_CHANGED`.
- A transition has up to 50 requirements, each `kind` and `key` once. `field` needs a value in a standard field and
  `custom_field` in a [custom field](#custom-fields) of the workspace, which gives it the `name`. `relationship` needs
  one that the work item reads with that key of a [kind](#work-item-types-and-priorities) of the workspace, whoever may view
  the other work item, and `review_link` an absolute http or https URL, which nobody opens. `children_finished` needs every
  sub-item completed or cancelled. `approval` needs an [approval](#required-approvals). Blank values do not count. A workflow can serve projects that lack a required field: a custom field
  that the list does not enable, or `estimate` while the project does not estimate. There the requirement stays, so it refuses the
  transition, and the check and the refusal name the field.
- `childrenPolicy` decides about unfinished sub-items when a work item enters a completed status from one that is not:
  `allow` proceeds, `warn` needs `"confirmed": true` and `block` refuses. A new workflow warns. The requirement
  `children_finished` refuses whatever the policy says and whatever was confirmed.
- A field that the caller may not view with `work_item.view_field` appears in requirements as the kind `field` with
  `isHidden`, without `key` and `name`. For a review link, the grant names `review_link`. A check ignores a value
  sent for such a field and shows the requirement as not met, so it confirms no guess. A submission judges the
  stored value. Whoever holds `workflow.manage` sees every requirement.
- A check stores nothing. Its `outcome` is `allowed`, `confirmation_required` or `refused`, and it explains every part
  of the decision. With a `listId` the grants of the caller in that list count, otherwise those in the whole workspace. A
  list with another effective workflow answers 400 `VALIDATION_FAILED` on `listId`.
- A check permits nothing. A submission is decided again from the stored state, by the same function:
  `Workflow.decideTransition` in `internal/biz/transition_check.go`. It answers 409 `STATUS_CHANGED` when the work item
  left the status that the caller saw, 403 without the transition or its grant, 409 `TRANSITION_REQUIREMENTS_UNMET` with
  one entry in `details` for each unmet requirement, and 409 `TRANSITION_CONFIRMATION_REQUIRED`. A policy that blocks
  counts as an unmet `children_finished` without an `id`. A [work item](#work-items) submits one with its other changes.
- Only direct [sub-items](#sub-items) count, each by the `effect` of its status in the workflow of its own list, whoever may
  view it. Archived ones count, and those in the Trash do not. The entry about them in `details` has `unfinishedSubItems` with
  the first 50 `items` that the caller may view, their `total` and a `hiddenCount` of the others.
- A name that another workflow of the workspace has answers 409 `WORKFLOW_NAME_TAKEN`, and one that another
  status of the workflow has 409 `STATUS_NAME_TAKEN`.
- A workflow that a project or list names cannot be deleted, also when that is in the [Trash](#trash), because it can
  return. That answers 409 `WORKFLOW_IN_USE`.
