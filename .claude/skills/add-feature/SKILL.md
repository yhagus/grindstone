---
name: add-feature
description: Adds or changes an API operation in this project, from its Protobuf definition to its feature test. Use when a task needs a new endpoint, resource, field, permission or error code.
---

# Add a feature

Follow roles, the smallest complete example, one file at a time. Skip a step only when the change does
not reach it.

1. **Test.** Write the scenario first with the `feature-testing` skill and see it fail.
2. **Definition.** Edit `api/<name>/v1/<name>.proto`, using `api/role/v1/role.proto` as the model.
   Give each operation its route, its `(api.policy.v1.access)` and `buf.validate` rules on its
   request. `docs/api.md`, "Request and response conventions", covers updates, lists and paging. Then
   generate with the `regenerate-code` skill.
3. **Schema.** When stored data changes, use the `database-migration` skill.
4. **Business rule.** `internal/biz/role.go` holds the type, the repository port and the steps the
   operations share. A change of state is a method of `biz.RoleUsecase` in
   `internal/biz/role_usecase.go`. A plain read needs only the repository port.
   A new resource gets files of its own in `internal/biz`, named after it.
5. **Audit.** Give a security-relevant change an action in `internal/biz/audit.go` and record its
   outcome as the role operations do.
6. **Storage.** Implement the port on `data.Store` in `internal/data`, as `internal/data/role.go` does.
   Translate a missing row or a duplicate key into a `biz.Failure` there.
7. **Service.** Map the request to the operation and the result to the reply, as
   `internal/service/role.go` does.
8. **Wiring.** A new service needs a field in `internal/server/services.go`, construction in
   `cmd/server/services.go` or `cmd/server/main.go`, and registration in `internal/server/http.go`.
9. **HTTP reply.** `encodeResponse` in `internal/server/http.go` lists the replies that answer 201 or
   have no body. Add yours there, describe it in `configs/openapi.yaml` and generate again.
10. **Web client.** `make generate` also writes the web client's types. The pages that use the
    operation are a separate change in `web/`, under "Web application" in `AGENTS.md`.

## New permission

Add it to `permissionCatalog` in `internal/biz/role.go` with the one or more identities it
works under, to the `permissions` enum in `configs/openapi.yaml` and to the expectations in
`tests/migration`. `make db-seed` grants it to administrators.

A permission of a workspace goes into `NewWorkspaceCatalog` in `internal/biz/workspace_permission.go`,
the `workspacePermission` enum in `configs/openapi.yaml` and the expectations in `tests/migration`
instead. Existing workspaces do not receive it: their members add it to the roles they choose, unless a migration
adds it to the presets, as `migrations/00016_workflows.sql` does.

## New error code

Declare it in `internal/biz/failure.go`, map it to a status in `internal/server/errors.go`, and add it
to the enum in `scripts/openapi.yq` and to `problem` in `tests/migration/contract_test.go`.

Done when the scenario passes over HTTP, the contract test covers the operation, and
`make check` passes.
