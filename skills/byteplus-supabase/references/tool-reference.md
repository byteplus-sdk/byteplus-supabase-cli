# CLI Tool Reference

This reference maps common tasks to `byteplus-supabase-cli` commands.

Use the exact executable name:

```text
byteplus-supabase-cli
```

Run `<command> --help` whenever a flag or argument is uncertain. Do not assume
that flags or authentication behavior from another CLI apply here.

For the generated command inventory, resource requirements, mutation types, and
confirmation behavior, see
[`capability-matrix.md`](capability-matrix.md).

## Authentication

Authenticate through BytePlus Console:

```bash
byteplus-supabase-cli login
```

Use cross-device login when necessary:

```bash
byteplus-supabase-cli login --remote
```

Inspect the configured profile:

```bash
byteplus-supabase-cli status -o json
```

Log out:

```bash
byteplus-supabase-cli logout
```

Console Login uses OAuth 2.0 with PKCE and temporary STS credentials cached
under the BytePlus profile directory. Use the documented login flow rather
than introducing undocumented site flags or credential variables.

## Target Selection

Use explicit resource flags in automation:

```text
--project-id <project-id>
--workspace-id <workspace-id>
--branch-id <branch-id>
```

General rules:

- Obtain a project ID with `projects list` or `projects search`.
- Workspace commands normally require a project ID.
- Branch and data-plane commands normally require a workspace ID.
- An omitted branch ID usually resolves to the workspace's default branch.
- Interactive terminals may prompt for missing resources.
- Non-interactive jobs should never depend on prompts.
- Use `-o json` for machine-readable output.
- Preserve stdout for structured data and stderr for progress or hints.

## Pagination

List commands return one page. Common flags are:

```text
--limit <count>
--offset <offset>
```

The normal default is 10 and the local maximum is 100. Some commands use
different defaults or backend-specific pagination rules; check `--help`.

Examples:

```bash
byteplus-supabase-cli projects list \
  --limit 10 \
  --offset 0 \
  -o json

byteplus-supabase-cli workspaces list \
  --project-id <project-id> \
  --limit 10 \
  --offset 0 \
  -o json

byteplus-supabase-cli branches list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --limit 10 \
  --offset 0 \
  -o json
```

Do not assume that a command supports an implicit fetch-all mode. Advance the
offset until the response indicates no next page.

## Project Commands

| Task | Command |
| --- | --- |
| List projects | `byteplus-supabase-cli projects list --limit 10 --offset 0 -o json` |
| Filter the list by name | `byteplus-supabase-cli projects list --search <name> -o json` |
| List starred projects | `byteplus-supabase-cli projects list --star -o json` |
| Search by name | `byteplus-supabase-cli projects search --name <name> -o json` |
| Search projects owned by the current user | `byteplus-supabase-cli projects search --mine -o json` |

Use the returned project ID, not its display name, as `--project-id`.

## Workspace Commands

| Task | Command |
| --- | --- |
| List workspaces | `byteplus-supabase-cli workspaces list --project-id <project-id> --limit 10 --offset 0 -o json` |
| List with detail | `byteplus-supabase-cli workspaces list --project-id <project-id> --detail -o json` |
| Create a workspace | `byteplus-supabase-cli workspaces create <name> --project-id <project-id>` |
| Rename a workspace | `byteplus-supabase-cli workspaces rename --project-id <project-id> --workspace-id <workspace-id> --name <new-name>` |
| Delete a workspace | `byteplus-supabase-cli workspaces delete --project-id <project-id> --workspace-id <workspace-id>` |
| Start a workspace | `byteplus-supabase-cli workspaces start --project-id <project-id> --workspace-id <workspace-id>` |
| Stop a workspace | `byteplus-supabase-cli workspaces stop --project-id <project-id> --workspace-id <workspace-id>` |
| List operation logs | `byteplus-supabase-cli workspaces operations --project-id <project-id> --workspace-id <workspace-id> -o json` |
| Show account overview | `byteplus-supabase-cli workspaces overview --project-id <project-id> -o json` |
| List API keys | `byteplus-supabase-cli workspaces api-keys --project-id <project-id> --workspace-id <workspace-id> -o json` |

### Destructive workspace operations

`workspaces stop` affects the complete workspace and all branches. It is not a
branch restart or an auto-suspend operation. A stopped workspace requires an
explicit `workspaces start`.

Before stop or delete:

- Restate the affected workspace.
- Explain the service impact.
- Verify deletion protection and dependent applications.
- Obtain explicit confirmation.

### Deletion protection

```bash
byteplus-supabase-cli workspaces deletion-protection get \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json

byteplus-supabase-cli workspaces deletion-protection \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --enable
```

Use `--disable` instead of `--enable` to turn it off.

### Compute settings

Read settings:

```bash
byteplus-supabase-cli workspaces compute-settings get \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

Update the Supabase compute range:

```bash
byteplus-supabase-cli workspaces compute-settings \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --min-cu 0.5 \
  --max-cu 2
```

Verify the effective compute independently with `computes list`.

### Workspace settings

```bash
byteplus-supabase-cli workspaces workspace-settings get \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json

byteplus-supabase-cli workspaces workspace-settings \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --history-retention-hours <hours>
```

### Network ACL

```bash
byteplus-supabase-cli workspaces network-acl get \
  <workspace-id> \
  --project-id <project-id> \
  -o json

byteplus-supabase-cli workspaces network-acl set \
  <workspace-id> \
  --project-id <project-id> \
  --mode append \
  --ip 192.0.2.10
```

`cover` replaces the allowlist, `append` adds entries, and `delete` removes
specific entries. The nested `network-acl delete` command removes the complete
allowlist and is destructive.

## Branch Commands

| Task | Command |
| --- | --- |
| List branches | `byteplus-supabase-cli branches list --project-id <project-id> --workspace-id <workspace-id> -o json` |
| Search branches | `byteplus-supabase-cli branches list --workspace-id <workspace-id> --search <keyword> -o json` |
| Create a branch | `byteplus-supabase-cli branches create <name> --workspace-id <workspace-id>` |
| Create from a parent | `byteplus-supabase-cli branches create <name> --workspace-id <workspace-id> --parent-id <branch-id>` |
| Get a branch | `byteplus-supabase-cli branches get --workspace-id <workspace-id> --branch-id <branch-id> -o json` |
| Get the default branch | `byteplus-supabase-cli branches get-default --workspace-id <workspace-id> -o json` |
| Set the default branch | `byteplus-supabase-cli branches set-default --workspace-id <workspace-id> --branch-id <branch-id>` |
| Rename a branch | `byteplus-supabase-cli branches update --workspace-id <workspace-id> --branch-id <branch-id> --name <new-name>` |
| Restart a branch | `byteplus-supabase-cli branches restart --workspace-id <workspace-id> --branch-id <branch-id>` |
| Delete a branch | `byteplus-supabase-cli branches delete --workspace-id <workspace-id> --branch-id <branch-id>` |

### Point-in-time restore

Inspect the restore window:

```bash
byteplus-supabase-cli branches restore-window \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

Find branches available at a target time:

```bash
byteplus-supabase-cli branches restorable \
  --workspace-id <workspace-id> \
  --restore-time <RFC3339> \
  -o json
```

Restore:

```bash
byteplus-supabase-cli branches restore \
  --workspace-id <workspace-id> \
  --branch-id <target-branch-id> \
  --source-branch-id <source-branch-id> \
  --restore-time <RFC3339>
```

Restore is a write operation. Confirm target and source branches before
execution.

## Compute Commands

```bash
byteplus-supabase-cli computes list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  --service-type Supabase \
  -o json
```

```bash
byteplus-supabase-cli computes get <compute-id> \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json
```

```bash
byteplus-supabase-cli computes update <compute-id> \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --name <new-name> \
  --min-cu 0.5 \
  --max-cu 2
```

Use `--service-type Supabase` when verifying Supabase compute settings. Generic
workspace detail may not distinguish every compute service type.

## Endpoint and Connection Commands

List branch endpoints:

```bash
byteplus-supabase-cli endpoints list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

Get a masked Postgres connection string:

```bash
byteplus-supabase-cli db connection-string \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  -o json
```

The password is masked by default. Use `--reveal` only in a controlled
environment and never copy the result into logs or chat.

## Database Commands

### Execute SQL

```bash
byteplus-supabase-cli db query \
  "SELECT now();" \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

Execute a file:

```bash
byteplus-supabase-cli db query \
  --file ./change.sql \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

`db query` is write-capable and can execute destructive SQL without a command
confirmation gate. Review SQL files manually.

### Advisors

```bash
byteplus-supabase-cli db advisors \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --fail-on error \
  -o json
```

### Database API configuration

```bash
byteplus-supabase-cli db api-config get \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json

byteplus-supabase-cli db api-config set \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  db_schema=public,storage
```

### Database and role resources

The current command tree includes:

```text
db databases list
db databases create
db databases delete
db accounts list
db accounts create
db accounts delete
db accounts reset-password
```

Run each leaf with `--help` before use because required database, account, and
credential flags are operation-specific.

### Generate types

```bash
byteplus-supabase-cli gen types \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --branch-id <branch-id> \
  --lang typescript \
  --schema public \
  > database.types.ts
```

Supported languages include TypeScript, Go, and Swift. Check `gen types --help`
for language-specific options.

### SQL equivalents

List application tables:

```bash
byteplus-supabase-cli db query \
  "SELECT table_schema, table_name FROM information_schema.tables WHERE table_schema NOT IN ('pg_catalog', 'information_schema') ORDER BY 1, 2;" \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

List installed extensions:

```bash
byteplus-supabase-cli db query \
  "SELECT name, installed_version FROM pg_available_extensions WHERE installed_version IS NOT NULL ORDER BY name;" \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

See [`sql-playbook.md`](sql-playbook.md) and
[`schema-guide.md`](schema-guide.md) for reviewed patterns.

## Auth Commands

```text
auth config get
auth config set
auth hooks get
auth hooks set
auth third-party list
auth third-party add
auth third-party sync
auth third-party remove
```

All remote Auth commands require explicit project and workspace context in
automation. Configuration and provider mutations require confirmation.

## Edge Function Commands

Standard workflow:

```bash
byteplus-supabase-cli functions new <name>

byteplus-supabase-cli functions deploy <name> \
  --project-id <project-id> \
  --workspace-id <workspace-id>
```

Other commands:

| Task | Command |
| --- | --- |
| List functions | `byteplus-supabase-cli functions list --workspace-id <workspace-id> -o json` |
| Download source | `byteplus-supabase-cli functions download <name> --workspace-id <workspace-id>` |
| Delete function | `byteplus-supabase-cli functions delete <name> --workspace-id <workspace-id>` |

Deployment runtimes:

```text
auto
deno
native-node20/v1
python3.9
python3.10
python3.12
```

Use `--no-verify-jwt` only for an intentionally public endpoint with its own
strong authentication or verification. See
[`edge-function-dev-guide.md`](edge-function-dev-guide.md).

## Secrets Commands

```bash
byteplus-supabase-cli secrets list \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  -o json

byteplus-supabase-cli secrets set \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --env-file ./function-secrets.env

byteplus-supabase-cli secrets unset \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  SECRET_NAME
```

Secret listings may expose names or digests rather than recoverable plaintext.

## Storage Commands

### Buckets

| Task | Command |
| --- | --- |
| List buckets | `byteplus-supabase-cli storage buckets list --workspace-id <workspace-id> -o json` |
| Get bucket | `byteplus-supabase-cli storage buckets get <bucket-id> --workspace-id <workspace-id> -o json` |
| Create bucket | `byteplus-supabase-cli storage buckets create <bucket-id> --workspace-id <workspace-id>` |
| Update bucket | `byteplus-supabase-cli storage buckets update <bucket-id> --workspace-id <workspace-id>` |
| Delete bucket | `byteplus-supabase-cli storage buckets delete <bucket-id> --workspace-id <workspace-id>` |

Bucket options include:

```text
--public
--private
--file-size-limit <bytes>
--allowed-mime-type <mime>
```

`--public` and `--private` are mutually exclusive on update.

### Objects

Object paths use:

```text
ss:///<bucket-id>/<path>
```

Examples:

```bash
byteplus-supabase-cli storage ls \
  ss:///<bucket-id>/ \
  --workspace-id <workspace-id>

byteplus-supabase-cli storage cp \
  ./local.txt \
  ss:///<bucket-id>/local.txt \
  --workspace-id <workspace-id>

byteplus-supabase-cli storage mv \
  ss:///<bucket-id>/old.txt \
  ss:///<bucket-id>/new.txt \
  --workspace-id <workspace-id>

byteplus-supabase-cli storage rm \
  ss:///<bucket-id>/new.txt \
  --workspace-id <workspace-id>
```

Use `--recursive` for supported directory operations. Storage deletion and move
operations require careful target review.

## Pages Commands

Use the high-level publish command for normal deployments:

```bash
byteplus-supabase-cli pages publish ./web \
  --project-id <project-id> \
  --workspace-id <workspace-id> \
  --name <pages-project-name> \
  --config ./pages.yaml \
  -o json
```

Lower-level commands:

```text
pages upload
pages create
pages deploy
pages bind
pages unbind
pages sync
pages get
pages list
pages deployments list
```

See [`pages-guide.md`](pages-guide.md) for binding, archive, environment, and
deployment-status rules.

## Sandbox Commands

Main command groups:

```text
sandbox list
sandbox info
sandbox create
sandbox connect
sandbox timeout
sandbox kill
sandbox exec
sandbox process start
sandbox code run
sandbox files *
sandbox port url
sandbox health
sandbox logs
sandbox metrics
sandbox quota *
templates list
```

Secure Sandboxes may require `SANDBOX_ACCESS_TOKEN` or
`--sandbox-access-token`. See [`sandbox-guide.md`](sandbox-guide.md).

## AI Gateway Commands

```text
ai-gateway config
ai-gateway init
ai-gateway status
ai-gateway test
ai-gateway models list
ai-gateway chat
ai-gateway chat completions
ai-gateway quota get
ai-gateway quota set-default
ai-gateway quota users list
ai-gateway quota users get
ai-gateway quota users set
ai-gateway usage
ai-gateway api-keys list
```

See [`ai-gateway-guide.md`](ai-gateway-guide.md) for token precedence and quota
semantics.

## High-Risk Operations

Review and confirm these operations carefully:

- `workspaces delete`
- `workspaces stop`
- `workspaces network-acl delete`
- `branches delete`
- `branches restore`
- `db query --file` when SQL can mutate data or schema
- `db databases delete`
- `db accounts delete`
- `db accounts reset-password`
- `functions delete`
- `functions deploy`
- `storage buckets delete`
- `storage rm`
- `pages publish`, `pages deploy`, and `pages unbind`
- `sandbox kill`
- `sandbox files remove`

Before execution:

1. Confirm target IDs.
2. Explain scope and impact.
3. Inspect files or predicates.
4. Verify backup or recovery options.
5. Obtain explicit approval.
6. Validate the result.

## Reference Guides

- [`capability-matrix.md`](capability-matrix.md): generated command inventory
- [`workflows.md`](workflows.md): end-to-end task sequences
- [`schema-guide.md`](schema-guide.md): database design and migrations
- [`sql-playbook.md`](sql-playbook.md): SQL examples
- [`rls-guide.md`](rls-guide.md): Row Level Security
- [`security-guide.md`](security-guide.md): security checklist
- [`edge-function-dev-guide.md`](edge-function-dev-guide.md): Edge Functions
- [`pages-guide.md`](pages-guide.md): Pages deployment
- [`sandbox-guide.md`](sandbox-guide.md): Sandbox operations
- [`ai-gateway-guide.md`](ai-gateway-guide.md): AI Gateway
