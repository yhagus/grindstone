---
name: regenerate-code
description: Regenerates this project's committed Protobuf and OpenAPI files. Use after changing a .proto file, configs/openapi.yaml, scripts/openapi.yq, or when make generate-check reports files out of sync.
---

# Regenerate code

Generated files are committed, so a fresh checkout builds without the generators. Edit the input and
let the command write the output.

| Input | Command | Output |
| --- | --- | --- |
| `api/<name>/v1/<name>.proto` | `make proto` | `*.pb.go` beside it and `internal/server/openapi.swagger.json` |
| `internal/conf/conf.proto` | `make proto` | `internal/conf/conf.pb.go` |
| `cmd/server/internal/resourcefixture/fixture.proto` | `make proto` | `*.pb.go` beside it, and nothing in the description |
| `configs/openapi.yaml`, `scripts/openapi.yq` | `make proto` | `internal/server/openapi.swagger.json` |
| `internal/server/openapi.swagger.json` | `make generate` | `web/app/generated/api.ts` |

## Steps

1. Edit the input. For an operation, `configs/openapi.yaml` records what Protobuf cannot say: success
   statuses other than 200, public operations, required and nullable fields, and enums.
   `scripts/openapi.yq` holds the error envelope with its codes, bare arrays and empty bodies.
2. Run `make proto-lint` after changing a Protobuf file. It expects a request and a response message
   per operation. `buf.yaml` lists the files that return a shared view instead, under `ignore_only`.
3. Run `make generate`. It runs through Go and downloads the pinned generators on first use.
   The last step writes the web client's types and needs Node.js, pnpm and the dependencies of
   `web/`. When one is missing, the command prints how to install it. On a host without them,
   write the types with `docker compose exec web sh /app/scripts/web-container.sh pnpm generate:api`.
4. Read the diff. Every generated change must follow from your edit. When one does not, look for an
   input someone changed without regenerating.
5. Update the code that uses the new bindings until `go build ./...` passes.
   In `web/`, `pnpm check` reports the code that no longer matches the API.
6. Run `make generate-check`, which regenerates into a scratch directory and lists every file that
   differs from the committed one.

A generated file without an input left, such as the bindings of a deleted Protobuf file, stays behind
until you delete it. `make generate-check` names it.

`make proto-breaking` compares the definitions with the `main` branch. Run it before changing or
removing a field, message or operation that clients already use.

Done when `make generate-check` passes and the inputs and outputs are in the same commit.
