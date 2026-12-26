# Run three application containers

Keep the project management domains in a modular Go application. Run one Nuxt frontend, one Kratos API and one queue/scheduler container so a self-hosted installation has few moving parts and background processing can run independently of requests. The two Go containers share a codebase and image.

## Deployment boundary

| Container | Responsibility |
| --- | --- |
| Frontend | Serve a single Nuxt application for administration, staff and published content. |
| API | Handle HTTP requests, authorization, project operations and real-time connections. |
| Queue/scheduler | Handle queued and scheduled background work in one container. There is no fourth application container for workers. |

Use PostgreSQL for durable application data, Redis with Asynq for jobs and S3-compatible RustFS for files. Running one local container for each dependency brings the base deployment to **six containers**. An installation with all three dependencies supplied externally runs **three**. Development mail capture and optional observability tools are outside the base count.

Pin compatible stable versions. The initial PostgreSQL target is 18.7. Database migration and seeding remain explicit commands. See [deployment and recovery](0020-release-and-recover-a-self-hosted-installation.md) for environment differences, storage and upgrades.

## Go application boundaries

Organize the existing Kratos layers by business domain as they grow. Protobuf defines operations and access policies. The server handles transport and authentication. Services translate requests and replies. Business use cases own changes of state and define the repository interfaces they need. The data layer implements those interfaces and runs transactions. Wire dependencies explicitly in the commands.

Keep storage, realtime and queue adapters behind the application boundaries. Adding a business domain or adapter does not require another process. Domain logic stays independent of transport and infrastructure packages.

## Background processing

Extend the transactional outbox used for mail. Commit a business change, its associated activity and critical pending events in one PostgreSQL transaction. The queue/scheduler dispatches the pending events through Redis and Asynq and executes the jobs. Consumers must tolerate retries without duplicating business effects.

Use this path for notifications, reminders, webhooks, automations, recurring work items, exports, scheduled reports, file processing and periodic cleanup. For example, retrying a scheduled occurrence must leave one work item for that occurrence.

## Real-time collaboration

The Go API handles live connections for [collaborative pages](0010-organize-and-share-collaborative-pages.md), board changes, comments, assignments, [notifications](0011-separate-inbox-from-my-work.md) and permission changes. Redis distributes events between API replicas when a deployment scales beyond one API container. The base deployment still runs three application containers.

For example, moving a card to Testing updates the board for other authorized viewers. If a viewer loses access, apply the new permissions to their open connection as well as future requests. [Page synchronization](0019-synchronize-pages-through-the-go-api.md) uses Tiptap and Yjs in the browser and WebSockets in the Go API.

## Redis and durability

Use Redis for Asynq queues, session revocation, throttling, temporary presence and event distribution. Cache permissions, workspace configuration and frequently read metadata selectively. Bound cache lifetimes and explicitly invalidate affected entries on changes. Expiry alone is insufficient for access revocation.

Enable Redis persistence and protect queued work from cache eviction. PostgreSQL holds the authoritative business records and critical pending events. Recover pending work from the outbox after an interruption. Keep job handling safe to retry even if delivery resumed before recovery completed.
