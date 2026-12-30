# grindstone

Plan projects, track work and write documentation together in a project management application that you host yourself. It runs on Docker, in English and Bahasa Indonesia.

## Features

- **[Workspaces and projects](docs/api.md#workspaces)** — Keep organizations apart and arrange each project in nested folders and lists.
- **[Work items](docs/api.md#work-items)** — Track work with your own types, priorities, [fields](docs/api.md#custom-fields), relationships, sub-items and files, and [repeat](docs/api.md#recurring-work-items) them on a schedule.
- **[Views](docs/api.md#saved-views)** — See the same work as a list, board, spreadsheet, calendar or Gantt chart, and save the filters you use.
- **[Workspace search](docs/api.md#workspace-search)** — Press Ctrl+K or Cmd+K to find work by a current or former key, a title, a passage from a page or a comment.
- **[Workflows and approvals](docs/api.md#workflows)** — Decide who may move work between statuses, and require a [review](docs/api.md#approvals) first.
- **[Cycles and modules](docs/api.md#cycles)** — Plan work by period or by deliverable.
- **[Intake](docs/api.md#intake)** — Collect requests through forms and review them before they become work.
- **[Time tracking](docs/api.md#time-on-work-items)** — Record time on work items and review it in [timesheets](docs/api.md#timesheets).
- **[Analytics](docs/analytics.md)** — Compare delivery with commitments, save reports and [share dashboards](docs/analytics.md#reporting-dashboards). Each viewer sees the work they can open.
- **[Exports](docs/file-exports.md)** — Download visible work items, schedule reports or, with separate administrator permission, export the installation audit history.
- **[Pages](docs/api.md#pages)** — Write together in real time, comment on passages, restore [versions](docs/api.md#page-versions) and export to Markdown or PDF.
- **[Automation](docs/api.md#automation-rules)** — Let rules act on work items when something happens to them.
- **[Inbox](docs/api.md#inbox)** — Follow work and choose what reaches you there, by mail or in the browser.
- **[Roles](docs/api.md#roles-of-a-workspace)** — Grant permissions for a workspace, project, folder or list.

**Expect changes before version 1.** Grindstone has no release yet, and the [delivery plan](docs/v1-delivery-plan.md) says what version 1 will hold.

**Keep a copy of `.env` apart from your backups.** `make setup` generates the secrets in it, and without `OUTBOX_ENCRYPTION_KEY` pending work such as unsent mail is lost for good.

## Quick start

You need Git, Make and Docker with Compose. The first start builds the images.

```sh
git clone https://github.com/yhagus/grindstone.git
cd grindstone
make setup
make up
make deploy-db-migrate
make deploy-db-seed
make deploy-storage-init
```

Open http://localhost:8000 in Chrome and sign in with `SEED_ADMIN_EMAIL` and `SEED_ADMIN_PASSWORD` from `.env`. Other browsers may not keep you signed in without HTTPS.

To try it alone, enable your own Staff identity at `/admin/identities`, create a workspace that you own at `/admin/workspaces`, then switch to the Staff dashboard.

To serve other computers, [put a proxy with HTTPS in front](docs/installation.md#behind-your-own-proxy).

## Useful commands

```sh
# Run the installation
make up                                   # start it and wait until it is healthy
make down                                 # remove its containers and keep the data
sh scripts/deploy.sh ps --all             # show the health of each container

# Find a problem
sh scripts/deploy.sh logs api             # read the log of the API
make deploy-queue-status                  # show whether background work runs
make deploy-storage-status                # show whether files can be stored

# Develop, after make setup and make down, because both use port 8000
docker compose up -d --wait               # start the development environment
docker compose exec app make db-migrate   # apply the migrations
docker compose exec app make db-seed      # create the administrator
docker compose exec app make storage-init # create the storage bucket

# Check a change, with Go, Node.js and pnpm on the host
make check                                # run the format, lint and type checks
make test                                 # run every test
make ci                                   # run everything before you push
```

When a container is unhealthy or does not start, see [Is it healthy?](docs/installation.md#is-it-healthy).

[Installation and upgrades](docs/installation.md) · [Settings and operations](docs/operations.md) · [API guide](docs/api.md) · [Development](docs/development.md) · [Web application](web/README.md) · [Glossary](GLOSSARY.md) · [License](LICENSE)
