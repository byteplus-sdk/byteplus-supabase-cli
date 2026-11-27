

# Live e2e tests

Black-box end-to-end tests that drive the **compiled CLI binary** against a
**real BytePlus account**: `TestMain` provisions one Supabase workspace per
run and the tests exercise CLI commands against it. **The harness never
deletes anything by default** — it prints the exact cleanup commands and
leaves the workspace for you to remove by hand; automatic teardown is opt-in
via `BYTED_SUPABASE_E2E_DELETE=1` (for CI). Guarded by the `live_e2e` build
tag so `go test ./...` never touches the cloud. (The shell scripts under
`tests/` are unrelated — they smoke the local `start` docker stack.)

## Running

```sh
make build
export VOLCENGINE_ACCESS_KEY=...   # test account with the AIDAP service-linked role enabled
export VOLCENGINE_SECRET_KEY=...
export BYTED_SUPABASE_E2E_PROJECT=...
go test -tags live_e2e -v -timeout 45m ./test/e2e/...
```

Creating a workspace bills the account. Keep runs on a dedicated test account,
and consider `BYTED_SUPABASE_E2E_CREATE_ARGS="--suspend-timeout-seconds 300"`.

## Environment contract

| Variable | Meaning |
|---|---|
| `VOLCENGINE_ACCESS_KEY` / `VOLCENGINE_SECRET_KEY` | Required (headless auth). Without them the harness refuses to provision — set `BYTED_SUPABASE_E2E_USE_PROFILE=1` to explicitly opt into the local `~/.byteplus/config.json` profile instead. |
| `BYTED_SUPABASE_E2E_PROJECT` | Required. The ByteAIDAP project that owns the workspace; every workspace command is IAM-scoped by it. |
| `BYTED_SUPABASE_E2E_BIN` | Path to the binary under test. Default: `dist/byteplus-supabase-cli` (from `make build`). |
| `BYTED_SUPABASE_E2E_WORKSPACE` | Reuse this existing workspace instead of provisioning; the harness never deletes a reused workspace. For local debugging. |
| `BYTED_SUPABASE_E2E_DELETE` | Opt into automatic teardown: delete the provisioned workspace when the run ends (deletion protection is lifted first). Meant for CI; unset, cleanup is manual. |
| `BYTED_SUPABASE_E2E_CREATE_ARGS` | Extra whitespace-separated args for `workspaces create` (e.g. `--suspend-timeout-seconds 300`). |
| `BYTED_SUPABASE_E2E_READY_TIMEOUT` | How long to wait for `Running` (Go duration, default `15m`). |
| `BYTED_SUPABASE_E2E_DATA_PLANE` | Opt into the data-plane suite (secrets/functions/storage/db query/gen types). |

## Test tiers

| File | Coverage | Mutates? |
|---|---|---|
| `smoke_test.go` | workspace detail, api-keys, operations | no |
| `readonly_test.go` | workspaces list/overview, endpoints list, branches list, `--version`, `update --check` | no |
| `manage_test.go` | rename cycle | reversible, restores state |
| `dataplane_test.go` | secrets/functions/storage/db query/gen types via the branch gateway | opt-in |

## Lifecycle & cleanup

Workspaces are named `cli-e2e-live-<run-id>-<rand>` (run id from
`GITHUB_RUN_ID` / `CI_PIPELINE_ID` / `BUILD_ID`, else a timestamp) so they are
easy to spot and a CI sweep can target exactly one run's leftovers.

By default every run ends by printing the two cleanup commands (deletion
protection is on by default, hence two steps):

```sh
byteplus-supabase-cli workspaces deletion-protection --workspace-id <id> --disable --yes
byteplus-supabase-cli workspaces delete --workspace-id <id> --yes
```

With `BYTED_SUPABASE_E2E_DELETE=1` (CI), the harness runs these itself — also
for a half-provisioned workspace when setup fails — and a failed deletion
fails the run loudly. Sweep orphans by filtering `workspaces list --output json`
for `name =~ ^cli-e2e-live-`.

## Known constraints

- The test account must have the AIDAP service-linked role enabled, or
  `workspaces create` fails before provisioning.
- New workspaces have **deletion protection enabled by default**
  (`deletion_protection_status: "DeletionProtectionEnable"`), so teardown always
  runs `deletion-protection --disable --yes` before `delete`.
- `workspaces api-keys` masks keys as `****` unless `--reveal` is passed; the
  test passes `--reveal` because it asserts the anon and service keys differ.
- `update --check` is skipped when the package is not yet published on npm:
  a 404 there is a release-state condition, not a CLI failure.
