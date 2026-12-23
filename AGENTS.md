# AGENTS.md

## Priorities

- **Stay within scope.** Solve only the requested problem. Preserve unrelated
  behavior, keep tests focused, and remove unnecessary changes. Fix unrelated
  issues only when they block the requested work. Never edit during read-only
  reviews or diagnoses.
- **Favor simplicity and maintainability.** Write readable, well-structured
  code. Reuse existing functionality and avoid unnecessary abstractions,
  overengineering, and speculative features.
- **Suggest follow-ups in chat.** For unrelated, non-blocking issues, propose
  separate PRs or tickets in chat. Do not implement or open them unless asked.

## Repo Shape

- This is a Go workspace (`go.work`) with three modules: root `github.com/linode/linodego/v3`, `./k8s`, and `./test`.
- Root package files implement the public API client; `k8s/` is a separate helper module for LKE Kubernetes client behavior; `test/` is a separate module for unit and integration tests and replaces both local modules.
- API resource files follow a flat root pattern (`instances.go`, `volumes.go`, etc.) and usually pair public types with `Client` methods that call helpers in `request_helpers.go`.

## Commands

- Use the toolchain in [go.work](go.work). Root `go test ./...` skips both nested modules. `make test-unit` covers the root and `test/unit`; check `k8s` separately with `(cd k8s && go test ./...)`. Packages reporting `[no test files]` were compiled, not behaviorally tested.
- Focused [unit test](test/unit/volume_test.go): `make TEST_ARGS="-run TestListVolumes" test-unit`.
- Focused [fixture playback](test/integration/volumes_test.go): `make TEST_ARGS="-run TestVolumes_List_smoke" test-int`. Check the verbose output for the expected test name; a pattern matching nothing can still pass.
- `make test` runs build, lint, unit tests and fixture playback. `make vet` and `make build` check the whole workspace; after dependency changes, `make tidy` runs in each module.

## Lint And Formatting

- `make lint` uses Docker by default: `docker run ... golangci/golangci-lint:latest`; set `SKIP_DOCKER=1` to use local `golangci-lint`.
- `golangci-lint fmt` is the preferred formatter, if available. Fallback to `gofumpt` if `golangci-lint` is unavailable. Fallback to `go fmt` if `gofumpt` is unavailable.
- `make build` already depends on `vet` and `lint`; use `SKIP_LINT=1 make test` only when intentionally matching CI's test job behavior.
- [CI](.github/workflows/ci.yml) checks for a clean diff after `make tidy` and formatting with its pinned `gofumpt`.

## Tests And Fixtures

- `test/unit` uses embedded JSON fixtures from `test/unit/fixtures/*.json` and `ClientBaseCase` helpers in `test/unit/base.go`; add/update JSON fixtures there for unit tests.
- `test/integration` uses go-vcr YAML fixtures under `test/integration/fixtures`; `make test-int` runs them in replay mode with a fake token and `LINODE_API_VERSION=v4beta`.
- Recording and smoke tests require `LINODE_TOKEN` and approval for live resources and cleanup. Use `make -s TEST_ARGS="-run TestName" fixtures` for focused recording. Without `-s`, Make echoes the expanded token in the recipe. Never log credentials.
- Fixture recording creates real Linode resources and `TestMain` creates a Cloud Firewall by default; set `ENABLE_CLOUD_FW=false` only if you intentionally want to skip that setup.
- After successful recording, the [fixtures target](Makefile) runs `sanitize` across the entire fixture directory. [Smoke tests](test/Makefile) (`make test-smoke`) also record YAML but skip that step. Check for local fixture edits before either run.
- Sanitization is partial, especially for account details. Inspect all changed fixtures for sensitive data before sharing or committing them, including after a failed run.

## Environment

- `.env` is loaded by the root Makefile if present; `.gitignore` excludes it.
- Common env vars: `LINODE_TOKEN`, `LINODE_DEBUG`, `LINODE_URL`, `LINODE_API_VERSION`, `LINODE_CA`, `LINODE_CONFIG`, and `LINODE_PROFILE`.
- `NewClient` reads `LINODE_URL`, `LINODE_API_VERSION`, `LINODE_CA`, and `LINODE_DEBUG`; `NewClientFromEnv` prefers `LINODE_TOKEN` over config-file profiles.

## Conventions And Gotchas

- Optional fields in create or update options structs must use `json:",omitzero"`.
- Every field with a `json:",omitzero"` tag MUST be a nil-able type (pointers, slices, maps, interfaces, etc.) so omitted vs explicit zero values can be distinguished and serialized correctly when needed. Non-nil-able types (plain `string`, `int`, `bool`, structs, etc.) must not use `omitzero`.
- Do not add a second nil-able layer to an `omitzero` field (e.g., `*[]T` or `**T`) unless the SDK needs to preserve an API distinction between explicit JSON `null` and an omitted field. A nil outer pointer omits the field, while a non-nil outer pointer to a nil inner value sends `null`.
- List APIs mutate the supplied `*ListOptions` with `Page`, `Pages`, and `Results`; do not reuse one `ListOptions` across list calls.
- Use `formatAPIPath` for endpoint paths with user-provided string path segments so path escaping matches the client helpers.
- CI enforces PR titles like `TPT-1234: Description` unless labels exempt the PR (`dependencies`, `hotfix`, `community-contribution`, `ignore-for-release`).
- The `e2e_scripts` directory is a git submodule used by CI report/upload and cleanup jobs; clone/update submodules before reproducing those workflows.

## Maintaining This File

If guidance is or becomes stale, report the evidence and propose a correction. Edit this file only with explicit user approval.
