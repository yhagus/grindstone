# Share one frontend and sign-in across dashboards

Use one Nuxt application with an Administrator layout under `/admin` and a Staff layout rooted at `/`. One account can serve people who manage the installation and also work on projects.

## Dashboard access

Only identities authorized for the current sign-in provider are available. Users with one available identity go straight to its dashboard. Those with both choose after sign-in and can switch from either layout without signing in again. The API enforces the [active identity and scoped roles](0004-separate-dashboard-identities-from-scoped-roles.md). Switching to Staff disables installation administration privileges until the user switches back.

For example, if a company provider grants access to both dashboards and local sign-in grants only Staff, signing in locally opens Staff directly. The user must authenticate through the company provider to enter Administrator in this example. The [version 1 scope](0013-keep-version-one-independent-of-external-services.md) keeps local sign-in available without requiring an external provider.

The two dashboards share [one design system and language preferences](0016-use-one-responsive-interface-for-project-work.md#appearance-and-language). Both layouts offer the dashboard switcher when the current sign-in permits both identities. Staff manage workspace roles, workflows, projects, automations and settings according to their scoped permissions.

After the first Administrator is established, registration defaults to invitation only. An installation can also allow open registration, restrict registration to approved email domains or require single sign-on. Prevent removal, deactivation or demotion of the last active installation Administrator.

## Invitations without a mail server

The seed command creates the first verified Administrator. In explicitly configured local mode, an authorized administrator can privately hand a new user an expiring, single-use invitation. The recipient sets a password and signs in as Staff. Acceptance leaves the email unverified and cannot claim an existing account or confer Administrator access. Mail-enabled installations keep their verification policy during an outage.

## Administrator navigation

Open administration on Overview and group the installation controls as follows.

| Section | Destinations |
| --- | --- |
| Access Management | Users, Identities, Administrators, Sessions |
| Organization | Workspaces, Memberships |
| System | General Settings, Authentication, Email, Storage, Background Jobs, Audit Logs, System Health |

## Administrative controls

Keep infrastructure credentials, encryption keys, ports, proxy configuration and service addresses in deployment settings. Administrators can change product policy without restarting services. This includes registration, authentication options, file limits, quotas, retention, notifications, public sharing and workspace defaults.

**Background Jobs** shows an overview, scheduled, pending, processing, completed and failed jobs, durations and retry history. Authorized administrators can inspect failures, retry eligible jobs and cancel pending work. The queue/scheduler handles execution. Job details must respect content permissions and keep secrets out of the dashboard.

**Storage** reports usage by workspace and project, connectivity, and failed or incomplete uploads. Administrators can manage quotas, file sizes, allowed file types, orphan cleanup and expired exports. Usage visibility grants no permission to read private files.

**System Health** shows the running version, service health, queue status and storage usage even when the [optional monitoring profile](0020-release-and-recover-a-self-hosted-installation.md#environments) is off.

## Routing

The default browser origin is `http://localhost:8000`. Serve the frontend there and forward `/api` and its subpaths to Kratos, preserving the existing `/api/v1/...` paths. This lets the frontend serve as the entry point without requiring another proxy container.

Also support a deployment proxy routing separate frontend and API subdomains, for example `app.example.com` and `api.example.com`. The same API paths apply in both deployments.

Use readable workspace slugs, project identifiers and work item keys in the browser. Lists and pages use stable identifiers so moving them leaves their links intact. Opening a work item in a side panel updates browser history so Back returns to the previous view.

| Destination | Example browser path |
| --- | --- |
| Installation administration | `/admin`, `/admin/users`, `/admin/workspaces` |
| Workspace and personal views | `/vnt`, `/vnt/inbox`, `/vnt/my-work`, `/vnt/dashboards` |
| Project and its features | `/vnt/projects/VLD`, `/vnt/projects/VLD/cycles`, `/vnt/projects/VLD/modules`, `/vnt/projects/VLD/settings` |
| Work item | `/vnt/work-items/VLD-142` |
| Movable resources | `/vnt/pages/{page_id}`, `/vnt/lists/{list_id}` |

The [developer API](0013-keep-version-one-independent-of-external-services.md#developer-api) uses the stable workspace ID for scoped operations.
