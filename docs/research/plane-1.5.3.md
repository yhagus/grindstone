# Plane 1.5.3 Community Edition

[Use cases](#typical-uses) · [Actors and permissions](#who-uses-plane-and-what-each-actor-can-do) · [Features](#feature-catalogue) · [Startup](#running-plane) · [Stack](#technology-stack) · [Architecture](#application-architecture) · [Data model](#data-model) · [Verification](#verification-and-limits)

## What Plane does

**Plane is an open-source project management application** for tracking work, planning releases and documenting decisions. Teams can triage requests, assign them to a release, write specifications together and publish a roadmap for outside feedback. Plane offers a hosted service and a self-hosted Community Edition. Plane publishes this code under AGPL-3.0. [License][p001] · [Project description][p002] · [Edition][p003] · [Application routes][p004]

One installation can host several **workspaces**. Each workspace has its own address, members and projects. A **project** owns a workflow and a set of **work items**. The code also calls a work item an `Issue`. A key such as `SHOP-42` combines the project's identifier with a sequence number. A person can work in several projects and have a different role in each. [Workspace][p005] · [Project][p006] · [Sequence][p007] · [Lookup by key][p008] · [Membership][p009]

Three tools organize the same work items in different ways. A **cycle** answers “When will we work on this?” A **module** answers “Which deliverable does this contribute to?” A **view** saves a query and display choices. The same checkout bug can appear in a two-week cycle, the Payments module and a filtered view of urgent bugs assigned to a particular engineer. [Planning tools][p010] · [View fields][p011] · [Filters][p012]

**How it runs.** Three browser applications share a Django backend and PostgreSQL database. A Node service handles collaborative documents. Background workers handle notifications, webhooks, exports and maintenance. [Service map](#runtime-topology) · [Deployment][p013]

**Source and scope · 26 December 2026.** I compared the 5,294 files under `/Users/bagusvnt/www/apps/oss/plane-1.5.3` with the [official v1.5.3 release](https://github.com/makeplane/plane/releases/tag/v1.5.3). The Git tree ID computed from local file names, contents and modes matches the tree of [commit `940e27c`](https://api.github.com/repos/makeplane/plane/commits/v1.5.3) exactly (`70c74d4691ff1c14855af35da148041c1009639f`). Both the [root package][p014] and [Python project][p015] still say `1.5.2`. Instance registration reads `APP_VERSION` from its environment. [Version handling][p016]

This report covers **Community Edition**. I used the tagged source for feature availability, including the [Community registration][p017], [web routes][p018] and [empty extension routes][p019]. Plane also distributes other [editions](https://developers.plane.so/self-hosting/editions-and-versions). Their documentation can describe additional features. All code links below point to the matching release.

### Typical uses

- **Triage incoming requests.** A support team invites a reporter as a guest. The reporter submits steps to reproduce a bug through Intake. A project admin checks for duplicates, asks for details or accepts the report. The team can keep pending requests out of the normal backlog. [Submission][p020] · [Decisions][p021] · [Backlog exclusion][p022]
- **Plan a release.** A lead writes the release brief in a project page, divides delivery into modules, schedules work in cycles and checks the completion chart. When a cycle ends, the team can move unfinished items to another cycle and keep a snapshot of progress. [Page editor][p023] · [Modules][p024] · [Cycle transfer][p025]
- **Coordinate several teams.** Link a web task to a blocking API task in another project, save a workspace view and compare new work with resolved work. Each viewer's project memberships and guest restrictions still apply to the results. [Cross-project links][p026] · [Workspace filtering][p027] · [Work-item analytics][p028]
- **Share a roadmap.** A project admin can publish a dedicated project as a board and enable voting or discussion. Choose the project carefully. Publication exposes its eligible work items to anyone with the link. A filter a visitor selects changes the display, so it should never be used to hide confidential items. [Publish controls][p029] · [Board query][p030]

## Who uses Plane and what each actor can do

### People, membership and authority

The instance, workspace and project have separate access checks. The two membership records each hold an active flag and one of three roles, Admin (20), Member (15) or Guest (5). Each workspace records an owner. A membership can also record a free-text company role. Neither adds a fourth permission tier. [Role values][p031] · [Workspace membership][p032] · [Project membership][p009] · [Owner][p033]

| Actor | What the application allows |
| --- | --- |
| Self-hosting operator | Install, configure, start, upgrade, back up and restore the deployment. These operations require access to the host. [Installer actions][p034] · [Restore script][p035] |
| Visitor, prospective user or invitee | Sign up where enabled, sign in or recover an account. The handlers for workspace and project invitation links check both the invitation token and the signed-in email before accepting a response. [Login options][p036] · [Account screens][p037] · [Workspace invitation][p038] · [Project invitation][p039] |
| Signed-in account holder | Manage their profile, email and preferences and check their session. They can create a workspace if the instance permits it. The ordinary creation path sets the creator as owner and workspace Admin, then schedules example data. [Account endpoints][p040] · [Creation][p041] |
| Instance administrator | Use **God Mode** to configure the installation, manage other instance admins, search workspaces and create one. The permission check looks for an instance-admin record with role at least 15. The only role defined for this record is Admin (20). Project access still follows the project's own checks. [Admin console][p042] · [Admin management][p043] · [Workspace management][p044] · [Permission][p045] · [Model][p046] |
| Workspace Admin | Update or delete the workspace, change other people's roles, remove members, manage webhooks and join private projects. The workspace deletion handler checks Admin status even when someone else is recorded as owner. [Settings and deletion][p047] · [Members][p048] · [Webhooks][p049] · [Joining][p050] |
| Workspace Member | Discover public projects and projects they already belong to, join public projects and create projects. The workspace invitation API lets Members invite other Members and Guests. Only Admins receive the invitation token and link in listings. [Discovery][p051] · [Creation][p052] · [Invitation permission][p053] · [Invitation handling][p054] |
| Workspace Guest | See joined projects and a reduced member directory. Direct project membership assignment caps workspace Guests at project Guest. Demoting a workspace user to Guest also lowers their project roles, subject to the sole-admin check. [Project list][p055] · [Directory and demotion][p056] · [Assignment limits][p057] |
| Project Admin | Manage project settings, membership and workflow states, triage Intake requests, publish or unpublish a board and delete others' work items. Only a workspace Admin can use the member editing endpoint to change a peer’s role or grant an equal role. [Roles][p058] · [States][p059] · [Triage][p060] · [Publication][p061] · [Deletion][p062] |
| Project Member | Create and edit ordinary work items, plan cycles and modules, edit shared pages and archive or unarchive a project through the app API. An Admin or the creator can delete an individual item. Bulk deletion requires Admin access. [Create][p063] · [Edit][p064] · [Cycles][p065] · [Modules][p066] · [Pages][p067] · [Project archiving][p068] · [Bulk deletion][p069] |
| Project Guest | Submit through Intake and comment on visible items. By default, work-item visibility is limited to items the Guest created. Enabling `guest_view_all_features` broadens visibility. The ordinary work-item creation endpoint still requires Member or Admin. The cycle list accepts Guests while individual cycle details require Member or Admin. [Submission][p070] · [Comments][p071] · [Visibility][p072] · [Creation][p073] · [Cycle list][p074] · [Cycle detail][p075] |

**Role exceptions.** The common project permission decorator accepts a workspace Admin who has any active membership in the project. The app's project edit and deletion handlers also accept workspace Admins outside that project. The creator exception checks active membership in both scopes. For example, the [individual work-item edit][p064] and [delete][p076] handlers both allow creator access. The versioned API has its own permission classes, so check the specific endpoint when automating. [Common checks][p077] · [Project edit][p078] · [Project deletion][p079] · [API example][p080] · [API rules][p081]

**Object ownership.** The project creator becomes a project Admin. A different designated lead is added as Admin unless they are a workspace Guest. Modules have leads and members, cycles have owners, and work items have creators, assignees and subscribers. Profiles aggregate work a user created, was assigned or follows. A private page belongs to its owner, and a Guest who can see someone else's shared page has read-only live access. [Creation][p082] · [Module roles][p083] · [Cycle owner][p084] · [Profile][p085] · [Page access][p086]

### Public readers and contributors

A **public project** is discoverable within its workspace. Workspace Members and Admins can join it. A **published project** has a separate Space link. Anonymous visitors can read the board and enabled external comments. Drafts, archived work and items in triage are excluded from the board's work-item query. [Project visibility][p087] · [Join rules][p088] · [Public reads][p089] · [Comments][p090]

Signed-in visitors can post external comments, react and vote when the publisher enables those actions. Plane can record an outside participant as a `ProjectPublicMember` separately from the project's internal membership. Space offers List and Kanban. Its API also accepts submissions to an explicitly linked Intake, though the Community publishing form omits that field. [Session check][p091] · [Participant tracking][p092] · [Reactions][p093] · [Votes][p094] · [Layouts][p095] · [Intake API][p096] · [Publish payload][p097]

### Machines and connected services

- **API clients** act as the active user behind a valid, unexpired `X-Api-Key`. Users create, edit and revoke their own tokens. [Key validation][p098] · [Token management][p099]
- **The Plane seed bot** uses a service account of type `WORKSPACE_SEED` with workspace role 20. It creates starter projects, states, labels, cycles, modules, work items, views and pages. Interactive sign-in rejects bot accounts. [Seed job][p100] · [Login rule][p101]
- **Workers and the scheduler** process background jobs, including notifications, expired snoozes, automated closure and cleanup. [Schedule][p102]
- **External services** include identity providers, the outgoing mail server, image and AI providers, and webhook recipients. A telemetry collector can receive instance metrics when telemetry is enabled. These are service connections, separate from project roles. [Configuration][p103] · [Webhook delivery][p104] · [Metrics][p105]

## Feature catalogue

### Accounts, workspace setup and navigation

- **Identity and onboarding.** The web app and Space have separate sign-in paths. Instance options cover registration, email and password, emailed magic codes, and OAuth through Google, GitHub, GitLab or Gitea. Account settings include profile details, email verification, password recovery, notifications, API tokens, interface theme, language and time zone. The API also supports account deactivation, with restrictions for instance administrators. [Auth routes][p106] · [Instance switches][p103] · [Profile tabs][p107] · [Preferences][p108] · [Theme][p109] · [Deactivation][p110]
- **Getting around.** Home offers configurable widgets for quick links, recent activity and personal sticky notes. Users can group favorites, customize their sidebar, keep drafts, view active cycles across projects and open member profiles and activity histories. Global search spans workspaces, projects, items, cycles, modules, views, pages and Intake. The command palette groups navigation, creation, contextual actions, preferences and help. [Home][p111] · [Personal tools][p112] · [Workspace screens][p113] · [Search][p114] · [Commands][p115]
- **Project setup.** Choose a name, identifier, visibility, time zone, lead and default assignee. Configure states and labels, plus category or point estimates. Project settings let an admin switch on Cycles, Modules, Views, Pages and Intake separately. The database defaults turn on Pages and leave the other four off. The example project created by the seed bot also enables Cycles, Modules and Views. A [project creation request][p116] can supply its own choices. [Project fields and defaults][p117] · [Settings][p118] · [Estimation][p119] · [Seed path][p120]

### From request to completed work

1. **Capture and triage.** Users can keep a draft and convert it once they can write to the chosen project. Intake gives incoming requests their own Triage state. An admin can reject a request, link a duplicate, snooze it until a chosen date, or accept it into the project's default state. A periodic job returns expired snoozes to Pending. [Draft conversion][p121] · [Intake statuses][p021] · [Acceptance][p122] · [Snooze expiry][p123]
2. **Define the work.** Each item can carry a rich description, parent, multiple assignees, labels, estimate, priority, start date and target date. The initial workflow includes Backlog, Todo, In Progress, Done and Cancelled. Teams can add sub-items, attach files, save URLs and link duplicates, related work, blockers and date dependencies. [Item fields][p124] · [Default states][p125] · [Files and links][p126] · [Relation types][p127]
3. **Plan and visualize.** The main app offers List, Kanban, Calendar, Spreadsheet and Gantt layouts. Filter by properties such as priority, dates, assignee, subscriber or label. Save sorting, grouping and visible fields as a private or shared project or workspace view. Guests see only their own workspace views. Project view lists apply a separate guest visibility setting. [Layouts][p128] · [Saved settings][p129] · [Workspace views][p130] · [Project views][p131]
4. **Manage delivery.** Set dates and an owner on a cycle, check for date conflicts, assign items and measure progress by count or estimate points. A module tracks its own status, lead, members, dates and links. A work item can contribute to multiple modules. Both cycles and modules support favorites and archives. [Cycle data][p132] · [Cycle actions][p133] · [Chart][p134] · [Module membership][p135] · [Module actions][p136]
5. **Review and clean up.** Item history and description versions help reconstruct changes. Teams can adjust dates in bulk, archive and restore work, and browse project, item, cycle and module archives. The built-in automations close stale open work and archive eligible completed or cancelled work. They check inactivity, cycle and module dates and Intake status. [Versions][p137] · [Bulk dates][p138] · [Restore][p139] · [Archive screens][p140] · [Automation rules][p141]

### Collaboration, reporting and integration

**Discussion and notifications.** Participants can comment, mention teammates, subscribe to items, and react to work items and comments. The notification center supports read and unread status, snoozing, archiving and marking all as read. Users can set email preferences for property changes, state changes, comments, mentions and completion. A background job groups messages by recipient and item for email delivery. [Discussion][p142] · [Mentions][p143] · [Notification controls][p144] · [Preferences][p145] · [Email batching][p146]

**Workspace customization and activity.** The app API includes [workspace themes][p147], member statistics and [personal activity and completion graphs][p148]. A separate [activity export][p149] returns up to 10,000 visible activity records for one user on a chosen date as CSV. It excludes comments, votes, reactions and draft changes.

**Project pages.** People can co-edit rich documents, mention users and add files. Pages support parent and child relationships, private or project visibility, favorites, duplication, version history, locking and archiving. The owner controls changes to visibility. The [export dialog][p150] offers PDF and Markdown downloads. The live service checks membership and page access for each connection. [Editor][p151] · [Hierarchy][p152] · [Page operations][p153] · [Ownership][p154] · [Live access][p155]

**Analytics and exports.** The overview counts people, projects, work items, cycles and Intake requests. The Work Items report includes trends in new and resolved items, configurable insights and a detail table. The project statistics API can narrow results to a cycle or module. Workspace Admins and Members can request CSV, XLSX or JSON exports and see their own export history. The worker filters the selected projects by membership and guest visibility. Saved analytics and emailed chart exports have separate endpoints. [Overview][p156] · [Charts][p028] · [Project filters][p157] · [File formats][p158] · [Export filters][p159] · [Analytics export][p160]

**Integrations.** The versioned API covers projects, members, invitations, states, labels, work items, cycles, modules, Intake, assets, users and stickies. Work-item routes include search, comments, links, attachments, relations and activity. Workspace webhooks send project, item, comment, cycle and module events to configured URLs. Admins can inspect delivery logs and regenerate secrets. [API registration][p161] · [Work-item operations][p162] · [Event types][p163] · [Logs and secrets][p164]

### Where Community support stops

- **Optional services.** God Mode includes email credential testing and separate settings for authentication providers, image search and AI. Unsplash returns an empty result without an access key. The work-item editor shows generation controls when a language model key is configured. The server lists OpenAI, Anthropic and Gemini and sends completions through the OpenAI client. Native connectivity to the other providers remains unverified. [Email test][p165] · [Configuration][p103] · [Image search][p166] · [Description controls][p167] · [Provider code][p168]
- **Editor limits.** The README advertises AI in Pages. The Community editor configuration disables the AI and collaboration-cursor extensions. Shared document editing is wired separately. [README][p169] · [Disabled extensions][p170] · [Collaborative editor][p171] · [WebSocket setup][p172]
- **Edition and route limits.** Billing shows a Community plan and a comparison. The epic dialog renders nothing, and the workflow drag-and-drop hook performs no transition checks. Integration and importer code exists, but the registered Community settings and API routes expose no turnkey Jira import, GitHub issue sync or Slack integration. [Billing][p173] · [Epic dialog][p174] · [Workflow hook][p175] · [Settings routes][p176] · [Extensions][p019] · [API registration][p177]

## Running Plane

### Choose a startup path

| Goal | What to have on the host | What starts |
| --- | --- | --- |
| Develop this checkout | Bash, a running Docker engine with Compose, Node.js ≥22.22.0 with Corepack and access to package and image registries. Plane recommends at least **12 GB RAM** for development. | Eight local Compose services plus four host development servers launched by `pnpm dev`. [Contributor guide][p178] · [local manifest][p179] · [dev servers][p180] |
| Run prebuilt Community images | Docker with Compose, Bash and Docker access. The Community guide gives **2 vCPUs and 4 GB RAM** as the minimum for its EC2 example. Plan capacity around workload, concurrency and uploaded data. | The release installer creates `plane-app/docker-compose.yaml` and `plane-app/plane.env`. Review settings, then choose Start. Thirteen service definitions include the proxy, four infrastructure services and a one-shot migrator. [Community guide][p181] · [deployment][p013] |
| Run the Python API directly | Python 3.12.x and exactly `uv 0.12.21`, plus accessible database, cache, queue and object store. Configure reachable hostnames and ports. The local Compose file keeps RabbitMQ inside its network. | `uv sync` in `apps/api` installs the development and test groups. Running Django alone leaves the worker, scheduler, migrations and frontends to be started separately. [Python pins][p182] · [environment][p183] · [broker][p184] |
| Evaluate the all-in-one image | Container runtime, external PostgreSQL, Redis-compatible cache, RabbitMQ, S3-compatible storage, domain, connection values and two persistent, distinct secrets. | One application container runs the proxy, UIs, API, Live, workers and migrations. Its internal ports differ from multi-container Compose. [AIO requirements][p185] · [secret handling][p186] |

The repository also includes a [Swarm deployment script][p187] and [Helm instructions for Kubernetes][p188]. The release installer and the source tree both use the filename `setup.sh` for different jobs. The installer can resolve newer releases, so check the selected image tags when reproducing v1.5.3. [Installer][p189] · [source setup][p190]

### First start from this directory

**Local preflight.** On 26 December the active shell reported Node `26.13.0` and Docker Compose `5.8.0`. It could not find `corepack`. The installed `~/.nvm/versions/node/v24.20.0/bin` provided Node `24.20.0` and Corepack `0.35.0` when placed first on `PATH`. The repository pins [Node 22.22.0][p191] and [pnpm 11.10.0][p192]. Those checks describe this machine at inspection time.

`lsof` showed `kiri` already listening on **3000, 5432, 6379, 8000 and 9000** on loopback. Recheck these ports before using the defaults. To run concurrently, change published host ports and the [web dev port][p193], then align all three UIs’ `VITE_*` URLs, the API’s base URLs, CORS and storage endpoint, and Live’s API and Redis URLs. Internal database and queue addresses stay on the Compose network. [Web][p194] · [Admin][p195] · [Space][p196] · [API][p197] · [Live][p198]

With those prerequisites satisfied, the [source workflow][p199] starts with `./setup.sh`. **Save any existing settings first.** The script overwrites six `.env` files (root, API, Web, Admin, Space and Live), generates Django and storage credentials, enables pnpm and installs packages. Make any port changes after setup and before starting the services. [Setup script][p200]

```bash
cd /Users/bagusvnt/www/apps/oss/plane-1.5.3
./setup.sh
# Review the generated .env files and port bindings here.
docker compose -f docker-compose-local.yml up -d
pnpm dev
```

1. The [migrator][p201] waits for PostgreSQL, applies Django migrations and exits. The [local API][p202] waits for the schema, registers the instance, loads settings, attempts bucket setup, clears cache and starts Django. The [worker][p203] and [scheduler][p204] wait for migrations too.
2. With the default ports, check [Django on 8000](http://localhost:8000/) for `{"status":"OK"}` and [Live on 3100](http://localhost:3100/live/health/) for an OK response with a timestamp and version. These checks establish process availability. Test uploads and background delivery separately. [Django route][p205] · [response][p206] · [Live controller][p207]
3. Register the first instance admin at [God mode on 3001](http://localhost:3001/god-mode/), then use the same credentials at [Web on 3000](http://localhost:3000/). Create a workspace, project and work item. Publish the project if you want to exercise [Space on 3002](http://localhost:3002/spaces/). [Onboarding][p208] · [Space routes][p209]

### Configuration details to check

- **Storage addresses.** Local Compose publishes ports 9000 (S3) and 9090 (console). The API sample sets `AWS_S3_ENDPOINT_URL=http://localhost:9000` and `USE_MINIO=0`. The browser can use the published address, but the API container has its own loopback. Server-side bucket checks and metadata requests may fail there. Verify an upload and subsequent download. For a proxy deployment the Community manifest uses `http://plane-minio:9000` internally and signs browser requests for the incoming host in MinIO mode. [Local storage][p210] · [API defaults][p211] · [S3 clients][p212] · [deployment defaults][p213]
- **Live configuration.** The root [source-build Compose file][p214] declares Live with no environment block. Its runtime image starts Node directly, and the service validates `API_BASE_URL` and `LIVE_SERVER_SECRET_KEY`. The [Community deployment][p215] passes [these values and Redis settings][p216]. Use the local manifest plus `pnpm dev` for development. [Runtime image][p217] · [validation][p218]

## Technology stack

Versions below come from the release manifests. The complete dependency graphs, including transitive packages, are in [pnpm-lock.yaml][p219] and [uv.lock][p220].

| Layer | Technologies and responsibilities |
| --- | --- |
| Monorepo and builds | pnpm workspaces include the four JavaScript apps and shared packages. API and proxy build separately. Turborepo 2.10.11 sequences builds and parallel development tasks. TypeScript 5.8.3, Vite 8.2.4 and tsdown build the clients and Live. [Workspace][p221] · [versions][p222] · [task graph][p223] · [Live scripts][p224] |
| UI and state | React and React DOM 19.2.8, React Router 8.5.3, MobX 6.12, SWR 2.4.2, Axios, React Hook Form and Recharts. Styling and localization use Tailwind CSS 4.2.4, PostCSS, Propel, Plane Blocks and i18next with ICU. [Web dependencies][p225] · [catalog][p226] · [UI convention][p227] · [translations][p228] |
| Rich text and collaboration | Tiptap 3.31.3 and ProseMirror for editing, Yjs for shared documents, Hocuspocus 3.4.4 for synchronization. The Node service uses Express 4.22, express-ws, ioredis, React PDF and Sharp. [Editor][p229] · [pins][p230] · [Live][p231] · [Express][p232] |
| HTTP backend | Python 3.12, Django 5.2.20, Django REST Framework 3.18.3, django-filter, psycopg 3.3.4, WhiteNoise and drf-spectacular. Development uses Django’s server. Production uses Gunicorn 23 with Uvicorn 0.29 workers serving the ASGI application. [Dependencies][p233] · [production command][p234] · [HTTP router][p235] |
| Durable records | PostgreSQL 15.7 holds workspaces, memberships, projects, work items, page contents, sessions, configuration and history. Django supports an optional read replica. [Database][p236] · [models][p237] · [instance data][p238] |
| Cache and coordination | `plane-redis` runs **Valkey 7.2.11**. Django uses the Redis protocol for caching and API throttling. Live uses it for communication and locks across replicas. Browser sessions use Django’s database-backed store. [Cache][p239] · [throttle][p240] · [Live Redis][p241] · [sessions][p242] |
| Job delivery | Celery 5.5.3 and Beat use **RabbitMQ 3.13.6** over AMQP. The broker carries jobs, the worker executes them and Beat schedules periodic work. [Backend dependencies][p243] · [broker selection][p244] · [schedule][p245] |
| Object storage | `plane-minio` is the service name. The local and Community deployments run **pgsty/silo**, an S3-compatible server, tagged `RELEASE.2026-09-16T00-00-00Z`. Django uses django-storages and boto3. An external S3 bucket can supply the same capability. [Images][p246] · [local storage][p210] · [client][p247] · [external storage][p248] |
| Edge and operations | Caddy routes HTTP and WebSocket traffic. The proxy supports TLS configuration, upload limits and trusted proxy settings. Django and Celery provide structured logs. Scout APM and OpenTelemetry metrics have separate controls. [Proxy][p249] · [production logging][p250] · [worker logging][p251] · [metrics][p252] |
| Development checks | `pnpm check` covers formatting, linting and types. There are Vitest tests in Live, Ruff and pytest tooling for Python, a five-service isolated API test stack, and a migration graph check in CI. [JS checks][p253] · [Live tests][p254] · [Python tools][p255] · [test Compose][p256] · [migration check][p257] |

**Optional integrations and telemetry.** A local email/password installation can start without OAuth clients, an LLM key, Unsplash or an external mail provider. Delivery of real invitation and recovery emails needs mail configuration. Set these options in God Mode and review the instance’s telemetry choice. Telemetry is enabled by default in the instance model. Registration checks GitHub for releases and enqueues a metrics task, which checks that choice before sending. [Instance settings][p258] · [configuration UI][p259] · [telemetry default][p260] · [registration][p261] · [metrics gate][p262]

## Application architecture

**One Django application owns the core data and business rules.** Its browser API, public board API, instance administration and developer API are modules with different entry points. The same Python image runs HTTP, background work, periodic scheduling and migrations as separate processes. The JavaScript side has three user interfaces and an independent collaboration server. This is a modular monolith with separately deployed clients, workers and Live. [Django modules][p263] · [URL dispatch][p264] · [service definitions][p265] · [Plane’s self-hosting overview](https://developers.plane.so/self-hosting/plane-architecture)

### Runtime topology

The diagram shows the Community Compose deployment. Arrows indicate requests, job delivery or storage access. Browser code downloaded from the UI services makes its own requests through Caddy. Local development uses individual host ports. [Caddy routing][p266] · [connections][p267] · [published ports and volumes][p268]

```mermaid
flowchart TB
    B["Browser or API client"] --> P["Caddy proxy · 80 / 443"]
    P -->|"/"| W["Web · static React"]
    P -->|"/god-mode/"| A["Admin · static React"]
    P -->|"/spaces/"| S["Space · server-rendered React"]
    P -->|"/live/"| L["Live · Node and WebSockets"]
    P -->|"/api/ · /auth/ · /static/"| D["Django and DRF"]
    P -->|"Signed bucket requests"| O[("S3 object storage")]
    L -->|"Identity, page access, load and save"| D
    L <--> V[("Valkey")]
    D <--> V
    D <--> G[("PostgreSQL")]
    D --> O
    D --> Q["RabbitMQ"]
    T["Celery Beat"] --> Q
    Q --> C["Celery worker"]
    C <--> G
    C --> O
    C --> X["Mail, webhook receivers and metrics"]
    M["Migrator · runs once"] --> G
```

### Code and service boundaries

| Component | Local port | Responsibilities and source |
| --- | --- | --- |
| `apps/web` | 3000 | The main client. React Router nests screens under a common layout. Domain stores collect state for workspaces, projects, work items, cycles, pages and notifications. Service classes make credentialed HTTP requests. [Routing][p269] · [stores][p270] · [HTTP client][p271] |
| `apps/admin` | 3001 | Instance setup and God Mode. Web and Admin both build static, client-rendered applications and ship Caddy as their file server. [Web rendering][p272] · [Admin rendering][p273] · [Web image][p274] · [Admin image][p275] |
| `apps/space` | 3002 | The public board app uses React Router with server rendering and its own Node server. It resolves project links and `/spaces/issues/:anchor`. [Rendering][p276] · [routes][p209] · [image][p277] |
| `apps/live` | 3100 | Express mounts a router at `/live`. The controllers handle collaboration sockets, document commands, health checks and page PDF export. [Server][p278] · [controllers][p279] · [PDF endpoint][p280] |
| `apps/api` | 8000 | Django handles HTTP, authentication, permission checks, validation, queries, writes and job submission. `plane.db` contains shared models and migrations, `plane.bgtasks` contains asynchronous jobs, and `plane.license` holds instance records and settings. [Middleware][p281] · [models][p237] · [tasks][p282] |
| `apps/proxy` | Full deployment only | Caddy forwards Web, Admin, Space and Live to port 3000 **in their respective containers**, Django to 8000 and the upload bucket to 9000. The catch-all goes to Web. [Rules][p266] |
| `packages/` | Shared code | `blocks`, `editor`, `hooks`, `i18n`, `shared-state`, `services`, `types`, `constants` and `utils` supply reusable UI and application code. Live also consumes `decorators` and `logger`. Tooling includes codemods and TypeScript and Tailwind configuration. [Package tree][p283] · [Web imports][p284] · [Live imports][p285] |

### API boundaries and identity

[The root URL configuration][p264] separates callers. A route prefixed `/api/public/` serves public boards. A third-party integration normally calls `/api/v1/`.

| URL family | Caller and behavior |
| --- | --- |
| `/auth/` | Browser authentication, sign-in callbacks, sign-out, password recovery, CSRF token and Space sign-in paths. [Auth routes][p286] |
| `/api/` | First-party application endpoints. The standard viewset authenticates a session, then endpoint permissions check active memberships and roles. The middleware also handles CORS, CSRF, request size and logging. [Routes][p287] · [viewset][p288] · [permission decorator][p289] · [middleware][p290] |
| `/api/instances/` | Instance information, setup and administrator sign-in, plus privileged configuration, administrator and workspace endpoints. The default protected views require an instance admin. Requests use a separate `admin-session-id` cookie and check an admin session marker. The regular app uses `session-id`. [Routes][p291] · [admin permission][p292] · [session selection][p293] · [cookies][p294] |
| `/api/public/` | Space resolves a published board by its anchor. Read and interaction endpoints check their own access rules. Board writes are scoped to eligible items in that project and workspace. [Public routes][p295] · [scope][p296] |
| `/api/v1/` | API clients authenticate with `X-Api-Key`. Plane checks the key and associated account, updates the last-used time, then applies endpoint permissions and per-key throttling. The sample limit is 60 requests per minute. [Key middleware][p098] · [throttling][p297] · [sample][p298] |
| `/api/schema/` | Setting `ENABLE_DRF_SPECTACULAR=1` enables an OpenAPI schema, Swagger UI and ReDoc. The default is off. [Switch][p299] · [paths][p300] |

### Route coverage

To check feature coverage, I followed the [Django URL includes][p264] into each registered module and counted its explicit `path()` declarations. A single path may expose several HTTP methods, mount a router or preserve an older name. Use these figures to find the corresponding source files. The number of distinct user actions differs.

| Route group | Declarations | What is registered |
| --- | ---: | --- |
| [First-party app][p177] | 234 | Twenty modules cover workspaces, users, projects, work items, states, cycles, modules, estimates, Intake, views, pages, search, analytics, exports, notifications, API tokens, webhooks, assets, external tools and time zones. |
| [Authentication][p106] | 37 | Account and Space credentials, email codes, provider callbacks, recovery and CSRF. |
| [Instance administration][p301] | 14 | Bootstrap, separate administrator sign-in and sessions, configuration, email tests and workspace management. |
| [Public boards][p302] | 25 | Projects, work items, Intake and assets. |
| [Developer API][p161] | 69 | Includes both [legacy issue and current work-item URLs][p303]. The [invitation][p304] and [sticky note][p305] routers each count as one mount. |
| [Django root][p205] | 2 | Health check and robots.txt on the API server. |

One example of why registration matters is **estimates**. The [app includes estimate routes][p306]. The developer API contains an [estimate URL file][p307], but its [registry][p161] omits that file. A client using `/api/v1/` cannot assume it has the app’s estimate management endpoints.

### Data model

Plane stores different teams’ records in shared PostgreSQL tables. The workspace slug and project UUID provide context on typical requests. On project-scoped models, the base class derives the workspace from the project. Query filters and membership checks use these relationships. The diagram shows key associations and omits most attributes and auxiliary tables. [Workspace scope][p005] · [project scope][p308] · [example query][p309]

```mermaid
erDiagram
    USER ||--o{ WORKSPACE_MEMBER : joins
    WORKSPACE ||--o{ WORKSPACE_MEMBER : admits
    WORKSPACE ||--o{ PROJECT : contains
    USER ||--o{ PROJECT_MEMBER : joins
    PROJECT ||--o{ PROJECT_MEMBER : admits
    PROJECT ||--o{ ISSUE : tracks
    STATE |o--o{ ISSUE : classifies
    ISSUE |o--o{ ISSUE : parents
    CYCLE ||--o{ CYCLE_ISSUE : schedules
    ISSUE ||--o{ CYCLE_ISSUE : links
    MODULE ||--o{ MODULE_ISSUE : groups
    ISSUE ||--o{ MODULE_ISSUE : links
    PROJECT ||--o{ INTAKE : receives_through
    INTAKE ||--o{ INTAKE_ISSUE : receives
    ISSUE ||--o{ INTAKE_ISSUE : enters
    PROJECT ||--o{ PROJECT_PAGE : links
    PAGE ||--o{ PROJECT_PAGE : appears_in
    WORKSPACE ||--o{ PAGE : contains
    PAGE ||--o{ PAGE_VERSION : retains
```

- **Identity and tenancy.** A user can hold independent [workspace memberships][p310] and [project memberships][p311]. [Instance administrators][p312] are recorded separately.
- **Work and planning.** `Issue` holds the state, parent, priority, estimate, dates and description. Join tables represent [assignees and labels][p313], [cycles][p314], [modules][p315] and [Intake decisions][p021]. A saved [view][p316] stores filters and presentation settings. Changes to the underlying item can change which views it appears in.
- **Documents and sharing.** A [page][p317] belongs to a workspace, has an owner and can have a parent. [ProjectPage and PageVersion][p318] separate project links from saved revisions. A [DeployBoard][p319] stores the public anchor and interaction switches.
- **Lifecycle.** The shared base supplies UUIDs, audit information and soft deletion through `deleted_at`. Archiving uses a separate field. The active issue query excludes drafts, triage, archived items and archived projects. A periodic job permanently deletes eligible soft-deleted rows after a configurable window, 60 days by default. [Base model][p320] · [soft deletion][p321] · [query][p022] · [purge][p322] · [retention][p323]

### What happens during common operations

#### A member creates a work item

1. The [MobX store][p324] calls the [issue service][p325]. It sends `POST /api/workspaces/{slug}/projects/{project_id}/issues/`. The [Django route][p326] selects `IssueViewSet.create`.
2. The [view][p327] checks permissions and provides project, workspace and default-assignee context. The [serializer][p328] checks dates, description data and related records. The [model][p329] takes a PostgreSQL transaction-level advisory lock for that project while assigning the next sequence number. This keeps concurrent creations from picking the same number.
3. After saving, Django queues issue activity, webhook processing and description versioning, then returns HTTP 201 with the item. The store adds it to the UI. The worker records activity and can enqueue notifications and webhook delivery. A successful creation response confirms the work item. Delivery happens independently. [Response][p330] · [activity][p331] · [webhook selection][p332]

#### Two people edit the same page

The [editor][p333] opens a Hocuspocus connection to [Live][p334]. Live accepts `project_page` sockets and verifies each participant’s identity, page access and read-only status with Django. A second editor must pass those checks even if another user already loaded the document. [Socket authorization][p335] · [Django decision][p086]

Live loads the binary document, with a fallback that converts existing HTML. It synchronizes edits via Yjs, coordinates replicas through Valkey and uses a 10-second debounce to batch saves. It writes binary, HTML and JSON representations back through Django’s page description endpoint. The authoritative page remains in PostgreSQL. [Extensions][p336] · [debounce][p337] · [load and store][p338] · [HTTP write][p339] · [Django handler][p340]

#### A member adds an attachment

Django validates the project and target, creates a `FileAsset` row and returns signed upload fields. The browser posts the file to object storage and confirms completion to Django. A worker fills in storage metadata. For download, the project endpoint checks access and upload status before redirecting to a short-lived signed URL. This split explains why database backups and bucket backups both matter. [Create and confirm][p341] · [browser upload][p342] · [metadata job][p343] · [download][p344]

#### A team searches, reports and exports

Search builds membership-aware Django queries over the shared database. Analytics groups and counts work items in the API. The [deployment manifest][p013] requires no dedicated search engine or reporting warehouse. Larger work-item exports use a background task to filter accessible items, build files per project, zip them and save the result in object storage. The project page export dialog can generate PDF and Markdown locally in the browser. [Search][p345] · [aggregation][p346] · [export job][p347] · [page export][p348]

### Operations and failure boundaries

| Symptom | What to check first |
| --- | --- |
| API never finishes starting | Check PostgreSQL and the migrator’s exit status. The API, worker and Beat all wait for schema readiness. [API startup][p349] · [migrations][p201] |
| Items save but notifications or webhooks lag | Check RabbitMQ and worker logs. Check Beat separately for batched mail and expired snoozes, scheduled every five minutes, and daily archiving, cleanup and retention jobs. [Broker][p350] · [schedule][p245] |
| Work items load but collaborative editing fails | Check Live, WebSocket routing, the Valkey connection and Django’s page access response. [Live startup][p351] · [access][p352] |
| Text works but uploads or exports fail | Check S3 credentials, bucket, endpoint reachability, browser-visible host and size limits. The API and proxy samples default to 5 MiB. [API][p353] · [proxy][p354] · [signed requests][p355] |

For recovery, preserve PostgreSQL, uploaded objects and the instance configuration, including the original Django `SECRET_KEY`. The API uses that key to protect saved settings. Keep a separate shared `LIVE_SERVER_SECRET_KEY` for API-to-Live calls. The multi-container deployment also defines named volumes for Valkey, RabbitMQ, logs and Caddy state. [Configuration initialization][p356] · [secret requirements][p186] · [Live key][p357] · [volumes][p358]

## Verification and limits

I inspected the source, compared the local tree with the tagged release, checked `setup.sh` syntax with `bash -n` and rendered four Compose configurations using `docker compose config` against temporary copies of the example environments. The [local][p359], [source build][p360], [isolated tests][p256] and [Community installer][p361] manifests resolved to 8, 13, 5 and 13 services respectively. Compose warned that host-mode port publishing is specific to Swarm. The checks establish configuration structure. They do not test runtime behavior. I did not install dependencies, launch containers, sign in, connect external providers or run the application tests. The flows above describe the source as shipped.

[p001]: https://github.com/makeplane/plane/blob/v1.5.3/LICENSE.txt#L1-L12
[p002]: https://github.com/makeplane/plane/blob/v1.5.3/README.md#L27-L47
[p003]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/models/instance.py#L15-L35
[p004]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/urls.py#L18-L25
[p005]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/workspace.py#L119-L139
[p006]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/project.py#L68-L102
[p007]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/issue.py#L188-L215
[p008]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/api/urls/work_item.py#L87-L104
[p009]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/project.py#L260-L274
[p010]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/components/project/settings/features-list.tsx#L30-L56
[p011]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/view.py#L58-L71
[p012]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/project.py#L39-L60
[p013]: https://github.com/makeplane/plane/blob/v1.5.3/deployments/cli/community/docker-compose.yml#L72-L258
[p014]: https://github.com/makeplane/plane/blob/v1.5.3/package.json#L1-L7
[p015]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/pyproject.toml#L1-L5
[p016]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/management/commands/register_instance.py#L27-L33
[p017]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/management/commands/register_instance.py#L55-L70
[p018]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/app/routes/core.ts
[p019]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/app/routes/extended.ts#L7-L9
[p020]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/intake/base.py#L229-L279
[p021]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/intake.py#L46-L75
[p022]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/issue.py#L92-L101
[p023]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/components/pages/editor/editor-body.tsx#L277-L305
[p024]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/module.py#L67-L94
[p025]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/utils/cycle_transfer_issues.py#L425-L464
[p026]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/issue/relation.py#L269-L294
[p027]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/view/base.py#L179-L199
[p028]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/components/analytics/work-items/root.tsx#L14-L23
[p029]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/components/project/publish-project/modal.tsx#L312-L357
[p030]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/space/views/issue.py#L107-L132
[p031]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/permissions/base.py#L15-L21
[p032]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/workspace.py#L198-L211
[p033]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/workspace.py#L131-L138
[p034]: https://github.com/makeplane/plane/blob/v1.5.3/deployments/cli/community/README.md#L92-L117
[p035]: https://github.com/makeplane/plane/blob/v1.5.3/deployments/cli/community/restore.sh
[p036]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/api/views/instance.py#L119-L127
[p037]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/app/routes/core.ts#L15-L44
[p038]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/workspace/invite.py#L196-L230
[p039]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/project/invite.py#L204-L246
[p040]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/urls/user.py#L24-L67
[p041]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/workspace/base.py#L82-L140
[p042]: https://github.com/makeplane/plane/blob/v1.5.3/apps/admin/app/routes.ts#L10-L24
[p043]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/api/views/admin.py#L46-L88
[p044]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/api/views/workspace.py#L35-L99
[p045]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/api/permissions/instance.py#L12-L18
[p046]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/models/instance.py#L53-L62
[p047]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/workspace/base.py#L157-L173
[p048]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/workspace/member.py#L96-L179
[p049]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/webhook/base.py#L20-L43
[p050]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/project/invite.py#L144-L179
[p051]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/project/base.py#L102-L129
[p052]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/project/base.py#L258-L272
[p053]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/permissions/workspace.py#L61-L72
[p054]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/workspace/invite.py#L37-L84
[p055]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/project/base.py#L102-L115
[p056]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/workspace/member.py#L65-L137
[p057]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/project/member.py#L96-L111
[p058]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/project/member.py#L269-L322
[p059]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/state/base.py#L46-L90
[p060]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/intake/base.py#L423-L434
[p061]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/project/base.py#L573-L622
[p062]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/issue/base.py#L720-L736
[p063]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/issue/base.py#L406-L423
[p064]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/issue/base.py#L630-L635
[p065]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/cycle/base.py#L272-L280
[p066]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/module/base.py#L296-L303
[p067]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/permissions/page.py#L105-L130
[p068]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/project/base.py#L438-L454
[p069]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/issue/base.py#L779-L789
[p070]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/intake/base.py#L229-L244
[p071]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/issue/comment.py#L93-L122
[p072]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/permissions/base.py#L108-L174
[p073]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/issue/base.py#L406-L419
[p074]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/cycle/base.py#L185-L190
[p075]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/cycle/base.py#L412-L417
[p076]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/issue/base.py#L720-L734
[p077]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/permissions/base.py#L21-L101
[p078]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/project/base.py#L325-L351
[p079]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/project/base.py#L393-L410
[p080]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/api/views/issue.py#L589-L607
[p081]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/permissions/project.py#L135-L166
[p082]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/project/base.py#L266-L290
[p083]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/module.py#L86-L93
[p084]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/cycle.py#L60-L69
[p085]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/workspace/user.py#L152-L167
[p086]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/page/live.py#L35-L71
[p087]: https://github.com/makeplane/plane/blob/v1.5.3/packages/constants/src/project.ts#L21-L36
[p088]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/project/invite.py#L144-L159
[p089]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/space/views/issue.py#L74-L123
[p090]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/space/views/issue.py#L254-L274
[p091]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/space/views/base.py#L62-L69
[p092]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/space/views/issue.py#L294-L333
[p093]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/space/views/issue.py#L425-L437
[p094]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/space/views/issue.py#L635-L652
[p095]: https://github.com/makeplane/plane/blob/v1.5.3/apps/space/components/issues/issue-layouts/root.tsx#L62-L78
[p096]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/space/views/intake.py#L113-L127
[p097]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/components/project/publish-project/modal.tsx#L151-L171
[p098]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/api/middleware/api_authentication.py#L17-L55
[p099]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/api.py#L20-L62
[p100]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/bgtasks/workspace_seed_task.py#L522-L565
[p101]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/authentication/adapter/base.py#L344-L358
[p102]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/celery.py#L46-L79
[p103]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/api/views/instance.py#L119-L145
[p104]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/bgtasks/webhook_task.py#L280-L341
[p105]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/bgtasks/telemetry_metrics.py#L66-L99
[p106]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/authentication/urls.py#L49-L153
[p107]: https://github.com/makeplane/plane/blob/v1.5.3/packages/constants/src/settings/profile.ts#L25-L54
[p108]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/components/settings/profile/content/pages/preferences/root.tsx#L25-L38
[p109]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/components/settings/profile/content/pages/preferences/default-list.tsx#L11-L22
[p110]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/user/base.py#L282-L291
[p111]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/components/home/home-dashboard-widgets.tsx#L22-L54
[p112]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/urls/workspace.py#L188-L258
[p113]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/app/routes/core.ts#L62-L115
[p114]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/search/base.py#L296-L311
[p115]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/components/power-k/config/commands.ts#L17-L35
[p116]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/project/base.py#L258-L290
[p117]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/project.py#L68-L119
[p118]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/app/routes/core.ts#L294-L346
[p119]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/estimate.py#L13-L22
[p120]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/bgtasks/workspace_seed_task.py#L88-L113
[p121]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/workspace/draft.py#L242-L270
[p122]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/serializers/intake.py#L62-L97
[p123]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/bgtasks/issue_automation_task.py#L156-L172
[p124]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/issue.py#L104-L161
[p125]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/state.py#L14-L62
[p126]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/urls/issue.py#L104-L146
[p127]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/issue.py#L272-L290
[p128]: https://github.com/makeplane/plane/blob/v1.5.3/packages/constants/src/issue/layout.ts#L37-L69
[p129]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/view.py#L14-L71
[p130]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/view/base.py#L57-L93
[p131]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/view/base.py#L297-L350
[p132]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/cycle.py#L60-L80
[p133]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/urls/cycle.py#L40-L105
[p134]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/components/cycles/analytics-sidebar/sidebar-chart.tsx#L35-L79
[p135]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/module.py#L152-L164
[p136]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/urls/module.py#L37-L104
[p137]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/urls/issue.py#L247-L282
[p138]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/issue/base.py#L1118-L1145
[p139]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/urls/issue.py#L222-L232
[p140]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/app/routes/core.ts#L221-L252
[p141]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/bgtasks/issue_automation_task.py#L26-L132
[p142]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/urls/issue.py#L150-L214
[p143]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/bgtasks/notification_task.py#L85-L116
[p144]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/notification/base.py#L156-L246
[p145]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/notification.py#L81-L108
[p146]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/bgtasks/email_notification_task.py#L47-L91
[p147]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/urls/workspace.py#L123-L130
[p148]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/urls/user.py#L65-L81
[p149]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/workspace/base.py#L342-L393
[p150]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/components/pages/modals/export-page-modal.tsx#L160-L199
[p151]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/components/pages/editor/editor-body.tsx#L277-L309
[p152]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/page.py#L23-L53
[p153]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/urls/page.py#L19-L81
[p154]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/page/base.py#L179-L215
[p155]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/page/live.py#L15-L27
[p156]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/analytic/advance.py#L66-L121
[p157]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/analytic/project_analytics.py#L58-L93
[p158]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/exporter/base.py#L23-L74
[p159]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/bgtasks/export_task.py#L150-L164
[p160]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/analytic/base.py#L186-L265
[p161]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/api/urls/__init__.py#L5-L31
[p162]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/api/urls/work_item.py#L87-L156
[p163]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/webhook.py#L34-L45
[p164]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/webhook/base.py#L114-L129
[p165]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/urls.py#L63-L67
[p166]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/external/base.py#L215-L244
[p167]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/components/issues/issue-modal/components/description-editor.tsx#L247-L293
[p168]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/external/base.py#L69-L145
[p169]: https://github.com/makeplane/plane/blob/v1.5.3/README.md#L63-L65
[p170]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/hooks/use-editor-flagging.ts#L32-L48
[p171]: https://github.com/makeplane/plane/blob/v1.5.3/packages/editor/src/hooks/use-collaborative-editor.ts#L65-L85
[p172]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/components/pages/editor/editor-body.tsx#L78-L100
[p173]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/components/workspace/billing/root.tsx#L46-L68
[p174]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/components/epic-modal/modal.tsx#L24-L26
[p175]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/components/workflow/use-workflow-drag-n-drop.ts#L10-L23
[p176]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/app/routes/core.ts#L263-L285
[p177]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/urls/__init__.py#L5-L47
[p178]: https://github.com/makeplane/plane/blob/v1.5.3/CONTRIBUTING.md#L32-L98
[p179]: https://github.com/makeplane/plane/blob/v1.5.3/docker-compose-local.yml#L1-L141
[p180]: https://github.com/makeplane/plane/blob/v1.5.3/AGENTS.md#L3-L8
[p181]: https://github.com/makeplane/plane/blob/v1.5.3/deployments/cli/community/README.md#L9-L117
[p182]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/pyproject.toml#L84-L124
[p183]: https://github.com/makeplane/plane/blob/v1.5.3/AGENTS.md#L21-L32
[p184]: https://github.com/makeplane/plane/blob/v1.5.3/docker-compose-local.yml#L12-L25
[p185]: https://github.com/makeplane/plane/blob/v1.5.3/deployments/aio/community/README.md#L5-L48
[p186]: https://github.com/makeplane/plane/blob/v1.5.3/deployments/aio/community/README.md#L100-L107
[p187]: https://github.com/makeplane/plane/blob/v1.5.3/deployments/swarm/community/swarm.sh
[p188]: https://github.com/makeplane/plane/blob/v1.5.3/deployments/kubernetes/community/README.md
[p189]: https://github.com/makeplane/plane/blob/v1.5.3/deployments/cli/community/install.sh#L1-L44
[p190]: https://github.com/makeplane/plane/blob/v1.5.3/setup.sh#L46-L99
[p191]: https://github.com/makeplane/plane/blob/v1.5.3/.node-version
[p192]: https://github.com/makeplane/plane/blob/v1.5.3/package.json#L39-L42
[p193]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/package.json#L7-L11
[p194]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/.env.example
[p195]: https://github.com/makeplane/plane/blob/v1.5.3/apps/admin/.env.example
[p196]: https://github.com/makeplane/plane/blob/v1.5.3/apps/space/.env.example
[p197]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/.env.example#L1-L72
[p198]: https://github.com/makeplane/plane/blob/v1.5.3/apps/live/.env.example
[p199]: https://github.com/makeplane/plane/blob/v1.5.3/CONTRIBUTING.md#L43-L98
[p200]: https://github.com/makeplane/plane/blob/v1.5.3/setup.sh#L22-L99
[p201]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/bin/docker-entrypoint-migrator.sh
[p202]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/bin/docker-entrypoint-api-local.sh
[p203]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/bin/docker-entrypoint-worker.sh
[p204]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/bin/docker-entrypoint-beat.sh
[p205]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/web/urls.py#L5-L8
[p206]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/web/views.py#L8-L9
[p207]: https://github.com/makeplane/plane/blob/v1.5.3/apps/live/src/controllers/health.controller.ts#L11-L20
[p208]: https://github.com/makeplane/plane/blob/v1.5.3/CONTRIBUTING.md#L77-L100
[p209]: https://github.com/makeplane/plane/blob/v1.5.3/apps/space/app/routes.ts#L10-L16
[p210]: https://github.com/makeplane/plane/blob/v1.5.3/docker-compose-local.yml#L26-L49
[p211]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/.env.example#L32-L49
[p212]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/settings/storage.py#L45-L69
[p213]: https://github.com/makeplane/plane/blob/v1.5.3/deployments/cli/community/docker-compose.yml#L23-L28
[p214]: https://github.com/makeplane/plane/blob/v1.5.3/docker-compose.yml#L99-L107
[p215]: https://github.com/makeplane/plane/blob/v1.5.3/deployments/cli/community/docker-compose.yml#L50-L68
[p216]: https://github.com/makeplane/plane/blob/v1.5.3/deployments/cli/community/docker-compose.yml#L107-L118
[p217]: https://github.com/makeplane/plane/blob/v1.5.3/apps/live/Dockerfile.live#L72-L85
[p218]: https://github.com/makeplane/plane/blob/v1.5.3/apps/live/src/env.ts#L10-L42
[p219]: https://github.com/makeplane/plane/blob/v1.5.3/pnpm-lock.yaml
[p220]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/uv.lock
[p221]: https://github.com/makeplane/plane/blob/v1.5.3/pnpm-workspace.yaml#L1-L6
[p222]: https://github.com/makeplane/plane/blob/v1.5.3/pnpm-workspace.yaml#L169-L183
[p223]: https://github.com/makeplane/plane/blob/v1.5.3/turbo.json#L38-L71
[p224]: https://github.com/makeplane/plane/blob/v1.5.3/apps/live/package.json#L15-L24
[p225]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/package.json#L25-L84
[p226]: https://github.com/makeplane/plane/blob/v1.5.3/pnpm-workspace.yaml#L117-L170
[p227]: https://github.com/makeplane/plane/blob/v1.5.3/AGENTS.md#L12-L20
[p228]: https://github.com/makeplane/plane/blob/v1.5.3/CONTRIBUTING.md#L136-L179
[p229]: https://github.com/makeplane/plane/blob/v1.5.3/packages/editor/package.json#L37-L65
[p230]: https://github.com/makeplane/plane/blob/v1.5.3/pnpm-workspace.yaml#L20-L50
[p231]: https://github.com/makeplane/plane/blob/v1.5.3/apps/live/package.json#L29-L63
[p232]: https://github.com/makeplane/plane/blob/v1.5.3/pnpm-workspace.yaml#L105-L107
[p233]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/pyproject.toml#L5-L91
[p234]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/bin/docker-entrypoint-api.sh#L35-L38
[p235]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/asgi.py#L7-L18
[p236]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/settings/common.py#L234-L268
[p237]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/__init__.py
[p238]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/models/instance.py#L22-L83
[p239]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/settings/common.py#L294-L316
[p240]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/api/rate_limit.py#L12-L28
[p241]: https://github.com/makeplane/plane/blob/v1.5.3/apps/live/src/extensions/redis.ts#L26-L53
[p242]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/session.py#L9-L33
[p243]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/pyproject.toml#L20-L23
[p244]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/settings/common.py#L383-L401
[p245]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/celery.py#L46-L101
[p246]: https://github.com/makeplane/plane/blob/v1.5.3/deployments/cli/community/docker-compose.yml#L185-L229
[p247]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/settings/storage.py#L11-L69
[p248]: https://github.com/makeplane/plane/blob/v1.5.3/deployments/aio/community/README.md#L42-L48
[p249]: https://github.com/makeplane/plane/blob/v1.5.3/apps/proxy/Caddyfile.ce
[p250]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/settings/production.py#L17-L58
[p251]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/celery.py#L104-L119
[p252]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/bgtasks/telemetry_metrics.py#L66-L95
[p253]: https://github.com/makeplane/plane/blob/v1.5.3/package.json#L9-L20
[p254]: https://github.com/makeplane/plane/blob/v1.5.3/apps/live/package.json#L19-L24
[p255]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/pyproject.toml#L93-L114
[p256]: https://github.com/makeplane/plane/blob/v1.5.3/docker-compose-test.yml
[p257]: https://github.com/makeplane/plane/blob/v1.5.3/.github/workflows/migration-check.yml
[p258]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/utils/instance_config_variables/core.py
[p259]: https://github.com/makeplane/plane/blob/v1.5.3/apps/admin/app/routes.ts#L12-L24
[p260]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/models/instance.py#L33-L38
[p261]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/management/commands/register_instance.py#L35-L85
[p262]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/bgtasks/telemetry_metrics.py#L73-L86
[p263]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/settings/common.py#L97-L119
[p264]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/urls.py#L18-L40
[p265]: https://github.com/makeplane/plane/blob/v1.5.3/deployments/cli/community/docker-compose.yml#L72-L183
[p266]: https://github.com/makeplane/plane/blob/v1.5.3/apps/proxy/Caddyfile.ce#L1-L24
[p267]: https://github.com/makeplane/plane/blob/v1.5.3/deployments/cli/community/docker-compose.yml#L1-L70
[p268]: https://github.com/makeplane/plane/blob/v1.5.3/deployments/cli/community/docker-compose.yml#L231-L269
[p269]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/app/routes.ts#L13-L25
[p270]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/store/root.store.ts
[p271]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/services/api.service.ts#L12-L60
[p272]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/react-router.config.ts#L10-L12
[p273]: https://github.com/makeplane/plane/blob/v1.5.3/apps/admin/react-router.config.ts#L6-L16
[p274]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/Dockerfile.web#L112-L132
[p275]: https://github.com/makeplane/plane/blob/v1.5.3/apps/admin/Dockerfile.admin#L114-L134
[p276]: https://github.com/makeplane/plane/blob/v1.5.3/apps/space/react-router.config.ts#L4-L15
[p277]: https://github.com/makeplane/plane/blob/v1.5.3/apps/space/Dockerfile.space#L100-L114
[p278]: https://github.com/makeplane/plane/blob/v1.5.3/apps/live/src/server.ts#L38-L55
[p279]: https://github.com/makeplane/plane/blob/v1.5.3/apps/live/src/controllers/index.ts#L7-L12
[p280]: https://github.com/makeplane/plane/blob/v1.5.3/apps/live/src/controllers/pdf-export.controller.ts#L95-L109
[p281]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/settings/common.py#L97-L137
[p282]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/settings/common.py#L401-L432
[p283]: https://github.com/makeplane/plane/tree/v1.5.3/packages
[p284]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/package.json#L28-L37
[p285]: https://github.com/makeplane/plane/blob/v1.5.3/apps/live/package.json#L29-L45
[p286]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/authentication/urls.py
[p287]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/urls/__init__.py
[p288]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/base.py#L67-L80
[p289]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/permissions/base.py#L21-L105
[p290]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/settings/common.py#L121-L137
[p291]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/urls.py
[p292]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/api/views/base.py#L42-L48
[p293]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/authentication/middleware/session.py#L24-L35
[p294]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/settings/common.py#L449-L467
[p295]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/space/urls/project.py#L20-L62
[p296]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/space/views/issue.py#L74-L99
[p297]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/api/views/base.py#L52-L70
[p298]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/.env.example#L80-L81
[p299]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/settings/common.py#L634-L639
[p300]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/urls.py#L27-L40
[p301]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/urls.py#L24-L73
[p302]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/space/urls/__init__.py#L5-L11
[p303]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/api/urls/work_item.py#L24-L156
[p304]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/api/urls/invite.py
[p305]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/api/urls/sticky.py
[p306]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/urls/__init__.py#L26-L46
[p307]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/api/urls/estimate.py#L13-L29
[p308]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/project.py#L230-L240
[p309]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/issue/base.py#L220-L233
[p310]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/workspace.py#L198-L221
[p311]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/project.py#L260-L305
[p312]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/models/instance.py#L53-L67
[p313]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/issue.py#L104-L165
[p314]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/cycle.py#L104-L124
[p315]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/module.py#L152-L170
[p316]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/view.py#L58-L82
[p317]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/page.py#L23-L55
[p318]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/page.py#L135-L175
[p319]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/deploy_board.py#L19-L40
[p320]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/base.py#L17-L44
[p321]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/mixins.py#L48-L86
[p322]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/bgtasks/deletion_task.py#L141-L164
[p323]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/settings/common.py#L504-L532
[p324]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/store/issue/helpers/base-issues.store.ts#L526-L544
[p325]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/services/issue/issue.service.ts#L24-L38
[p326]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/urls/issue.py#L42-L46
[p327]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/issue/base.py#L406-L433
[p328]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/serializers/issue.py#L140-L255
[p329]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/db/models/issue.py#L180-L215
[p330]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/issue/base.py#L419-L492
[p331]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/bgtasks/issue_activities_task.py#L1632-L1649
[p332]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/bgtasks/webhook_task.py#L449-L499
[p333]: https://github.com/makeplane/plane/blob/v1.5.3/packages/editor/src/hooks/use-yjs-setup.ts#L44-L105
[p334]: https://github.com/makeplane/plane/blob/v1.5.3/apps/live/src/controllers/collaboration.controller.ts#L15-L30
[p335]: https://github.com/makeplane/plane/blob/v1.5.3/apps/live/src/lib/auth.ts#L63-L121
[p336]: https://github.com/makeplane/plane/blob/v1.5.3/apps/live/src/extensions/index.ts#L13-L19
[p337]: https://github.com/makeplane/plane/blob/v1.5.3/apps/live/src/hocuspocus.ts#L45-L51
[p338]: https://github.com/makeplane/plane/blob/v1.5.3/apps/live/src/extensions/database.ts#L26-L92
[p339]: https://github.com/makeplane/plane/blob/v1.5.3/apps/live/src/services/page/core.service.ts#L118-L125
[p340]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/page/base.py#L545-L592
[p341]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/asset/v2.py#L745-L807
[p342]: https://github.com/makeplane/plane/blob/v1.5.3/packages/services/src/file/file-upload.service.ts#L23-L47
[p343]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/bgtasks/storage_metadata_task.py#L14-L28
[p344]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/asset/v2.py#L825-L852
[p345]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/search/base.py#L47-L110
[p346]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/app/views/analytic/advance.py#L144-L169
[p347]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/bgtasks/export_task.py#L131-L228
[p348]: https://github.com/makeplane/plane/blob/v1.5.3/apps/web/components/pages/modals/export-page-modal.tsx#L149-L200
[p349]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/bin/docker-entrypoint-api.sh#L1-L38
[p350]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/settings/common.py#L383-L399
[p351]: https://github.com/makeplane/plane/blob/v1.5.3/apps/live/src/server.ts#L47-L59
[p352]: https://github.com/makeplane/plane/blob/v1.5.3/apps/live/src/lib/auth.ts#L87-L121
[p353]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/.env.example#L32-L43
[p354]: https://github.com/makeplane/plane/blob/v1.5.3/deployments/cli/community/docker-compose.yml#L30-L40
[p355]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/settings/storage.py#L59-L99
[p356]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/license/management/commands/configure_instance.py#L18-L40
[p357]: https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/settings/common.py#L497-L499
[p358]: https://github.com/makeplane/plane/blob/v1.5.3/deployments/cli/community/docker-compose.yml#L259-L269
[p359]: https://github.com/makeplane/plane/blob/v1.5.3/docker-compose-local.yml
[p360]: https://github.com/makeplane/plane/blob/v1.5.3/docker-compose.yml
[p361]: https://github.com/makeplane/plane/blob/v1.5.3/deployments/cli/community/docker-compose.yml
