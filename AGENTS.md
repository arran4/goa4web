# Goa4Web development guidelines

Use the [engineering standards](https://arran4.github.io/blog/post/2026/055-suggested-coding-standards-for-repositories-and-agents/) selectively; project-specific rules take precedence. The files in `specs/` describe current behaviour; change them only when explicitly requested. See [query naming](specs/query_naming.md) and [permissions](specs/permissions.md) before changing protected operations.

## API, database and authorization

Changes to public routes, methods, authentication/scopes, parameters, response fields, errors/status or pagination must update the canonical `docs/api/swagger.yaml` and contract tests in the same PR. The downloadable `/usr/api-keys/swagger.yaml` is rendered from the embedded canonical specification by `docs/api/swagger.go`; do not introduce a second copy. Run `go test ./docs/api` to verify both forms against the actual route and payload contracts.

- Add queries under `internal/db/*.sql`, maintaining the corresponding SQLite schema/queries as configured in `sqlc.yaml`. Run `sqlc generate` with a version at least as new as the version in the generated files. Never edit generated `*.sql.go` or add SQLC overrides just to rename structs; prefer Go type aliases.
- Use the generated `db.Querier` instead of exposing `*sql.DB`; proxy queries through `CoreData`, not `cd.Queries()`, so caching/invalidation remains possible.
- Add a new numbered migration for every schema change; never edit an existing migration. Synchronize `database/schema.mysql.sql`, migration `schema_version`, and `ExpectedSchemaVersion` in `handlers/constants.go`. Migration-defined roles must also appear in `database/seed.sql`; optional roles belong outside migrations.

Every protected SQL query must have an explicit authorization context:

- User-facing queries use `For<Role>` (e.g. `ForUser`, `ForLister`, `ForWriter`), take the corresponding actor ID, and enforce that actor's grants in SQL.
- `Admin` queries are authorized by the administrative caller/middleware; `System` queries are trusted internal operations. Neither accepts caller/viewer IDs **for grant enforcement**; IDs identifying target records remain valid. Never expose a `System` query directly to a user-facing handler.
- Unqualified names are only for genuinely authorization-neutral operations. Rename ambiguous protected legacy queries when touching them. Changes to authorization predicates require auditing the related role-query family across web, API, search, feed and notifications.

## Configuration and code

Configuration precedence is flag > file > environment > default. Follow [config/readme.md](config/readme.md) and use the centralized keys in `config/env.go` and matching examples. Avoid global state; inject dependencies through constructors/options.

Comment every constant declaration. Keep default HTML/text templates as standalone embedded files; filename-registered forum templates must not wrap the entire file in a redundant `define` block (see [template layout](core/templates/site/README.md)).

Report errors once at the responsible executable boundary. Wrap with `%w` when it conveys useful caller-relevant context or identity; do not both log and return the same failure (#3077).

## Testing and verification

For code changes, prefer a failing regression first, then run the full `go test ./...` suite rather than repeated per-file commands. For SQLite behaviour also run `go test -tags sqlite ./...`. Before committing code, run `go mod tidy`, `go fmt ./...`, `go vet ./...` and `golangci-lint` as applicable; report a failed tidy rather than conceal it. Follow CI for platform and database combinations. Prefer in-memory fixtures and narrow fakes; preserve focused filesystem integration tests for actual disk/permissions/symlink/rename/upload/migration semantics, with isolated storage and a clear reason (#3141).

### Scenario coverage

`internal/scenario` and `testdata/scenarios` describe application intent, not SQL snapshots or an HTTP-test DSL. Create representative state/actions through normal domain operations and assert user-visible outcomes. For significant changes, extend the scenario and its behavioural/integration test where practical; layer transport-specific HTTP/API tests over scenario-created state. Do not bypass business logic or seed derived search indexes, queues, caches, thumbnails, WebSocket state or counts that application behaviour can generate.

Priorities from #3079:

- Private forum first: topic/participant/thread/reply lifecycle, access boundaries, read/subscription/label state.
- User management: realistic actors, roles and account states.
- News: protect active behaviour during forum consolidation; avoid new machinery that will immediately become legacy.
- Bookmarks, linker, blogs, writings, image boards and FAQ: token coverage unless specifically working on their behaviour or migration.

### Visual verification

For HTML changes, use the existing template verification CLI and inspect rendered output:

```sh
./goa4web test verification template -template <path> -data <data.json> -listen :8080
```

Use JSON `Dot` data and optional `User`, `Config`, `URL`; see command help and `cmd/goa4web/test_verification_template.go` for conversion rules, stdout and `-output`. Capture screenshots when useful; commit them only for user documentation or the README. Never commit generated binaries. If database setup blocks frontend verification, report the limitation and required manual check.

For engineering audits, inspect code/tests, distinguish confirmed gaps from hypotheses and record existing issue overlap/results in #3147. Do not treat instructions as implementation or merge automatically.
